package core

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"strings"
	"time"

	"mintmail/internal/mailx"
	"mintmail/internal/store"
)

// The demo account lets people (and developers, per PRD §13 "frontend can mock via dev fixtures")
// explore MintMail without connecting a real mailbox. It never touches the network.

const demoEmail = "you@mintmail.example"

func (c *Core) AddDemoAccount() (store.Account, error) {
	if err := c.checkLimit(demoEmail); err != nil {
		return store.Account{}, err
	}
	a := store.Account{
		Provider: "demo", AuthType: "none", EmailAddress: demoEmail, DisplayName: "You (demo)",
		Color: c.nextColor(), Notify: true, Signature: "<p>— Sent from MintMail 🌿</p>",
	}
	if err := c.Store.InsertAccount(&a); err != nil {
		return a, err
	}
	if err := c.seedDemo(a); err != nil {
		return a, err
	}
	_ = c.Store.TouchAccountSynced(a.ID)
	l := store.Label{AccountID: a.ID, Name: "Clients", Color: "#FFD3B6"}
	_ = c.Store.CreateLabel(&l)
	l2 := store.Label{AccountID: a.ID, Name: "Research", Color: "#E6E6FA"}
	_ = c.Store.CreateLabel(&l2)
	if convs, err := c.Store.ListConversations(store.ListFilter{View: "all", AccountID: a.ID}); err == nil {
		for _, cv := range convs {
			switch {
			case strings.Contains(cv.Subject, "brief"):
				_ = c.Store.ApplyLabel([]string{cv.ID}, l.ID)
				_ = c.Store.SetConversationFlag([]string{cv.ID}, "starred", true)
			case strings.Contains(cv.Subject, "dataset"):
				_ = c.Store.ApplyLabel([]string{cv.ID}, l2.ID)
			case strings.Contains(cv.Subject, "Invoice"):
				_ = c.Store.SetConversationFlag([]string{cv.ID}, "archived", true)
			}
		}
	}
	c.startRunner(a)
	c.emit("accounts:changed", nil)
	c.emit("conversations:reload", nil)
	c.updateBadge()
	return a, nil
}

type demoMsg struct {
	from mailx.Address
	to   []mailx.Address
	cc   []mailx.Address
	ago  time.Duration
	text string
	html string
	atts []mailx.ParsedAttachment
	read bool
}

