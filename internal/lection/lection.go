// Package lection joins the readings of the Apostle and the Gospel out of the
// verses of a Bible in another language: cut where the Slavonic reading begins
// or ends in the middle of a verse, with the liturgical beginning («Во время
// оно», «Братие»…) of its Slavonic text.
package lection

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"gopkg.in/yaml.v3"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/bible"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/orthlib"
)

// Kind: how a beginning joins the verse.
type Kind int

const (
	Narrative Kind = iota // «Во время оно» + what happened
	Speech                // «Рече Господь:» + the Lord's words
	Vocative              // «Братие,» + the verse without its own address
)

// Opening is a liturgical beginning of the Slavonic readings, in plain letters
// (hip.PlainString, lower case).
type Opening struct {
	Slavonic string
	Kind     Kind
}

// The openings.
const (
	ToJews      = "рече гдсь ко пришедшым к нему иудеом"
	ToDisciples = "рече гдсь своим учеником"
	Parable     = "рече гдсь притчу сию"
	Lord        = "рече гдсь"
	ThatTime    = "во время оно"
	ThoseDays   = "во дни оны"
	Brethren    = "братие"
	Timothy     = "чадо тимофее"
	SonTimothy  = "сыне тимофее"
	Titus       = "чадо тите"
	Beloved     = "возлюбленнии"
)

// Openings, the longest first.
var Openings = []Opening{
	{ToJews, Speech}, {ToDisciples, Speech}, {Parable, Speech}, {Lord, Speech},
	{ThatTime, Narrative}, {ThoseDays, Narrative},
	{Brethren, Vocative}, {Timothy, Vocative}, {SonTimothy, Vocative}, {Titus, Vocative}, {Beloved, Vocative},
}

// OpeningOf: the beginning of a Slavonic reading (nil: none), and whether the
// words after it name Jesus (for a verse that says «he»).
func OpeningOf(cu string) (*Opening, bool) {
	plain := strings.ToLower(hip.PlainString(cu))
	// The grave and acute on е/и, precomposed or not.
	plain = strings.Map(func(r rune) rune {
		switch r {
		case '\u0300', '\u0301':
			return -1
		case 'ѐ':
			return 'е'
		case 'ѝ':
			return 'и'
		}
		return r
	}, plain)
	plain = strings.Join(strings.Fields(plain), " ")
	plain = strings.Replace(plain, "учнком", "учеником", 1) // written with a titlo
	plain = strings.Replace(plain, "к нему иудеем", "к нему иудеом", 1)
	for i := range Openings {
		f := &Openings[i]
		if strings.HasPrefix(plain, f.Slavonic) {
			rest := strings.Fields(strings.TrimLeft(plain[len(f.Slavonic):], " ,:"))
			jesus := false
			for k := 0; k < len(rest) && k < 4; k++ {
				jesus = jesus || strings.HasPrefix(rest[k], "иис")
			}
			return f, jesus
		}
	}
	return nil, false
}

// Book of a translation: its USFM code and the announcement of its readings.
type Book struct{ Code, Announce string }

// Translation is a Bible the readings are taken from.
type Translation struct {
	Bible    bible.Bible
	Lang     string
	SourceID string
	Books    map[string]Book // by the lectionary's code (orthlib)
	Incipits *Incipits
	// Formulas: the openings in the language, by the Slavonic.
	Formulas map[string]string
	// Join joins an opening to the first verse; false where the rules are not
	// sure.
	Join func(o *Opening, jesus bool, verse string) (string, bool)
	// Speech: the Lord's words left of a cut verse, as they follow a colon.
	Speech func(words string) string
	// Renumber: where the Slavonic numbering of the verses differs (nil: nowhere).
	Renumber func(code string, r bible.Range) []bible.Range
}

