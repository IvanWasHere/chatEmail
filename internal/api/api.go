// Package api is the IPC surface bound to the frontend, grouped by domain (PRD §10.2).
// Each struct becomes a generated TypeScript module under frontend/wailsjs/go/api/.
package api

import (
	"encoding/base64"
	"errors"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"chatmail/internal/core"
	"chatmail/internal/store"
)

type base struct{ c *core.Core }

// ---------------- accounts.* ----------------

type Accounts struct{ base }

type Preset struct {
	IMAPServer string `json:"imapServer"`
	IMAPPort   int    `json:"imapPort"`
	SMTPServer string `json:"smtpServer"`
	SMTPPort   int    `json:"smtpPort"`
	OAuthReady bool   `json:"oauthReady"`
}

func (a *Accounts) List() ([]store.Account, error)                     { return a.c.Store.ListAccounts() }
func (a *Accounts) Add(in core.NewAccountInput) (store.Account, error) { return a.c.AddAccount(in) }
func (a *Accounts) AddDemo() (store.Account, error)                    { return a.c.AddDemoAccount() }
func (a *Accounts) Remove(id string) error {
	err := a.c.RemoveAccount(id)
	go a.c.PurgeOrphanFiles()
	return err
}
func (a *Accounts) Update(acc store.Account, newPassword string) error {
	return a.c.UpdateAccount(acc, newPassword)
}
func (a *Accounts) TestConnection(in core.NewAccountInput) error { return a.c.TestAccount(in) }
func (a *Accounts) Sync(id string)                               { a.c.TriggerSync(id) }
func (a *Accounts) Statuses() []core.AccountStatus               { return a.c.Statuses() }
func (a *Accounts) Colors() []string                             { return core.AccountColors }
func (a *Accounts) Presets(provider string) Preset {
	h, p, sh, sp := core.Presets(provider)
	s := a.c.Settings()
	ready := (provider == "gmail" && s.GoogleClientID != "") || (provider == "microsoft" && s.MicrosoftClientID != "")
	return Preset{IMAPServer: h, IMAPPort: p, SMTPServer: sh, SMTPPort: sp, OAuthReady: ready}
}

// ---------------- conversations.* ----------------

type Conversations struct{ base }

func (s *Conversations) List(f store.ListFilter) ([]store.Conversation, error) {
	return s.c.Store.ListConversations(f)
}
func (s *Conversations) Get(id string) (core.ConversationView, error) {
	return s.c.OpenConversation(id, 0)
}
func (s *Conversations) LoadOlder(id string, before int64) (core.ConversationView, error) {
	return s.c.OpenConversation(id, before)
}
func (s *Conversations) MarkRead(ids []string, read bool) error {
	return s.c.MarkConversationsRead(ids, read)
}
func (s *Conversations) MarkMessagesRead(ids []string, read bool) error {
	return s.c.MarkMessagesRead(ids, read)
}
func (s *Conversations) MarkAllRead(accountID string) error  { return s.c.MarkAllRead(accountID) }
func (s *Conversations) Star(ids []string, on bool) error    { return s.c.Star(ids, on) }
func (s *Conversations) Archive(ids []string, on bool) error { return s.c.Archive(ids, on) }
func (s *Conversations) Trash(ids []string, on bool) error   { return s.c.Trash(ids, on) }
func (s *Conversations) Spam(ids []string, on bool) error    { return s.c.Spam(ids, on) }
func (s *Conversations) DeleteForever(ids []string) error    { return s.c.DeleteForever(ids) }
func (s *Conversations) AssignLabel(ids []string, labelID string, on bool) error {
	var err error
	if on {
		err = s.c.Store.ApplyLabel(ids, labelID)
	} else {
		err = s.c.Store.RemoveLabel(ids, labelID)
	}
	if err == nil {
		for _, id := range ids {
			s.c.Emit("conversation:updated", id)
		}
		s.c.Emit("labels:changed", nil)
	}
	return err
}
func (s *Conversations) Merge(targetID string, sourceIDs []string) error {
	if err := s.c.Store.MergeConversations(targetID, sourceIDs); err != nil {
		return err
	}
	s.c.Emit("conversations:reload", nil)
	return nil
}
func (s *Conversations) Split(messageID string) (string, error) {
	id, err := s.c.Store.SplitConversation(messageID)
	if err == nil {
		s.c.Emit("conversations:reload", nil)
	}
	return id, err
}
func (s *Conversations) Counts() (map[string]int, error) { return s.c.Store.ViewCounts() }
func (s *Conversations) Print(id string) error           { return s.c.PrintConversation(id) }

// ---------------- messages.* ----------------

type Messages struct{ base }

