package mailx

import (
	"crypto/rand"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/smtp"
	"strings"
	"time"

	"github.com/emersion/go-imap"
	"github.com/emersion/go-imap/client"
)

var randRead = rand.Read

// Credentials authenticate against IMAP or SMTP: either a password or an OAuth2 access token.
type Credentials struct {
	Username    string
	Password    string
	AccessToken string
}

// ServerConfig describes one endpoint.
type ServerConfig struct {
	Host string
	Port int
}

func (s ServerConfig) addr() string { return net.JoinHostPort(s.Host, fmt.Sprint(s.Port)) }

// ---------- SASL XOAUTH2 (Gmail / Microsoft) ----------

type xoauth2 struct{ user, token string }

func (x *xoauth2) Start() (string, []byte, error) {
	return "XOAUTH2", []byte("user=" + x.user + "\x01auth=Bearer " + x.token + "\x01\x01"), nil
}

// On failure the server sends a JSON error challenge; an empty reply ends the exchange.
func (x *xoauth2) Next(challenge []byte) ([]byte, error) { return []byte{}, nil }

type smtpXOAuth2 struct{ user, token string }

func (a smtpXOAuth2) Start(_ *smtp.ServerInfo) (string, []byte, error) {
	return "XOAUTH2", []byte("user=" + a.user + "\x01auth=Bearer " + a.token + "\x01\x01"), nil
}

func (a smtpXOAuth2) Next(fromServer []byte, more bool) ([]byte, error) {
	if more {
		return nil, fmt.Errorf("xoauth2: %s", fromServer)
	}
	return nil, nil
}

// ---------- IMAP ----------

type IMAP struct {
	C       *client.Client
	Folders Folders
}

// Folders maps roles to server mailbox names, discovered via SPECIAL-USE or common names.
type Folders struct {
	Inbox, Sent, Archive, Trash, Spam, All string
}

func DialIMAP(cfg ServerConfig, cred Credentials) (*IMAP, error) {
	dialer := &net.Dialer{Timeout: 20 * time.Second}
	var c *client.Client
	var err error
	if cfg.Port == 143 {
		c, err = client.DialWithDialer(dialer, cfg.addr())
		if err == nil {
			err = c.StartTLS(&tls.Config{ServerName: cfg.Host})
		}
	} else {
		c, err = client.DialWithDialerTLS(dialer, cfg.addr(), &tls.Config{ServerName: cfg.Host})
	}
	if err != nil {
		if c != nil {
			c.Logout()
		}
		return nil, fmt.Errorf("connect %s: %w", cfg.addr(), err)
	}
	c.Timeout = 2 * time.Minute
	if cred.AccessToken != "" {
		err = c.Authenticate(&xoauth2{user: cred.Username, token: cred.AccessToken})
	} else {
		err = c.Login(cred.Username, cred.Password)
	}
	if err != nil {
		c.Logout()
		return nil, fmt.Errorf("login: %w", err)
	}
	m := &IMAP{C: c}
	if err := m.discoverFolders(); err != nil {
		c.Logout()
		return nil, err
	}
	return m, nil
}

func (m *IMAP) Close() {
	if m != nil && m.C != nil {
		_ = m.C.Logout()
	}
}

func (m *IMAP) discoverFolders() error {
	ch := make(chan *imap.MailboxInfo, 50)
	done := make(chan error, 1)
	go func() { done <- m.C.List("", "*", ch) }()
	names := map[string]string{}
	f := Folders{Inbox: "INBOX"}
	for info := range ch {
		lower := strings.ToLower(info.Name)
		names[lower] = info.Name
		for _, a := range info.Attributes {
			switch a {
			case imap.SentAttr:
				f.Sent = info.Name
			case imap.ArchiveAttr:
				f.Archive = info.Name
			case imap.TrashAttr:
				f.Trash = info.Name
			case imap.JunkAttr:
				f.Spam = info.Name
			case imap.AllAttr:
				f.All = info.Name
			}
		}
	}
	if err := <-done; err != nil {
		return fmt.Errorf("list folders: %w", err)
	}
	pick := func(cur string, cands ...string) string {
		if cur != "" {
			return cur
		}
		for _, c := range cands {
			if n, ok := names[strings.ToLower(c)]; ok {
				return n
			}
		}
		return ""
	}
	f.Sent = pick(f.Sent, "[Gmail]/Sent Mail", "Sent", "Sent Items", "Sent Messages", "INBOX.Sent")
	f.Archive = pick(f.Archive, "Archive", "Archives", "INBOX.Archive")
	f.Trash = pick(f.Trash, "[Gmail]/Trash", "Trash", "Deleted Items", "Deleted Messages", "INBOX.Trash")
	f.Spam = pick(f.Spam, "[Gmail]/Spam", "Spam", "Junk", "Junk E-mail", "INBOX.Junk")
	m.Folders = f
	return nil
}