// Readings: the text of every reading of the corpus with a reference (meta
// ref: the lectionary's and the pericopes'), of its announcement
// (<id>.announce), and of their copies (meta copied_from).
//
// Each reading begins with its liturgical incipit: by hand (Incipits) or by
// the rules (Join); the readings the rules are not sure of are returned as
// todo, by their first verse.
func (tr *Translation) Readings(units []corpus.Unit) ([]corpus.Unit, []string, []IncipitTodo) {
	texts := map[string]string{}
	var warnings []string
	inc, renumber := tr.Incipits, tr.Renumber
	if inc == nil {
		inc = &Incipits{}
	}
	if renumber == nil {
		renumber = func(_ string, r bible.Range) []bible.Range { return []bible.Range{r} }
	}
	todo := map[string]*IncipitTodo{}
	var todoOrder []string
	for _, u := range units {
		ref, _ := u.Meta["ref"].(string)
		if ref == "" {
			continue
		}
		// A composite reading: «Mt_26:1-20; Jn_13:3-17; …».
		var parts []part
		var problems []string
		announce := ""
		for r := range strings.SplitSeq(ref, "; ") {
			code, ranges, err := orthlib.ParseRef(r)
			if err != nil {
				problems = append(problems, err.Error())
				continue
			}
			book, ok := tr.Books[code]
			if !ok {
				problems = append(problems, fmt.Sprintf("no book for %q", code))
				continue
			}
			if announce == "" {
				announce = book.Announce
			}
			ps, w := rangeParts(tr.Bible, book.Code, ranges, inc, renumber)
			parts, problems = append(parts, ps...), append(problems, w...)
		}
		if len(problems) > 0 {
			warnings = append(warnings, fmt.Sprintf("%s (%s, %s): %s", u.ID, ref, tr.Lang, strings.Join(problems, "; ")))
		}
		if len(parts) == 0 {
			continue
		}
		if o, jesus := OpeningOf(u.Body); o != nil {
			p := &parts[0]
			hand, byHand := inc.Verses[p.key]
			switch {
			case p.first == "" || p.written:
			case byHand && hand.None:
			case byHand && hand.Text != "":
				p.first = tr.withFormula(hand.Text, o)
			case p.mid && o.Kind == Speech:
				// The verse is cut after «he said:» or within the Lord's words.
				p.first = tr.Formulas[o.Slavonic] + " " + tr.Speech(p.first)
			default:
				if joined, ok := tr.Join(o, jesus, p.first); ok {
					p.first = joined
					break
				}
				td := todo[p.key]
				if td == nil {
					td = &IncipitTodo{Verse: p.key, Formula: tr.Formulas[o.Slavonic], Slavonic: slavonicStart(u.Body), Text: p.first}
					todo[p.key] = td
					todoOrder = append(todoOrder, p.key)
				}
				td.Readings = append(td.Readings, u.ID)
			}
		}
		texts[u.ID] = Sentence(joinParts(parts))
		texts[u.ID+".announce"] = announce
	}
	// The copies (the Menaion's and the Triodion's readings cite the
	// pericopes), possibly of copies.
	for changed := true; changed; {
		changed = false
		for _, u := range units {
			from, _ := u.Meta["copied_from"].(string)
			if from == "" || texts[u.ID] != "" {
				continue
			}
			if t := texts[from]; t != "" {
				texts[u.ID], changed = t, true
			}
		}
	}
	known := map[string]bool{}
	for _, u := range units {
		known[u.ID] = true
	}
	var out []corpus.Unit
	for _, id := range slices.Sorted(maps.Keys(texts)) {
		if known[id] {
			out = append(out, corpus.Unit{ID: id, Lang: tr.Lang, Body: texts[id], SourceID: tr.SourceID})
		}
	}
	var todos []IncipitTodo
	for _, k := range todoOrder {
		todos = append(todos, *todo[k])
	}
	return out, warnings, todos
}

// withFormula: a beginning written by hand with the formula of opening o: the
// same verse may begin readings with different ones («Во время оно», «Во дни
// оны»).
func (tr *Translation) withFormula(text string, o *Opening) string {
	own, has := tr.Formulas[o.Slavonic], ""
	for _, f := range tr.Formulas {
		if strings.HasPrefix(text, f) && len(f) > len(has) {
			has = f
		}
	}
	if has == "" || strings.HasPrefix(own, has) && strings.HasPrefix(text, own) {
		return text
	}
	return own + text[len(has):]
}

