// Package civil renders Church Slavonic in the civil (Russian) script, as
// the parish editions print it: titla expanded (бг҃ъ → Бог, гдⷭ҇и →
// Господи), archaic letters replaced (ѣ → е, і → и, ѡ → о, ѿ → от),
// stress and breathing marks and the final ъ dropped, numerals in Arabic
// figures, the Greek question mark (;) as «?».
//
// Words under titla are expanded from titla.tsv (whole words, learned
// from the civil-script editions of st-sergius.org), then by the stems of
// stems.tsv; a word of numeral letters alone is a number.
package civil

import (
	_ "embed"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const lang = "cu-civil"

// Lang is the language code of the civil-script texts.
const Lang = lang

var (
	//go:embed titla.tsv
	titlaTSV string
	//go:embed stems.tsv
	stemsTSV string
	//go:embed words.tsv
	wordsTSV string
	//go:embed stress.tsv
	stressTSV string
)

type stem struct{ abbr, exp string }

var (
	words    map[string]string // titla word (key) -> civil form
	forms    map[string]string // converted word (lower case) -> the editions' spelling and case
	stresses map[string]string // civil word without stress (lower case) -> with its stress
	stems    []stem            // longest first
)

func init() {
	words = map[string]string{}
	for _, l := range strings.Split(titlaTSV, "\n") {
		if k, v, ok := strings.Cut(l, "\t"); ok && !strings.HasPrefix(l, "#") {
			words[k] = v
		}
	}
	stresses = map[string]string{}
	for _, l := range strings.Split(stressTSV, "\n") {
		if k, v, ok := strings.Cut(l, "\t"); ok && !strings.HasPrefix(l, "#") {
			stresses[k] = v
		}
	}
	forms = map[string]string{}
	for _, l := range strings.Split(wordsTSV, "\n") {
		if k, v, ok := strings.Cut(l, "\t"); ok && !strings.HasPrefix(l, "#") {
			forms[k] = v
		}
	}
	for _, l := range strings.Split(stemsTSV, "\n") {
		if k, v, ok := strings.Cut(l, "\t"); ok && !strings.HasPrefix(l, "#") {
			stems = append(stems, stem{strings.TrimSpace(k), strings.TrimSpace(v)})
		}
	}
	// Longest abbreviations first: "архагг҃л" before "агг҃л".
	for i := 1; i < len(stems); i++ {
		for j := i; j > 0 && utf8.RuneCountInString(stems[j].abbr) > utf8.RuneCountInString(stems[j-1].abbr); j-- {
			stems[j], stems[j-1] = stems[j-1], stems[j]
		}
	}
}

var reHushY = regexp.MustCompile(`[шщжчШЩЖЧ][ыЫяЯ]`)

const (
	titlo    = '҃'
	pokrytie = '҇'
	thousand = '҂'
)

// isSup reports a superscript (combining) Cyrillic letter: ⷭ ⷣ ⷢ …
func isSup(r rune) bool {
	return r >= 0x2de0 && r <= 0x2dff || r >= 0xa674 && r <= 0xa67b || r == 0xa69e || r == 0xa69f
}

// supBase is the plain letter of a superscript one (ⷭ → с).
func supBase(r rune) string {
	if r >= 0x2de0 && r <= 0x2dff {
		// U+2DE0 … U+2DFF: б в г д ж з к л м н о п р с т х ц ч ш щ ѳ ст а є ꙉ ꙋ ѣ ю ꙗ ѧ ѫ ѭ
		sup := []string{"б", "в", "г", "д", "ж", "з", "к", "л", "м", "н", "о", "п", "р", "с", "т", "х",
			"ц", "ч", "ш", "щ", "ѳ", "ст", "а", "є", "г", "у", "ѣ", "ю", "я", "ѧ", "ѫ", "ѭ"}
		return sup[r-0x2de0]
	}
	switch r {
	case 0xa674:
		return "є"
	case 0xa675:
		return "и"
	case 0xa676:
		return "ї"
	case 0xa677:
		return "у"
	case 0xa678:
		return "ъ"
	case 0xa679:
		return "ы"
	case 0xa67a:
		return "ь"
	case 0xa67b:
		return "ѡ"
	case 0xa69e:
		return "ф"
	case 0xa69f:
		return "є"
	}
	return string(r)
}

// key is a word as the dictionaries list it: lower case, without stress,
// breathing and other marks, titla and superscript letters kept.
func key(w string) string {
	var b strings.Builder
	for _, r := range w {
		if r == titlo || r == pokrytie || isSup(r) {
			b.WriteRune(r)
			continue
		}
		if unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r) {
			continue
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}

// stressKey is key with the marks of stress kept.
func stressKey(w string) string {
	var b strings.Builder
	for _, r := range w {
		if r == titlo || r == pokrytie || isSup(r) || r == oxia || r == varia || r == kamora {
			b.WriteRune(r)
			continue
		}
		if unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r) {
			continue
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}

func hasTitla(k string) bool {
	return strings.ContainsFunc(k, func(r rune) bool { return r == titlo || r == pokrytie || isSup(r) })
}

var letters = map[rune]string{
	'ѡ': "о", 'ѻ': "о", 'ѽ': "о", 'ꙍ': "о", 'ѿ': "от", 'ѹ': "у", 'ꙋ': "у", 'є': "е", 'ѥ': "е",
	'ѣ': "е", 'і': "и", 'ї': "и", 'ѧ': "я", 'ꙗ': "я", 'ѩ': "я", 'ѫ': "у", 'ѭ': "ю",
	'ѯ': "кс", 'ѱ': "пс", 'ѳ': "ф", 'ѕ': "з", 'ꙁ': "з", 'ꙃ': "з", 'ꙑ': "ы", 'ꙉ': "г",
	'ѐ': "е", 'ѝ': "и",
}

var numerals = map[rune]int{
	'а': 1, 'в': 2, 'г': 3, 'д': 4, 'є': 5, 'е': 5, 'ѕ': 6, 'з': 7, 'и': 8, 'ѳ': 9,
	'і': 10, 'ї': 10, 'к': 20, 'л': 30, 'м': 40, 'н': 50, 'ѯ': 60, 'ѻ': 70, 'о': 70, 'п': 80, 'ч': 90,
	'р': 100, 'с': 200, 'т': 300, 'ѵ': 400, 'у': 400, 'ф': 500, 'х': 600, 'ѱ': 700, 'ѿ': 800, 'ѡ': 800, 'ц': 900,
}

// number reads a word of numeral letters under a titlo (ві҃ = 12).
func number(k string) (int, bool) {
	n, mult, seen := 0, 1, false
	for _, r := range k {
		switch {
		case r == titlo:
		case r == thousand:
			mult = 1000
		default:
			v, ok := numerals[r]
			if !ok {
				return 0, false
			}
			n += v * mult
			mult, seen = 1, true
		}
	}
	return n, seen && strings.ContainsRune(k, titlo)
}

// fold writes a word in civil letters: archaic letters replaced, marks
// dropped, superscript letters inline, the final ъ dropped. The case of
// each letter is kept.
func fold(w string) string {
	var b strings.Builder
	prevVowel := false
	rs := []rune(w)
	for i, r := range rs {
		if isSup(r) {
			for _, l := range supBase(r) {
				out, ok := letters[l]
				if !ok {
					out = string(l)
				}
				b.WriteString(out)
			}
			prevVowel = false
			continue
		}
		if r == oxia || r == varia || r == kamora {
			// All three marks of stress become the acute.
			if prevVowel && !strings.HasSuffix(b.String(), acute) {
				b.WriteString(acute)
			}
			continue
		}
		if unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r) || r == thousand {
			continue
		}
		lr := unicode.ToLower(r)
		up := lr != r
		if st, ok := stressed[lr]; ok { // ѐ ѝ ѷ: a letter with its stress
			out := st
			if up {
				out = capitalize(out)
			}
			b.WriteString(out + acute)
			prevVowel = true
			continue
		}
		out, ok := letters[lr]
		switch {
		case lr == 'ѵ' && i+1 < len(rs) && (rs[i+1] == oxia || rs[i+1] == varia || rs[i+1] == kamora):
			out, ok = "и", true // паѵ́сїй → Паи́сий: under stress it is the vowel
		case lr == 'ѿ' && i+1 < len(rs) && unicode.ToLower(rs[i+1]) == 'т':
			out, ok = "о", true // Ѿтроцы → Отроцы
		case lr == 'ѵ' && prevVowel:
			out, ok = "в", true // па́ѵелъ → Павел
		case lr == 'ѵ':
			out, ok = "и", true
		}
		if !ok {
			out = string(lr)
		}
		if up {
			out = capitalize(out)
		}
		b.WriteString(out)
		prevVowel = strings.ContainsRune("аеиоуыэюяѣєѡѻѹꙋіїѧꙗ", lr)
	}
	s := reHushY.ReplaceAllStringFunc(b.String(), func(m string) string {
		// нашым → нашим, нашя → наша, as the civil editions spell them.
		r := []rune(m)
		switch r[1] {
		case 'ы':
			r[1] = 'и'
		case 'Ы':
			r[1] = 'И'
		case 'я':
			r[1] = 'а'
		case 'Я':
			r[1] = 'А'
		}
		return string(r)
	})
	if len([]rune(s)) > 1 {
		s = strings.TrimSuffix(strings.TrimSuffix(s, "ъ"), "Ъ")
	}
	return s
}

const (
	oxia   = '\u0301'
	varia  = '\u0300'
	kamora = '\u0311'
	acute  = "\u0301"
)

// stressed letters: precomposed with their mark of stress.
var stressed = map[rune]string{'ѐ': "е", 'ѝ': "и", 'ѷ': "и"}

const vowels = "аеёиіоуыэюяАЕЁИІОУЫЭЮЯ"

func vowelCount(w string) int {
	n := 0
	for _, r := range w {
		if strings.ContainsRune(vowels, r) {
			n++
		}
	}
	return n
}

// unstress drops the marks of stress.
func unstress(w string) string { return strings.ReplaceAll(w, acute, "") }

// stressIndex is the number of the stressed vowel (1-based), 0 if none.
func stressIndex(w string) int {
	n := 0
	for _, r := range w {
		switch {
		case strings.ContainsRune(vowels, r):
			n++
		case r == oxia:
			return n
		}
	}
	return 0
}

// withStress puts the stress on the i-th vowel of w (1-based), dropping
// any other (some editions print a stress of their own).
func withStress(w string, i int) string {
	var b strings.Builder
	n := 0
	for _, r := range unstress(w) {
		b.WriteRune(r)
		if strings.ContainsRune(vowels, r) {
			n++
			if n == i {
				b.WriteString(acute)
			}
		}
	}
	return b.String()
}

// finishStress leaves monosyllables without stress and gives the stress
// from stress.tsv to words that came without one (most words under titla).
func finishStress(w string) string {
	switch vowelCount(w) {
	case 0:
		return w
	case 1:
		return unstress(w)
	}
	if stressIndex(w) > 0 {
		return w
	}
	if st, ok := stresses[strings.ToLower(w)]; ok {
		return withStress(w, stressIndex(st))
	}
	return w
}

func capitalize(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r)) + s[n:]
}

