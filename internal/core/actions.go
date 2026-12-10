package core

import (
	"log"

	"github.com/emersion/go-imap"

	"chatmail/internal/store"
)

// Local state changes apply immediately; the matching server change runs in the background.
// If the server is unreachable the local state still stands.

func (c *Core) serverOp(accountID string, fn func(a store.Account, m mailxIMAP) error) {
	a, err := c.Store.GetAccount(accountID)
	if err != nil || a.Provider == "demo" {
		return
	}
	go func() {
		lock := c.accountLock(accountID)
		lock.Lock()
		defer lock.Unlock()
		m, err := c.dial(a)
		if err != nil {
			log.Printf("server op (%s): %v", a.EmailAddress, err)
			return
		}
		defer m.Close()
		if err := fn(a, m); err != nil {
			log.Printf("server op (%s): %v", a.EmailAddress, err)
			c.setStatus(AccountStatus{AccountID: a.ID, State: "error", Message: "Server update failed: " + err.Error()})
		}
	}()
}

// groupByAccountFolder buckets server-side messages for batched IMAP commands.
func groupByAccountFolder(ms []store.Message) map[string]map[string][]uint32 {
	out := map[string]map[string][]uint32{}
	for _, m := range ms {
		if m.UID == 0 || m.Folder == "" {
			continue
		}
		if out[m.AccountID] == nil {
			out[m.AccountID] = map[string][]uint32{}
		}
		out[m.AccountID][m.Folder] = append(out[m.AccountID][m.Folder], m.UID)
	}
	return out
}

func (c *Core) pushFlag(ms []store.Message, flag string, add bool) {
	for acc, folders := range groupByAccountFolder(ms) {
		folders := folders
		c.serverOp(acc, func(a store.Account, m mailxIMAP) error {
			for f, uids := range folders {
				if err := m.SetFlag(f, uids, flag, add); err != nil {
					return err
				}
			}
			return nil
		})
	}
}

func (c *Core) changed(convIDs ...string) {
	for _, id := range convIDs {
		c.emit("conversation:updated", id)
	}
	c.emit("counts:changed", nil)
	c.updateBadge()
}

func (c *Core) MarkMessagesRead(ids []string, read bool) error {
	ms, err := c.Store.MarkRead(ids, read)
	if err != nil {
		return err
	}
	c.pushFlag(ms, imap.SeenFlag, read)
	conv := map[string]bool{}
	for _, m := range ms {
		conv[m.ConversationID] = true
	}
	for id := range conv {
		c.changed(id)
	}
	return nil
}

func (c *Core) MarkConversationsRead(ids []string, read bool) error {
	ms, err := c.Store.MarkConversationsRead(ids, read)
	if err != nil {
		return err
	}
	c.pushFlag(ms, imap.SeenFlag, read)
	c.changed(ids...)
	return nil
}

func (c *Core) MarkAllRead(accountID string) error {
	ms, err := c.Store.MarkAllRead(accountID)
	if err != nil {
		return err
	}
	c.pushFlag(ms, imap.SeenFlag, true)
	c.changed()
	c.emit("conversations:reload", nil)
	return nil
}

func (c *Core) Star(ids []string, on bool) error {
	if err := c.Store.SetConversationFlag(ids, "starred", on); err != nil {
		return err
	}
	if ms, err := c.Store.ConversationServerMessages(ids); err == nil {
		c.pushFlag(ms, imap.FlaggedFlag, on)
	}
	c.changed(ids...)
	return nil
}

// moveTo relocates conversations' server copies to a role folder (archive/trash/spam/inbox).
func (c *Core) moveTo(ids []string, role string) {
	ms, err := c.Store.ConversationServerMessages(ids)
	if err != nil {
		return
	}
	for acc, folders := range groupByAccountFolder(ms) {
		folders := folders
		accMsgs := ms
		c.serverOp(acc, func(a store.Account, m mailxIMAP) error {
			dest := ""
			switch role {
			case "archive":
				dest = m.Folders.Archive
				if dest == "" {
					dest = m.Folders.All // Gmail: leaving INBOX for All Mail = archive
				}
			case "trash":
				dest = m.Folders.Trash
			case "spam":
				dest = m.Folders.Spam
			}
			if dest == "" {
				return nil
			}
			for f, uids := range folders {
				// Archive only takes mail out of the inbox; sent copies stay where they are.
				if role == "archive" && f != m.Folders.Inbox {
					continue
				}
				if f == m.Folders.Sent && role != "trash" {
					continue
				}
				if err := m.Move(f, uids, dest); err != nil {
					return err
				}
				// New UIDs in dest are unknown without UIDPLUS; keep location for display only.
				for _, msg := range accMsgs {
					if msg.AccountID == a.ID && msg.Folder == f {
						_ = c.Store.UpdateMessageLocation(msg.ID, dest, 0)
					}
				}
			}
			return nil
		})
	}
}

func (c *Core) Archive(ids []string, on bool) error {
	if err := c.Store.SetConversationFlag(ids, "archived", on); err != nil {
		return err
	}
	if on {
		c.moveTo(ids, "archive")
	}
	c.changed(ids...)
	c.emit("conversations:reload", nil)
	return nil
}

func (c *Core) Trash(ids []string, on bool) error {
	if err := c.Store.SetConversationFlag(ids, "trashed", on); err != nil {
		return err
	}
	if on {
		c.moveTo(ids, "trash")
	}
	c.changed(ids...)
	c.emit("conversations:reload", nil)
	return nil
}

func (c *Core) Spam(ids []string, on bool) error {
	if err := c.Store.SetConversationFlag(ids, "spam", on); err != nil {
		return err
	}
	if on {
		c.moveTo(ids, "spam")
	}
	c.changed(ids...)
	c.emit("conversations:reload", nil)
	return nil
}

// DeleteForever removes trashed conversations locally (server copies remain in Trash
// until the server's own retention empties it).
func (c *Core) DeleteForever(ids []string) error {
	if err := c.Store.DeleteConversations(ids); err != nil {
		return err
	}
	c.changed()
	c.emit("conversations:reload", nil)
	return nil
}