// part: one range of a reading in the translation.
type part struct {
	key     string // the first verse: «LUK 9:12», «LUK 9:12b»
	first   string // its text
	rest    string // the verses after it
	mid     bool   // first is the second part of a verse
	written bool   // first is by hand, with the formula if it has one
	cut     bool   // the range ends in the middle of a verse
}

// rangeParts: the ranges of a reading, the verses at the ends cut where the
// reading begins («34b») or ends («23a») in the middle of them.
func rangeParts(b bible.Bible, code string, ranges []orthlib.VerseRange, inc *Incipits, renumber func(string, bible.Range) []bible.Range) ([]part, []string) {
	var out []part
	var problems []string
	for _, r := range ranges {
		from, to := bible.Range{FromChapter: r.FromChapter, FromVerse: r.FromVerse}, bible.Range{ToChapter: r.ToChapter, ToVerse: r.ToVerse}
		p := part{key: fmt.Sprintf("%s %d:%d", code, r.FromChapter, r.FromVerse)}
		firstVerse, lastVerse := b[code][r.FromChapter][r.FromVerse], b[code][r.ToChapter][r.ToVerse]
		midText, written := "", false
		if r.Mid {
			if h := inc.Verses[p.key+"b"]; h.Text != "" {
				midText, written = h.Text, true
			} else if i, ok := inc.Cut(p.key, "b", firstVerse); !ok {
				problems = append(problems, "no cut for "+p.key+"b")
			} else if midText = strings.TrimSpace(firstVerse[i:]); midText == "" {
				from.FromVerse++ // the translation has the second part in the next verse
				p.key = fmt.Sprintf("%s %d:%d", code, r.FromChapter, from.FromVerse)
			} else {
				midText = UpperFirst(midText)
			}
		}
		rs := bible.Range{FromChapter: from.FromChapter, FromVerse: from.FromVerse, ToChapter: to.ToChapter, ToVerse: to.ToVerse}
		var text string
		for _, x := range renumber(code, rs) {
			t, missing := b.Passage(code, []bible.Range{x})
			if len(missing) > 0 {
				problems = append(problems, "no verse "+strings.Join(missing, ", "))
			}
			if p.first == "" {
				p.key = fmt.Sprintf("%s %d:%d", code, x.FromChapter, x.FromVerse)
				p.first = b[code][x.FromChapter][x.FromVerse]
			}
			text = strings.TrimSpace(text + " " + t)
		}
		if text == "" {
			continue
		}
		if r.EndMid {
			key := fmt.Sprintf("%s %d:%d", code, r.ToChapter, r.ToVerse)
			if h := inc.Verses[key+"a"]; h.Text != "" {
				text, p.cut = strings.TrimSuffix(text, lastVerse)+h.Text, true
			} else if i, ok := inc.Cut(key, "a", lastVerse); !ok {
				problems = append(problems, "no cut for "+key+"a")
			} else {
				text, p.cut = strings.TrimSuffix(text, lastVerse)+lastVerse[:i], true
			}
		}
		if !strings.HasPrefix(text, p.first) {
			p.first = "" // the reading is within one verse, or the verse is missing
		}
		p.rest = text[len(p.first):]
		if midText != "" {
			p.key, p.first, p.mid, p.written = p.key+"b", midText, true, written
		}
		out = append(out, p)
	}
	return out, problems
}

// joinParts joins the ranges of a reading. Where one is cut in the middle of a
// sentence and the next begins a new one, the sentence is closed.
func joinParts(parts []part) string {
	var s string
	for i, p := range parts {
		t := strings.TrimSpace(p.first + p.rest)
		if i > 0 && parts[i-1].cut {
			if r, _ := utf8.DecodeRuneInString(t); unicode.IsUpper(r) {
				if e := strings.TrimRight(s, ",; "); !strings.HasSuffix(e, ":") && !strings.ContainsAny(e[len(e)-1:], ".!?") {
					s = e + "."
				}
			}
		}
		s = strings.TrimSpace(s + " " + t)
	}
	return s
}

