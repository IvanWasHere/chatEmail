package mailx

import (
	"regexp"
	"strings"
)

var (
	// "On Tue, Dec 8, 2026 at 10:14 AM Maya <maya@x.com> wrote:" — may be wrapped over two lines.
	onWroteRe     = regexp.MustCompile(`(?m)^On\b.{0,200}?(\n.{0,120}?)?wrote:\s*$`)
	originalMsgRe = regexp.MustCompile(`(?mi)^-{2,}\s*(Original Message|Forwarded message)\s*-{2,}`)
	outlookRe     = regexp.MustCompile(`(?m)^_{10,}\s*$|^From: .+\n(Sent|Date): .+`)
	quoteBlockRe  = regexp.MustCompile(`(?m)^>`)
)

// SplitQuotedText separates the new part of a plain-text reply from the quoted history.
func SplitQuotedText(text string) (main, quoted string) {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	idx := -1
	for _, re := range []*regexp.Regexp{onWroteRe, originalMsgRe, outlookRe} {
		if loc := re.FindStringIndex(text); loc != nil && (idx == -1 || loc[0] < idx) {
			idx = loc[0]
		}
	}
	// A trailing run of "> " lines with nothing new after it is quoted history too.
	if loc := quoteBlockRe.FindStringIndex(text); loc != nil && (idx == -1 || loc[0] < idx) {
		rest := text[loc[0]:]
		onlyQuotes := true
		for _, l := range strings.Split(rest, "\n") {
			if t := strings.TrimSpace(l); t != "" && !strings.HasPrefix(t, ">") {
				onlyQuotes = false
				break
			}
		}
		if onlyQuotes {
			idx = loc[0]
		}
	}
	if idx <= 0 {
		return strings.TrimSpace(text), ""
	}
	return strings.TrimSpace(text[:idx]), strings.TrimSpace(text[idx:])
}

var htmlQuoteMarkers = []string{
	`<div class="gmail_quote`,
	`<blockquote type="cite"`,
	`<div id="divRplyFwdMsg"`,
	`<div id="appendonsend"`,
	`<hr id="stopSpelling"`,
	`<div class="moz-cite-prefix"`,
	`<div class="yahoo_quoted"`,
	`<blockquote class="gmail_quote"`,
}

// SplitQuotedHTML cuts sanitized HTML at the first known quote container.
func SplitQuotedHTML(h string) (main, quoted string) {
	lower := strings.ToLower(h)
	idx := -1
	for _, m := range htmlQuoteMarkers {
		if i := strings.Index(lower, strings.ToLower(m)); i >= 0 && (idx == -1 || i < idx) {
			idx = i
		}
	}
	if idx <= 0 {
		return h, ""
	}
	return h[:idx], h[idx:]
}

var subjectPrefixRe = regexp.MustCompile(`(?i)^\s*((re|fw|fwd|aw|wg|sv|vs|antw|r)(\[\d+\])?\s*:\s*)+`)

// NormalizeSubject strips reply/forward prefixes for thread matching.
func NormalizeSubject(s string) string {
	s = subjectPrefixRe.ReplaceAllString(s, "")
	return strings.ToLower(strings.Join(strings.Fields(s), " "))
}

// HasReplyPrefix reports whether a subject looks like a reply or forward.
func HasReplyPrefix(s string) bool { return subjectPrefixRe.MatchString(s) }
