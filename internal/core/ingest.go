package core

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"mintmail/internal/mailx"
	"mintmail/internal/store"
)

type ingestOpts struct {
	Folder   string
	UID      uint32
	Seen     bool
	Notify   bool
	Outbound bool // force direction (e.g. message from the Sent folder or one we just sent)
}

type NewMailEvent struct {
	AccountID      string `json:"accountId"`
	ConversationID string `json:"conversationId"`
	MessageID      string `json:"messageId"`
	Direction      string `json:"direction"`
}

var unsafeName = regexp.MustCompile(`[^\w.\- ]+`)

// ingest stores one parsed message: threading, contacts, attachments, FTS, events.
// It returns the stored message ID ("" when skipped as a duplicate).
func (c *Core) ingest(a store.Account, p *mailx.Parsed, o ingestOpts) (string, error) {
	if p.IsMDN {
		if p.MDNOriginalID != "" {
			if conv, err := c.Store.MarkSeen(a.ID, p.MDNOriginalID, p.Date.UnixMilli()); err == nil {
				c.emit("conversation:updated", conv)
			}
		}
		return "", nil
	}
	if p.MessageID == "" {
		p.MessageID = "local-" + a.ID + "-" + o.Folder + "-" + itoa(int(o.UID)) + "-" + itoa(int(p.Date.UnixMilli()))
	}
	if id, ok := c.Store.MessageExists(a.ID, p.MessageID); ok {
		// Already known (e.g. we sent it and now see it in Sent, or it was moved between folders).
		if o.UID > 0 {
			_ = c.Store.UpdateMessageLocation(id, o.Folder, o.UID)
		}
		return "", nil
	}

	outbound := o.Outbound || c.ownAddress(a, p.From.Email)
	direction := "inbound"
	if outbound {
		direction = "outbound"
	}
	cps := counterparts(a, p, outbound)
	cpKey := strings.Join(cps, ",")
	sentAt := p.Date.UnixMilli()

	text := strings.TrimSpace(p.Text)
	cleanHTML, remote := mailx.SanitizeHTML(p.HTML)
	if text == "" && cleanHTML != "" {
		text = mailx.HTMLToText(cleanHTML)
	}
	mainText, quotedText := mailx.SplitQuotedText(text)
	mainHTML, quotedHTML := mailx.SplitQuotedHTML(cleanHTML)

	msg := store.Message{
		ID: store.NewID(), AccountID: a.ID, Folder: o.Folder, UID: o.UID,
		MessageID: p.MessageID, InReplyTo: p.InReplyTo, References: p.References,
		From: store.Address{Name: p.From.Name, Email: p.From.Email},
		To:   toStoreAddrs(p.To), Cc: toStoreAddrs(p.Cc), Subject: p.Subject,
		BodyText: mainText, QuotedText: quotedText, BodyHTML: mainHTML, QuotedHTML: quotedHTML,
		HasRemoteImages: remote, Snippet: mailx.Snippet(firstNonEmpty(mainText, text), 140),
		SentAt: sentAt, Direction: direction, IsRead: o.Seen || outbound,
	}

	// Attachments: written to the cache directory now (we already hold the bytes).
	for _, pa := range p.Attachments {
		att := store.Attachment{
			ID: store.NewID(), Filename: pa.Filename, MimeType: pa.MimeType, SizeBytes: int64(len(pa.Data)),
			ContentID: pa.ContentID, Inline: pa.Inline,
		}
		path := filepath.Join(c.Store.AttachmentDir(), att.ID+"-"+safeName(pa.Filename))
		if err := os.WriteFile(path, pa.Data, 0o600); err == nil {
			att.LocalPath = path
		}
		if pa.ContentID != "" {
			ref := "/att/" + att.ID
			msg.BodyHTML = strings.ReplaceAll(msg.BodyHTML, "cid:"+pa.ContentID, ref)
			msg.QuotedHTML = strings.ReplaceAll(msg.QuotedHTML, "cid:"+pa.ContentID, ref)
		}
		msg.Attachments = append(msg.Attachments, att)
	}

	convID, err := c.assignConversation(a, p, cps, cpKey, sentAt)
	if err != nil {
		return "", err
	}
	if convID == "" {
		conv := store.Conversation{AccountID: a.ID, Subject: p.Subject, Counterparts: cps, LastMessageAt: sentAt, FirstMessageAt: sentAt}
		if err := c.Store.InsertConversation(&conv, mailx.NormalizeSubject(p.Subject), cpKey); err != nil {
			return "", err
		}
		convID = conv.ID
	} else {
		existing, err := c.Store.GetConversation(convID)
		if err == nil {
			merged := unionSorted(existing.Counterparts, cps)
			_ = c.Store.TouchConversation(convID, sentAt, merged, strings.Join(merged, ","))
		}
		if !outbound {
			_ = c.Store.Unarchive(convID)
		}
	}
	msg.ConversationID = convID
	if err := c.Store.InsertMessage(&msg); err != nil {
		return "", err
	}
	// The contact book derives from history.
	if !outbound {
		_ = c.Store.UpsertContact(p.From.Email, p.From.Name, a.ID, sentAt)
	}
	for _, ad := range append(append([]mailx.Address{}, p.To...), p.Cc...) {
		if !c.ownAddress(a, ad.Email) {
			_ = c.Store.UpsertContact(ad.Email, ad.Name, a.ID, sentAt)
		}
	}

	c.emit("mail:new", NewMailEvent{AccountID: a.ID, ConversationID: convID, MessageID: msg.ID, Direction: direction})
	if o.Notify && !outbound && !msg.IsRead && a.Notify {
		subject := p.Subject
		c.notifier.newMail(a, convID, firstNonEmpty(p.From.Name, p.From.Email), subject, msg.Snippet)
	}
	return msg.ID, nil
}

