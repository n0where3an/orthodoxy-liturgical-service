package german

import (
	"html"
	"io"
	"regexp"
	"strings"
)

var (
	reHTMLSkip = regexp.MustCompile(`(?is)<(?:script|style|head)\b.*?</(?:script|style|head)>|<!--.*?-->`)
	reHTMLTag  = regexp.MustCompile(`<(/?)([a-zA-Z][a-zA-Z0-9]*)([^>]*)>`)
	reClass    = regexp.MustCompile(`class="([^"]*)"`)
	// The lines of a hymn: «/», «//», «*» between spaces.
	// («// Was», «//Was»); some pages show a broken «/div>».
	reLineMark = regexp.MustCompile(`\s+(?:/{1,2}|\*)\s+|\s+//|/div>?`)
	// Words the translator supplied stand in ‹› or <>.
	reSupplied = strings.NewReplacer("‹", "", "›", "", "<", "", ">", "")
)

// rubricClasses: the spans and blocks of orthodoxer-gottesdienst.de that
// are not read out — rubrics, tones, the speakers, notes.
var rubricClasses = map[string]bool{"lit": true, "litAnweisung": true, "litKommentar": true, "festlitAnweisung": true,
	"kononLitInfo": true, "toene": true, "actor": true, "actorAngabe": true, "anmerkungText": true}

func isRubric(attrs string) bool {
	m := reClass.FindStringSubmatch(attrs)
	if m == nil {
		return false
	}
	for _, c := range strings.Fields(m[1]) {
		if rubricClasses[c] {
			return true
		}
	}
	return false
}

// ParseHTML reads a page of orthodoxer-gottesdienst.de: the reading text,
// the rubrics replaced by paragraph breaks.
func ParseHTML(name string, r io.Reader) (*Book, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	src := reHTMLSkip.ReplaceAllString(string(raw), "")
	var b strings.Builder
	type element struct {
		name   string
		rubric bool
	}
	var open []element // span, div and the like; the rest needs no closing
	rubrics := 0
	text := func(s string) {
		if rubrics == 0 {
			b.WriteString(strings.NewReplacer("\r", " ", "\n", " ", "\t", " ").Replace(html.UnescapeString(s)))
		}
	}
	pos := 0
	tags := reHTMLTag.FindAllStringSubmatchIndex(src, -1)
	for i, m := range tags {
		text(src[pos:m[0]])
		pos = m[1]
		closing, tag, attrs := m[2] != m[3], strings.ToLower(src[m[4]:m[5]]), src[m[6]:m[7]]
		switch tag {
		case "br", "p", "li", "tr", "td", "h1", "h2", "h3", "h4", "h5":
			b.WriteByte('\n')
		case "span", "div":
			if tag == "div" {
				b.WriteByte('\n')
			}
			if !closing {
				rubric := isRubric(attrs)
				// A drop cap is sometimes marked as a rubric: a single
				// letter that the word goes on from («„M» + «utter»).
				if rubric && i+1 < len(tags) {
					inner, after := html.UnescapeString(src[m[1]:tags[i+1][0]]), src[tags[i+1][1]:]
					if len([]rune(strings.TrimLeft(inner, "„«"))) == 1 && isLower(after) {
						rubric = false
					}
				}
				open = append(open, element{tag, rubric})
				if rubric {
					b.WriteByte('\n')
					rubrics++
				}
				continue
			}
			for len(open) > 0 {
				e := open[len(open)-1]
				open = open[:len(open)-1]
				if e.rubric {
					rubrics--
				}
				if e.name == tag {
					break
				}
			}
		}
	}
	text(src[pos:])
	s := reLineMark.ReplaceAllString(reSupplied.Replace(b.String()), " ")
	return &Book{Name: name, Text: Clean(s)}, nil
}
