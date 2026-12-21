package orthlib

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

// Kathisma numbers in Church Slavonic numerals, as folded by hip.Plain
// (ѕ folds to з, ѳ to ф): "кафисма ии." is the 18th.
var kathismaNumber = map[string]int{
	"а": 1, "в": 2, "г": 3, "д": 4, "е": 5, "з": 6, "з2": 7, "и": 8, "ф": 9, "і": 10,
	"аи": 11, "ви": 12, "ги": 13, "ди": 14, "еи": 15, "зи": 16, "зи2": 17, "ии": 18, "фи": 19, "к": 20,
}

var (
	reKathisma = regexp.MustCompile(`^кафисма ([а-яі]+)\.?$`)
	reStasis   = regexp.MustCompile(`^слава:?$`)
)

// ImportPsalter cuts the 20 kathismata into stases (ps.kathisma.N.K, K=1..3)
// from the Следованная Псалтирь. Kathismata are numbered by order of
// appearance, since 6/7 and 16/17 fold to the same letters.
func ImportPsalter(root string) ([]corpus.Unit, []string, error) {
	path := filepath.Join(root, "sledpsalt", "sp", "01ps.hip")
	d, err := LoadDoc(path)
	if err != nil {
		return nil, nil, err
	}
	var units []corpus.Unit
	var warnings []string
	kathisma, stasis := 0, 0
	var lines []string
	flush := func() {
		if kathisma == 0 || stasis == 0 || stasis > 3 || len(lines) == 0 {
			lines = nil
			return
		}
		units = append(units, corpus.Unit{
			ID: fmt.Sprintf("ps.kathisma.%d.%d", kathisma, stasis), Book: "psalter", Kind: "stasis",
			Lang: "cu", Body: strings.Join(lines, "\n"), SourceID: "orthlib.psalter",
			Meta: map[string]any{"kathisma": kathisma, "stasis": stasis},
		})
		lines = nil
	}
	for _, p := range d.Paras {
		text := CleanText(p.Text())
		plain := hip.PlainString(text)
		if reKathisma.MatchString(plain) {
			flush()
			kathisma++
			stasis = 1
			if kathisma > 20 {
				break
			}
			continue
		}
		if kathisma == 0 || stasis > 3 {
			continue
		}
		// Psalm 150 ends with the full doxology before Psalm 151
		// and the rule for reading the Psalter.
		if kathisma == 20 && stasis == 3 && strings.HasPrefix(plain, "слава, и ныне") {
			break
		}
		if reStasis.MatchString(plain) {
			flush()
			stasis++
			continue
		}
		if isSuperscription(text) {
			continue // "Псалом Давиду, а.", "Песнь степеней, рк."
		}
		lines = append(lines, stripVerseNumber(text))
	}
	flush()
	if kathisma != 20 {
		warnings = append(warnings, fmt.Sprintf("psalter: found %d kathismata", kathisma))
	}
	return units, warnings, nil
}

// isSuperscription: a short line ending with the psalm number under titlo,
// not starting with a verse number.
func isSuperscription(text string) bool {
	w := strings.Fields(text)
	if len(w) == 0 || len(w) > 24 || stripVerseNumber(text) != text {
		return false
	}
	last := strings.TrimSuffix(w[len(w)-1], ".")
	return strings.ContainsRune(last, '\u0483') && len([]rune(last)) <= 6 && strings.HasSuffix(w[len(w)-1], ".")
}

// stripVerseNumber removes a leading verse number ("а҃. ", "і҃в. ").
func stripVerseNumber(s string) string {
	rs := []rune(s)
	i := 0
	for i < len(rs) && i < 8 && (unicode.IsLetter(rs[i]) || unicode.Is(unicode.Mn, rs[i])) {
		i++
	}
	if i > 0 && i+1 < len(rs) && rs[i] == '.' && rs[i+1] == ' ' && strings.ContainsRune(string(rs[:i]), '҃') {
		return string(rs[i+2:])
	}
	return s
}

