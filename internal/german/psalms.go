package german

import (
	"regexp"
	"slices"
	"strings"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/bible"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/lection"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/psalmverse"
)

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
	ws := " " + strings.Join(psalmverse.Words(s), " ")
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
	psalmverse.AddCanticles(all)
	p := psalmverse.NewPsalter(all)
	titles := map[int]int{}
	for ps, vs := range all {
		if ps > psalmverse.CanticleBase {
			continue
		}
		h, _ := lutherPsalm(ps, 1)
		n := len(b["PSA"][h])
		if ps == 9 {
			n += len(b["PSA"][10])
		}
		titles[ps] = slavonicTitleVerses(vs, n)
	}
	return psalmverse.Units(p, units, have, "de", LutherSource.ID, " Vers: ", func(m psalmverse.Match) string {
		return lutherText(m, verseText(m, b, titles[m.Psalm]))
	})
}

// verseText: Luther's verses of a match (nil when he has none: the
// superscription, a verse not in his psalm).
func verseText(m psalmverse.Match, b bible.Bible, title int) []string {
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
	for v := m.From; v <= m.To; v++ {
		if m.Psalm > psalmverse.CanticleBase {
			c := psalmverse.Canticles[m.Psalm-psalmverse.CanticleBase-1]
			if !add(c.Book, c.Chapter, c.First+v-1) {
				return nil
			}
			continue
		}
		if r, ok := lutherVerses[m.Psalm][v]; ok {
			h, _ := lutherPsalm(m.Psalm, 1)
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
		h, hv := lutherPsalm(m.Psalm, v-title)
		if h == 0 || !add("PSA", h, hv) {
			return nil
		}
	}
	return parts
}

// lutherText: the part of Luther's verses that the match is of the
// Slavonic, cut at Luther's clauses; «HERR» written «Herr», without «Sela»
// and the quotation marks.
func lutherText(m psalmverse.Match, parts []string) string {
	t := reSela.ReplaceAllString(strings.Join(parts, " "), "")
	t = reLord.ReplaceAllStringFunc(t, func(s string) string { return "Herr" + strings.ToLower(s[4:]) })
	words := strings.Fields(strings.NewReplacer("(", "", ")", "").Replace(reQuote.Replace(t)))
	if len(words) == 0 {
		return ""
	}
	from, to := psalmverse.Cut(m, words)
	return lection.Sentence(strings.Join(words[from:to], " "))
}
