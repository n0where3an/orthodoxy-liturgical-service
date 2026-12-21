package german

import (
	"fmt"
	"maps"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/bible"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/orthlib"
	"gopkg.in/yaml.v3"
)

// LutherSource: the German readings of the Apostle and the Gospel.
var LutherSource = corpus.Source{
	ID:      "de.luther1912",
	Title:   "Lutherbibel 1912",
	URL:     "https://ebible.org/details.php?id=deu1912",
	License: "public-domain",
	Note: "USFM from eBible.org; corrected to the Orthodox reading where it departs from it (data/german/luther.yaml); " +
		"the verses of each reading joined, without the liturgical incipit.",
}

// usfmBooks: the lectionary's book codes (orthlib) -> USFM, with the
// German announcement («Lesung aus…»).
var usfmBooks = map[string]struct{ code, announce string }{
	"Mt":       {"MAT", "Lesung aus dem heiligen Evangelium nach Matthäus."},
	"Mk":       {"MRK", "Lesung aus dem heiligen Evangelium nach Markus."},
	"Lk":       {"LUK", "Lesung aus dem heiligen Evangelium nach Lukas."},
	"Jn":       {"JHN", "Lesung aus dem heiligen Evangelium nach Johannes."},
	"Acts":     {"ACT", "Lesung aus der Apostelgeschichte."},
	"Jas":      {"JAS", "Lesung aus dem Brief des heiligen Apostels Jakobus."},
	"I Pet":    {"1PE", "Lesung aus dem ersten Brief des heiligen Apostels Petrus."},
	"II Pet":   {"2PE", "Lesung aus dem zweiten Brief des heiligen Apostels Petrus."},
	"I Jn":     {"1JN", "Lesung aus dem ersten Brief des heiligen Apostels Johannes."},
	"II Jn":    {"2JN", "Lesung aus dem zweiten Brief des heiligen Apostels Johannes."},
	"III Jn":   {"3JN", "Lesung aus dem dritten Brief des heiligen Apostels Johannes."},
	"Jude":     {"JUD", "Lesung aus dem Brief des heiligen Apostels Judas."},
	"Rom":      {"ROM", "Lesung aus dem Brief des heiligen Apostels Paulus an die Römer."},
	"I Cor":    {"1CO", "Lesung aus dem ersten Brief des heiligen Apostels Paulus an die Korinther."},
	"II Cor":   {"2CO", "Lesung aus dem zweiten Brief des heiligen Apostels Paulus an die Korinther."},
	"Gal":      {"GAL", "Lesung aus dem Brief des heiligen Apostels Paulus an die Galater."},
	"Eph":      {"EPH", "Lesung aus dem Brief des heiligen Apostels Paulus an die Epheser."},
	"Phil":     {"PHP", "Lesung aus dem Brief des heiligen Apostels Paulus an die Philipper."},
	"Philip":   {"PHP", "Lesung aus dem Brief des heiligen Apostels Paulus an die Philipper."},
	"Col":      {"COL", "Lesung aus dem Brief des heiligen Apostels Paulus an die Kolosser."},
	"I Thess":  {"1TH", "Lesung aus dem ersten Brief des heiligen Apostels Paulus an die Thessalonicher."},
	"II Thess": {"2TH", "Lesung aus dem zweiten Brief des heiligen Apostels Paulus an die Thessalonicher."},
	"I Tim":    {"1TI", "Lesung aus dem ersten Brief des heiligen Apostels Paulus an Timotheus."},
	"II Tim":   {"2TI", "Lesung aus dem zweiten Brief des heiligen Apostels Paulus an Timotheus."},
	"Tit":      {"TIT", "Lesung aus dem Brief des heiligen Apostels Paulus an Titus."},
	"Philem":   {"PHM", "Lesung aus dem Brief des heiligen Apostels Paulus an Philemon."},
	"Heb":      {"HEB", "Lesung aus dem Brief des heiligen Apostels Paulus an die Hebräer."},
}