func isUpper(w string) bool {
	for _, r := range w {
		if unicode.IsLetter(r) {
			return unicode.IsUpper(r)
		}
	}
	return false
}

// Word renders one word.
func Word(w string) string {
	// A Latin n before a capital: a leftover of the HIP source (nГдⷭ҇и).
	if rs := []rune(w); len(rs) > 1 && rs[0] == 'n' && unicode.IsUpper(rs[1]) {
		w = string(rs[1:])
	}
	out := convert(w)
	if f, ok := forms[strings.ToLower(unstress(out))]; ok {
		if isUpper(out) {
			f = capitalize(f)
		}
		if i := stressIndex(out); i > 0 && vowelCount(f) == vowelCount(unstress(out)) {
			f = withStress(f, i)
		}
		out = f
	}
	return finishStress(out)
}

func convert(w string) string {
	k := key(w)
	if !hasTitla(k) {
		return fold(w)
	}
	out := ""
	if v, ok := words[k]; ok {
		out = v
		// The dictionary has no stress; the word may have it after the
		// abbreviation (бл҃гослове́нъ).
		if st := fold(expand(stressKey(w))); stressIndex(st) > 0 && vowelCount(unstress(st)) == vowelCount(out) {
			out = withStress(out, stressIndex(st))
		}
	} else if n, ok := number(k); ok && !stemmed(k) {
		return strconv.Itoa(n)
	} else if sk := stressKey(w); stemmed(sk) {
		out = fold(expand(sk))
	} else {
		// A mark of stress inside the abbreviation (и҆́мⷬ҇къ): the stems
		// without it; the stress comes from stress.tsv.
		out = fold(expand(k))
	}
	if isUpper(w) {
		out = capitalize(out)
	}
	return out
}

