package german

import (
	"math"
	"regexp"
	"slices"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/bible"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

// psalmVerseUnit: the units that are verses of the psalms (or may be): the
// verses of the antiphons, the prokeimena and their verses, the alleluia
// verses, the entrance verses, the koinonika, the verses of the aposticha.
// (by the id, or the kind of the unit: «sl.prokeimenon.mon.verse»,
// «sl.alleluia.fri.verse.1», «lit.matins.every_breath»).
var psalmVerseUnit = regexp.MustCompile(`(\.antiphon\.\d+\.\d+|prokeimenon|alleluia|entrance|kinonik|\.verse)(\.|$)`)

// IsPsalmVerseUnit tells whether a unit is of the kinds that quote the
// psalms (PsalmUnits matches only these; what is not a verse of a psalm is
// not found in the psalter and stays as it is).
func IsPsalmVerseUnit(u corpus.Unit) bool {
	switch u.Kind {
	case "verse", "prokeimenon", "kinonik":
		return true
	}
	return psalmVerseUnit.MatchString(u.ID)
}

// SameSlavonicUnits: the German of the psalm-verse units without one whose
// Slavonic is that of a unit with a German text (de: unit → German; the
// refrains, «Слава… и ныне», the troparia repeated in the antiphons), so
// that a refrain is rendered as the liturgical translation has it, not by
// Luther's verse.
func SameSlavonicUnits(units []corpus.Unit, de map[string]string, sourceOf map[string]string) []corpus.Unit {
	byCu := map[string]string{}
	var ids []string
	for id := range de {
		ids = append(ids, id)
	}
	sort.Strings(ids) // the first unit of a text, for a stable result
	cu := map[string]string{}
	for _, u := range units {
		cu[u.ID] = u.Body
	}
	for _, id := range ids {
		if k := slavonicKey(cu[id]); k != "" && byCu[k] == "" {
			byCu[k] = id
		}
	}
	var out []corpus.Unit
	done := map[string]bool{}
	for _, u := range units {
		if de[u.ID] != "" || done[u.ID] || !IsPsalmVerseUnit(u) {
			continue
		}
		if from := byCu[slavonicKey(u.Body)]; from != "" {
			done[u.ID] = true
			out = append(out, corpus.Unit{ID: u.ID, Lang: "de", Body: de[from], SourceID: sourceOf[from]})
		}
	}
	return out
}

// slavonicKey: a Slavonic text without its marks and punctuation.
func slavonicKey(s string) string { return strings.Join(slavonicWords(s), " ") }

// slavonicWords: the words of a Slavonic text in civil letters, without
// punctuation and the one-letter words («въ», «и҆», «ѿ» are not always
// where the other text has them).
func slavonicWords(s string) []string {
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

// sameWord: two Slavonic words alike, or one the abbreviation of the other
// («чтна» «честна», «првднымъ» «праведнымъ»: the same first and last letter,
// the letters of the shorter in the longer in order).
func sameWord(a, b string) bool {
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

// psalmMatch: where a unit is in a psalm: the verses from..to (LXX), the
// matched words from i0 to i1 of their Slavonic words, of n.
type psalmMatch struct {
	psalm, from, to int
	i0, i1, n       int
	matched         int
	score, density  float64
}

// align: the longest in-order matching of u in w (sameWord): the number of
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
			case sameWord(u[i], w[j]):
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
		case sameWord(u[i], w[j]) && dp[i][j] == dp[i+1][j+1]+1:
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

// psalter: the Slavonic verses as words, with an index of words.
type psalter struct {
	verses map[int]map[int][]string
	index  map[string][][2]int // a word (its first and last letter) → psalm, verse
}

func newPsalter(slav map[int]map[int]string) *psalter {
	p := &psalter{verses: map[int]map[int][]string{}, index: map[string][][2]int{}}
	for ps, vs := range slav {
		p.verses[ps] = map[int][]string{}
		for v, t := range vs {
			ws := slavonicWords(t)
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
// (sameWord).
func stem(w string) string {
	r := []rune(w)
	return string([]rune{r[0], r[len(r)-1]})
}

// find: the verse (or two verses) of the psalter that the words u are, or
// ok false.
func (p *psalter) find(u []string) (best psalmMatch, ok bool) {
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
			c := psalmMatch{psalm: pv[0], from: span[0], to: span[1], i0: i0, i1: i1, n: len(w), matched: m,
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
	if short && (best.matched != len(u) || best.i1-best.i0+1 != len(u)) {
		return best, false
	}
	return best, best.score >= 0.8 && best.density >= 0.7
}

// quality: the words matched less half the words skipped between them
// («Хвали́те гдⷭ҇а всѝ а҆́гг҃ли є҆гѡ̀» is 148:2, not the end of 148:1 and 148:2).
func (m psalmMatch) quality() float64 {
	return float64(m.matched) - 0.5*float64(m.i1-m.i0+1-m.matched)
}

func better(a, b psalmMatch) bool {
	switch {
	case b.matched == 0:
		return a.matched > 0
	case a.quality() != b.quality():
		return a.quality() > b.quality()
	case a.matched != b.matched:
		return a.matched > b.matched
	case a.density != b.density:
		return a.density > b.density
	case (a.to - a.from) != (b.to - b.from):
		return a.to-a.from < b.to-b.from
	case a.psalm != b.psalm:
		return a.psalm < b.psalm
	}
	return a.from < b.from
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

// lutherPsalm: the psalm and verse of Luther (Hebrew numbering) of a psalm
// and verse of the Septuagint, its verses counted without the
// superscription; 0 when not there.
func lutherPsalm(p, v int) (int, int) {
	switch {
	case p <= 8 || p >= 148:
		return p, v
	case p == 9 && v <= 20:
		return 9, v
	case p == 9:
		return 10, v - 20
	case p <= 112, p >= 116 && p <= 145:
		return p + 1, v
	case p == 113 && v <= 8:
		return 114, v
	case p == 113:
		return 115, v - 8
	case p == 114:
		return 116, v
	case p == 115:
		return 116, v + 9
	case p == 146:
		return 147, v
	case p == 147:
		return 147, v + 11
	}
	return 0, 0
}

// titleWords: the words of Luther's superscriptions, which his verse 1
// begins with.
var titleWords = regexp.MustCompile(`\b(Psalm|Psalmlied|Lied|Davids|Asaphs|Korah|Salomos|Moses|Mose|Ethans|Hemans|vorzusingen|Unterweisung|Gebet|Gülden|Kleinod|Lehre|Halleluja|Höhern Chor|Wallfahrt)\b`)

// stripTitle: verse 1 of Luther without the superscription before it.
func stripTitle(t string) string {
	for {
		t = strings.TrimSpace(t)
		if rest, ok := strings.CutPrefix(t, "Halleluja!"); ok {
			t = rest
			continue
		}
		i := strings.Index(t, ". ")
		if i < 0 || !titleWords.MatchString(t[:i]) || i > 200 {
			return t
		}
		t = t[i+2:]
	}
}

// slavonicTitle: the words of the Slavonic superscriptions (their
// beginnings).
var slavonicTitle = []string{"псал", "песн", "конец", "разум", "двду", "асаф", "коре", "столпопис", "идифум", "молитва нищ"}

// slavonicTitleVerses: how many verses (0–2) of a Slavonic psalm are its
// superscription, which Luther has in his verse 1: its first verses with
// the words of a superscription, no more than it has verses more than
// Luther's psalm (h).
func slavonicTitleVerses(slav map[int]string, lutherVerses int) int {
	n := 0
	for v := range slav {
		n = max(n, v)
	}
	t := 0
	if n-lutherVerses > 0 && isTitle(slav[1]) {
		t = min(n-lutherVerses, 2) // «Въ коне́цъ, ѱало́мъ дв҃дꙋ,» «внегда̀…»
	}
	return t
}

func isTitle(s string) bool {
	ws := " " + strings.Join(slavonicWords(s), " ")
	for _, w := range slavonicTitle {
		if strings.Contains(ws, " "+w) {
			return true
		}
	}
	return false
}

var (
	reSela  = regexp.MustCompile(`\s*\(?Sela\.?\)?`)
	reQuote = strings.NewReplacer("“", "", "”", "", "„", "", "»", "", "«", "")
)

// lutherVerses: where the Slavonic divides a psalm otherwise than Luther
// (beyond the superscription): LXX psalm → Slavonic verse → Luther's
// verses (from, to) of the same psalm.
var lutherVerses = map[int]map[int][2]int{
	13:  {7: {7, 7}, 8: {7, 7}},
	65:  {2: {1, 2}},
	86:  {2: {1, 2}},
	92:  {4: {3, 3}, 5: {4, 4}, 6: {5, 5}},
	127: {4: {3, 3}, 5: {4, 4}, 6: {5, 5}, 7: {6, 6}},
	129: {1: {1, 2}, 2: {2, 2}, 3: {3, 4}, 4: {5, 5}, 5: {6, 7}, 6: {7, 8}},
	139: {6: {5, 5}, 7: {6, 6}, 8: {7, 7}, 9: {8, 8}, 10: {9, 9}, 11: {10, 10}, 12: {11, 11}, 13: {12, 12}, 14: {13, 13}},
}

// redivide: where a Slavonic verse holds the ends of two of Luther's, the
// Slavonic psalm is divided anew as Luther's: LXX psalm → the Slavonic
// words that begin a verse of Luther in the middle of a Slavonic one
// (split), the Slavonic verses that are the rest of the verse before
// (join).
var redivide = map[int]struct {
	split []string
	join  []int
}{
	// Luther's 116:4 «Aber ich rief an den Namen des HERRN: O HERR, errette
	// meine Seele!» and 5 «Der HERR ist gnädig…».
	114: {split: []string{"и҆ и҆́мѧ гдⷭ҇не призва́хъ", "млⷭ҇тивъ гдⷭ҇ь и҆ првⷣнъ"}, join: []int{4}},
}

// redivided: a psalm's verses divided anew (redivide).
func redivided(vs map[int]string, split []string, join []int) map[int]string {
	n := 0
	for v := range vs {
		n = max(n, v)
	}
	var out []string
	for v := 1; v <= n; v++ {
		pieces := []string{vs[v]}
		for _, st := range split {
			last := pieces[len(pieces)-1]
			if j := strings.Index(last, st); j > 0 {
				pieces = append(pieces[:len(pieces)-1], strings.TrimSpace(last[:j]), last[j:])
			}
		}
		if slices.Contains(join, v) && len(out) > 0 {
			out[len(out)-1] += " " + pieces[0]
			pieces = pieces[1:]
		}
		out = append(out, pieces...)
	}
	m := map[int]string{}
	for i, t := range out {
		m[i+1] = t
	}
	return m
}

// canticles: the verses of the biblical songs that are sung as verses
// (the Magnificat, the Benedictus, the Nunc dimittis, Habakkuk, Isaiah),
// in civil letters, as more psalms: 1000 + their order.
var canticles = []struct {
	book    string
	chapter int
	verses  []string // from verse first
	first   int
}{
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
	// Isaiah 26:11 and 15 (in the Hebrew text Luther's are other verses).
	{"ISA", 26, []string{
		"От нощи утренюет дух мой к тебе, Боже, зане свет повеления твоя на земли. Правде научитеся живущии на земли",
	}, 9},
}

// reStich: «Сті́хъ:» between two verses of a unit.
var reStich = regexp.MustCompile(`[.:;,]?\s*Сті́хъ:\s*`)

// PsalmUnits: the German (Luther 1912) of the psalm-verse units without a
// German text (have), found in the psalter (slav: PsalmVerses) and the
// biblical songs by their words. A verse quoted in part is cut at the
// clause nearest to its part; the verses of a unit joined by «Стихъ:» are
// found one by one.
func PsalmUnits(slav map[int]map[int]string, b bible.Bible, units []corpus.Unit, have map[string]bool) []corpus.Unit {
	all := map[int]map[int]string{}
	for ps, vs := range slav {
		if r, ok := redivide[ps]; ok {
			vs = redivided(vs, r.split, r.join)
		}
		all[ps] = vs
	}
	for i, c := range canticles {
		all[1001+i] = map[int]string{}
		for j, v := range c.verses {
			if v != "" {
				all[1001+i][1+j] = v
			}
		}
	}
	p := newPsalter(all)
	titles := map[int]int{}
	for ps, vs := range all {
		if ps > 1000 {
			continue
		}
		h, _ := lutherPsalm(ps, 1)
		n := len(b["PSA"][h])
		if ps == 9 {
			n += len(b["PSA"][10])
		}
		titles[ps] = slavonicTitleVerses(vs, n)
	}
	german := func(text string) string {
		m, ok := p.find(slavonicWords(text))
		if !ok {
			return ""
		}
		return lutherText(m, verseText(m, b, titles[m.psalm]))
	}
	cache := map[string]string{}
	var out []corpus.Unit
	done := map[string]bool{}
	for _, u := range units {
		if have[u.ID] || done[u.ID] || !IsPsalmVerseUnit(u) || u.Body == "" {
			continue
		}
		key := slavonicKey(u.Body)
		de, seen := cache[key]
		if !seen {
			var parts []string
			for _, part := range reStich.Split(u.Body, -1) {
				g := german(part)
				if g == "" {
					parts = nil
					break
				}
				parts = append(parts, g)
			}
			de = strings.Join(parts, " Vers: ")
			cache[key] = de
		}
		if de != "" {
			done[u.ID] = true
			out = append(out, corpus.Unit{ID: u.ID, Lang: "de", Body: de, SourceID: LutherSource.ID})
		}
	}
	return out
}

// verseText: Luther's verses of a match (nil when he has none: the
// superscription, a verse not in his psalm).
func verseText(m psalmMatch, b bible.Bible, title int) []string {
	var parts []string
	add := func(code string, ch, v int) bool {
		t := b[code][ch][v]
		if t == "" {
			return false
		}
		if code == "PSA" && v == 1 {
			t = stripTitle(t)
		}
		t = strings.TrimPrefix(t, "Und Maria sprach: ")
		if n := len(parts); n > 0 && parts[n-1] == t {
			return true // two Slavonic verses of one of Luther's
		}
		parts = append(parts, t)
		return true
	}
	for v := m.from; v <= m.to; v++ {
		if m.psalm > 1000 {
			c := canticles[m.psalm-1001]
			if !add(c.book, c.chapter, c.first+v-1) {
				return nil
			}
			continue
		}
		if r, ok := lutherVerses[m.psalm][v]; ok {
			h, _ := lutherPsalm(m.psalm, 1)
			for lv := r[0]; lv <= r[1]; lv++ {
				if !add("PSA", h, lv) {
					return nil
				}
			}
			continue
		}
		if v <= title {
			return nil
		}
		h, hv := lutherPsalm(m.psalm, v-title)
		if h == 0 || !add("PSA", h, hv) {
			return nil
		}
	}
	return parts
}

// lutherText: the part of Luther's verses that the match is of the
// Slavonic, cut at Luther's clauses; «HERR» written «Herr», without «Sela»
// and the quotation marks.
func lutherText(m psalmMatch, parts []string) string {
	t := reSela.ReplaceAllString(strings.Join(parts, " "), "")
	t = reLord.ReplaceAllStringFunc(t, func(s string) string { return "Herr" + strings.ToLower(s[4:]) })
	lw := strings.Fields(strings.NewReplacer("(", "", ")", "").Replace(reQuote.Replace(t)))
	if len(lw) == 0 {
		return ""
	}
	// The clause boundaries of Luther's words (after the word i); a comma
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
	f0, f1 := float64(m.i0)/float64(m.n), float64(m.i1+1)/float64(m.n)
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
	from, to := 0, len(lw)
	if f0 > 0.15 {
		from = nearest(f0, 0, func(b int) bool { return b <= len(lw)-minLen })
	}
	if f1 < 0.85 {
		to = nearest(f1, len(lw), func(b int) bool { return b >= from+minLen })
	}
	if to <= from {
		from, to = 0, len(lw)
	}
	return sentence(strings.Join(lw[from:to], " "))
}
