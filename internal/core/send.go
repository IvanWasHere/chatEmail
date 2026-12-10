package core

import (
	"context"
	"errors"
	"fmt"
	"html"
	"log"
	"mime"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	"mintmail/internal/mailx"
	"mintmail/internal/store"
)

type mailxIMAP = *mailx.IMAP

type SendResult struct {
	DraftID        string `json:"draftId"`
	MessageID      string `json:"messageId"`
	ConversationID string `json:"conversationId"`
	Status         string `json:"status"` // sent | queued | failed | scheduled
	Error          string `json:"error"`
}

func (c *Core) DraftDir(draftID string) string {
	return filepath.Join(c.Store.Dir, "drafts", draftID)
}

// SaveDraft persists the composer state (autosave + crash safety).
func (c *Core) SaveDraft(d store.Draft) (store.Draft, error) {
	if d.Status == "" || d.Status == "failed" {
		d.Status = "draft"
	}
	if err := c.Store.SaveDraft(&d); err != nil {
		return d, err
	}
	c.emit("draft:saved", map[string]any{"draftId": d.ID, "timestamp": d.UpdatedAt, "conversationId": d.ConversationID})
	return d, nil
}

func (c *Core) DiscardDraft(id string) error {
	d, err := c.Store.GetDraft(id)
	if err != nil {
		return err
	}
	_ = os.RemoveAll(c.DraftDir(id))
	if err := c.Store.DeleteDraft(id); err != nil {
		return err
	}
	c.emit("draft:saved", map[string]any{"draftId": id, "deleted": true, "conversationId": d.ConversationID})
	c.changed(d.ConversationID)
	return nil
}

// AddDraftFiles copies files into the draft's own directory so a draft survives the originals moving.
func (c *Core) AddDraftFiles(draftID string, paths []string) ([]store.DraftAttachment, error) {
	dir := c.DraftDir(draftID)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	out := []store.DraftAttachment{}
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			return out, err
		}
		da, err := c.writeDraftFile(dir, filepath.Base(p), data)
		if err != nil {
			return out, err
		}
		out = append(out, da)
	}
	return out, nil
}

func (c *Core) AddDraftBytes(draftID, filename, mimeType string, data []byte) (store.DraftAttachment, error) {
	dir := c.DraftDir(draftID)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return store.DraftAttachment{}, err
	}
	da, err := c.writeDraftFile(dir, filename, data)
	if mimeType != "" {
		da.MimeType = mimeType
	}
	return da, err
}

func (c *Core) writeDraftFile(dir, name string, data []byte) (store.DraftAttachment, error) {
	path := filepath.Join(dir, fmt.Sprintf("%d-%s", time.Now().UnixNano(), safeName(name)))
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return store.DraftAttachment{}, err
	}
	mt := mime.TypeByExtension(filepath.Ext(name))
	if mt == "" {
		mt = "application/octet-stream"
	}
	return store.DraftAttachment{Path: path, Filename: name, MimeType: mt, SizeBytes: int64(len(data))}, nil
}

// Send attempts delivery right away. On failure the draft is queued for retry
// (3 attempts with exponential backoff; network outages wait for reconnection).
func (c *Core) Send(d store.Draft) (SendResult, error) {
	if len(d.To)+len(d.Cc)+len(d.Bcc) == 0 {
		return SendResult{}, errors.New("add at least one recipient")
	}
	d.Status = "sending"
	d.Attempts = 0
	d.LastError = ""
	if err := c.Store.SaveDraft(&d); err != nil {
		return SendResult{}, err
	}
	res := c.deliver(d)
	return res, nil
}

// ScheduleSend stores the draft with a future send time; the scheduler dispatches it.
func (c *Core) ScheduleSend(d store.Draft, at int64) (SendResult, error) {
	if len(d.To)+len(d.Cc)+len(d.Bcc) == 0 {
		return SendResult{}, errors.New("add at least one recipient")
	}
	if at <= store.Now() {
		return c.Send(d)
	}
	d.Status = "scheduled"
	d.ScheduledAt = at
	if err := c.Store.SaveDraft(&d); err != nil {
		return SendResult{}, err
	}
	c.changed(d.ConversationID)
	return SendResult{DraftID: d.ID, ConversationID: d.ConversationID, Status: "scheduled"}, nil
}

