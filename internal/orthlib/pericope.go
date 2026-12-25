package orthlib

import (
	"fmt"
	"regexp"
	"strings"
)

// Span is a part of a reading, between two places of a book.
type Span struct{ From, To Pos }

// pericopeRubric: the pericopes read on two occasions with different bounds,
// or whose end is not marked with the day they begin with. The bounds are
// those of the rubrics («Конец…», «Преступи…», «Чти…») that match: the
// saint's or the feast's, since the Menaion cites readings by the pericope
// (the ordinary readings go by their verses, ImportReadings). «=» gives the
// verses where the source has no rubric.
var pericopeRubric = map[string]string{
	"mt.38":  `вс\S+ сты[хм]`, // 10:32-33, 37-38; 19:27-30
	"mt.67":  `апслом`,        // SS Peter and Paul
	"mt.74":  `понедельнику ф-му`,
	"mt.75":  `стаго дха`,         // the Monday of the Holy Spirit
	"mt.103": `стому`,             // 24:42-47
	"mk.69":  `мироносицам`,       // not the 8th Passion Gospel
	"lk.1":   `р\S*ству иоанна`,   // the Nativity of the Forerunner, the liturgy
	"lk.3":   `блговещению`,       // 1:24-38
	"lk.4":   `бцде`,              // 1:39-49, 56
	"lk.6":   `обрезанию`,         // 2:20-21, 40-52
	"lk.7":   `на литургии`,       // the Meeting: 2:22-40
	"lk.54":  `бцде`,              // 10:38-42; 11:27-28
	"lk.96":  `понедельнику сырн`, // 19:29-40; 22:7-39
	"lk.97":  `понедельнику ки`,   // 19:37-44
	"jn.46":  `=Jn_13:31-18:1`,    // the 1st Passion Gospel
	"jn.60":  `крсту`,             // the Exaltation: 19:6-11, 13-20, 25-28, 30-35
	"jn.61":  `бгослову`,          // 19:25-27; 21:24-25
	"jn.65":  `антипасхи`,         // 20:19-31
	"ap.40":  `стому`,             // St Dionysius
	"ap.49":  `стому`,             // St Constantine: 26:1-5, 12-20
	"ap.57":  `пророку`,           // the prophet Elijah
	"ap.125": `крсту`,             // the Exaltation
	"ap.133": `великой субботе`,   // 5:6-8
	"ap.208": `стым женам`,        // 3:23-29
	"ap.209": `празднику`,         // the Nativity
	"ap.280": `стому`,             // 1:12-17
	"ap.291": `исповедником`,      // 1:8-18
	"ap.300": `титу|апслу, в зачало`,
	"ap.302": `крщению`,      // 2:11-14; 3:4-7
	"ap.305": `безплотным`,   // 2:2-10
	"ap.328": `оцем|стых оц`, // the Fathers: 11:9-10, 17-23, 32-40
	"ap.330": `всем стым`,    // 11:33-12:2
	"ap.331": `мучеником`,    // the Forty Martyrs
	"ap.334": `собором`,      // 13:7-16

	"ap.73.half":  `апслу`,             // St John the Theologian: 4:12-19
	"ap.260.half": `луке`,              // 4:5-9, 14, 18
	"ap.311.half": `стителем`,          // 5:4-10
	"ap.329.half": `поста|православию`, // the Sunday of Orthodoxy
	"ap.331.half": `трусу`,             // an earthquake: 12:6-13, 25-27
}

// pericopeLabel: which of several pericopes of the same number «от полу» is
// meant, by its label; the others have no unit.
var pericopeLabel = map[string]string{"ap.73.half": "септемвриа"}