// LutherReadings: the German text of every reading of the corpus with a
// reference (meta ref: the lectionary's and the pericopes'), of its
// announcement (<id>.announce), and of their copies (meta copied_from).
//
// Each reading begins with its liturgical incipit (incipit.go): by hand
// (inc) or by the rules; the readings the rules are not sure of are
// returned as todo, by their first verse.
func LutherReadings(b bible.Bible, units []corpus.Unit, inc *Incipits) ([]corpus.Unit, []string, []IncipitTodo) {
	de := map[string]string{}
	var warnings []string
	wc := newWordCase(b)
	if inc == nil {
		inc = &Incipits{}
	}
	todo := map[string]*IncipitTodo{}
	var todoOrder []string
	for _, u := range units {
		ref, _ := u.Meta["ref"].(string)
		if ref == "" {
			continue
		}
		code, ranges, err := orthlib.ParseRef(ref)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("%s: %v", u.ID, err))
			continue
		}
		book, ok := usfmBooks[code]
		if !ok {
			warnings = append(warnings, fmt.Sprintf("%s: no German book for %q", u.ID, code))
			continue
		}
		var rs []bible.Range
		for _, r := range ranges {
			rs = append(rs, slavonicToLuther(book.code, bible.Range{FromChapter: r.FromChapter, FromVerse: r.FromVerse,
				ToChapter: r.ToChapter, ToVerse: r.ToVerse})...)
		}
		text, missing := b.Passage(book.code, rs)
		if len(missing) > 0 {
			warnings = append(warnings, fmt.Sprintf("%s (%s): Luther has no %s", u.ID, ref, strings.Join(missing, ", ")))
		}
		if text == "" {
			continue
		}
		if f, jesus := slavonicFormula(u.Body); f != nil {
			key := fmt.Sprintf("%s %d:%d", book.code, rs[0].FromChapter, rs[0].FromVerse)
			first := b[book.code][rs[0].FromChapter][rs[0].FromVerse]
			if first != "" && strings.HasPrefix(text, first) {
				rest := text[len(first):]
				hand, byHand := inc.Verses[key]
				byHand = byHand && (hand.None || hand.Text != "")
				switch {
				case byHand && hand.None:
				case byHand:
					text = hand.Text + rest
				default:
					if joined, ok := joinIncipit(f, jesus, first, wc); ok {
						text = joined + rest
					} else {
						td := todo[key]
						if td == nil {
							td = &IncipitTodo{Verse: key, Formula: f.german, Slavonic: slavonicStart(u.Body), Luther: first}
							todo[key] = td
							todoOrder = append(todoOrder, key)
						}
						td.Readings = append(td.Readings, u.ID)
					}
				}
			}
		}
		de[u.ID] = sentence(text)
		de[u.ID+".announce"] = book.announce
	}
	// The copies (the Menaion's and the Triodion's readings cite the
	// pericopes), possibly of copies.
	for changed := true; changed; {
		changed = false
		for _, u := range units {
			from, _ := u.Meta["copied_from"].(string)
			if from == "" || de[u.ID] != "" {
				continue
			}
			if t := de[from]; t != "" {
				de[u.ID], changed = t, true
			}
		}
	}
	known := map[string]bool{}
	for _, u := range units {
		known[u.ID] = true
	}
	var out []corpus.Unit
	for _, id := range slices.Sorted(maps.Keys(de)) {
		if known[id] {
			out = append(out, corpus.Unit{ID: id, Lang: "de", Body: de[id], SourceID: LutherSource.ID})
		}
	}
	var todos []IncipitTodo
	for _, k := range todoOrder {
		todos = append(todos, *todo[k])
	}
	return out, warnings, todos
}

// slavonicStart: the first words of a Slavonic reading, for the worklist.
func slavonicStart(cu string) string {
	ws := strings.Fields(cu)
	if len(ws) > 12 {
		ws = ws[:12]
	}
	return strings.Join(ws, " ")
}

// slavonicToLuther: where the Slavonic verse numbering differs from
// Luther's. Romans 14:24–26 (the doxology) is Luther's 16:25–27.
func slavonicToLuther(code string, r bible.Range) []bible.Range {
	if code == "ROM" && r.FromChapter == 14 && r.ToChapter == 14 && r.ToVerse > 23 {
		var out []bible.Range
		if r.FromVerse <= 23 {
			out = append(out, bible.Range{FromChapter: 14, FromVerse: r.FromVerse, ToChapter: 14, ToVerse: 23})
		}
		from := max(r.FromVerse, 24)
		return append(out, bible.Range{FromChapter: 16, FromVerse: from + 1, ToChapter: 16, ToVerse: r.ToVerse + 1})
	}
	return []bible.Range{r}
}