// FetchedMessage is a message pulled from the server.
type FetchedMessage struct {
	UID   uint32
	Flags []string
	Raw   []byte
	Index int // 1-based position in this fetch run
	Total int
}

// FetchNew returns messages in folder newer than lastUID (or since `since` on first sync / UIDVALIDITY reset).
// The returned uidValidity must be persisted with the highest UID seen.
func (m *IMAP) FetchNew(folder string, uidValidity, lastUID uint32, since time.Time, handle func(FetchedMessage) error) (uint32, uint32, error) {
	mbox, err := m.C.Select(folder, true)
	if err != nil {
		return uidValidity, lastUID, fmt.Errorf("select %s: %w", folder, err)
	}
	if mbox.UidValidity != uidValidity {
		lastUID = 0
	}
	criteria := imap.NewSearchCriteria()
	if lastUID == 0 {
		criteria.Since = since
	} else {
		ss := new(imap.SeqSet)
		ss.AddRange(lastUID+1, 0)
		criteria.Uid = ss
	}
	if mbox.Messages == 0 {
		return mbox.UidValidity, lastUID, nil
	}
	uids, err := m.C.UidSearch(criteria)
	if err != nil {
		return mbox.UidValidity, lastUID, fmt.Errorf("search: %w", err)
	}
	fresh := uids[:0]
	for _, u := range uids {
		if u > lastUID {
			fresh = append(fresh, u)
		}
	}
	section := &imap.BodySectionName{Peek: true}
	items := []imap.FetchItem{imap.FetchUid, imap.FetchFlags, section.FetchItem()}
	const batch = 25
	maxUID := lastUID
	idx := 0
	for i := 0; i < len(fresh); i += batch {
		end := min(i+batch, len(fresh))
		ss := new(imap.SeqSet)
		ss.AddNum(fresh[i:end]...)
		ch := make(chan *imap.Message, batch)
		done := make(chan error, 1)
		go func() { done <- m.C.UidFetch(ss, items, ch) }()
		var herr error
		for msg := range ch {
			if herr != nil {
				continue
			}
			lit := msg.GetBody(section)
			if lit == nil {
				continue
			}
			raw, _ := io.ReadAll(lit)
			idx++
			if err := handle(FetchedMessage{UID: msg.Uid, Flags: msg.Flags, Raw: raw, Index: idx, Total: len(fresh)}); err != nil {
				herr = err
			}
			if msg.Uid > maxUID {
				maxUID = msg.Uid
			}
		}
		if err := <-done; err != nil {
			return mbox.UidValidity, maxUID, fmt.Errorf("fetch: %w", err)
		}
		if herr != nil {
			return mbox.UidValidity, maxUID, herr
		}
	}
	return mbox.UidValidity, maxUID, nil
}

// FetchRaw downloads a single message by UID (used to restore evicted attachments).
func (m *IMAP) FetchRaw(folder string, uid uint32) ([]byte, error) {
	if _, err := m.C.Select(folder, true); err != nil {
		return nil, err
	}
	var out []byte
	err := m.FetchNewOne(uid, func(raw []byte) { out = raw })
	if err == nil && out == nil {
		err = errors.New("message no longer on server")
	}
	return out, err
}

func (m *IMAP) FetchNewOne(uid uint32, cb func([]byte)) error {
	section := &imap.BodySectionName{Peek: true}
	ss := new(imap.SeqSet)
	ss.AddNum(uid)
	ch := make(chan *imap.Message, 1)
	done := make(chan error, 1)
	go func() { done <- m.C.UidFetch(ss, []imap.FetchItem{section.FetchItem()}, ch) }()
	for msg := range ch {
		if lit := msg.GetBody(section); lit != nil {
			b := make([]byte, lit.Len())
			_, _ = io.ReadFull(lit, b)
			cb(b)
		}
	}
	return <-done
}

// SetFlag adds or removes a flag (e.g. \Seen, \Flagged) on UIDs in a folder.
func (m *IMAP) SetFlag(folder string, uids []uint32, flag string, add bool) error {
	if len(uids) == 0 {
		return nil
	}
	if _, err := m.C.Select(folder, false); err != nil {
		return err
	}
	ss := new(imap.SeqSet)
	ss.AddNum(uids...)
	var op imap.FlagsOp = imap.RemoveFlags
	if add {
		op = imap.AddFlags
	}
	return m.C.UidStore(ss, imap.FormatFlagsOp(op, true), []interface{}{flag}, nil)
}

// Move moves UIDs from one folder to another (MOVE, or COPY+EXPUNGE fallback).
func (m *IMAP) Move(folder string, uids []uint32, dest string) error {
	if len(uids) == 0 || dest == "" || dest == folder {
		return nil
	}
	if _, err := m.C.Select(folder, false); err != nil {
		return err
	}
	ss := new(imap.SeqSet)
	ss.AddNum(uids...)
	return m.C.UidMove(ss, dest)
}