// pericopeExtra: other readings that begin where a pericope does: the unit,
// the pericope, its label (of several «от полу»), the rubric.
var pericopeExtra = []struct{ key, of, label, rubric string }{
	{"mt.10.beatitudes", "mt.10", "", `преподобным`},              // 4:25-5:12, without «Вы есте соль земли»
	{"mt.67.dedication", "mt.67", "", `сщению`},                   // the dedication of a church: 16:13-18
	{"mk.2.theophany", "mk.2", "", `на утрени`},                   // the Theophany, matins: 1:9-11
	{"lk.3.forerunner", "lk.3", "", `р\S*ству иоанна`},            // the Nativity of the Forerunner, matins
	{"ap.96.half.january", "ap.96.half", "ианнуари", `ианнуарию`}, // the Seventy Apostles: 8:8-14
}

// labelled: whether a label of the pericope has the word (any, if empty).
func (z Zachalo) labelled(word string) bool {
	return strings.Contains(strings.Join(z.Labels, "; "), word)
}

// citedPericope: the unit of the pericope the Menaion cites for unit id by
// its number: the readings that differ from the pericope's main one.
func citedPericope(id, src string) string {
	switch {
	case src == "lect.zach.mt.10": // only the saints' (the ordinary one goes by its verses)
		return "lect.zach.mt.10.beatitudes"
	case strings.HasPrefix(id, "me.10.03.lit.") && src == "lect.zach.ap.40.half": // St Dionysius: the Apostol's is the whole one, «от полу» is a Tuesday's
		return "lect.zach.ap.40"
	case src == "lect.zach.mt.55.half":
		// 3 October: the Gospel has 55 («сие и октовриа г, стому дионисию»).
		// 19 November: its menologion too has «от полу», but the text marks
		// no half; the whole pericope.
		return "lect.zach.mt.55"
	case strings.HasPrefix(id, "me.09.13.lit."): // the Church of the Resurrection
		return strings.Replace(src, "lect.zach.mt.67", "lect.zach.mt.67.dedication", 1)
	case strings.HasPrefix(id, "me.01.06.matins."):
		return strings.Replace(src, "lect.zach.mk.2", "lect.zach.mk.2.theophany", 1)
	case strings.HasPrefix(id, "me.06.24.matins."):
		return strings.Replace(src, "lect.zach.lk.3", "lect.zach.lk.3.forerunner", 1)
	case strings.HasPrefix(id, "me.01.04.lit.") && src == "lect.zach.ap.96":
		return "lect.zach.ap.96.half.january"
	case strings.HasPrefix(id, "me.07.25.lit.") && src == "lect.zach.ap.210": // «от полу» is missing: SS Joachim and Anna's
		return "lect.zach.ap.210.half"
	}
	return src
}

// weekdays: the days in the labels («суббота е недели») and in the rubrics
// («конец субботе»).
var weekdays = []*regexp.Regexp{
	regexp.MustCompile(`(?:^|[\s,])(?:понедел|пнд)`), regexp.MustCompile(`(?:^|[\s,])вторник`),
	regexp.MustCompile(`(?:^|[\s,])сред[аеу]`), regexp.MustCompile(`(?:^|[\s,])четверт(?:ок|к)`),
	regexp.MustCompile(`(?:^|[\s,])пят(?:ок|к)`), regexp.MustCompile(`(?:^|[\s,])суббот`),
}

var reSundayLabel = regexp.MustCompile(`(?:^|[\s,])недел[яюи]`)

// labelDays: the days a label or a rubric names (0 Monday … 6 Sunday). In
// «суббота е недели» the week is not the Sunday; in «конец субботе, и
// недели» it is.
func labelDays(label string) []int {
	var out []int
	for _, part := range regexp.MustCompile(`,| и `).Split(label, -1) {
		n := len(out)
		for d, re := range weekdays {
			if re.MatchString(part) {
				out = append(out, d)
			}
		}
		if len(out) == n && reSundayLabel.MatchString(part) {
			out = append(out, 6)
		}
	}
	return out
}

func common(a, b []int) bool {
	for _, x := range a {
		for _, y := range b {
			if x == y {
				return true
			}
		}
	}
	return false
}

