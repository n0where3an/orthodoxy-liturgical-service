// Package psalmverse finds the verses of the psalms (and of the biblical
// songs) that the prokeimena, alleluias, koinonika, antiphons and stichoi of
// the services are, by their Slavonic words, and cuts a translation's verse
// where the service quotes a part of it.
package psalmverse

import (
	"math"
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

// verseUnit: the units that are verses of the psalms (or may be): the
// verses of the antiphons, the prokeimena and their verses, the alleluia
// verses, the entrance verses, the koinonika, the verses of the aposticha.
// (by the id, or the kind of the unit: «sl.prokeimenon.mon.verse»,
// «sl.alleluia.fri.verse.1», «lit.matins.every_breath»).
var verseUnit = regexp.MustCompile(`(\.antiphon\.\d+\.\d+|prokeimenon|alleluia|entrance|kinonik|\.verse)(\.|$)`)

// IsUnit tells whether a unit is of the kinds that quote the
// psalms (PsalmUnits matches only these; what is not a verse of a psalm is
// not found in the psalter and stays as it is).
func IsUnit(u corpus.Unit) bool {
	switch u.Kind {
	case "verse", "prokeimenon", "kinonik":
		return true
	}
	return verseUnit.MatchString(u.ID)
}

// SameSlavonic: the translation of the psalm-verse units without one whose
// Slavonic is that of a translated unit (texts: unit → text in lang; the
// refrains, «Слава… и ныне», the troparia repeated in the antiphons), so
// that a refrain is rendered as the liturgical translation has it, not by the
// Bible's verse.
func SameSlavonic(units []corpus.Unit, lang string, texts, sourceOf map[string]string) []corpus.Unit {
	byCu := map[string]string{}
	var ids []string
	for id := range texts {
		ids = append(ids, id)
	}
	sort.Strings(ids) // the first unit of a text, for a stable result
	cu := map[string]string{}
	for _, u := range units {
		cu[u.ID] = u.Body
	}
	for _, id := range ids {
		if k := Key(cu[id]); k != "" && byCu[k] == "" {
			byCu[k] = id
		}
	}
	var out []corpus.Unit
	done := map[string]bool{}
	for _, u := range units {
		if texts[u.ID] != "" || done[u.ID] || !IsUnit(u) {
			continue
		}
		if from := byCu[Key(u.Body)]; from != "" {
			done[u.ID] = true
			out = append(out, corpus.Unit{ID: u.ID, Lang: lang, Body: texts[from], SourceID: sourceOf[from]})
		}
	}
	return out
}

// Key: a Slavonic text without its marks and punctuation.
func Key(s string) string { return strings.Join(Words(s), " ") }

// Words: the words of a Slavonic text in civil letters, without
// punctuation and the one-letter words («въ», «и҆», «ѿ» are not always
// where the other text has them).
func Words(s string) []string {
	p := strings.NewReplacer("ѐ", "е", "ѝ", "и", "Ѐ", "е", "Ѝ", "и").Replace(hip.PlainString(s))
	var out []string
	for _, w := range strings.Fields(p) {
		w = strings.TrimFunc(w, func(r rune) bool { return !unicode.IsLetter(r) })
		w = strings.TrimSuffix(w, "ъ")
		if utf8.RuneCountInString(w) > 1 {
			out = append(out, w)
		}
	}
	return out
}

// SameWord: two Slavonic words alike, or one the abbreviation of the other
// («чтна» «честна», «првднымъ» «праведнымъ»: the same first and last letter,
// the letters of the shorter in the longer in order).
func SameWord(a, b string) bool {
	if a == b {
		return true
	}
	ra, rb := []rune(a), []rune(b)
	if len(ra) > len(rb) {
		ra, rb = rb, ra
	}
	// Another ending («гора̀» «го́рꙋ»).
	if len(ra) >= 4 && len(rb)-len(ra) <= 1 && string(ra[:len(ra)-1]) == string(rb[:len(ra)-1]) {
		return true
	}
	if len(ra) < 3 || ra[0] != rb[0] || ra[len(ra)-1] != rb[len(rb)-1] {
		return false
	}
	j := 0
	for _, r := range rb {
		if j < len(ra) && ra[j] == r {
			j++
		}
	}
	return j == len(ra)
}

// Match: where a unit is in a psalm: the verses From..To (LXX), the matched
// words from I0 to I1 of their Slavonic words, of N.
type Match struct {
	Psalm, From, To int
	I0, I1, N       int
	matched         int
	score, density  float64
}

// Place: the match without what tells how good it is, to compare places.
func (m Match) Place() Match {
	return Match{Psalm: m.Psalm, From: m.From, To: m.To, I0: m.I0, I1: m.I1, N: m.N}
}

// align: the longest in-order matching of u in w (SameWord): the number of
// words matched and the first and last matched word of w.
func align(u, w []string) (matched, i0, i1 int) {
	n, m := len(u), len(w)
	dp := make([][]int, n+1)
	for i := range dp {
		dp[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			switch {
			case SameWord(u[i], w[j]):
				dp[i][j] = dp[i+1][j+1] + 1
			case dp[i+1][j] >= dp[i][j+1]:
				dp[i][j] = dp[i+1][j]
			default:
				dp[i][j] = dp[i][j+1]
			}
		}
	}
	i0, i1 = -1, -1
	// The latest start, so that a word repeated in the verse is matched
	// where the rest is; then the earliest matches.
	j0 := 0
	for j0 < m && dp[0][j0+1] == dp[0][0] {
		j0++
	}
	for i, j := 0, j0; i < n && j < m; {
		switch {
		case SameWord(u[i], w[j]) && dp[i][j] == dp[i+1][j+1]+1:
			if i0 < 0 {
				i0 = j
			}
			i1 = j
			i, j = i+1, j+1
		case dp[i+1][j] >= dp[i][j+1]:
			i++
		default:
			j++
		}
	}
	return dp[0][0], i0, i1
}

// Psalter: the Slavonic verses as words, with an index of words.
type Psalter struct {
	verses map[int]map[int][]string
	index  map[string][][2]int // a word (its first and last letter) → psalm, verse
}

func NewPsalter(slav map[int]map[int]string) *Psalter {
	p := &Psalter{verses: map[int]map[int][]string{}, index: map[string][][2]int{}}
	for ps, vs := range slav {
		p.verses[ps] = map[int][]string{}
		for v, t := range vs {
			ws := Words(t)
			p.verses[ps][v] = ws
			seen := map[string]bool{}
			for _, w := range ws {
				if k := stem(w); !seen[k] {
					seen[k] = true
					p.index[k] = append(p.index[k], [2]int{ps, v})
				}
			}
		}
	}
	return p
}

// stem: the first and last letter of a word, which its abbreviation keeps
// (SameWord).
func stem(w string) string {
	r := []rune(w)
	return string([]rune{r[0], r[len(r)-1]})
}

// Find: the verse (or two verses) of the psalter that the words u are, or
// ok false.
func (p *Psalter) Find(u []string) (best Match, ok bool) {
	if len(u) < 2 {
		return best, false
	}
	// The candidates: the verses with the most words of u.
	hits := map[[2]int]int{}
	for _, k := range uniq(u) {
		for _, pv := range p.index[stem(k)] {
			hits[pv]++
		}
	}
	need := (len(uniq(u)) + 1) / 2
	for pv, h := range hits {
		if h < need {
			continue
		}
		for _, span := range [][2]int{{pv[1], pv[1]}, {pv[1] - 1, pv[1]}, {pv[1], pv[1] + 1}} {
			var w []string
			okSpan := true
			for v := span[0]; v <= span[1]; v++ {
				ws, has := p.verses[pv[0]][v]
				if !has {
					okSpan = false
					break
				}
				w = append(w, ws...)
			}
			if !okSpan {
				continue
			}
			m, i0, i1 := align(u, w)
			if i0 < 0 {
				continue
			}
			c := Match{Psalm: pv[0], From: span[0], To: span[1], I0: i0, I1: i1, N: len(w), matched: m,
				score: float64(m) / float64(len(u)), density: float64(m) / float64(i1-i0+1)}
			if span[0] != span[1] { // two verses only when one is not enough
				first := len(p.verses[pv[0]][span[0]])
				if i0 >= first || i1 < first {
					continue
				}
			}
			if better(c, best) {
				best = c
			}
		}
	}
	if best.matched == 0 {
		return best, false
	}
	short := len(u) <= 3
	if short && (best.matched != len(u) || best.I1-best.I0+1 != len(u)) {
		return best, false
	}
	return best, best.score >= 0.8 && best.density >= 0.7
}

// quality: the words matched less half the words skipped between them
// («Хвали́те гдⷭ҇а всѝ а҆́гг҃ли є҆гѡ̀» is 148:2, not the end of 148:1 and 148:2).
func (m Match) quality() float64 {
	return float64(m.matched) - 0.5*float64(m.I1-m.I0+1-m.matched)
}

func better(a, b Match) bool {
	switch {
	case b.matched == 0:
		return a.matched > 0
	case a.quality() != b.quality():
		return a.quality() > b.quality()
	case a.matched != b.matched:
		return a.matched > b.matched
	case a.density != b.density:
		return a.density > b.density
	case (a.To - a.From) != (b.To - b.From):
		return a.To-a.From < b.To-b.From
	case a.Psalm != b.Psalm:
		return a.Psalm < b.Psalm
	}
	return a.From < b.From
}

func uniq(ws []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, w := range ws {
		if !seen[w] {
			seen[w] = true
			out = append(out, w)
		}
	}
	return out
}

// Canticle is a biblical song: its verses from First of a chapter (Book: the
// USFM code), in Slavonic.
type Canticle struct {
	Book    string
	Chapter int
	Verses  []string
	First   int
}

// CanticleBase: the i-th canticle (from 0) is the psalm CanticleBase+1+i.
const CanticleBase = 1000

// Canticles: the verses of the biblical songs that are sung as verses
// (the Magnificat, the Benedictus, the Nunc dimittis, Habakkuk, Isaiah),
// in civil letters, as more psalms: 1000 + their order.
// (Canticle numbers its verses from 1.)
var Canticles = []Canticle{
	{"LUK", 1, []string{
		"Величит душа моя Господа",
		"и возрадовася дух мой о Бозе Спасе моем",
		"яко призре на смирение рабы своея, се бо отныне ублажат мя вси роди",
		"яко сотвори мне величие Сильный, и свято имя его",
		"и милость его в роды родов боящимся его",
		"сотвори державу мышцею своею, расточи гордыя мыслию сердца их",
		"низложи сильныя со престол, и вознесе смиренныя",
		"алчущия исполни благ, и богатящияся отпусти тщы",
		"восприят Израиля отрока своего, помянути милости",
		"якоже глагола ко отцем нашим, Аврааму и семени его до века",
	}, 46},
	{"LUK", 1, []string{
		"Благословен Господь Бог Израилев, яко посети и сотвори избавление людем своим",
		"и воздвиже рог спасения нам в дому Давида отрока своего",
	}, 68},
	{"LUK", 1, []string{
		"И ты, отроча, пророк Вышняго наречешися: предъидеши бо пред лицем Господним уготовати пути его",
	}, 76},
	{"LUK", 2, []string{
		"Ныне отпущаеши раба твоего, Владыко, по глаголу твоему, с миром",
		"яко видеста очи мои спасение твое",
		"еже еси уготовал пред лицем всех людей",
		"свет во откровение языков, и славу людей твоих Израиля",
	}, 29},
	{"HAB", 3, []string{
		"Господи, услышах слух твой и убояхся, Господи, разумех дела твоя и ужасохся: посреде двою животну познан будеши, внегда приближитися летом познаешися, внегда приити времени явишися, внегда смятется душа моя, во гневе милости помянеши",
		"Бог от юга приидет, и Святый из горы приосененныя чащи. Покры небеса добродетель его, и хвалы его исполнь земля",
	}, 2},
	// Isaiah 26:11 and 15 are not here: in the Hebrew text they are other verses.
	{"ISA", 26, []string{
		"От нощи утренюет дух мой к тебе, Боже, зане свет повеления твоя на земли. Правде научитеся живущии на земли",
	}, 9},
}

// AddCanticles adds the canticles to a psalter (psalm → verse → Slavonic).
func AddCanticles(psalms map[int]map[int]string) {
	for i, c := range Canticles {
		vs := map[int]string{}
		for j, v := range c.Verses {
			vs[1+j] = v
		}
		psalms[CanticleBase+1+i] = vs
	}
}

// reStich: «Сті́хъ:» between two verses of a unit.
var reStich = regexp.MustCompile(`[.:;,]?\s*Сті́хъ:\s*`)

// Units: the translation of the psalm-verse units without one (have), found
// in the psalter by their words. text gives the translation of a match («»:
// none). The verses of a unit joined by «Стихъ:» are found one by one and
// joined by stich.
func Units(p *Psalter, units []corpus.Unit, have map[string]bool, lang, sourceID, stich string, text func(Match) string) []corpus.Unit {
	one := func(s string) string {
		m, ok := p.Find(Words(s))
		if !ok {
			return ""
		}
		return text(m)
	}
	cache := map[string]string{}
	var out []corpus.Unit
	done := map[string]bool{}
	for _, u := range units {
		if have[u.ID] || done[u.ID] || !IsUnit(u) || u.Body == "" {
			continue
		}
		key := Key(u.Body)
		t, seen := cache[key]
		if !seen {
			var parts []string
			for _, part := range reStich.Split(u.Body, -1) {
				g := one(part)
				if g == "" {
					parts = nil
					break
				}
				parts = append(parts, g)
			}
			t = strings.Join(parts, stich)
			cache[key] = t
		}
		if t != "" {
			done[u.ID] = true
			out = append(out, corpus.Unit{ID: u.ID, Lang: lang, Body: t, SourceID: sourceID})
		}
	}
	return out
}

// Cut: the part (from, to) of the words lw of a translation's verses that the
// match is of the Slavonic, cut at the translation's clauses.
func Cut(m Match, lw []string) (from, to int) {
	// The clause boundaries of the words (after the word i); a comma
	// is the weaker («auf daß nicht,»).
	bounds := map[int]float64{0: 0, len(lw): 0}
	for i, w := range lw {
		switch w[len(w)-1] {
		case ';', ':', '.', '!', '?':
			bounds[i+1] = 0
		case ',':
			bounds[i+1] = 0.05
		}
	}
	f0, f1 := float64(m.I0)/float64(m.N), float64(m.I1+1)/float64(m.N)
	// No piece shorter than half of what the Slavonic part is of its verse
	// («Gott,» of «Вскꙋ́ю бж҃е, ѿри́нꙋлъ ны̀ є҆сѝ до конца̀»).
	minLen := max(1, int(math.Round(0.5*(f1-f0)*float64(len(lw)))))
	// Not a comma by a piece of one or two words: an address, an apposition
	// («Und die Himmel werden, Herr, deine Wunder preisen»).
	var at []int
	for b := range bounds {
		at = append(at, b)
	}
	sort.Ints(at)
	for k := 1; k < len(at)-1; k++ {
		if bounds[at[k]] > 0 && (at[k]-at[k-1] <= 2 || at[k+1]-at[k] <= 2) {
			delete(bounds, at[k])
		}
	}
	nearest := func(f float64, dflt int, ok func(int) bool) int {
		best, bd := dflt, 2.0
		for b, penalty := range bounds {
			if !ok(b) {
				continue
			}
			d := math.Abs(float64(b)/float64(len(lw))-f) + penalty
			if d < bd || d == bd && b < best {
				best, bd = b, d
			}
		}
		return best
	}
	from, to = 0, len(lw)
	if f0 > 0.15 {
		from = nearest(f0, 0, func(b int) bool { return b <= len(lw)-minLen })
	}
	if f1 < 0.85 {
		to = nearest(f1, len(lw), func(b int) bool { return b >= from+minLen })
	}
	if to <= from {
		from, to = 0, len(lw)
	}
	return from, to
}
