package mailx

import (
	"html"
	"regexp"
	"strings"
	"sync"

	"github.com/microcosm-cc/bluemonday"
)

var (
	policyOnce sync.Once
	policy     *bluemonday.Policy
)

func htmlPolicy() *bluemonday.Policy {
	policyOnce.Do(func() {
		p := bluemonday.UGCPolicy()
		p.AllowURLSchemes("http", "https", "mailto", "cid", "tel")
		p.AllowDataURIImages()
		p.AllowAttrs("bgcolor", "align", "valign", "width", "height", "border", "cellpadding", "cellspacing", "color", "face", "size").Globally()
		p.AllowElements("font", "center", "span", "div", "table", "thead", "tbody", "tfoot", "tr", "td", "th", "colgroup", "col")
		// Styling without url(): background-image and the background shorthand are left out on purpose,
		// so CSS cannot be used to load remote (tracking) images.
		p.AllowStyles("color", "background-color", "font-family", "font-size", "font-weight", "font-style",
			"text-align", "text-decoration", "line-height", "letter-spacing", "margin", "margin-top", "margin-bottom",
			"margin-left", "margin-right", "padding", "padding-top", "padding-bottom", "padding-left", "padding-right",
			"border", "border-top", "border-bottom", "border-left", "border-right", "border-collapse", "border-radius",
			"border-color", "border-width", "border-style", "width", "max-width", "min-width", "height", "vertical-align",
			"display", "white-space", "word-break", "text-transform", "list-style-type").Globally()
		p.RequireNoFollowOnLinks(true)
		p.AddTargetBlankToFullyQualifiedLinks(true)
		policy = p
	})
	return policy
}

var (
	remoteImgRe = regexp.MustCompile(`(<img\b[^>]*?)\ssrc="(https?://[^"]*)"`)
	tagRe       = regexp.MustCompile(`(?s)<(script|style|head)\b.*?</(script|style|head)>|<[^>]+>`)
	blankRe     = regexp.MustCompile(`\n{3,}`)
	spaceRe     = regexp.MustCompile(`[ \t\r\f]+`)
)

// SanitizeHTML cleans untrusted mail HTML. Remote images are neutralised into data-remote-src
// so the UI can load them on request.
func SanitizeHTML(raw string) (clean string, hasRemote bool) {
	if strings.TrimSpace(raw) == "" {
		return "", false
	}
	clean = htmlPolicy().Sanitize(raw)
	if remoteImgRe.MatchString(clean) {
		hasRemote = true
		clean = remoteImgRe.ReplaceAllString(clean, `$1 data-remote-src="$2"`)
	}
	return clean, hasRemote
}

// HTMLToText extracts readable text from HTML (for search, snippets and text-less messages).
func HTMLToText(h string) string {
	s := strings.NewReplacer("<br>", "\n", "<br/>", "\n", "<br />", "\n", "</p>", "\n\n", "</div>", "\n", "</tr>", "\n", "</li>", "\n").Replace(h)
	s = tagRe.ReplaceAllString(s, "")
	s = html.UnescapeString(s)
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimSpace(spaceRe.ReplaceAllString(l, " "))
	}
	s = strings.Join(lines, "\n")
	return strings.TrimSpace(blankRe.ReplaceAllString(s, "\n\n"))
}

// Snippet is a one-line preview of a message body.
func Snippet(text string, n int) string {
	s := strings.Join(strings.Fields(text), " ")
	r := []rune(s)
	if len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}