func swatchPNG(c1, c2 color.RGBA) []byte {
	img := image.NewRGBA(image.Rect(0, 0, 240, 160))
	for y := 0; y < 160; y++ {
		for x := 0; x < 240; x++ {
			t := float64(x+y) / 400
			img.Set(x, y, color.RGBA{
				R: uint8(float64(c1.R)*(1-t) + float64(c2.R)*t),
				G: uint8(float64(c1.G)*(1-t) + float64(c2.G)*t),
				B: uint8(float64(c1.B)*(1-t) + float64(c2.B)*t), A: 255,
			})
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

func (c *Core) seedDemo(a store.Account) error {
	me := mailx.Address{Name: "You", Email: demoEmail}
	maya := mailx.Address{Name: "Maya Rivera", Email: "maya@studio.example"}
	tom := mailx.Address{Name: "Tom Becker", Email: "tom@launchpad.example"}
	lena := mailx.Address{Name: "Lena Ortiz", Email: "lena@launchpad.example"}
	priya := mailx.Address{Name: "Priya Shah", Email: "priya.shah@uni.example"}
	news := mailx.Address{Name: "Mint Weekly", Email: "hello@mintweekly.example"}
	jo := mailx.Address{Name: "Jo Park", Email: "jo@talentbridge.example"}
	vendor := mailx.Address{Name: "Pixel Print Co.", Email: "billing@pixelprint.example"}

	brief := []byte("# Project brief — v2\n\nGoals:\n- Refresh the brand palette (mint + coral)\n- Deliver 3 landing page concepts\n\nDeadline: Friday\n")
	mood := swatchPNG(color.RGBA{168, 230, 207, 255}, color.RGBA{255, 170, 165, 255})
	dataset := []byte("sample_id,temperature,ph\n1,21.4,7.1\n2,22.0,6.9\n3,21.8,7.3\n")

	threads := [][]demoMsg{
		{
			{from: me, to: []mailx.Address{maya}, ago: 50 * time.Hour, text: "Hi Maya, attached is the v2 brief. Can you confirm by Friday?",
				atts: []mailx.ParsedAttachment{{Filename: "brief-v2.md", MimeType: "text/markdown", Data: brief}}},
			{from: maya, to: []mailx.Address{me}, ago: 49 * time.Hour, text: "Got it — reviewing now.\nWill send feedback today.", read: true},
			{from: maya, to: []mailx.Address{me}, ago: 26 * time.Hour, text: "Here's a first moodboard swatch for the palette 🎨",
				atts: []mailx.ParsedAttachment{{Filename: "moodboard.png", MimeType: "image/png", Data: mood}}, read: true},
			{from: me, to: []mailx.Address{maya}, ago: 25 * time.Hour, text: "Love it. The coral is exactly what I had in mind."},
			{from: maya, to: []mailx.Address{me}, ago: 40 * time.Minute, text: "Quick question — do you prefer PDF or Figma for the next round?\n\nOn Tue, Maya Rivera wrote:\n> Here's a first moodboard swatch for the palette"},
		},
		{
			{from: tom, to: []mailx.Address{me, lena}, ago: 30 * time.Hour, text: "Team — kickoff for the beta is Thursday 10:00. Agenda in the doc."},
			{from: lena, to: []mailx.Address{tom, me}, ago: 29 * time.Hour, text: "I'll bring the onboarding metrics.", read: true},
			{from: me, to: []mailx.Address{tom, lena}, ago: 28 * time.Hour, text: "Sounds good, I'll demo the new chat view."},
			{from: tom, to: []mailx.Address{me, lena}, ago: 3 * time.Hour, text: "Moving it to 10:30 — room clash. Sorry!"},
		},
		{
			{from: priya, to: []mailx.Address{me}, ago: 72 * time.Hour, text: "Hello! Sharing the cleaned dataset from the field run.",
				atts: []mailx.ParsedAttachment{{Filename: "field-run-dataset.csv", MimeType: "text/csv", Data: dataset}}, read: true},
			{from: me, to: []mailx.Address{priya}, ago: 70 * time.Hour, text: "Thanks Priya! Is sample 2's pH reading confirmed?"},
			{from: priya, to: []mailx.Address{me}, ago: 20 * time.Hour, text: "Yes — re-measured twice, 6.9 holds.", read: true},
		},
		{
			{from: news, to: []mailx.Address{me}, ago: 5 * time.Hour, html: `<div style="font-family:Georgia,serif;max-width:520px">
<h2 style="color:#2E3A33">This week in calm computing 🌱</h2>
<img src="https://picsum.photos/520/200" alt="Header image" width="520" height="200">
<p>Three tiny habits for a lighter inbox, a review of quiet keyboards, and our reading list.</p>
<table style="border-collapse:collapse"><tr><td style="padding:8px;background-color:#EFF7F1">1. Batch your email twice a day</td></tr>
<tr><td style="padding:8px">2. Archive, don't delete</td></tr><tr><td style="padding:8px;background-color:#EFF7F1">3. One label per project</td></tr></table>
<p><a href="https://example.com/read">Read the full issue →</a></p></div>`},
		},
		{
			{from: jo, to: []mailx.Address{me}, ago: 90 * time.Minute, text: "Hi there,\n\nI came across your portfolio and would love to chat about a product design role. Are you open to a 20-minute call this week?\n\nBest,\nJo"},
		},
		{
			{from: vendor, to: []mailx.Address{me}, ago: 10 * 24 * time.Hour, text: "Invoice #2041 for the poster print run is attached. Thank you for your business!",
				atts: []mailx.ParsedAttachment{{Filename: "invoice-2041.txt", MimeType: "text/plain", Data: []byte("Invoice #2041\nPoster print run x50\nTotal: 120.00\n")}}, read: true},
		},
	}
	subjects := []string{"Project brief v2", "Beta kickoff", "Cleaned field dataset", "Mint Weekly #42", "Product design role", "Invoice #2041"}

	for ti, th := range threads {
		var prevID string
		var refs []string
		for i, dm := range th {
			subj := subjects[ti]
			if i > 0 {
				subj = "Re: " + subj
			}
			p := &mailx.Parsed{
				MessageID: fmt.Sprintf("demo-%d-%d@mintmail.example", ti, i), InReplyTo: prevID, References: append([]string{}, refs...),
				From: dm.from, To: dm.to, Cc: dm.cc, Subject: subj, Date: time.Now().Add(-dm.ago), Text: dm.text, HTML: dm.html,
				Attachments: dm.atts,
			}
			if _, err := c.ingest(a, p, ingestOpts{Seen: dm.read}); err != nil {
				return err
			}
			prevID = p.MessageID
			refs = append(refs, p.MessageID)
		}
	}
	return nil
}

var demoReplies = []string{
	"Thanks — got it! 🌿",
	"Perfect, I'll take a look this afternoon.",
	"Sounds great. Talk soon!",
}

// demoAutoReply simulates the counterpart answering, to show live message append.
func (c *Core) demoAutoReply(a store.Account, inReplyTo, convID string) {
	time.Sleep(4 * time.Second)
	conv, err := c.Store.GetConversation(convID)
	if err != nil || len(conv.Counterparts) == 0 || conv.Counterparts[0] == demoEmail {
		return
	}
	from := mailx.Address{Email: conv.Counterparts[0]}
	if ct, err := c.Store.ContactByEmail(from.Email); err == nil {
		from.Name = ct.Name
	}
	subj := conv.Subject
	if !mailx.HasReplyPrefix(subj) {
		subj = "Re: " + subj
	}
	p := &mailx.Parsed{
		MessageID: fmt.Sprintf("demo-reply-%d@mintmail.example", time.Now().UnixNano()), InReplyTo: inReplyTo,
		References: []string{inReplyTo}, From: from, To: []mailx.Address{{Email: demoEmail}}, Subject: subj, Date: time.Now(),
		Text: demoReplies[time.Now().Second()%len(demoReplies)],
	}
	if _, err := c.ingest(a, p, ingestOpts{Notify: true}); err != nil {
		c.emit("error", errors.New("demo reply: "+err.Error()).Error())
	}
	c.updateBadge()
}
