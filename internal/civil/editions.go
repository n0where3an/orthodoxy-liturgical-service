package civil

import (
	"fmt"
	"hash/fnv"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/par"
)

// The civil-script editions of st-sergius.org: Menaion (RussMN), Octoechos
// (RussOK), Triodion (RussTR) and Pentecostarion (RussPT), as text
// (scripts/extract-st-sergius.sh). They print the same Slavonic texts as
// the corpus, but with their own capitals (Тя, Твой of God), punctuation
// and spelling, and without stress.
var (
	// EditionSource: texts taken from the editions, stress added.
	EditionSource = corpus.Source{
		ID:      "cu-civil.st-sergius",
		Title:   "Минея, Октоих, Триоди гражданским шрифтом (st-sergius.org)",
		URL:     "https://www.st-sergius.org/services",
		License: "read from a local copy at import, not distributed with the project",
		Note:    "Matched to the Slavonic texts word for word; stress taken from the Slavonic.",
	}
	// ConvertedSource: texts converted from the Slavonic by this package.
	ConvertedSource = corpus.Source{
		ID:      "cu-civil.converted",
		Title:   "Церковнославянский гражданским шрифтом (преобразование)",
		License: "derived from the Slavonic texts of the corpus",
		Note:    "internal/civil: titla expanded, archaic letters replaced, stress kept.",
	}
)

// EditionDirs are the directories of the civil-script editions.
var EditionDirs = []string{"RussMN", "RussOK", "RussTR", "RussPT"}

type token struct {
	norm       string
	text       string
	start, end int // byte offsets in the file text
	file       int
}

// Editions is the word stream of the civil-script editions with an index
// of word trigrams.
type Editions struct {
	texts  []string
	toks   []token
	index  map[uint64][]int
	nfiles int
}

var (
	reEdWord = regexp.MustCompile(`[А-Яа-яЁёІіѢѣi\x{0301}]+`)
	// Notes of the editions inside or after a text: [Дважды], [ЗРИ] …
	reBracket = regexp.MustCompile(`\[[^\]]*\]`)
	reHyphen  = regexp.MustCompile(`([а-яё])-\n([а-яё])`)
)

// edNorm reduces a word for matching: lower case, no stress, е for ё/ѣ,
// и for і (and the Latin i the PDFs use in мiръ).
func edNorm(w string) string {
	w = strings.ToLower(unstress(w))
	return strings.NewReplacer("ё", "е", "ѣ", "е", "і", "и", "i", "и", "й", "и").Replace(w)
}

// LoadEditions reads the editions under dir (dir/RussMN/*.txt …).
func LoadEditions(dir string) (*Editions, error) {
	ed := &Editions{index: map[uint64][]int{}}
	for _, d := range EditionDirs {
		files, err := filepath.Glob(filepath.Join(dir, d, "*.txt"))
		if err != nil {
			return nil, err
		}
		for _, f := range files {
			b, err := os.ReadFile(f)
			if err != nil {
				return nil, err
			}
			// Page breaks and words broken at the end of a line.
			text := strings.ReplaceAll(string(b), "\f", "\n")
			text = reHyphen.ReplaceAllString(text, "$1$2")
			fi := len(ed.texts)
			ed.texts = append(ed.texts, text)
			for _, m := range reEdWord.FindAllStringIndex(text, -1) {
				w := text[m[0]:m[1]]
				ed.toks = append(ed.toks, token{norm: edNorm(w), text: w, start: m[0], end: m[1], file: fi})
			}
		}
	}
	if len(ed.toks) == 0 {
		return nil, fmt.Errorf("%s: no civil-script editions (run scripts/extract-st-sergius.sh)", dir)
	}
	for i := 0; i+2 < len(ed.toks); i++ {
		h := trigram(ed.toks[i].norm, ed.toks[i+1].norm, ed.toks[i+2].norm)
		ed.index[h] = append(ed.index[h], i)
	}
	ed.nfiles = len(ed.texts)
	return ed, nil
}

func trigram(a, b, c string) uint64 {
	h := fnv.New64a()
	h.Write([]byte(a + " " + b + " " + c))
	return h.Sum64()
}

// match finds the converted text's words in the editions: the same words
// in the same order. Words may differ in spelling by two letters
// (Вечерняя / Вечерния, наша / нашя); up to one in twenty may differ
// more. The first and the last word must agree. It returns the index of
// the first token.
func (ed *Editions) match(words []string) (int, bool) {
	n := len(words)
	if n < 6 {
		return 0, false // too short to place
	}
	allowed := n / 20
	same := func(a, b string) bool { return a == b || editDistance(a, b) <= 2 && len([]rune(a)) > 3 }
	for k := 0; k+2 < n && k < 8; k++ {
		for _, p := range ed.index[trigram(words[k], words[k+1], words[k+2])] {
			start := p - k
			if start < 0 || start+n > len(ed.toks) || ed.toks[start].file != ed.toks[start+n-1].file {
				continue
			}
			if !same(ed.toks[start].norm, words[0]) || !same(ed.toks[start+n-1].norm, words[n-1]) {
				continue
			}
			miss := 0
			for i := 0; i < n && miss <= allowed; i++ {
				if !same(ed.toks[start+i].norm, words[i]) {
					miss++
				}
			}
			if miss <= allowed {
				return start, true
			}
		}
	}
	return 0, false
}

