package orthlib

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// complineRefrain composes the refrain of a saint's canon read at compline
// with the canon of the Theotokos («молебные» refrains: «Преподобне отче
// (имярек), моли Бога о нас», «Святии мученицы, молите Бога о нас»;
// Богослужебные указания, 3 марта 2026) from the title of the day's service:
// the rank (genitive) gives the address, the name its vocative — as the day's
// hymns address the saint («васі́лїе великоимени́те»), else by the ending of
// the genitive; «(и҆́мѧрекъ)» when neither is found. Several commemorations
// («…: И҆ ст҃а́гѡ стефа́на») are addressed together. "" when the title names
// no saint (a feast, a forefeast, an icon).
func complineRefrain(title string, texts []string) string {
	// A commemoration whose service is printed elsewhere («И прпдбнаго
	// оца нашего Евфимиа… Служба его писана по сей службе», 1 April) has no
	// canon here.
	var kept []string
	for _, part := range strings.Split(title, ":") {
		var pl []string
		for _, w := range strings.Fields(part) {
			pl = append(pl, plainWord(w))
		}
		if j := strings.Join(pl, " "); !(strings.Contains(j, "слꙋжба") && strings.Contains(j, "писана")) {
			kept = append(kept, part)
		}
	}
	title = firstSentence(strings.Join(kept, ":"))
	// The forefeast or afterfeast of a feast of the Theotokos: its canon,
	// addressed to her (24 March: «служба предпразднства», Богослужебные
	// указания, 31 марта 2026).
	if head := plainWord(strings.Fields(title + " x")[0]); (strings.HasPrefix(head, "предпразд") || strings.HasPrefix(head, "попразд") || strings.HasPrefix(head, "ѿдан") || strings.HasPrefix(head, "отдан")) &&
		strings.Contains(strings.SplitN(title, ":", 2)[0], "бцⷣы") {
		return "Прест҃а́ѧ бцⷣе, сп҃сѝ на́съ."
	}
	var parts []string
	plural := false
	for _, part := range strings.Split(title, ":") {
		addr, pl, ok := refrainAddress(part, texts)
		if !ok {
			continue
		}
		parts = append(parts, addr)
		plural = plural || pl
	}
	if len(parts) == 0 {
		return ""
	}
	verb := "молѝ"
	if plural || len(parts) > 1 {
		verb = "моли́те"
	}
	s := strings.Join(parts, ", и҆ ") + ", " + verb + " бг҃а ѡ҆ на́съ."
	r, n := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r)) + s[n:]
}

// firstSentence: the title up to its first full stop before a capital letter
// (the Menaion's note after it: «Є҆гда̀ и҆́мать феѵрꙋа́рїй…»).
func firstSentence(s string) string {
	rs := []rune(s)
	for i := 0; i+2 < len(rs); i++ {
		if rs[i] == '.' && rs[i+1] == ' ' && unicode.IsUpper(rs[i+2]) {
			return string(rs[:i])
		}
	}
	return strings.TrimSuffix(s, ".")
}

// martyrRe: a martyr's rank word (plain): its prefix, stem and ending.
var martyrRe = regexp.MustCompile(`^(свѧщенно|сщенно|преподобно|прпбно|велико)?(мꙋч[еє]ни|мчни)(ка|цы|къ|цъ|кѡвъ)$`)