// sentence: a reading as it is read: capitalised, ending with a full stop
// (a passage may begin or end in the middle of a sentence).
func sentence(s string) string {
	s = strings.TrimSpace(s)
	r, n := utf8.DecodeRuneInString(s)
	s = string(unicode.ToUpper(r)) + s[n:]
	s = strings.TrimRight(s, ",;: ")
	if !strings.HasSuffix(s, ".") && !strings.HasSuffix(s, "!") && !strings.HasSuffix(s, "?") &&
		!strings.HasSuffix(s, "“") && !strings.HasSuffix(s, "\"") {
		s += "."
	}
	return s
}

// LutherCorrections is data/german/luther.yaml: where the Lutherbibel is
// brought to the Orthodox reading of the New Testament.
type LutherCorrections struct {
	Verses []struct {
		Ref  string `yaml:"ref"` // "LUK 1:28"
		From string `yaml:"from"`
		To   string `yaml:"to"`
		Text string `yaml:"text"` // the whole verse
		Why  string `yaml:"why"`
	} `yaml:"verses"`
	// Kirche: «Gemeinde» → «Kirche» in these books, but for the verses except.
	Kirche struct {
		Books  []string `yaml:"books"`
		Except []string `yaml:"except"`
	} `yaml:"kirche"`
	// Lord: «HERR», «HERRN» → «Herr», «Herrn» in these books.
	Lord struct {
		Books []string `yaml:"books"`
	} `yaml:"lord"`
}

// LoadLutherCorrections reads data/german/luther.yaml.
func LoadLutherCorrections(path string) (*LutherCorrections, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var c LutherCorrections
	if err := yaml.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	for _, v := range c.Verses {
		if _, _, _, err := parseVerseRef(v.Ref); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		if v.Text == "" && (v.From == "" || v.From == v.To) {
			return nil, fmt.Errorf("%s: %s: from/to or text required", path, v.Ref)
		}
	}
	return &c, nil
}

var (
	reGemeinde = regexp.MustCompile(`\bGemeinde(n?)\b`)
	reLord     = regexp.MustCompile(`\bHERR(N|E|EN)?\b`)
)

// Apply corrects the verses of b in place: the verses first, then
// «Gemeinde» and «HERR». It returns the corrections that found nothing to
// change.
func (c *LutherCorrections) Apply(b bible.Bible) []string {
	var warnings []string
	for _, v := range c.Verses {
		code, ch, n, _ := parseVerseRef(v.Ref)
		t, ok := b[code][ch][n]
		switch {
		case !ok:
			warnings = append(warnings, fmt.Sprintf("Luther correction %s: no such verse", v.Ref))
		case v.Text != "":
			b[code][ch][n] = v.Text
		case !strings.Contains(t, v.From):
			warnings = append(warnings, fmt.Sprintf("Luther correction %s: %q not in %q", v.Ref, v.From, t))
		default:
			b[code][ch][n] = strings.Replace(t, v.From, v.To, 1)
		}
	}
	except := map[string]bool{}
	for _, r := range c.Kirche.Except {
		except[r] = true
	}
	for _, code := range c.Kirche.Books {
		for ch, vs := range b[code] {
			for n, t := range vs {
				if !except[fmt.Sprintf("%s %d:%d", code, ch, n)] {
					vs[n] = reGemeinde.ReplaceAllString(t, "Kirche$1")
				}
			}
		}
	}
	for _, code := range c.Lord.Books {
		for _, vs := range b[code] {
			for n, t := range vs {
				vs[n] = reLord.ReplaceAllStringFunc(t, func(s string) string { return "Herr" + strings.ToLower(s[4:]) })
			}
		}
	}
	return warnings
}

// parseVerseRef parses "LUK 1:28".
func parseVerseRef(ref string) (code string, ch, verse int, err error) {
	code, cv, ok := strings.Cut(ref, " ")
	c, v, ok2 := strings.Cut(cv, ":")
	ch, err1 := strconv.Atoi(c)
	verse, err2 := strconv.Atoi(v)
	if !ok || !ok2 || err1 != nil || err2 != nil {
		return "", 0, 0, fmt.Errorf("bad verse reference %q", ref)
	}
	return code, ch, verse, nil
}