// slavonicStart: the first words of a Slavonic reading, for the worklist.
func slavonicStart(cu string) string {
	ws := strings.Fields(cu)
	if len(ws) > 12 {
		ws = ws[:12]
	}
	return strings.Join(ws, " ")
}

// Sentence: a reading as it is read: capitalised, ending with a full stop
// (a passage may begin or end in the middle of a sentence).
func Sentence(s string) string {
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

// Incipits is data/<language>/incipits.yaml: the beginnings written by hand,
// by the reading's first verse («LUK 8:26»): text replaces the first verse
// with the formula; none keeps the verse as it is. A part of a verse has «a»
// or «b» after the number; cuts are the last words of the verses' first parts.
type Incipits struct {
	Verses map[string]struct {
		Text string `yaml:"text"`
		None bool   `yaml:"none"`
	} `yaml:"verses"`
	Cuts map[string]string `yaml:"cuts"`
}

// Cut returns where verse key (text t) is divided for its part («a», «b»).
func (in *Incipits) Cut(key, part, t string) (int, bool) {
	words, ok := in.Cuts[key+part]
	if !ok {
		if words, ok = in.Cuts[key]; !ok {
			return 0, false
		}
	}
	if words == "" {
		return 0, true
	}
	i := strings.Index(t, words)
	if i < 0 {
		return 0, false
	}
	return i + len(words), true
}

// LoadIncipits reads data/<language>/incipits.yaml (a missing file: none).
func LoadIncipits(path string) (*Incipits, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return &Incipits{}, nil
	}
	if err != nil {
		return nil, err
	}
	var in Incipits
	if err := yaml.Unmarshal(data, &in); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &in, nil
}

// IncipitTodo: a reading whose beginning is to be written by hand.
type IncipitTodo struct {
	Verse    string // «LUK 8:26»
	Formula  string
	Slavonic string // the Slavonic beginning
	Text     string // the first verse in the translation
	Readings []string
}

// UpperFirst: s with a capital.
func UpperFirst(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r)) + s[n:]
}

// WriteIncipitTodo writes the worklist in the form of
// data/<language>/incipits.yaml: each entry's text is to be written (with the
// formula), or none: true set. bible is the translation's name, target the file
// the entries are to be moved to.
func WriteIncipitTodo(path, bible, target string, todos []IncipitTodo) error {
	var b strings.Builder
	fmt.Fprintf(&b, "# The readings whose beginning the rules could not join to the first verse of\n")
	fmt.Fprintf(&b, "# the %s. Write text (the formula and the verse, joined) or set\n", bible)
	fmt.Fprintf(&b, "# none: true, and move the entry to %s.\n# Written by `liturgy-admin import`.\n", target)
	fmt.Fprintf(&b, "# %d entries.\nverses:\n", len(todos))
	q := func(s string) string { out, _ := yaml.Marshal(s); return strings.TrimSpace(string(out)) }
	for _, t := range todos {
		fmt.Fprintf(&b, "  # %s | %s\n  # %s: %s\n  # %s\n", t.Formula, t.Slavonic, bible, t.Text, strings.Join(t.Readings, ", "))
		fmt.Fprintf(&b, "  %s:\n    text: \"\"\n", q(t.Verse))
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// ParseVerseRef parses "LUK 1:28".
func ParseVerseRef(ref string) (code string, ch, verse int, err error) {
	code, cv, ok := strings.Cut(ref, " ")
	c, v, ok2 := strings.Cut(cv, ":")
	ch, err1 := strconv.Atoi(c)
	verse, err2 := strconv.Atoi(v)
	if !ok || !ok2 || err1 != nil || err2 != nil {
		return "", 0, 0, fmt.Errorf("bad verse reference %q", ref)
	}
	return code, ch, verse, nil
}
