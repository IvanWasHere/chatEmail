package core

import (
	"database/sql"
	"errors"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"strings"
	"time"

	"mintmail/internal/mailx"
	"mintmail/internal/store"
)

// ReplyContext pre-fills a draft for reply / replyAll / forward of a message.
func (c *Core) ReplyContext(messageID, mode string) (store.Draft, error) {
	m, err := c.Store.GetMessage(messageID)
	if err != nil {
		return store.Draft{}, err
	}
	a, err := c.Store.GetAccount(m.AccountID)
	if err != nil {
		return store.Draft{}, err
	}
	d := store.Draft{
		AccountID: a.ID, ConversationID: m.ConversationID, Mode: mode,
		To: []string{}, Cc: []string{}, Bcc: []string{}, Attachments: []store.DraftAttachment{}, References: []string{},
	}
	fmtAddr := func(ad store.Address) string {
		if ad.Name != "" && !strings.ContainsAny(ad.Name, `"<>,`) {
			return fmt.Sprintf("%s <%s>", ad.Name, ad.Email)
		}
		return ad.Email
	}
	notMe := func(list []store.Address) []string {
		out := []string{}
		for _, ad := range list {
			if !c.ownAddress(a, ad.Email) {
				out = append(out, fmtAddr(ad))
			}
		}
		return out
	}
	outbound := m.Direction == "outbound"
	switch mode {
	case "reply":
		if outbound {
			d.To = notMe(m.To)
		} else {
			d.To = []string{fmtAddr(m.From)}
		}
	case "replyAll":
		if outbound {
			d.To = notMe(m.To)
		} else {
			d.To = append([]string{fmtAddr(m.From)}, notMe(m.To)...)
		}
		d.Cc = notMe(m.Cc)
	case "forward":
		d.ConversationID = ""
		d.ForwardOf = m.ID
		body := m.BodyHTML + m.QuotedHTML
		if strings.TrimSpace(body) == "" {
			body = strings.ReplaceAll(html.EscapeString(strings.TrimSpace(m.BodyText+"\n\n"+m.QuotedText)), "\n", "<br>")
		}
		to := []string{}
		for _, t := range m.To {
			to = append(to, fmtAddr(t))
		}
		d.BodyHTML = fmt.Sprintf(`<p></p><p>---------- Forwarded message ---------<br>From: %s<br>Date: %s<br>Subject: %s<br>To: %s</p>%s`,
			html.EscapeString(fmtAddr(m.From)), time.UnixMilli(m.SentAt).Format("Mon, Jan 2, 2006 at 3:04 PM"),
			html.EscapeString(m.Subject), html.EscapeString(strings.Join(to, ", ")), body)
	default:
		return d, fmt.Errorf("unknown mode %q", mode)
	}
	subj := m.Subject
	if mode == "forward" {
		if !strings.HasPrefix(strings.ToLower(subj), "fwd:") {
			subj = "Fwd: " + subj
		}
	} else {
		if !mailx.HasReplyPrefix(subj) {
			subj = "Re: " + subj
		}
		d.InReplyTo = m.MessageID
		d.References = append(append([]string{}, m.References...), m.MessageID)
	}
	d.Subject = subj
	return d, nil
}

// ReplyContextForConversation replies to the latest message of a conversation
// (preferring the counterpart's latest message).
func (c *Core) ReplyContextForConversation(convID, mode string) (store.Draft, error) {
	msgs, _, err := c.Store.ConversationMessages(convID, 0, 50)
	if err != nil {
		return store.Draft{}, err
	}
	if len(msgs) == 0 {
		return store.Draft{}, errors.New("conversation is empty")
	}
	pick := msgs[len(msgs)-1]
	if mode != "forward" {
		for i := len(msgs) - 1; i >= 0; i-- {
			if msgs[i].Direction == "inbound" {
				pick = msgs[i]
				break
			}
		}
	}
	return c.ReplyContext(pick.ID, mode)
}

