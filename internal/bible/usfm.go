// Package bible reads Bibles in USFM (Unified Standard Format Markers), as
// eBible.org distributes them: one .usfm file per book, zipped.
package bible

import (
	"archive/zip"
	"bufio"
	"fmt"
	"io"
	"path"
	"regexp"
	"strconv"
	"strings"
)

// Bible: USFM book code (MAT, ROM, 1CO…) -> chapter -> verse -> text.
type Bible map[string]map[int]map[int]string

// LoadZip reads every .usfm file of a zip archive.
func LoadZip(file string) (Bible, error) {
	zr, err := zip.OpenReader(file)
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	b := Bible{}
	for _, f := range zr.File {
		if !strings.EqualFold(path.Ext(f.Name), ".usfm") && !strings.EqualFold(path.Ext(f.Name), ".sfm") {
			continue
		}
		r, err := f.Open()
		if err != nil {
			return nil, err
		}
		code, chapters, err := Parse(r)
		r.Close()
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f.Name, err)
		}
		if code != "" {
			b[code] = chapters
		}
	}
	if len(b) == 0 {
		return nil, fmt.Errorf("%s: no USFM books", file)
	}
	return b, nil
}

var (
	// \w word|strong="G1234"\w*: the word alone.
	reWord = regexp.MustCompile(`\\\+?w\s+([^|\\]*)(?:\|[^\\]*)?\\\+?w\*`)
	// Footnotes and cross references with their content.
	reNote = regexp.MustCompile(`\\(f|fe|x)\s.*?\\(f|fe|x)\*`)
	// Any other marker, opening or closing.
	reMarker = regexp.MustCompile(`\\\+?[a-z]+[0-9]*\*?`)
	reSpaces = regexp.MustCompile(`\s+`)
	// «[19:40]»: the verse's number in another numbering, printed in front.
	reAltNumber = regexp.MustCompile(`^\[\d+:\d+\]\s*`)
)

// headings: paragraph markers whose line is not verse text (titles,
// headings, the book's identification).
var headings = map[string]bool{"id": true, "ide": true, "h": true, "toc1": true, "toc2": true, "toc3": true,
	"mt": true, "mt1": true, "mt2": true, "mt3": true, "ms": true, "ms1": true, "mr": true, "s": true, "s1": true,
	"s2": true, "s3": true, "r": true, "rem": true, "sts": true, "cl": true, "cp": true, "sr": true, "d": true}

// Parse reads one USFM book: its code and its verses.
func Parse(r io.Reader) (string, map[int]map[int]string, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	code := ""
	chapters := map[int]map[int]string{}
	ch, v := 0, 0
	add := func(s string) {
		if ch == 0 || v == 0 {
			return
		}
		s = clean(s)
		if s == "" {
			return
		}
		if prev := chapters[ch][v]; prev != "" {
			s = prev + " " + s
		}
		chapters[ch][v] = s
	}
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if !strings.HasPrefix(line, `\`) {
			add(line)
			continue
		}
		tag, rest, _ := strings.Cut(line[1:], " ")
		rest = strings.TrimSpace(rest)
		switch {
		case tag == "id":
			code = strings.ToUpper(strings.Fields(rest + " ")[0])
		case tag == "c":
			n, err := strconv.Atoi(strings.Fields(rest + " ")[0])
			if err != nil {
				return code, nil, fmt.Errorf("bad chapter %q", line)
			}
			ch, v = n, 0
			if chapters[ch] == nil {
				chapters[ch] = map[int]string{}
			}
		case headings[tag]:
		case tag == "v":
			addVerses(line, &v, add)
		default:
			// A paragraph marker (\p, \q1, \m…) may carry text and verses.
			addVerses(rest, &v, add)
		}
	}
	return code, chapters, sc.Err()
}

var reVerse = regexp.MustCompile(`\\v\s+(\d+)[-\d]*\s*`)

// addVerses splits a line at its \v markers.
func addVerses(s string, v *int, add func(string)) {
	locs := reVerse.FindAllStringSubmatchIndex(s, -1)
	if locs == nil {
		add(s)
		return
	}
	add(s[:locs[0][0]])
	for i, l := range locs {
		*v, _ = strconv.Atoi(s[l[2]:l[3]])
		end := len(s)
		if i+1 < len(locs) {
			end = locs[i+1][0]
		}
		add(s[l[1]:end])
	}
}

// clean drops the markers of a piece of verse text.
func clean(s string) string {
	s = reNote.ReplaceAllString(s, "")
	s = reWord.ReplaceAllString(s, "$1")
	s = reMarker.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, "//", "")
	s = strings.ReplaceAll(s, "~", " ")
	s = strings.TrimSpace(reSpaces.ReplaceAllString(s, " "))
	return reAltNumber.ReplaceAllString(s, "")
}

// Range is a passage: from chapter:verse to chapter:verse, inclusive.
type Range struct{ FromChapter, FromVerse, ToChapter, ToVerse int }

// Passage joins the verses of the ranges of a book; missing lists the
// verses it does not have.
func (b Bible) Passage(code string, ranges []Range) (text string, missing []string) {
	book := b[code]
	if book == nil {
		return "", []string{code}
	}
	var parts []string
	for _, r := range ranges {
		for c := r.FromChapter; c <= r.ToChapter; c++ {
			from, to := 1, 1<<30
			if c == r.FromChapter {
				from = r.FromVerse
			}
			if c == r.ToChapter {
				to = r.ToVerse
			}
			for v := from; v <= to; v++ {
				t, ok := book[c][v]
				if !ok {
					if to == 1<<30 || v > lastVerse(book[c]) {
						break // the rest of the chapter (a number beyond it: merged into the last verse)
					}
					missing = append(missing, fmt.Sprintf("%s %d:%d", code, c, v))
					continue
				}
				parts = append(parts, t)
			}
		}
	}
	return strings.Join(parts, " "), missing
}

func lastVerse(ch map[int]string) int {
	n := 0
	for v := range ch {
		n = max(n, v)
	}
	return n
}