// refrainAddress: the address of one commemoration of the title (vocative,
// plural, found).
func refrainAddress(part string, texts []string) (string, bool, bool) {
	var words, plain []string
	for _, w := range strings.Fields(part) {
		w = strings.Trim(w, ",.;:!")
		if p := plainWord(w); p != "" {
			words, plain = append(words, w), append(plain, p)
		}
	}
	has := func(i int, ws ...string) bool {
		if i < 0 || i >= len(plain) {
			return false
		}
		for _, w := range ws {
			if plain[i] == w {
				return true
			}
		}
		return false
	}
	femHoly := func(i int) bool {
		return has(i, "свѧтыѧ", "стыѧ", "прпбныѧ", "преподобныѧ")
	}
	// name: the saint's vocative after the rank at i.
	name := func(i int, fem bool) string {
		for i < len(plain) && (has(i, "и", "нашегѡ", "нашеѧ", "исповѣдника", "чꙋдотворца", "игꙋмена") || strings.HasPrefix(plain[i], "єѵл")) {
			i++
		}
		if i >= len(plain) || !isName(words[i], plain[i]) {
			return "(и҆́мѧрекъ)"
		}
		return refrainVocative(words[i], plain[i], fem, texts)
	}
	for i, p := range plain {
		if m := martyrRe.FindStringSubmatch(p); m != nil {
			holy := m[1] == "" || m[1] == "велико"
			switch m[3] {
			case "ка":
				addr := replaceEnding(words[i], 2, "че")
				if holy {
					addr = "свѧты́й " + addr
				}
				return addr + " " + name(i+1, false), false, true
			case "цы":
				if !femHoly(i - 1) {
					continue
				}
				addr := replaceEnding(words[i], 1, "е")
				if holy {
					addr = "свѧта́ѧ " + addr
				}
				return addr + " " + name(i+1, true), false, true
			default:
				addr := strings.ReplaceAll(replaceEnding(words[i], utf8.RuneCountInString(m[3]), "цы"), "є", "е")
				if holy {
					addr = "свѧті́и " + addr
				}
				return addr, true, true
			}
		}
		switch {
		case p == "ѻца" || p == "ѻтца":
			if has(i-1, "прпбнагѡ", "преподобнагѡ") {
				return "прпⷣбне ѻ҆́тче " + name(i+1, false), false, true
			}
			if has(i-1, "стыхъ", "свѧтыхъ") {
				return "свѧти́телю ѻ҆́тче " + name(i+1, false), false, true
			}
		case p == "ѻцъ" || p == "ѻтецъ" || p == "ѻтєцъ":
			if has(i-1, "прпбныхъ", "преподобныхъ") {
				return "прпⷣбнїи ѻ҆тцы̀", true, true
			}
		case p == "матере" && femHoly(i-1):
			if has(i-1, "прпбныѧ", "преподобныѧ") {
				return "прпⷣбнаѧ ма́ти " + name(i+1, true), false, true
			}
			return "свѧта́ѧ ма́ти " + name(i+1, true), false, true
		case p == "апла" || p == "апостола":
			return "свѧты́й а҆по́столе " + name(i+1, false), false, true
		case p == "аплъ" || p == "апостолъ":
			return "свѧті́и а҆по́столи", true, true
		case p == "архаггла" || p == "архангела":
			return "свѧты́й а҆рха́гг҃ле " + name(i+1, false), false, true
		case p == "пррока" || p == "прорка" || p == "пророка":
			return "свѧты́й проро́че " + name(i+1, false), false, true
		case p == "прпбнагѡ" || p == "преподобнагѡ":
			if !has(i+1, "ѻца", "ѻтца") {
				return "прпⷣбне ѻ҆́тче " + name(i+1, false), false, true
			}
		}
	}
	// «Ст҃а́гѡ стефа́на чꙋдотво́рца», «Ст҃ы́хъ …».
	if has(0, "и") {
		words, plain = words[1:], plain[1:]
	}
	switch {
	case len(plain) > 1 && has(0, "свѧтагѡ", "стагѡ") && isName(words[1], plain[1]):
		return "свѧты́й " + name(1, false), false, true
	case len(plain) > 1 && has(0, "свѧтыхъ", "стыхъ"):
		return "свѧті́и", true, true
	}
	return "", false, false
}

// replaceEnding drops the word's last n letters (with their marks) and adds
// the ending.
func replaceEnding(w string, n int, end string) string {
	rs := []rune(w)
	for n > 0 && len(rs) > 0 {
		r := rs[len(rs)-1]
		rs = rs[:len(rs)-1]
		if unicode.IsLetter(r) && !isMark(r) {
			n--
		}
	}
	return string(rs) + end
}

// isName: a lowercase word in the genitive (a name, not a rank or a place).
func isName(w, p string) bool {
	r, _ := utf8.DecodeRuneInString(w)
	if !unicode.IsLower(r) || martyrRe.MatchString(p) {
		return false
	}
	return strings.HasSuffix(p, "а") || strings.HasSuffix(p, "ы") || strings.HasSuffix(p, "и") || strings.HasSuffix(p, "ѧ")
}

// refrainVocative: the name's vocative as the hymns have it, else by its
// genitive: -а → -е (masculine), -ы → -о, -и → -е, -ѧ → -е.
func refrainVocative(w, p string, fem bool, texts []string) string {
	w = lowerFirst(w)
	stem := []rune(p)
	stem = stem[:len(stem)-1]
	for _, t := range texts {
		for _, tw := range strings.Fields(t) {
			tw = strings.Trim(tw, ",.;:!*?()")
			tp := []rune(plainWord(tw))
			if len(tp) != len(stem)+1 || string(tp[:len(stem)]) != string(stem) {
				continue
			}
			if end := tp[len(stem)]; end == 'е' || end == 'є' || end == 'о' || end == 'ѡ' {
				return lowerFirst(tw)
			}
		}
	}
	last, _ := utf8.DecodeLastRuneInString(p)
	switch {
	case last == 'а' && !fem:
		return replaceEnding(w, 1, "е")
	case last == 'ы':
		return replaceEnding(w, 1, "о")
	case last == 'и' || last == 'ѧ':
		return replaceEnding(w, 1, "е")
	}
	return "(и҆́мѧрекъ)"
}

// isMark: a combining mark or superscript letter (titlo, stress, breathing).
func isMark(r rune) bool {
	return r >= 0x0300 && r <= 0x036F || r >= 0x0483 && r <= 0x0489 || r >= 0x2DE0 && r <= 0x2DFF || r >= 0xA66F && r <= 0xA67F
}

// plainWord: the word's letters, lowercase, without stresses, breathings,
// titla and superscript letters.
func plainWord(w string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(w) {
		if !isMark(r) && unicode.IsLetter(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}