// PrintConversation renders the thread as a clean printable page and opens it in the
// system browser, whose print dialog can save to PDF.
func (c *Core) PrintConversation(convID string) error {
	conv, err := c.Store.GetConversation(convID)
	if err != nil {
		return err
	}
	msgs, _, err := c.Store.ConversationMessages(convID, 0, 10000)
	if err != nil {
		return err
	}
	var b strings.Builder
	esc := html.EscapeString
	b.WriteString(`<!doctype html><html><head><meta charset="utf-8"><title>` + esc(conv.Subject) + `</title><style>
body{font-family:-apple-system,"Segoe UI",Inter,sans-serif;color:#2E3A33;max-width:720px;margin:32px auto;padding:0 16px}
h1{font-size:18px;margin:0}.meta{color:#6B7A72;font-size:12px;margin:4px 0 24px}
.row{display:flex;margin:10px 0}.row.out{justify-content:flex-end}
.b{max-width:70%;padding:10px 14px;border-radius:12px;background:#FFE8E5;font-size:14px;line-height:1.45;white-space:pre-wrap;border:1px solid #f3d6d2}
.out .b{background:#A8E6CF;border-color:#94d6bb}.who{font-size:11px;color:#6B7A72;margin-bottom:4px}
.att{font-size:12px;margin-top:6px;color:#2E3A33}@media print{body{margin:0}}</style></head><body>`)
	b.WriteString(`<h1>` + esc(conv.Subject) + `</h1><div class="meta">` + esc(strings.Join(conv.Counterparts, ", ")) +
		fmt.Sprintf(" · %d messages", len(msgs)) + `</div>`)
	for _, m := range msgs {
		cls := "row"
		if m.Direction == "outbound" {
			cls += " out"
		}
		who := firstNonEmpty(m.From.Name, m.From.Email)
		b.WriteString(`<div class="` + cls + `"><div class="b"><div class="who">` + esc(who) + " · " +
			time.UnixMilli(m.SentAt).Format("Mon, Jan 2 · 15:04") + `</div>` + esc(firstNonEmpty(m.BodyText, mailx.HTMLToText(m.BodyHTML))))
		for _, a := range m.Attachments {
			if !a.Inline {
				b.WriteString(`<div class="att">📎 ` + esc(a.Filename) + `</div>`)
			}
		}
		b.WriteString(`</div></div>`)
	}
	b.WriteString(`<script>window.onload=()=>setTimeout(()=>window.print(),300)</script></body></html>`)
	dir := filepath.Join(os.TempDir(), "mintmail-print")
	_ = os.MkdirAll(dir, 0o700)
	path := filepath.Join(dir, convID+".html")
	if err := os.WriteFile(path, []byte(b.String()), 0o600); err != nil {
		return err
	}
	return OpenPath(path)
}

// ConversationView bundles what the chat pane needs.
type ConversationView struct {
	Conversation store.Conversation `json:"conversation"`
	Messages     []store.Message    `json:"messages"`
	HasMore      bool               `json:"hasMore"`
	Drafts       []store.Draft      `json:"drafts"`
	Participants []store.Address    `json:"participants"`
}

func (c *Core) OpenConversation(id string, before int64) (ConversationView, error) {
	conv, err := c.Store.GetConversation(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ConversationView{}, errors.New("conversation not found")
		}
		return ConversationView{}, err
	}
	msgs, more, err := c.Store.ConversationMessages(id, before, 50)
	if err != nil {
		return ConversationView{}, err
	}
	drafts, _ := c.Store.DraftsForConversation(id)
	v := ConversationView{Conversation: conv, Messages: msgs, HasMore: more, Drafts: drafts, Participants: []store.Address{}}
	for _, e := range conv.Counterparts {
		ad := store.Address{Email: e}
		if ct, err := c.Store.ContactByEmail(e); err == nil {
			ad.Name = ct.Name
		}
		v.Participants = append(v.Participants, ad)
	}
	return v, nil
}
