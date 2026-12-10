package core

import (
	"context"
	"errors"
	"log"
	"net"
	"slices"
	"time"

	"github.com/emersion/go-imap"

	"mintmail/internal/mailx"
	"mintmail/internal/store"
)

// runner owns the long-lived sync loop of one account.
type runner struct {
	cancel  context.CancelFunc
	trigger chan struct{}
}

func (c *Core) startRunner(a store.Account) {
	if a.Provider == "demo" {
		c.setStatus(AccountStatus{AccountID: a.ID, State: "idle", Message: "Demo account"})
		return
	}
	c.mu.Lock()
	if _, ok := c.runners[a.ID]; ok {
		c.mu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	r := &runner{cancel: cancel, trigger: make(chan struct{}, 1)}
	c.runners[a.ID] = r
	c.mu.Unlock()
	go c.runAccount(ctx, a.ID, r)
}

func (c *Core) stopRunner(id string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if r, ok := c.runners[id]; ok {
		r.cancel()
		delete(c.runners, id)
	}
	delete(c.status, id)
}

// TriggerSync wakes an account's loop for an immediate incremental sync.
func (c *Core) TriggerSync(id string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for aid, r := range c.runners {
		if id == "" || aid == id {
			select {
			case r.trigger <- struct{}{}:
			default:
			}
		}
	}
}

func (c *Core) runAccount(ctx context.Context, id string, r *runner) {
	backoff := 5 * time.Second
	for ctx.Err() == nil {
		a, err := c.Store.GetAccount(id)
		if err != nil {
			return // account removed
		}
		err = c.syncSession(ctx, a, r)
		if ctx.Err() != nil {
			return
		}
		state := "error"
		var nerr net.Error
		if errors.As(err, &nerr) || errors.Is(err, context.DeadlineExceeded) {
			state = "offline"
		}
		c.setStatus(AccountStatus{AccountID: id, State: state, Message: errString(err)})
		log.Printf("sync %s: %v (retry in %s)", a.EmailAddress, err, backoff)
		select {
		case <-ctx.Done():
			return
		case <-time.After(backoff):
		case <-r.trigger:
		}
		backoff = min(backoff*2, 5*time.Minute)
	}
}

// syncSession holds one IMAP connection: sync, then IDLE until something changes, repeat.
func (c *Core) syncSession(ctx context.Context, a store.Account, r *runner) error {
	m, err := c.dial(a)
	if err != nil {
		return err
	}
	defer m.Close()
	for ctx.Err() == nil {
		if err := c.syncFolders(a, m); err != nil {
			return err
		}
		c.setStatus(AccountStatus{AccountID: a.ID, State: "idle", Message: "Up to date"})
		stop := make(chan struct{})
		go func() {
			select {
			case <-ctx.Done():
			case <-r.trigger:
			case <-stop:
				return
			}
			close(stop)
		}()
		// Servers drop idle connections after ~30 min; re-issue well before that.
		err := m.Idle(stop, 20*time.Minute)
		select {
		case <-stop:
		default:
			close(stop)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (c *Core) syncFolders(a store.Account, m *mailx.IMAP) error {
	folders := []struct {
		name     string
		outbound bool
	}{{m.Folders.Inbox, false}}
	if m.Folders.Sent != "" {
		folders = append(folders, struct {
			name     string
			outbound bool
		}{m.Folders.Sent, true})
	}
	since := time.Now().AddDate(0, 0, -c.Settings().InitialSyncDays)
	for _, f := range folders {
		st, err := c.Store.GetSyncState(a.ID, f.name)
		if err != nil {
			return err
		}
		initial := st.LastUID == 0
		if initial {
			c.setStatus(AccountStatus{AccountID: a.ID, State: "syncing", Message: "Fetching " + f.name})
		}
		lastProgress := time.Time{}
		validity, last, err := m.FetchNew(f.name, st.UIDValidity, st.LastUID, since, func(fm mailx.FetchedMessage) error {
			p, perr := mailx.Parse(fm.Raw)
			if perr != nil {
				log.Printf("parse uid %d in %s: %v", fm.UID, f.name, perr)
				return nil
			}
			seen := slices.Contains(fm.Flags, imap.SeenFlag)
			if _, err := c.ingest(a, p, ingestOpts{Folder: f.name, UID: fm.UID, Seen: seen, Notify: !initial, Outbound: f.outbound}); err != nil {
				return err
			}
			if slices.Contains(fm.Flags, imap.FlaggedFlag) {
				if id, ok := c.Store.MessageExists(a.ID, p.MessageID); ok {
					if msg, err := c.Store.GetMessage(id); err == nil {
						_ = c.Store.SetConversationFlag([]string{msg.ConversationID}, "starred", true)
					}
				}
			}
			if initial && (time.Since(lastProgress) > 300*time.Millisecond || fm.Index == fm.Total) {
				lastProgress = time.Now()
				st := AccountStatus{AccountID: a.ID, State: "syncing", Message: "Syncing " + f.name, Fetched: fm.Index, Total: fm.Total}
				c.setStatus(st)
				c.emit("sync:progress", st)
			}
			return nil
		})
		if last > st.LastUID || validity != st.UIDValidity {
			_ = c.Store.SaveSyncState(store.SyncState{AccountID: a.ID, Folder: f.name, UIDValidity: validity, LastUID: last})
		}
		if err != nil {
			return err
		}
	}
	_ = c.Store.TouchAccountSynced(a.ID)
	c.emit("sync:done", a.ID)
	c.updateBadge()
	go c.enforceCacheLimit()
	return nil
}

// TestConnection validates IMAP and SMTP settings with the given credentials.
func TestConnection(a store.Account, cred mailx.Credentials) error {
	m, err := mailx.DialIMAP(mailx.ServerConfig{Host: a.IMAPServer, Port: a.IMAPPort}, cred)
	if err != nil {
		return err
	}
	m.Close()
	return mailx.TestSMTP(mailx.ServerConfig{Host: a.SMTPServer, Port: a.SMTPPort}, cred)
}
