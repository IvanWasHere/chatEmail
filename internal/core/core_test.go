package core

import (
	"strings"
	"testing"
	"time"

	"mintmail/internal/mailx"
	"mintmail/internal/store"
)

func newTestCore(t *testing.T) *Core {
	t.Helper()
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	return New(st)
}

func testAccount(t *testing.T, c *Core) store.Account {
	a := store.Account{Provider: "demo", AuthType: "none", EmailAddress: "me@x.example", Notify: true}
	if err := c.Store.InsertAccount(&a); err != nil {
		t.Fatal(err)
	}
	return a
}

func msg(id, irt string, refs []string, from, to, subj string, at time.Time) *mailx.Parsed {
	return &mailx.Parsed{MessageID: id, InReplyTo: irt, References: refs, From: mailx.Address{Email: from},
		To: []mailx.Address{{Email: to}}, Subject: subj, Date: at, Text: "body of " + id}
}

func TestThreadingHeadersAndFallback(t *testing.T) {
	c := newTestCore(t)
	a := testAccount(t, c)
	now := time.Now()
	must := func(p *mailx.Parsed, o ingestOpts) string {
		id, err := c.ingest(a, p, o)
		if err != nil {
			t.Fatal(err)
		}
		m, _ := c.Store.GetMessage(id)
		return m.ConversationID
	}
	c1 := must(msg("a1", "", nil, "bob@x.example", "me@x.example", "Hello", now.Add(-5*time.Hour)), ingestOpts{})
	// Proper reply via headers.
	c2 := must(msg("a2", "a1", []string{"a1"}, "me@x.example", "bob@x.example", "Re: Hello", now.Add(-4*time.Hour)), ingestOpts{})
	if c1 != c2 {
		t.Fatalf("reply not threaded: %s vs %s", c1, c2)
	}
	// Broken headers, same counterpart, within 14 days → fallback grouping.
	c3 := must(msg("a3", "", nil, "bob@x.example", "me@x.example", "Something else", now.Add(-3*time.Hour)), ingestOpts{})
	if c3 != c1 {
		t.Fatalf("fallback grouping failed")
	}
	// Different counterpart → new conversation.
	c4 := must(msg("b1", "", nil, "carol@x.example", "me@x.example", "Hello", now), ingestOpts{})
	if c4 == c1 {
		t.Fatalf("different counterpart merged")
	}
	// Out-of-order: child arrives before its parent.
	c5 := must(msg("d2", "d1", []string{"d1"}, "dan@x.example", "me@x.example", "Re: Plan", now), ingestOpts{})
	c6 := must(msg("d1", "", nil, "me@x.example", "dan@x.example", "Plan", now.Add(-time.Hour)), ingestOpts{})
	if c5 != c6 {
		t.Fatalf("out-of-order parent not threaded")
	}
	// Duplicates are skipped.
	if id, _ := c.ingest(a, msg("a1", "", nil, "bob@x.example", "me@x.example", "Hello", now), ingestOpts{}); id != "" {
		t.Fatal("duplicate ingested")
	}
	conv, err := c.Store.GetConversation(c1)
	if err != nil {
		t.Fatal(err)
	}
	if conv.MessageCount != 3 || conv.UnreadCount != 2 {
		t.Fatalf("counts: %+v", conv)
	}
	// Split and merge.
	m3, _ := c.Store.MessageExists(a.ID, "a3")
	nid, err := c.Store.SplitConversation(m3)
	if err != nil {
		t.Fatal(err)
	}
	if n, _ := c.Store.GetConversation(nid); n.MessageCount != 1 {
		t.Fatalf("split count %d", n.MessageCount)
	}
	if err := c.Store.MergeConversations(c1, []string{nid}); err != nil {
		t.Fatal(err)
	}
	if conv, _ = c.Store.GetConversation(c1); conv.MessageCount != 3 {
		t.Fatalf("merge count %d", conv.MessageCount)
	}
}