func (m *Messages) Send(d store.Draft) (core.SendResult, error)  { return m.c.Send(d) }
func (m *Messages) SaveDraft(d store.Draft) (store.Draft, error) { return m.c.SaveDraft(d) }
func (m *Messages) ScheduleSend(d store.Draft, at int64) (core.SendResult, error) {
	return m.c.ScheduleSend(d, at)
}
func (m *Messages) CancelScheduled(id string) error         { return m.c.CancelScheduled(id) }
func (m *Messages) DiscardDraft(id string) error            { return m.c.DiscardDraft(id) }
func (m *Messages) GetDraft(id string) (store.Draft, error) { return m.c.Store.GetDraft(id) }
func (m *Messages) ListDrafts() ([]store.Draft, error)      { return m.c.Store.ListDrafts() }
func (m *Messages) ReplyContext(messageID, mode string) (store.Draft, error) {
	return m.c.ReplyContext(messageID, mode)
}
func (m *Messages) ReplyContextForConversation(convID, mode string) (store.Draft, error) {
	return m.c.ReplyContextForConversation(convID, mode)
}

// Forward prepares a forward draft of a message (attachments are carried over at send time).
func (m *Messages) Forward(messageID string) (store.Draft, error) {
	return m.c.ReplyContext(messageID, "forward")
}

func (m *Messages) Delete(messageID string) error {
	msg, err := m.c.Store.GetMessage(messageID)
	if err != nil {
		return err
	}
	if err := m.c.Store.DeleteMessage(messageID); err != nil {
		return err
	}
	m.c.Emit("conversation:updated", msg.ConversationID)
	m.c.Emit("conversations:reload", nil)
	return nil
}

func (m *Messages) PickAttachments(draftID string) ([]store.DraftAttachment, error) {
	paths, err := runtime.OpenMultipleFilesDialog(m.c.Ctx(), runtime.OpenDialogOptions{Title: "Attach files"})
	if err != nil || len(paths) == 0 {
		return []store.DraftAttachment{}, err
	}
	return m.c.AddDraftFiles(draftID, paths)
}

func (m *Messages) AddFiles(draftID string, paths []string) ([]store.DraftAttachment, error) {
	return m.c.AddDraftFiles(draftID, paths)
}

func (m *Messages) AddPastedFile(draftID, filename, mimeType, dataBase64 string) (store.DraftAttachment, error) {
	if i := strings.Index(dataBase64, ","); i >= 0 && strings.HasPrefix(dataBase64, "data:") {
		dataBase64 = dataBase64[i+1:]
	}
	data, err := base64.StdEncoding.DecodeString(dataBase64)
	if err != nil {
		return store.DraftAttachment{}, errors.New("could not read pasted file")
	}
	return m.c.AddDraftBytes(draftID, filename, mimeType, data)
}

func (m *Messages) OpenAttachment(id string) error { return m.c.OpenAttachment(id) }

func (m *Messages) SaveAttachmentAs(id string) (string, error) {
	att, _, _, _, _, err := m.c.Store.GetAttachment(id)
	if err != nil {
		return "", err
	}
	dest, err := runtime.SaveFileDialog(m.c.Ctx(), runtime.SaveDialogOptions{Title: "Save attachment", DefaultFilename: att.Filename})
	if err != nil || dest == "" {
		return "", err
	}
	return dest, m.c.SaveAttachmentTo(id, dest)
}

// ---------------- contacts.* ----------------

type Contacts struct{ base }

func (s *Contacts) List() ([]store.Contact, error) {
	return s.c.Store.ListContacts(2000, s.c.Settings().Gravatar)
}
func (s *Contacts) Search(q string) ([]store.Contact, error) {
	return s.c.Store.SearchContacts(q, 10, s.c.Settings().Gravatar)
}
func (s *Contacts) Get(id string) (store.ContactDetail, error) {
	return s.c.Store.ContactDetail(id, s.c.Settings().Gravatar)
}
func (s *Contacts) Update(ct store.Contact) error {
	err := s.c.Store.UpdateContact(ct)
	s.c.Emit("contacts:changed", nil)
	return err
}
func (s *Contacts) Add(name string, emails []string, notes string) (store.Contact, error) {
	ct, err := s.c.Store.AddContact(name, emails, notes)
	s.c.Emit("contacts:changed", nil)
	return ct, err
}
func (s *Contacts) Merge(targetID string, sourceIDs []string) error {
	err := s.c.Store.MergeContacts(targetID, sourceIDs)
	s.c.Emit("contacts:changed", nil)
	return err
}
func (s *Contacts) Delete(id string) error {
	err := s.c.Store.DeleteContact(id)
	s.c.Emit("contacts:changed", nil)
	return err
}

// ---------------- labels.* ----------------

type Labels struct{ base }

