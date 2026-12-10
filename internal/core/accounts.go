package core

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"chatmail/internal/mailx"
	"chatmail/internal/oauth"
	"chatmail/internal/secrets"
	"chatmail/internal/store"
)

// AccountColors is the fixed palette of 6 pastel account accents (PRD §6.1).
var AccountColors = []string{"#A8E6CF", "#FFAAA5", "#B3E5FC", "#FFD3B6", "#E6E6FA", "#FFF5BA"}

const MaxAccounts = 5

// NewAccountInput is what the onboarding wizard collects.
type NewAccountInput struct {
	Provider    string `json:"provider"` // gmail | microsoft | imap
	AuthType    string `json:"authType"` // password | oauth
	Email       string `json:"email"`
	DisplayName string `json:"displayName"`
	Username    string `json:"username"`
	Password    string `json:"password"`
	IMAPServer  string `json:"imapServer"`
	IMAPPort    int    `json:"imapPort"`
	SMTPServer  string `json:"smtpServer"`
	SMTPPort    int    `json:"smtpPort"`
}

// Presets fills server settings for well-known providers.
func Presets(provider string) (imapHost string, imapPort int, smtpHost string, smtpPort int) {
	switch provider {
	case "gmail":
		return "imap.gmail.com", 993, "smtp.gmail.com", 465
	case "microsoft":
		return "outlook.office365.com", 993, "smtp.office365.com", 587
	}
	return "", 993, "", 465
}

func (in *NewAccountInput) normalize() error {
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	if !strings.Contains(in.Email, "@") {
		return errors.New("enter a valid email address")
	}
	if in.Provider == "" {
		in.Provider = "imap"
	}
	if in.AuthType == "" {
		in.AuthType = "password"
	}
	if in.Provider == "gmail" || in.Provider == "microsoft" {
		h, p, sh, sp := Presets(in.Provider)
		if in.IMAPServer == "" {
			in.IMAPServer, in.IMAPPort = h, p
		}
		if in.SMTPServer == "" {
			in.SMTPServer, in.SMTPPort = sh, sp
		}
	}
	if in.IMAPPort == 0 {
		in.IMAPPort = 993
	}
	if in.SMTPPort == 0 {
		in.SMTPPort = 465
	}
	if in.Username == "" {
		in.Username = in.Email
	}
	if in.IMAPServer == "" || in.SMTPServer == "" {
		return errors.New("IMAP and SMTP servers are required")
	}
	return nil
}

func (in NewAccountInput) account() store.Account {
	return store.Account{
		Provider: in.Provider, AuthType: in.AuthType, EmailAddress: in.Email, DisplayName: in.DisplayName,
		Username: in.Username, IMAPServer: in.IMAPServer, IMAPPort: in.IMAPPort,
		SMTPServer: in.SMTPServer, SMTPPort: in.SMTPPort, Notify: true,
	}
}

// TestAccount validates a password-based configuration without saving it.
func (c *Core) TestAccount(in NewAccountInput) error {
	if err := in.normalize(); err != nil {
		return err
	}
	return TestConnection(in.account(), mailx.Credentials{Username: in.Username, Password: in.Password})
}

func (c *Core) nextColor() string {
	accs, _ := c.Store.ListAccounts()
	used := map[string]bool{}
	for _, a := range accs {
		used[a.Color] = true
	}
	for _, col := range AccountColors {
		if !used[col] {
			return col
		}
	}
	return AccountColors[len(accs)%len(AccountColors)]
}

func (c *Core) checkLimit(email string) error {
	accs, _ := c.Store.ListAccounts()
	if len(accs) >= MaxAccounts {
		return errors.New("chatMail supports up to 5 accounts")
	}
	for _, a := range accs {
		if strings.EqualFold(a.EmailAddress, email) {
			return errors.New("this account is already connected")
		}
	}
	return nil
}