func TestBuildParseRoundTrip(t *testing.T) {
	raw, id, err := mailx.Build(mailx.Outgoing{
		From: mailx.Address{Name: "Me", Email: "me@x.example"}, To: []mailx.Address{{Email: "bob@x.example"}},
		Subject: "Héllo ✓", Text: "plain", HTML: `<p>hi <img src="data:image/png;base64,iVBORw0KGgo="></p>`,
		InReplyTo: "parent@x", References: []string{"root@x", "parent@x"},
		Attachments: []mailx.FileAttachment{{Filename: "a.txt", MimeType: "text/plain", Data: []byte("hello")}},
	})
	if err != nil {
		t.Fatal(err)
	}
	p, err := mailx.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if p.MessageID != id || p.Subject != "Héllo ✓" || p.InReplyTo != "parent@x" || len(p.References) != 2 {
		t.Fatalf("headers: %+v", p)
	}
	if strings.TrimSpace(p.Text) != "plain" || !strings.Contains(p.HTML, "cid:") {
		t.Fatalf("bodies: %q %q", p.Text, p.HTML)
	}
	var att, inline int
	for _, a := range p.Attachments {
		if a.Inline {
			inline++
		} else {
			att++
			if string(a.Data) != "hello" || a.Filename != "a.txt" {
				t.Fatalf("attachment %+v", a)
			}
		}
	}
	if att != 1 || inline != 1 {
		t.Fatalf("attachments: %d regular, %d inline", att, inline)
	}
}

func TestQuoteSplitAndSanitize(t *testing.T) {
	main, quoted := mailx.SplitQuotedText("Sounds good!\n\nOn Tue, Dec 8, 2026 at 10:14 AM Maya <m@x> wrote:\n> earlier")
	if main != "Sounds good!" || !strings.HasPrefix(quoted, "On Tue") {
		t.Fatalf("split: %q / %q", main, quoted)
	}
	h, remote := mailx.SanitizeHTML(`<p onclick="x()">Hi<script>alert(1)</script><img src="https://t.example/p.gif"></p>`)
	if strings.Contains(h, "script") || strings.Contains(h, "onclick") || !remote || strings.Contains(h, ` src="https`) {
		t.Fatalf("sanitize: %s", h)
	}
	if got := mailx.NormalizeSubject("Re: FWD: re[2]:  Hello  World"); got != "hello world" {
		t.Fatalf("normalize: %q", got)
	}
}

func TestDemoSeedSearchAndViews(t *testing.T) {
	c := newTestCore(t)
	a, err := c.AddDemoAccount()
	if err != nil {
		t.Fatal(err)
	}
	inbox, err := c.Store.ListConversations(store.ListFilter{View: "inbox"})
	if err != nil {
		t.Fatal(err)
	}
	if len(inbox) != 5 { // invoice thread is archived
		t.Fatalf("inbox has %d conversations", len(inbox))
	}
	res, err := c.Store.Search(store.SearchQuery{Text: "dataset"}, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Messages) == 0 || len(res.Attachments) == 0 || len(res.Conversations) == 0 {
		t.Fatalf("search: %+v", res)
	}
	// Send in demo mode records an outbound bubble in the right conversation.
	var maya store.Conversation
	for _, cv := range inbox {
		if strings.Contains(cv.Subject, "brief") {
			maya = cv
		}
	}
	d, err := c.ReplyContextForConversation(maya.ID, "reply")
	if err != nil {
		t.Fatal(err)
	}
	if len(d.To) != 1 || !strings.Contains(d.To[0], "maya@studio.example") || !strings.HasPrefix(d.Subject, "Re:") {
		t.Fatalf("reply ctx: %+v", d)
	}
	d.BodyText, d.BodyHTML = "PDF please", "<p>PDF please</p>"
	r, err := c.Send(d)
	if err != nil || r.Status != "sent" {
		t.Fatalf("send: %+v %v", r, err)
	}
	if r.ConversationID != maya.ID {
		t.Fatalf("sent message landed in %s, want %s", r.ConversationID, maya.ID)
	}
	view, err := c.OpenConversation(maya.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	last := view.Messages[len(view.Messages)-1]
	if last.Direction != "outbound" || last.BodyText != "PDF please" {
		t.Fatalf("last bubble %+v", last)
	}
	_ = a
}

func TestDND(t *testing.T) {
	s := DefaultSettings()
	s.DNDScheduled = true
	s.DNDStart, s.DNDEnd = "22:00", "07:00"
	at := func(h int) time.Time { return time.Date(2026, 1, 1, h, 0, 0, 0, time.Local) }
	if !inDND(s, at(23)) || !inDND(s, at(3)) || inDND(s, at(12)) {
		t.Fatal("DND window wrong")
	}
}