func (s *Labels) List() ([]store.Label, error) { return s.c.Store.ListLabels() }
func (s *Labels) Create(l store.Label) (store.Label, error) {
	l.Name = strings.TrimSpace(l.Name)
	if l.Name == "" {
		return l, errors.New("label name is required")
	}
	err := s.c.Store.CreateLabel(&l)
	s.c.Emit("labels:changed", nil)
	return l, err
}
func (s *Labels) Update(l store.Label) error {
	err := s.c.Store.UpdateLabel(l)
	s.c.Emit("labels:changed", nil)
	return err
}
func (s *Labels) Delete(id string) error {
	err := s.c.Store.DeleteLabel(id)
	s.c.Emit("labels:changed", nil)
	s.c.Emit("conversations:reload", nil)
	return err
}
func (s *Labels) Apply(convIDs []string, labelID string) error {
	return (&Conversations{s.base}).AssignLabel(convIDs, labelID, true)
}
func (s *Labels) Remove(convIDs []string, labelID string) error {
	return (&Conversations{s.base}).AssignLabel(convIDs, labelID, false)
}

// ---------------- search.* ----------------

type Search struct{ base }

func (s *Search) Query(q store.SearchQuery) (store.SearchResults, error) {
	return s.c.Store.Search(q, s.c.Settings().Gravatar)
}

// ---------------- notifications.* ----------------

type Notifications struct{ base }

type NotificationSettings struct {
	Enabled      bool            `json:"enabled"`
	DND          bool            `json:"dnd"`
	DNDScheduled bool            `json:"dndScheduled"`
	DNDStart     string          `json:"dndStart"`
	DNDEnd       string          `json:"dndEnd"`
	DNDUntil     int64           `json:"dndUntil"`
	PerAccount   map[string]bool `json:"perAccount"`
}

func (n *Notifications) GetSettings() (NotificationSettings, error) {
	s := n.c.Settings()
	out := NotificationSettings{Enabled: s.NotificationsEnabled, DND: s.DND, DNDScheduled: s.DNDScheduled,
		DNDStart: s.DNDStart, DNDEnd: s.DNDEnd, DNDUntil: s.DNDUntil, PerAccount: map[string]bool{}}
	accs, err := n.c.Store.ListAccounts()
	for _, a := range accs {
		out.PerAccount[a.ID] = a.Notify
	}
	return out, err
}

func (n *Notifications) UpdateSettings(ns NotificationSettings) error {
	s := n.c.Settings()
	s.NotificationsEnabled, s.DND, s.DNDScheduled, s.DNDStart, s.DNDEnd, s.DNDUntil =
		ns.Enabled, ns.DND, ns.DNDScheduled, ns.DNDStart, ns.DNDEnd, ns.DNDUntil
	if err := n.c.SaveSettings(s); err != nil {
		return err
	}
	accs, _ := n.c.Store.ListAccounts()
	for _, a := range accs {
		if v, ok := ns.PerAccount[a.ID]; ok && v != a.Notify {
			a.Notify = v
			_ = n.c.Store.UpdateAccount(a)
		}
	}
	n.c.Emit("accounts:changed", nil)
	return nil
}

// TriggerDND turns Do Not Disturb on for the given minutes (0 = until turned off, -1 = off).
func (n *Notifications) TriggerDND(minutes int) error {
	s := n.c.Settings()
	switch {
	case minutes < 0:
		s.DND, s.DNDUntil = false, 0
	case minutes == 0:
		s.DND, s.DNDUntil = true, 0
	default:
		s.DND, s.DNDUntil = false, time.Now().Add(time.Duration(minutes)*time.Minute).UnixMilli()
	}
	return n.c.SaveSettings(s)
}

// ---------------- settings ----------------

type Settings struct{ base }

type AppInfo struct {
	Version  string `json:"version"`
	DataDir  string `json:"dataDir"`
	Messages int    `json:"messages"`
	Platform string `json:"platform"`
}

func (s *Settings) Get() core.Settings         { return s.c.Settings() }
func (s *Settings) Save(v core.Settings) error { return s.c.SaveSettings(v) }
func (s *Settings) Info() AppInfo {
	env := runtime.Environment(s.c.Ctx())
	return AppInfo{Version: Version, DataDir: s.c.Store.Dir, Messages: s.c.Store.MessageCount(), Platform: env.Platform}
}
func (s *Settings) OpenURL(url string) {
	if strings.HasPrefix(url, "http://") || strings.HasPrefix(url, "https://") || strings.HasPrefix(url, "mailto:") {
		runtime.BrowserOpenURL(s.c.Ctx(), url)
	}
}
func (s *Settings) SetTitle(title string) { runtime.WindowSetTitle(s.c.Ctx(), title) }

// Version is shown in Settings → About. Release builds set it from the git tag:
// -ldflags "-X chatmail/internal/api.Version=1.2.3"
var Version = "0.1.0-dev"

// Services builds every bound service around one core.
func Services(c *core.Core) []interface{} {
	b := base{c}
	return []interface{}{
		&Accounts{b}, &Conversations{b}, &Messages{b}, &Contacts{b}, &Labels{b},
		&Search{b}, &Notifications{b}, &Settings{b},
	}
}