// AddAccount validates, stores credentials in the OS keychain and starts the initial sync.
func (c *Core) AddAccount(in NewAccountInput) (store.Account, error) {
	if err := in.normalize(); err != nil {
		return store.Account{}, err
	}
	if err := c.checkLimit(in.Email); err != nil {
		return store.Account{}, err
	}
	a := in.account()
	a.Color = c.nextColor()
	var sec secrets.Secret
	if in.AuthType == "oauth" {
		tok, err := oauth.Authorize(context.Background(), in.Provider, c.oauthClient(in.Provider), in.Email, func(u string) {
			runtime.BrowserOpenURL(c.ctx, u)
		})
		if err != nil {
			return store.Account{}, err
		}
		if tok.RefreshToken == "" {
			return store.Account{}, errors.New("the provider did not return a refresh token")
		}
		sec.RefreshToken = tok.RefreshToken
		if err := TestConnection(a, mailx.Credentials{Username: a.Username, AccessToken: tok.AccessToken}); err != nil {
			return store.Account{}, err
		}
	} else {
		if err := TestConnection(a, mailx.Credentials{Username: in.Username, Password: in.Password}); err != nil {
			return store.Account{}, err
		}
		sec.Password = in.Password
	}
	if err := c.Store.InsertAccount(&a); err != nil {
		return a, err
	}
	if err := secrets.Save(a.ID, sec); err != nil {
		_ = c.Store.DeleteAccount(a.ID)
		return a, errors.New("could not save credentials to the system keychain: " + err.Error())
	}
	c.emit("accounts:changed", nil)
	c.startRunner(a)
	return a, nil
}

func (c *Core) UpdateAccount(a store.Account, newPassword string) error {
	cur, err := c.Store.GetAccount(a.ID)
	if err != nil {
		return err
	}
	cur.DisplayName, cur.Color, cur.Signature, cur.Notify = a.DisplayName, a.Color, a.Signature, a.Notify
	serverChanged := false
	if a.IMAPServer != "" && cur.Provider == "imap" {
		serverChanged = cur.IMAPServer != a.IMAPServer || cur.IMAPPort != a.IMAPPort || cur.SMTPServer != a.SMTPServer ||
			cur.SMTPPort != a.SMTPPort || cur.Username != a.Username
		cur.IMAPServer, cur.IMAPPort, cur.SMTPServer, cur.SMTPPort = a.IMAPServer, a.IMAPPort, a.SMTPServer, a.SMTPPort
		if a.Username != "" {
			cur.Username = a.Username
		}
	}
	if newPassword != "" {
		if err := TestConnection(cur, mailx.Credentials{Username: cur.Username, Password: newPassword}); err != nil {
			return err
		}
		if err := secrets.Save(cur.ID, secrets.Secret{Password: newPassword}); err != nil {
			return err
		}
		serverChanged = true
	}
	if err := c.Store.UpdateAccount(cur); err != nil {
		return err
	}
	if serverChanged {
		c.stopRunner(cur.ID)
		c.startRunner(cur)
	}
	c.emit("accounts:changed", nil)
	return nil
}

func (c *Core) RemoveAccount(id string) error {
	c.stopRunner(id)
	if err := c.Store.DeleteAccount(id); err != nil {
		return err
	}
	_ = secrets.Delete(id)
	c.emit("accounts:changed", nil)
	c.emit("conversations:reload", nil)
	c.updateBadge()
	return nil
}

// PurgeOrphanFiles deletes cached attachment files no longer referenced (after account removal).
func (c *Core) PurgeOrphanFiles() {
	entries, err := os.ReadDir(c.Store.AttachmentDir())
	if err != nil {
		return
	}
	atts, _ := c.Store.CachedAttachmentsLRU()
	keep := map[string]bool{}
	for _, a := range atts {
		keep[filepath.Base(a.LocalPath)] = true
	}
	for _, e := range entries {
		if !keep[e.Name()] {
			_ = os.Remove(filepath.Join(c.Store.AttachmentDir(), e.Name()))
		}
	}
}