func (c *Core) CancelScheduled(id string) error {
	d, err := c.Store.GetDraft(id)
	if err != nil {
		return err
	}
	d.Status = "draft"
	d.ScheduledAt = 0
	if err := c.Store.SaveDraft(&d); err != nil {
		return err
	}
	c.changed(d.ConversationID)
	return nil
}

func (c *Core) scheduler(ctx context.Context) {
	t := time.NewTicker(10 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		case <-c.sendKick:
		}
		due, err := c.Store.DueDrafts(store.Now())
		if err != nil {
			log.Println("scheduler:", err)
			continue
		}
		for _, d := range due {
			d.Status = "sending"
			_ = c.Store.SaveDraft(&d)
			c.deliver(d)
		}
	}
}

func isNetErr(err error) bool {
	var ne net.Error
	var oe *net.OpError
	var de *net.DNSError
	return errors.As(err, &ne) || errors.As(err, &oe) || errors.As(err, &de)
}

func (c *Core) deliver(d store.Draft) SendResult {
	res := SendResult{DraftID: d.ID, ConversationID: d.ConversationID}
	msgID, convID, err := c.transmit(d)
	if err == nil {
		res.Status, res.MessageID, res.ConversationID = "sent", msgID, convID
		_ = os.RemoveAll(c.DraftDir(d.ID))
		_ = c.Store.DeleteDraft(d.ID)
		c.emit("send:result", res)
		c.changed(convID)
		return res
	}
	res.Error = err.Error()
	if isNetErr(err) {
		// Offline: keep it queued and retry every 30 s without burning attempts.
		d.Status = "queued"
		d.NextAttemptAt = store.Now() + 30_000
	} else {
		d.Attempts++
		if d.Attempts >= 3 {
			d.Status = "failed"
		} else {
			d.Status = "queued"
			d.NextAttemptAt = store.Now() + int64(5_000*(1<<d.Attempts)) // 10 s, 20 s
		}
	}
	d.LastError = err.Error()
	_ = c.Store.SaveDraft(&d)
	res.Status = d.Status
	c.emit("send:result", res)
	c.changed(d.ConversationID)
	return res
}

func parseAddrList(list []string) ([]mailx.Address, error) {
	out := []mailx.Address{}
	for _, s := range list {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		addrs, err := mailParseList(s)
		if err != nil {
			return nil, fmt.Errorf("invalid address %q", s)
		}
		out = append(out, addrs...)
	}
	return out, nil
}