func (m *IMAP) Append(folder string, raw []byte) error {
	if folder == "" {
		return nil
	}
	return m.C.Append(folder, []string{imap.SeenFlag}, time.Now(), &literal{b: raw})
}

// Idle blocks until the server reports a change in INBOX, stop is closed, or timeout passes.
// If the server lacks IDLE, go-imap falls back to polling (we ask for 60 s).
func (m *IMAP) Idle(stop <-chan struct{}, timeout time.Duration) error {
	if _, err := m.C.Select(m.Folders.Inbox, true); err != nil {
		return err
	}
	updates := make(chan client.Update, 16)
	m.C.Updates = updates
	defer func() { m.C.Updates = nil }()
	idleStop := make(chan struct{})
	done := make(chan error, 1)
	go func() { done <- m.C.Idle(idleStop, &client.IdleOptions{PollInterval: 60 * time.Second}) }()
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	for {
		select {
		case u := <-updates:
			if _, ok := u.(*client.MailboxUpdate); ok {
				close(idleStop)
				return drain(done, updates)
			}
		case <-stop:
			close(idleStop)
			return drain(done, updates)
		case <-timer.C:
			close(idleStop)
			return drain(done, updates)
		case err := <-done:
			return err
		}
	}
}

func drain(done chan error, updates chan client.Update) error {
	for {
		select {
		case err := <-done:
			return err
		case <-updates:
		}
	}
}

type literal struct {
	b   []byte
	off int
}

func (l *literal) Len() int { return len(l.b) }
func (l *literal) Read(p []byte) (int, error) {
	if l.off >= len(l.b) {
		return 0, io.EOF
	}
	n := copy(p, l.b[l.off:])
	l.off += n
	return n, nil
}

// ---------- SMTP ----------

// Send delivers raw bytes. Port 465 uses implicit TLS; others require STARTTLS.
func Send(cfg ServerConfig, cred Credentials, from string, rcpts []string, raw []byte) error {
	dialer := &net.Dialer{Timeout: 20 * time.Second}
	var conn net.Conn
	var err error
	tlsCfg := &tls.Config{ServerName: cfg.Host}
	if cfg.Port == 465 {
		conn, err = tls.DialWithDialer(dialer, "tcp", cfg.addr(), tlsCfg)
	} else {
		conn, err = dialer.Dial("tcp", cfg.addr())
	}
	if err != nil {
		return fmt.Errorf("connect %s: %w", cfg.addr(), err)
	}
	_ = conn.SetDeadline(time.Now().Add(5 * time.Minute))
	c, err := smtp.NewClient(conn, cfg.Host)
	if err != nil {
		conn.Close()
		return err
	}
	defer c.Close()
	if cfg.Port != 465 {
		if ok, _ := c.Extension("STARTTLS"); !ok {
			return errors.New("server does not offer STARTTLS; refusing to send credentials in plaintext")
		}
		if err := c.StartTLS(tlsCfg); err != nil {
			return fmt.Errorf("starttls: %w", err)
		}
	}
	var auth smtp.Auth
	if cred.AccessToken != "" {
		auth = smtpXOAuth2{user: cred.Username, token: cred.AccessToken}
	} else {
		auth = smtp.PlainAuth("", cred.Username, cred.Password, cfg.Host)
	}
	if err := c.Auth(auth); err != nil {
		return fmt.Errorf("auth: %w", err)
	}
	if err := c.Mail(from); err != nil {
		return err
	}
	for _, r := range rcpts {
		if err := c.Rcpt(r); err != nil {
			return fmt.Errorf("recipient %s: %w", r, err)
		}
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(raw); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return c.Quit()
}

// TestSMTP connects and authenticates without sending.
func TestSMTP(cfg ServerConfig, cred Credentials) error {
	dialer := &net.Dialer{Timeout: 15 * time.Second}
	tlsCfg := &tls.Config{ServerName: cfg.Host}
	var conn net.Conn
	var err error
	if cfg.Port == 465 {
		conn, err = tls.DialWithDialer(dialer, "tcp", cfg.addr(), tlsCfg)
	} else {
		conn, err = dialer.Dial("tcp", cfg.addr())
	}
	if err != nil {
		return fmt.Errorf("SMTP connect: %w", err)
	}
	c, err := smtp.NewClient(conn, cfg.Host)
	if err != nil {
		conn.Close()
		return err
	}
	defer c.Close()
	if cfg.Port != 465 {
		if err := c.StartTLS(tlsCfg); err != nil {
			return fmt.Errorf("SMTP starttls: %w", err)
		}
	}
	var auth smtp.Auth
	if cred.AccessToken != "" {
		auth = smtpXOAuth2{user: cred.Username, token: cred.AccessToken}
	} else {
		auth = smtp.PlainAuth("", cred.Username, cred.Password, cfg.Host)
	}
	if err := c.Auth(auth); err != nil {
		return fmt.Errorf("SMTP auth: %w", err)
	}
	return c.Quit()
}