// ImportPsalms reads whole psalms from the Psalter (ps.psalm.<N>, one verse
// per line), for the services that sing them apart from the kathismata:
// the polyeleos (134, 135), the end of the Lenten vespers (144).
func ImportPsalms(root string, numbers ...int) ([]corpus.Unit, []string, error) {
	d, err := LoadDoc(filepath.Join(root, "sledpsalt", "sp", "01ps.hip"))
	if err != nil {
		return nil, nil, err
	}
	want := map[int]bool{}
	for _, n := range numbers {
		want[n] = true
	}
	var units []corpus.Unit
	cur := 0
	var lines []string
	flush := func() {
		if cur > 0 && len(lines) > 0 {
			units = append(units, corpus.Unit{ID: fmt.Sprintf("ps.psalm.%d", cur), Book: "psalter", Kind: "psalm",
				Lang: "cu", Body: strings.Join(lines, "\n"), SourceID: "orthlib.psalter"})
		}
		cur, lines = 0, nil
	}
	for _, p := range d.Paras {
		text := CleanText(pageRef.ReplaceAllString(p.Text(), ""))
		if isSuperscription(text) {
			flush()
			w := strings.Fields(text)
			if n := numeralValue(strings.TrimSuffix(w[len(w)-1], ".")); want[n] {
				cur = n
			}
			continue
		}
		if cur == 0 {
			continue
		}
		if v := stripVerseNumber(text); v != text {
			lines = append(lines, v)
		} else {
			flush() // «Слава», a kathisma heading: the psalm is over
		}
	}
	flush()
	if len(units) != len(numbers) {
		return units, nil, fmt.Errorf("psalms %v: %d found", numbers, len(units))
	}
	return units, nil, nil
}

// PsalmVerses reads the numbered verses of every psalm of the Psalter:
// psalm (LXX numbering) → verse → text. A psalm begins with a line of
// superscription ending with its number («Ѱало́мъ дв҃дꙋ, в҃.»), or else
// with its verse 1, which then is the superscription ending with the number
// («а҃. Въ коне́цъ… ѱало́мъ дв҃дꙋ, ѕ҃.»; kept as verse 1 without the number)
// or the first psalm's «Блажен муж».
func PsalmVerses(root string) (map[int]map[int]string, error) {
	d, err := LoadDoc(filepath.Join(root, "sledpsalt", "sp", "01ps.hip"))
	if err != nil {
		return nil, err
	}
	out := map[int]map[int]string{}
	cur := 0
	// endsWithNumber: the text without a trailing «, N.» where N is n.
	endsWithNumber := func(text string, n int) (string, bool) {
		w := strings.Fields(text)
		if len(w) < 2 || !strings.HasSuffix(w[len(w)-1], ".") || numeralValue(strings.TrimSuffix(w[len(w)-1], ".")) != n {
			return text, false
		}
		return strings.TrimRight(strings.Join(w[:len(w)-1], " "), ",:") + ".", true
	}
	for _, p := range d.Paras {
		text := CleanText(pageRef.ReplaceAllString(p.Text(), ""))
		rest := stripVerseNumber(text)
		if rest == text { // not a verse
			if _, ok := endsWithNumber(text, cur+1); ok && cur < 150 && len(strings.Fields(text)) <= 60 {
				cur++
				out[cur] = map[int]string{}
			}
			continue
		}
		v := numeralValue(strings.TrimSuffix(strings.TrimSpace(strings.TrimSuffix(text, rest)), "."))
		if v == 0 {
			continue
		}
		if v == 1 && cur < 150 && (cur == 0 || len(out[cur]) > 0) {
			cur++
			out[cur] = map[int]string{}
		}
		if cur == 0 {
			continue
		}
		if v == 1 {
			rest, _ = endsWithNumber(rest, cur)
		}
		if _, dup := out[cur][v]; !dup {
			out[cur][v] = rest
		}
	}
	if len(out) != 150 {
		return out, fmt.Errorf("psalter: %d psalms found", len(out))
	}
	return out, nil
}
