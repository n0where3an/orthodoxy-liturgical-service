// Package german imports German translations of the fixed texts from the
// service books of the Orthodox Bishops' Conference in Germany
// (liturgie.obkd.de). The books are PDFs; scripts/extract-german.sh turns
// them into poppler's XML (pdftohtml -xml), which keeps each line's font,
// colour and position. The texts are not stored in the project: the
// importer cuts them out of the local books by the first and last words
// given in data/german/units.yaml.
package german

import (
	"encoding/xml"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
)

// Book is the reading text of one service book: the black text, rubrics
// (red) replaced by paragraph breaks, footnotes and page numbers dropped.
type Book struct {
	Name string
	// Text holds paragraphs separated by '\n'; spaces are collapsed.
	Text string
}

type xmlDoc struct {
	Pages []xmlPage `xml:"page"`
}

type xmlFont struct {
	ID    string `xml:"id,attr"`
	Size  string `xml:"size,attr"`
	Color string `xml:"color,attr"`
}

type xmlPage struct {
	Height int       `xml:"height,attr"`
	Fonts  []xmlFont `xml:"fontspec"`
	Texts  []xmlText `xml:"text"`
}

type xmlText struct {
	Top    int    `xml:"top,attr"`
	Left   int    `xml:"left,attr"`
	Width  int    `xml:"width,attr"`
	Height int    `xml:"height,attr"`
	Font   string `xml:"font,attr"`
	Inner  string `xml:",innerxml"`
}

var (
	reTag    = regexp.MustCompile(`<[^>]*>`)
	reSpaces = regexp.MustCompile(`[ \t\x{00a0}]+`)
	// Repetitions are given by the rendering, not in the text.
	reRepeat = regexp.MustCompile(`\s*\((?:\d+|drei|zwölf)\s*(?:x|×|mal)\)`)
	reDigits = regexp.MustCompile(`^\d+$`)
)

// isRed reports a rubric colour: the books use several reds (#ff0000,
// #e22717, #d80e13, #ff2600 …).
func isRed(color string) bool {
	if len(color) != 7 || color[0] != '#' {
		return false
	}
	r, err1 := strconv.ParseUint(color[1:3], 16, 8)
	g, err2 := strconv.ParseUint(color[3:5], 16, 8)
	b, err3 := strconv.ParseUint(color[5:7], 16, 8)
	return err1 == nil && err2 == nil && err3 == nil && r > 0xa0 && g < 0x60 && b < 0x60
}

func unescape(s string) string {
	s = reTag.ReplaceAllString(s, "")
	r := strings.NewReplacer("&amp;", "&", "&lt;", "<", "&gt;", ">", "&quot;", `"`, "&#34;", `"`, "&#39;", "'")
	return r.Replace(s)
}

// ParseBook reads a book in poppler's XML.
func ParseBook(name string, r io.Reader) (*Book, error) {
	var doc xmlDoc
	dec := xml.NewDecoder(r)
	dec.Strict = false
	if err := dec.Decode(&doc); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	type font struct {
		size float64
		red  bool
	}
	fonts := map[string]font{}
	for _, p := range doc.Pages {
		for _, f := range p.Fonts {
			sz, _ := strconv.ParseFloat(f.Size, 64)
			fonts[f.ID] = font{sz, isRed(f.Color)}
		}
	}
	var b strings.Builder
	brk := func() {
		if b.Len() > 0 && !strings.HasSuffix(b.String(), "\n") {
			b.WriteByte('\n')
		}
	}
	// add appends a piece of black text; glued says it continues the
	// previous piece without a space (drop cap, split word).
	lastTop := -1
	add := func(s string, glued bool) {
		if s == "" {
			return
		}
		cur := b.String()
		switch {
		case glued, cur == "", strings.HasSuffix(cur, "\n"):
		case strings.HasSuffix(cur, "-") && len(s) > 0 && isLower(s):
			// A word broken at the end of a line ("Psalmen-" / "kathisma"
			// keeps its hyphen only before a capital).
			b.Reset()
			b.WriteString(strings.TrimSuffix(cur, "-"))
		case strings.HasSuffix(cur, "-") && !strings.HasSuffix(cur, " -"):
			// "Psalmen-" / "Kathisma": a compound broken at its hyphen.
		default:
			b.WriteByte(' ')
		}
		b.WriteString(s)
	}
	for _, p := range doc.Pages {
		texts := p.Texts
		// The footnotes stand below a rule drawn as a long run of spaces.
		end := len(texts)
		for i, t := range texts {
			raw := unescape(t.Inner)
			if strings.TrimSpace(raw) == "" && t.Width > 100 && len(raw) > 20 {
				end = i
				break
			}
		}
		lastTop = -1
		for i := 0; i < end; i++ {
			t := texts[i]
			if strings.Contains(t.Inner, "<a ") {
				continue // footnote reference
			}
			s := strings.TrimSpace(reSpaces.ReplaceAllString(unescape(t.Inner), " "))
			if s == "" {
				continue
			}
			f := fonts[t.Font]
			// Page numbers (running heads) and footnote numbers: digits
			// in a smaller font.
			if reDigits.MatchString(s) && (t.Height < 15 || t.Top < 40 || t.Top > p.Height-50) {
				continue
			}
			glued := false
			if f.red {
				// A drop cap: a red capital glued to the black rest of
				// the word ("G" + "ott unserer Väter").
				if i+1 < end && isDropCap(s) {
					n := texts[i+1]
					ns := unescape(n.Inner)
					if !fonts[n.Font].red && abs(n.Top-t.Top) < 6 && abs(n.Left-(t.Left+t.Width)) < 4 && isLower(ns) {
						brk()
						cap := strings.ToUpper(s[strings.LastIndexByte(s, ' ')+1:])
						add(cap, false)
						next := strings.TrimSpace(reSpaces.ReplaceAllString(ns, " "))
						add(next, true)
						lastTop = n.Top
						i++
						continue
					}
				}
				if s == "N." || s == "N" || s == "NN." {
					add("N.", false) // the name, inside a petition
					continue
				}
				brk()
				continue
			}
			// A piece on the same line right after the previous one without
			// a space (a word split by a font change).
			if lastTop >= 0 && abs(t.Top-lastTop) < 6 && i > 0 {
				prev := texts[i-1]
				praw := unescape(prev.Inner)
				if abs(t.Left-(prev.Left+prev.Width)) < 2 && !strings.HasSuffix(praw, " ") && !strings.HasPrefix(unescape(t.Inner), " ") && !fonts[prev.Font].red {
					glued = true
				}
			}
			add(s, glued)
			lastTop = t.Top
		}
	}
	text := b.String()
	var paras []string
	for _, p := range strings.Split(text, "\n") {
		p = strings.TrimSpace(reSpaces.ReplaceAllString(reRepeat.ReplaceAllString(p, ""), " "))
		if p != "" {
			paras = append(paras, p)
		}
	}
	return &Book{Name: name, Text: Clean(strings.Join(paras, "\n"))}, nil
}

func isDropCap(s string) bool {
	w := s[strings.LastIndexByte(s, ' ')+1:]
	if len([]rune(w)) != 1 {
		return false
	}
	// Some drop caps are set in lower case ("j" + "etzt").
	return strings.ContainsRune("ABCDEFGHIJKLMNOPQRSTUVWXYZÄÖÜabcdefghijklmnopqrstuvwxyzäöü", []rune(w)[0])
}

func isLower(s string) bool {
	for _, r := range s {
		return strings.ContainsRune("abcdefghijklmnopqrstuvwxyzäöüß", r)
	}
	return false
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