// Pericope returns the parts of the i-th pericope of b.Zachala as its
// rubrics bound them: from its beginning to its «Конец…», without what is
// left out between «Преступи…» and «Чти…». key is its unit's («lk.54»).
func (b *Book) Pericope(i int, key string) ([]Span, error) {
	z := b.Zachala[i]
	if ref, ok := strings.CutPrefix(pericopeRubric[key], "="); ok {
		return b.pericopeVerses(i, ref)
	} else if ref != "" {
		return b.pericopeBy(i, regexp.MustCompile(ref))
	}
	start := Pos{z.Chapter, z.Verse, z.Off}
	match := func(string) bool { return true } // no day: the first end
	if len(z.Labels) > 0 {
		if days := labelDays(z.Labels[0]); len(days) > 0 {
			match = func(label string) bool { return common(days, labelDays(label)) }
			if spans := b.follow(i, match, days); spans != nil {
				return spans, nil
			}
			match = func(string) bool { return true }
		}
	}
	for _, e := range b.events[z.event+1:] {
		if e.kind == "end" && !(e.at.Chapter == start.Chapter && e.at.Verse == start.Verse) {
			return []Span{{start, b.before(e.at)}}, nil
		}
	}
	return nil, fmt.Errorf("%s: no end of pericope %d", b.Name, z.N)
}

// pericopeVerses: the parts of the i-th pericope by a reference.
func (b *Book) pericopeVerses(i int, ref string) ([]Span, error) {
	_, ranges, err := ParseRef(ref)
	if err != nil {
		return nil, err
	}
	var out []Span
	for n, r := range ranges {
		s := Span{Pos{r.FromChapter, r.FromVerse, 0}, Pos{r.ToChapter, r.ToVerse, b.verseLen(r.ToChapter, r.ToVerse)}}
		if n == 0 {
			z := b.Zachala[i]
			s.From = Pos{z.Chapter, z.Verse, z.Off}
		}
		out = append(out, s)
	}
	return out, nil
}

// before: a rubric before a verse's first word ends the verse before.
func (b *Book) before(p Pos) Pos {
	if p.Off == 0 && p.Verse > 1 {
		return Pos{p.Chapter, p.Verse - 1, b.verseLen(p.Chapter, p.Verse-1)}
	}
	return p
}

// pericopeBy: the parts of the i-th pericope by the rubrics matching re.
func (b *Book) pericopeBy(i int, re *regexp.Regexp) ([]Span, error) {
	spans := b.follow(i, re.MatchString, nil)
	if spans == nil {
		return nil, fmt.Errorf("%s: no end of pericope %d for %q", b.Name, b.Zachala[i].N, re)
	}
	return spans, nil
}

// follow goes through the rubrics that match after the i-th pericope begins.
// With days, not farther than the next pericope of the same day: its end is
// that one's.
func (b *Book) follow(i int, match func(string) bool, days []int) []Span {
	z := b.Zachala[i]
	open, from := true, Pos{z.Chapter, z.Verse, z.Off}
	next := len(b.Zachala)
	for j := i + 1; j < len(b.Zachala) && days != nil; j++ {
		if n := b.Zachala[j]; len(n.Labels) > 0 && common(days, labelDays(n.Labels[0])) {
			next = j
			break
		}
	}
	var out []Span
	for _, e := range b.events[z.event+1:] {
		if e.kind == "zach" || !match(e.label) {
			continue
		}
		if next < len(b.Zachala) {
			if n := b.Zachala[next]; e.at.Chapter > n.Chapter || e.at.Chapter == n.Chapter && e.at.Verse > n.Verse {
				return nil
			}
		}
		switch {
		case e.kind == "skip" && open:
			out, open = append(out, Span{from, b.before(e.at)}), false
		case e.kind == "resume" && !open:
			from, open = e.at, true
		case e.kind == "end" && open:
			if len(out) == 0 && e.at.Chapter == z.Chapter && e.at.Verse == z.Verse {
				continue // the end of the reading before, in the same verse
			}
			return append(out, Span{from, b.before(e.at)})
		}
	}
	if days == nil && !open {
		return out // «Преступи…» to a pericope of another book
	}
	return nil
}

