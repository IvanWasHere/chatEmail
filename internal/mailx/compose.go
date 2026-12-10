package mailx

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"io"
	"mime"
	"regexp"
	"strings"
	"time"

	"github.com/emersion/go-message"
	"github.com/emersion/go-message/mail"
)

type FileAttachment struct {
	Filename string
	MimeType string
	Data     []byte
}

type Outgoing struct {
	From           Address
	To, Cc, Bcc    []Address
	Subject        string
	Text           string
	HTML           string
	InReplyTo      string
	References     []string
	Attachments    []FileAttachment
	RequestReceipt bool
}

type inlineImage struct {
	cid      string
	mimeType string
	data     []byte
}

var dataImgRe = regexp.MustCompile(`src="data:(image/[a-z+]+);base64,([A-Za-z0-9+/=\s]+)"`)

// extractInlineImages turns data: URI images (e.g. pasted into the composer) into cid: parts.
func extractInlineImages(h, domain string) (string, []inlineImage) {
	var imgs []inlineImage
	out := dataImgRe.ReplaceAllStringFunc(h, func(m string) string {
		sub := dataImgRe.FindStringSubmatch(m)
		data, err := base64.StdEncoding.DecodeString(strings.Join(strings.Fields(sub[2]), ""))
		if err != nil {
			return m
		}
		cid := fmt.Sprintf("img%d.%d@%s", len(imgs)+1, time.Now().UnixNano(), domain)
		imgs = append(imgs, inlineImage{cid: cid, mimeType: sub[1], data: data})
		return `src="cid:` + cid + `"`
	})
	return out, imgs
}

func toMailAddrs(as []Address) []*mail.Address {
	out := make([]*mail.Address, len(as))
	for i, a := range as {
		out[i] = &mail.Address{Name: a.Name, Address: a.Email}
	}
	return out
}

func wrapID(id string) string {
	id = strings.Trim(id, "<> ")
	if id == "" {
		return ""
	}
	return "<" + id + ">"
}

// Build renders an outgoing message to RFC 822 bytes and returns its Message-ID (without brackets).
func Build(o Outgoing) ([]byte, string, error) {
	domain := "chatmail.local"
	if _, d, ok := strings.Cut(o.From.Email, "@"); ok {
		domain = d
	}
	var h mail.Header
	h.SetDate(time.Now())
	h.SetAddressList("From", toMailAddrs([]Address{o.From}))
	if len(o.To) > 0 {
		h.SetAddressList("To", toMailAddrs(o.To))
	}
	if len(o.Cc) > 0 {
		h.SetAddressList("Cc", toMailAddrs(o.Cc))
	}
	h.SetSubject(o.Subject)
	msgID := fmt.Sprintf("%d.%s@%s", time.Now().UnixNano(), randToken(), domain)
	h.SetMessageID(msgID)
	if o.InReplyTo != "" {
		h.Set("In-Reply-To", wrapID(o.InReplyTo))
	}
	if len(o.References) > 0 {
		refs := make([]string, 0, len(o.References))
		for _, r := range o.References {
			if w := wrapID(r); w != "" {
				refs = append(refs, w)
			}
		}
		h.Set("References", strings.Join(refs, " "))
	}
	if o.RequestReceipt {
		h.Set("Disposition-Notification-To", o.From.Email)
	}
	h.Set("MIME-Version", "1.0")
	h.Set("X-Mailer", "chatMail")

	htmlBody, images := extractInlineImages(o.HTML, domain)

	var buf bytes.Buffer
	hasAtt := len(o.Attachments) > 0
	if hasAtt {
		h.SetContentType("multipart/mixed", nil)
	} else if len(images) > 0 {
		h.SetContentType("multipart/related", map[string]string{"type": "multipart/alternative"})
	} else {
		h.SetContentType("multipart/alternative", nil)
	}
	root, err := message.CreateWriter(&buf, h.Header)
	if err != nil {
		return nil, "", err
	}

	writeBody := func(parent *message.Writer, wrapRelated bool) error {
		target := parent
		if wrapRelated {
			var rh message.Header
			rh.SetContentType("multipart/related", map[string]string{"type": "multipart/alternative"})
			rw, err := parent.CreatePart(rh)
			if err != nil {
				return err
			}
			defer rw.Close()
			target = rw
		}
		alt := target
		if wrapRelated || hasAtt || len(images) > 0 {
			var ah message.Header
			ah.SetContentType("multipart/alternative", nil)
			aw, err := target.CreatePart(ah)
			if err != nil {
				return err
			}
			alt = aw
		}
		if err := writeText(alt, "text/plain", o.Text); err != nil {
			return err
		}
		if htmlBody != "" {
			if err := writeText(alt, "text/html", htmlBody); err != nil {
				return err
			}
		}
		if alt != target {
			if err := alt.Close(); err != nil {
				return err
			}
		}
		for _, img := range images {
			var ih message.Header
			ih.SetContentType(img.mimeType, nil)
			ih.Set("Content-Transfer-Encoding", "base64")
			ih.Set("Content-ID", "<"+img.cid+">")
			ih.SetContentDisposition("inline", nil)
			iw, err := target.CreatePart(ih)
			if err != nil {
				return err
			}
			if _, err := iw.Write(img.data); err != nil {
				return err
			}
			iw.Close()
		}
		return nil
	}

	if hasAtt {
		if err := writeBody(root, len(images) > 0); err != nil {
			return nil, "", err
		}
		for _, a := range o.Attachments {
			var ah message.Header
			mt := a.MimeType
			if mt == "" {
				mt = mime.TypeByExtension(extOf(a.Filename))
			}
			if mt == "" {
				mt = "application/octet-stream"
			}
			ah.SetContentType(mt, map[string]string{"name": a.Filename})
			ah.SetContentDisposition("attachment", map[string]string{"filename": a.Filename})
			ah.Set("Content-Transfer-Encoding", "base64")
			aw, err := root.CreatePart(ah)
			if err != nil {
				return nil, "", err
			}
			if _, err := aw.Write(a.Data); err != nil {
				return nil, "", err
			}
			aw.Close()
		}
	} else if err := writeBody(root, false); err != nil {
		return nil, "", err
	}
	if err := root.Close(); err != nil {
		return nil, "", err
	}
	return buf.Bytes(), msgID, nil
}

func writeText(w *message.Writer, ct, body string) error {
	var th message.Header
	th.SetContentType(ct, map[string]string{"charset": "utf-8"})
	th.Set("Content-Transfer-Encoding", "quoted-printable")
	pw, err := w.CreatePart(th)
	if err != nil {
		return err
	}
	if _, err := io.WriteString(pw, body); err != nil {
		return err
	}
	return pw.Close()
}

func extOf(name string) string {
	if i := strings.LastIndex(name, "."); i >= 0 {
		return name[i:]
	}
	return ""
}

func randToken() string {
	b := make([]byte, 6)
	_, _ = randRead(b)
	return fmt.Sprintf("%x", b)
}
