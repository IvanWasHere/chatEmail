// Package core is chatMail's application layer: sync orchestration, threading, sending,
// notifications and the attachment cache. The api package exposes it to the frontend.
package core

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"time"

	"chatmail/internal/mailx"
	"chatmail/internal/oauth"
	"chatmail/internal/secrets"
	"chatmail/internal/store"
)

// Settings are global preferences, persisted as one JSON document.
type Settings struct {
	ComposerMode         string            `json:"composerMode"` // panel | modal
	Theme                string            `json:"theme"`        // light | dark | system
	NotificationsEnabled bool              `json:"notificationsEnabled"`
	DND                  bool              `json:"dnd"`
	DNDScheduled         bool              `json:"dndScheduled"`
	DNDStart             string            `json:"dndStart"` // "22:00"
	DNDEnd               string            `json:"dndEnd"`   // "07:00"
	DNDUntil             int64             `json:"dndUntil"` // unix ms; temporary DND
	FallbackWindowDays   int               `json:"fallbackWindowDays"`
	InitialSyncDays      int               `json:"initialSyncDays"`
	CacheLimitMB         int               `json:"cacheLimitMB"`
	LoadRemoteImages     bool              `json:"loadRemoteImages"`
	Gravatar             bool              `json:"gravatar"`
	MarkReadDelaySec     int               `json:"markReadDelaySec"`
	RequestReadReceipts  bool              `json:"requestReadReceipts"`
	GoogleClientID       string            `json:"googleClientId"`
	GoogleClientSecret   string            `json:"googleClientSecret"`
	MicrosoftClientID    string            `json:"microsoftClientId"`
	Shortcuts            map[string]string `json:"shortcuts"`
	Language             string            `json:"language"`
}

func DefaultSettings() Settings {
	return Settings{
		ComposerMode: "panel", Theme: "light", NotificationsEnabled: true,
		DNDStart: "22:00", DNDEnd: "07:00", FallbackWindowDays: 14, InitialSyncDays: 30,
		CacheLimitMB: 1024, MarkReadDelaySec: 3, Shortcuts: map[string]string{}, Language: "en",
	}
}

type Core struct {
	ctx   context.Context
	Store *store.Store
	emit  func(event string, data any)

	mu      sync.Mutex
	runners map[string]*runner
	acctMu  map[string]*sync.Mutex // serialises server-side actions per account

	settingsMu sync.RWMutex
	settings   Settings

	sendKick chan struct{}
	notifier *notifier
	status   map[string]AccountStatus
}

type AccountStatus struct {
	AccountID string `json:"accountId"`
	State     string `json:"state"` // idle | syncing | error | offline
	Message   string `json:"message"`
	Fetched   int    `json:"fetched"`
	Total     int    `json:"total"`
	At        int64  `json:"at"`
}

func New(st *store.Store) *Core {
	c := &Core{
		Store:    st,
		emit:     func(string, any) {},
		runners:  map[string]*runner{},
		acctMu:   map[string]*sync.Mutex{},
		sendKick: make(chan struct{}, 1),
		status:   map[string]AccountStatus{},
	}
	c.settings = DefaultSettings()
	if raw := st.GetSetting("app", ""); raw != "" {
		_ = json.Unmarshal([]byte(raw), &c.settings)
	}
	if c.settings.Shortcuts == nil {
		c.settings.Shortcuts = map[string]string{}
	}
	c.notifier = newNotifier(c)
	return c
}

// Start wires the Wails context and launches background work.
func (c *Core) Start(ctx context.Context, emit func(string, any)) {
	c.ctx = ctx
	c.emit = emit
	c.notifier.init(ctx)
	_ = c.Store.RequeueInterrupted()
	go c.scheduler(ctx)
	go c.enforceCacheLimit()
	accs, err := c.Store.ListAccounts()
	if err != nil {
		log.Println("list accounts:", err)
		return
	}
	for _, a := range accs {
		c.startRunner(a)
	}
	c.updateBadge()
}