func editDistance(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev := make([]int, len(rb)+1)
	cur := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			c := 1
			if ra[i-1] == rb[j-1] {
				c = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+c)
		}
		prev, cur = cur, prev
	}
	return prev[len(rb)]
}

// Edition returns the text as the editions print it, with the stress of
// the converted text, or false when the editions do not have it.
func (ed *Editions) Edition(converted string) (string, bool) {
	if strings.Contains(converted, "\n") {
		return "", false // verses and paragraphs: keep the corpus layout
	}
	conv := reEdWord.FindAllString(converted, -1)
	words := make([]string, len(conv))
	for i, w := range conv {
		words[i] = edNorm(w)
	}
	start, ok := ed.match(words)
	if !ok {
		return "", false
	}
	first, last := ed.toks[start], ed.toks[start+len(words)-1]
	text := ed.texts[first.file]
	end := last.end
	for end < len(text) && strings.ContainsRune(".,:;!?»)…", rune(text[end])) {
		end++
	}
	span := text[first.start:end]
	if reBracket.MatchString(span) {
		return "", false
	}
	// The editions drop a drop-cap initial (Триодь, the alphabetical
	// stichera of St Andrew: «Яжестию» for «Тяжестию»): the corpus's letter.
	if loc := reEdWord.FindStringIndex(span); loc != nil {
		w := []rune(span[loc[0]:loc[1]])
		cw := []rune(words[0])
		if len(cw) == len(w)+1 && string(cw[1:]) == edNorm(string(w)) {
			init := []rune(conv[0])[0]
			w[0] = unicode.ToLower(w[0])
			span = span[:loc[0]] + string(init) + string(w) + span[loc[1]:]
		}
	}
	// Stress: from the converted word to the edition's, by the number of
	// the stressed vowel; every polysyllable must get one.
	var b strings.Builder
	pos, i := 0, 0
	for _, m := range reEdWord.FindAllStringIndex(span, -1) {
		b.WriteString(span[pos:m[0]])
		w := span[m[0]:m[1]]
		if i >= len(conv) {
			return "", false
		}
		cw := conv[i]
		i++
		w = strings.ReplaceAll(w, "i", "і") // мiръ: the editions' і, in Cyrillic
		switch {
		case vowelCount(w) <= 1:
		case stressIndex(cw) > 0 && vowelCount(w) == vowelCount(unstress(cw)):
			w = withStress(w, stressIndex(cw))
		default:
			return "", false
		}
		b.WriteString(w)
		pos = m[1]
	}
	b.WriteString(span[pos:])
	out := strings.Join(strings.Fields(b.String()), " ")
	if out == "" || !unicode.IsLetter([]rune(out)[0]) && []rune(out)[0] != '*' {
		return "", false
	}
	// A text the editions print within a longer one («…и́ныя молитвы: досто́йно
	// есть»): the corpus's capital.
	if r := []rune(out); unicode.IsLower(r[0]) {
		for _, c := range converted {
			if unicode.IsLetter(c) {
				if unicode.IsUpper(c) {
					r[0] = unicode.ToUpper(r[0])
					out = string(r)
				}
				break
			}
		}
	}
	return out, true
}

// Units returns the civil-script texts of the Slavonic units: from the
// editions where they have the text (ed may be nil), converted otherwise.
// The units are converted in parallel, in chunks kept in order.
func Units(cu []corpus.Unit, ed *Editions) (units []corpus.Unit, fromEditions int) {
	const chunk = 1000
	n := (len(cu) + chunk - 1) / chunk
	parts := make([][]corpus.Unit, n)
	counts := make([]int, n)
	par.For(n, func(i int) {
		parts[i], counts[i] = units1(cu[i*chunk:min((i+1)*chunk, len(cu))], ed)
	})
	for i := range parts {
		units = append(units, parts[i]...)
		fromEditions += counts[i]
	}
	return units, fromEditions
}

func units1(cu []corpus.Unit, ed *Editions) (units []corpus.Unit, fromEditions int) {
	for _, u := range cu {
		if u.Lang != "cu" || u.Body == "" {
			continue
		}
		body := Text(u.Body)
		src := ConvertedSource.ID
		// A text composed at import (a refrain) is in no edition.
		if gen, _ := u.Meta["generated"].(bool); ed != nil && !gen {
			if e, ok := ed.Edition(body); ok {
				body, src = e, EditionSource.ID
				fromEditions++
			}
		}
		units = append(units, corpus.Unit{ID: u.ID, Lang: Lang, Body: body, SourceID: src})
	}
	return units, fromEditions
}