// assignConversation implements the hybrid grouping of PRD §5.1.
func (c *Core) assignConversation(a store.Account, p *mailx.Parsed, cps []string, cpKey string, sentAt int64) (string, error) {
	// 1. Header chaining: In-Reply-To and References.
	ids := append([]string{}, p.References...)
	if p.InReplyTo != "" {
		ids = append(ids, p.InReplyTo)
	}
	if conv, err := c.Store.ConversationForMessageIDs(a.ID, ids); err != nil || conv != "" {
		return conv, err
	}
	// A reply to this message may have been synced first (e.g. Sent fetched before INBOX).
	if conv, err := c.Store.ConversationForReplyTo(a.ID, p.MessageID); err != nil || conv != "" {
		return conv, err
	}
	if cpKey == "" {
		return "", nil
	}
	// 2. Sender-pair fallback. With threading headers present we only match the same subject
	// (the parent is probably just older than our sync window); without headers, any exchange
	// with the same counterparts inside the rolling window collapses into one conversation.
	norm := mailx.NormalizeSubject(p.Subject)
	var since int64
	if len(ids) == 0 {
		days := c.Settings().FallbackWindowDays
		since = sentAt - int64(days)*24*int64(time.Hour/time.Millisecond)
	}
	return c.Store.FindConversationByCounterparts(a.ID, cpKey, norm, since)
}

func counterparts(a store.Account, p *mailx.Parsed, outbound bool) []string {
	set := map[string]bool{}
	add := func(e string) {
		e = strings.ToLower(strings.TrimSpace(e))
		if e != "" && !strings.EqualFold(e, a.EmailAddress) {
			set[e] = true
		}
	}
	if !outbound {
		add(p.From.Email)
	}
	for _, ad := range p.To {
		add(ad.Email)
	}
	for _, ad := range p.Cc {
		add(ad.Email)
	}
	if len(set) == 0 && outbound { // note to self
		set[strings.ToLower(a.EmailAddress)] = true
	}
	out := make([]string, 0, len(set))
	for e := range set {
		out = append(out, e)
	}
	sort.Strings(out)
	return out
}

func unionSorted(a, b []string) []string {
	set := map[string]bool{}
	for _, x := range a {
		set[x] = true
	}
	for _, x := range b {
		set[x] = true
	}
	out := make([]string, 0, len(set))
	for x := range set {
		out = append(out, x)
	}
	sort.Strings(out)
	return out
}

func toStoreAddrs(as []mailx.Address) []store.Address {
	out := make([]store.Address, len(as))
	for i, a := range as {
		out[i] = store.Address{Name: a.Name, Email: a.Email}
	}
	return out
}

func safeName(n string) string {
	n = unsafeName.ReplaceAllString(filepath.Base(n), "_")
	if len(n) > 80 {
		n = n[len(n)-80:]
	}
	if n == "" || n == "." {
		n = "file"
	}
	return n
}

func firstNonEmpty(ss ...string) string {
	for _, s := range ss {
		if strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}