func (c *Core) Ctx() context.Context { return c.ctx }

func (c *Core) Emit(event string, data any) { c.emit(event, data) }

func (c *Core) Settings() Settings {
	c.settingsMu.RLock()
	defer c.settingsMu.RUnlock()
	return c.settings
}

func (c *Core) SaveSettings(s Settings) error {
	if s.FallbackWindowDays <= 0 {
		s.FallbackWindowDays = 14
	}
	if s.InitialSyncDays <= 0 {
		s.InitialSyncDays = 30
	}
	if s.CacheLimitMB <= 0 {
		s.CacheLimitMB = 1024
	}
	if s.Shortcuts == nil {
		s.Shortcuts = map[string]string{}
	}
	b, err := json.Marshal(s)
	if err != nil {
		return err
	}
	if err := c.Store.SetSetting("app", string(b)); err != nil {
		return err
	}
	c.settingsMu.Lock()
	c.settings = s
	c.settingsMu.Unlock()
	go c.enforceCacheLimit()
	c.emit("settings:changed", s)
	return nil
}

func (c *Core) accountLock(id string) *sync.Mutex {
	c.mu.Lock()
	defer c.mu.Unlock()
	m, ok := c.acctMu[id]
	if !ok {
		m = &sync.Mutex{}
		c.acctMu[id] = m
	}
	return m
}

func (c *Core) setStatus(s AccountStatus) {
	s.At = store.Now()
	c.mu.Lock()
	c.status[s.AccountID] = s
	c.mu.Unlock()
	c.emit("account:status", s)
}

func (c *Core) Statuses() []AccountStatus {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]AccountStatus, 0, len(c.status))
	for _, s := range c.status {
		out = append(out, s)
	}
	return out
}

func (c *Core) oauthClient(provider string) oauth.ClientConfig {
	s := c.Settings()
	switch provider {
	case "gmail":
		id, sec := s.GoogleClientID, s.GoogleClientSecret
		if id == "" {
			id, sec = os.Getenv("CHATMAIL_GOOGLE_CLIENT_ID"), os.Getenv("CHATMAIL_GOOGLE_CLIENT_SECRET")
		}
		return oauth.ClientConfig{ClientID: id, ClientSecret: sec}
	case "microsoft":
		id := s.MicrosoftClientID
		if id == "" {
			id = os.Getenv("CHATMAIL_MICROSOFT_CLIENT_ID")
		}
		return oauth.ClientConfig{ClientID: id}
	}
	return oauth.ClientConfig{}
}

// credentials loads the account's secret from the OS keychain and, for OAuth accounts,
// exchanges the refresh token for a short-lived access token.
func (c *Core) credentials(a store.Account) (mailx.Credentials, error) {
	sec, err := secrets.Load(a.ID)
	if err != nil {
		return mailx.Credentials{}, err
	}
	cred := mailx.Credentials{Username: a.Username}
	if cred.Username == "" {
		cred.Username = a.EmailAddress
	}
	if a.AuthType == "oauth" {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		tok, err := oauth.AccessToken(ctx, a.Provider, c.oauthClient(a.Provider), sec.RefreshToken)
		if err != nil {
			return cred, err
		}
		cred.AccessToken = tok
		return cred, nil
	}
	cred.Password = sec.Password
	return cred, nil
}

func (c *Core) dial(a store.Account) (*mailx.IMAP, error) {
	cred, err := c.credentials(a)
	if err != nil {
		return nil, err
	}
	return mailx.DialIMAP(mailx.ServerConfig{Host: a.IMAPServer, Port: a.IMAPPort}, cred)
}

func (c *Core) ownAddress(a store.Account, email string) bool {
	return strings.EqualFold(strings.TrimSpace(email), a.EmailAddress)
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func fmtErr(format string, a ...any) error { return fmt.Errorf(format, a...) }