func stemmed(k string) bool {
	for _, s := range stems {
		if strings.Contains(k, s.abbr) {
			return true
		}
	}
	return false
}

// expand replaces the abbreviated stems of a word.
func expand(k string) string {
	for _, s := range stems {
		if strings.Contains(k, s.abbr) {
			k = strings.Replace(k, s.abbr, s.exp, 1)
		}
	}
	return k
}

func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r) || r == thousand || isSup(r)
}

// Text renders a text: each word by Word, the Greek question mark as «?»,
// a capital letter at the beginning of each sentence and paragraph.
func Text(s string) string {
	var b strings.Builder
	rs := []rune(s)
	start := true // at the beginning of a sentence
	for i := 0; i < len(rs); {
		if isWordRune(rs[i]) {
			j := i
			for j < len(rs) && isWordRune(rs[j]) {
				j++
			}
			w := Word(string(rs[i:j]))
			if start {
				w = capitalize(w)
				start = false
			}
			b.WriteString(w)
			i = j
			continue
		}
		r := rs[i]
		if r == ';' {
			r = '?'
		}
		switch {
		case r == '.' || r == '!' || r == '?' || r == '\n':
			start = true
		case unicode.IsDigit(r):
			start = false
		}
		b.WriteRune(r)
		i++
	}
	return b.String()
}
