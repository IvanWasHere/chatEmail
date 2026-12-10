// Package mailx holds protocol-level mail code: MIME parsing and composing, IMAP and SMTP.
package mailx

import (
	"bufio"
	"bytes"
	"io"
	"mime"
	"strings"
	"time"

	_ "github.com/emersion/go-message/charset" // non-UTF-8 charsets
	"github.com/emersion/go-message/mail"
)

type Address struct {
	Name  string
	Email string
}

type ParsedAttachment struct {
	Filename  string
	MimeType  string
	ContentID string
	Inline    bool
	Data      []byte
}

type Parsed struct {
	MessageID     string
	InReplyTo     string
	References    []string
	From          Address
	To            []Address
	Cc            []Address
	Subject       string
	Date          time.Time
	Text          string
	HTML          string
	Attachments   []ParsedAttachment
	IsMDN         bool
	MDNOriginalID string
}

const maxAttachmentBytes = 50 << 20

func convAddrs(list []*mail.Address) []Address {
	out := make([]Address, 0, len(list))
	for _, a := range list {
		if a == nil {
			continue
		}
		out = append(out, Address{Name: a.Name, Email: strings.ToLower(a.Address)})
	}
	return out
}

// Parse reads a full RFC 822 message.
func Parse(raw []byte) (*Parsed, error) {
	mr, err := mail.CreateReader(bytes.NewReader(raw))
	if err != nil && mr == nil {
		return nil, err
	}
	defer mr.Close()
	h := mr.Header
	p := &Parsed{}
	p.Subject, _ = h.Subject()
	p.Date, _ = h.Date()
	if p.Date.IsZero() {
		p.Date = time.Now()
	}
	p.MessageID, _ = h.MessageID()
	if ids, _ := h.MsgIDList("In-Reply-To"); len(ids) > 0 {
		p.InReplyTo = ids[0]
	}
	p.References, _ = h.MsgIDList("References")
	if from, _ := h.AddressList("From"); len(from) > 0 {
		p.From = convAddrs(from)[0]
	}
	to, _ := h.AddressList("To")
	cc, _ := h.AddressList("Cc")
	p.To, p.Cc = convAddrs(to), convAddrs(cc)

	if ct, params, _ := h.ContentType(); ct == "multipart/report" && strings.EqualFold(params["report-type"], "disposition-notification") {
		p.IsMDN = true
	}

	for {
		part, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			// Keep whatever we managed to read from a malformed message.
			break
		}
		switch ph := part.Header.(type) {
		case *mail.InlineHeader:
			ct, params, _ := ph.ContentType()
			body, _ := io.ReadAll(io.LimitReader(part.Body, maxAttachmentBytes))
			switch {
			case ct == "message/disposition-notification":
				p.IsMDN = true
				p.MDNOriginalID = originalMessageID(body)
			case ct == "text/plain" || ct == "":
				if p.Text == "" {
					p.Text = string(body)
				}
			case ct == "text/html":
				if p.HTML == "" {
					p.HTML = string(body)
				}
			default:
				cid := strings.Trim(ph.Get("Content-Id"), "<> ")
				name := params["name"]
				if _, dp, err := mime.ParseMediaType(ph.Get("Content-Disposition")); err == nil && dp["filename"] != "" {
					name = dp["filename"]
				}
				if name == "" {
					name = "attachment" + extFor(ct)
				}
				p.Attachments = append(p.Attachments, ParsedAttachment{
					Filename: name, MimeType: ct, ContentID: cid, Inline: cid != "" && strings.HasPrefix(ct, "image/"), Data: body,
				})
			}
		case *mail.AttachmentHeader:
			ct, _, _ := ph.ContentType()
			name, _ := ph.Filename()
			if name == "" {
				name = "attachment" + extFor(ct)
			}
			body, _ := io.ReadAll(io.LimitReader(part.Body, maxAttachmentBytes))
			cid := strings.Trim(ph.Get("Content-Id"), "<> ")
			p.Attachments = append(p.Attachments, ParsedAttachment{
				Filename: name, MimeType: ct, ContentID: cid, Data: body,
				// Inline images referenced from HTML are shown in the body, not as attachment cards.
				Inline: cid != "" && strings.HasPrefix(ct, "image/") && strings.Contains(p.HTML, "cid:"+cid),
			})
		}
	}
	// Late pass: an attachment may precede the HTML that references it.
	for i := range p.Attachments {
		a := &p.Attachments[i]
		if a.ContentID != "" && strings.HasPrefix(a.MimeType, "image/") && strings.Contains(p.HTML, "cid:"+a.ContentID) {
			a.Inline = true
		}
	}
	return p, nil
}

func originalMessageID(body []byte) string {
	sc := bufio.NewScanner(bytes.NewReader(body))
	for sc.Scan() {
		line := sc.Text()
		if k, v, ok := strings.Cut(line, ":"); ok && strings.EqualFold(strings.TrimSpace(k), "Original-Message-ID") {
			return strings.Trim(strings.TrimSpace(v), "<>")
		}
	}
	return ""
}

func extFor(ct string) string {
	if exts, _ := mime.ExtensionsByType(ct); len(exts) > 0 {
		return exts[0]
	}
	return ""
}