// verseLen: the runes of a verse.
func (b *Book) verseLen(chapter, verse int) int {
	if v := b.Chapters[chapter][verse]; v != nil {
		return len([]rune(v.Text))
	}
	return 0
}

// spanRanges: the verses of the parts, for the reference.
func (b *Book) spanRanges(spans []Span) []VerseRange {
	var out []VerseRange
	for _, s := range spans {
		out = append(out, VerseRange{FromChapter: s.From.Chapter, FromVerse: s.From.Verse, ToChapter: s.To.Chapter, ToVerse: s.To.Verse,
			Mid: s.From.Off > 0,
			// The last verse of a book is followed by its verse count («г҃:»).
			EndMid: s.To.Off+8 < b.verseLen(s.To.Chapter, s.To.Verse)})
	}
	return out
}

// dayPericope: the parts of pericope n as they are read on a day (0 Monday …
// 6 Sunday), if they are the verses of the reference; the rubrics tell where
// in a verse the reading begins and ends, the reference does not.
func (b *Book) dayPericope(prefix string, n, day int, ranges []VerseRange) (Zachalo, []Span) {
	near := func(c1, v1, c2, v2 int) bool { return c1 == c2 && v1-v2 <= 1 && v2-v1 <= 1 }
	same := func(spans []Span) bool {
		if len(spans) == 0 || len(spans) != len(ranges) {
			return false
		}
		for k, s := range spans {
			r := ranges[k]
			if !near(s.From.Chapter, s.From.Verse, r.FromChapter, r.FromVerse) || !near(s.To.Chapter, s.To.Verse, r.ToChapter, r.ToVerse) {
				return false
			}
		}
		return true
	}
	for i, z := range b.Zachala {
		if z.N != n {
			continue
		}
		spans := b.follow(i, func(l string) bool { return common([]int{day}, labelDays(l)) }, []int{day})
		if same(spans) {
			return z, spans
		}
	}
	// The rubrics do not name the day («конец всем стым»: All Saints' Sunday).
	for i, z := range b.Zachala {
		if z.N != n {
			continue
		}
		key := fmt.Sprintf("%s.%d", prefix, n)
		if z.Half {
			key += ".half"
		}
		if spans, err := b.Pericope(i, key); err == nil && same(spans) {
			return z, spans
		}
	}
	return Zachalo{}, nil
}

// PericopeText is the text of the parts of pericope z, with its liturgical
// beginning.
func (b *Book) PericopeText(z Zachalo, spans []Span) (string, error) {
	var parts []string
	for i, s := range spans {
		for c := s.From.Chapter; c <= s.To.Chapter; c++ {
			from, to := 1, len(b.Chapters[c])+3 // the numbers missing
			if c == s.From.Chapter {
				from = s.From.Verse
			}
			if c == s.To.Chapter {
				to = s.To.Verse
			}
			for v := from; v <= to; v++ {
				vs := b.Chapters[c][v]
				if vs == nil {
					continue
				}
				t := []rune(vs.Text)
				if c == s.To.Chapter && v == s.To.Verse && s.To.Off < len(t) {
					t = t[:s.To.Off]
				}
				first := c == s.From.Chapter && v == s.From.Verse
				switch {
				case first && i == 0 && z.Incipit != "":
					rest := ""
					if z.Replace <= len(t) {
						rest = string(t[z.Replace:])
					}
					inc := z.Incipit
					if strings.HasSuffix(inc, ";") { // a misprint for «:»
						inc = strings.TrimSuffix(inc, ";") + ":"
					}
					parts = append(parts, inc, strings.TrimSpace(rest))
					continue
				case first && s.From.Off <= len(t):
					t = t[s.From.Off:]
				}
				parts = append(parts, strings.TrimSpace(string(t)))
			}
		}
	}
	text := CleanText(strings.Join(parts, " "))
	if text == "" {
		return "", fmt.Errorf("%s: pericope %d is empty", b.Name, z.N)
	}
	return text, nil
}