// transmit builds MIME, sends via SMTP, saves a Sent copy and records the outbound bubble.
func (c *Core) transmit(d store.Draft) (string, string, error) {
	a, err := c.Store.GetAccount(d.AccountID)
	if err != nil {
		return "", "", fmt.Errorf("sending account not found")
	}
	to, err := parseAddrList(d.To)
	if err != nil {
		return "", "", err
	}
	cc, err := parseAddrList(d.Cc)
	if err != nil {
		return "", "", err
	}
	bcc, err := parseAddrList(d.Bcc)
	if err != nil {
		return "", "", err
	}
	out := mailx.Outgoing{
		From: mailx.Address{Name: a.DisplayName, Email: a.EmailAddress}, To: to, Cc: cc, Bcc: bcc,
		Subject: d.Subject, Text: d.BodyText, HTML: d.BodyHTML, InReplyTo: d.InReplyTo, References: d.References,
		RequestReceipt: c.Settings().RequestReadReceipts,
	}
	// Quote the message being replied to below the new text, as other clients expect.
	if (d.Mode == "reply" || d.Mode == "replyAll") && d.InReplyTo != "" {
		if id, ok := c.Store.MessageExists(a.ID, d.InReplyTo); ok {
			if orig, err := c.Store.GetMessage(id); err == nil {
				out.Text, out.HTML = appendQuote(out.Text, out.HTML, orig)
			}
		}
	}
	for _, da := range d.Attachments {
		data, err := os.ReadFile(da.Path)
		if err != nil {
			return "", "", fmt.Errorf("attachment %s: %w", da.Filename, err)
		}
		out.Attachments = append(out.Attachments, mailx.FileAttachment{Filename: da.Filename, MimeType: da.MimeType, Data: data})
	}
	if d.ForwardOf != "" {
		if orig, err := c.Store.GetMessage(d.ForwardOf); err == nil {
			for _, att := range orig.Attachments {
				if att.Inline {
					continue
				}
				path, err := c.EnsureAttachment(att.ID)
				if err != nil {
					return "", "", fmt.Errorf("forwarded attachment %s: %w", att.Filename, err)
				}
				data, err := os.ReadFile(path)
				if err != nil {
					return "", "", err
				}
				out.Attachments = append(out.Attachments, mailx.FileAttachment{Filename: att.Filename, MimeType: att.MimeType, Data: data})
			}
		}
	}
	raw, msgID, err := mailx.Build(out)
	if err != nil {
		return "", "", err
	}

	if a.Provider != "demo" {
		cred, err := c.credentials(a)
		if err != nil {
			return "", "", err
		}
		rcpts := []string{}
		for _, l := range [][]mailx.Address{to, cc, bcc} {
			for _, x := range l {
				rcpts = append(rcpts, x.Email)
			}
		}
		if err := mailx.Send(mailx.ServerConfig{Host: a.SMTPServer, Port: a.SMTPPort}, cred, a.EmailAddress, rcpts, raw); err != nil {
			return "", "", err
		}
		// Gmail and Microsoft file SMTP submissions into Sent themselves.
		if a.Provider == "imap" {
			c.serverOp(a.ID, func(_ store.Account, m mailxIMAP) error { return m.Append(m.Folders.Sent, raw) })
		}
	}

	// Record the outbound bubble without the quoted history (the chat shows it already).
	p, err := mailx.Parse(raw)
	if err != nil {
		return "", "", err
	}
	p.Text, p.HTML = d.BodyText, d.BodyHTML
	storedID, err := c.ingest(a, p, ingestOpts{Seen: true, Outbound: true})
	if err != nil {
		return "", "", err
	}
	convID := d.ConversationID
	if m, err := c.Store.GetMessage(storedID); err == nil {
		convID = m.ConversationID
	}
	if a.Provider == "demo" {
		go c.demoAutoReply(a, msgID, convID)
	}
	return msgID, convID, nil
}

func appendQuote(text, htmlBody string, orig store.Message) (string, string) {
	who := firstNonEmpty(orig.From.Name, orig.From.Email)
	when := time.UnixMilli(orig.SentAt).Format("Mon, Jan 2, 2006 at 3:04 PM")
	header := fmt.Sprintf("On %s, %s <%s> wrote:", when, who, orig.From.Email)
	origText := strings.TrimSpace(orig.BodyText + "\n\n" + orig.QuotedText)
	var qt strings.Builder
	for _, l := range strings.Split(origText, "\n") {
		qt.WriteString("> " + l + "\n")
	}
	text = strings.TrimRight(text, "\n") + "\n\n" + header + "\n" + qt.String()
	origHTML := orig.BodyHTML + orig.QuotedHTML
	if strings.TrimSpace(origHTML) == "" {
		origHTML = strings.ReplaceAll(html.EscapeString(origText), "\n", "<br>")
	}
	htmlBody = htmlBody + `<div class="gmail_quote"><div>` + html.EscapeString(header) +
		`</div><blockquote style="margin:0 0 0 .8ex;border-left:1px solid #ccc;padding-left:1ex">` + origHTML + `</blockquote></div>`
	return text, htmlBody
}
