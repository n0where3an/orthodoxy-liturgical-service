package german

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"gopkg.in/yaml.v3"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/bible"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

// The liturgical beginnings (incipits) of the readings in German. Which one
// a reading takes is read off its Slavonic text («Во время оно», «Братие»…:
// the liturgical Apostle and Gospel print it at the first verse); the
// German formula is then joined to Luther's first verse by rules after the
// manner of Maltzew's translations («Zu jener Zeit zog Jesus hinauf…»,
// «Zu jener Zeit, da Jesus…»), or by hand (data/german/incipits.yaml) where
// the rules are not sure. Without either the reading starts with the verse.

// incipitKind: how a formula joins the verse.
type incipitKind int

const (
	// inverted: «In jener Zeit» + the verb first («ging Jesus…»).
	inverted incipitKind = iota
	// speech: «Der Herr sprach zu seinen Jüngern:» + the Lord's words.
	speech
	// vocative: «Brüder,» + the verse without its own address.
	vocative
)

type formula struct {
	slavonic string // the plain Slavonic beginning (hip.PlainString, lower case)
	german   string
	kind     incipitKind
	// address: the verse's own address, removed after a vocative.
	address *regexp.Regexp
}

var (
	// The verse's own address with the punctuation after it (group 1).
	reBrueder = regexp.MustCompile(`(?:^|,\s*)(?:(?:[Ll]iebe|[Ll]ieben|[Mm]eine(?:\s+lieben?)?)\s+)?Brüder\s*([,.!:;])\s*`)
	reSohn    = regexp.MustCompile(`(?:^|,\s*)(?:[Mm]ein\s+)?(?:lieber\s+)?Sohn(?:\s+(?:Timotheus|Titus))?\s*([,.!:;])\s*`)
	reLieben  = regexp.MustCompile(`(?:^|,\s*)(?:[Ii]hr|[Mm]eine)\s+Lieben\s*([,.!:;])\s*`)
)

// formulas, the longest Slavonic beginning first.
var formulas = []formula{
	{"рече гдсь ко пришедшым к нему иудеом", "Der Herr sprach zu den Juden, die zu ihm gekommen waren:", speech, nil},
	{"рече гдсь своим учеником", "Der Herr sprach zu seinen Jüngern:", speech, nil},
	{"рече гдсь притчу сию", "Der Herr sprach dieses Gleichnis:", speech, nil},
	{"рече гдсь", "Der Herr sprach:", speech, nil},
	{"во время оно", "In jener Zeit", inverted, nil},
	{"во дни оны", "In jenen Tagen", inverted, nil},
	{"братие", "Brüder,", vocative, reBrueder},
	{"чадо тимофее", "Mein Sohn Timotheus,", vocative, reSohn},
	{"сыне тимофее", "Mein Sohn Timotheus,", vocative, reSohn},
	{"чадо тите", "Mein Sohn Titus,", vocative, reSohn},
	{"возлюбленнии", "Geliebte,", vocative, reLieben},
}

// slavonicFormula: the formula a reading begins with, and whether its
// Slavonic beginning names Jesus (for «er» in Luther's verse).
func slavonicFormula(cu string) (*formula, bool) {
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
	for i := range formulas {
		f := &formulas[i]
		if strings.HasPrefix(plain, f.slavonic) {
			rest := strings.Fields(strings.TrimLeft(plain[len(f.slavonic):], " ,:"))
			jesus := false
			for k := 0; k < len(rest) && k < 4; k++ {
				jesus = jesus || strings.HasPrefix(rest[k], "иис")
			}
			return f, jesus
		}
	}
	return nil, false
}

// wordCase: which words of the Bible stand in lower case inside a sentence
// (verbs, pronouns, particles) and which capitalised (nouns, names).
type wordCase struct{ lower, upper map[string]bool }

func newWordCase(b bible.Bible) wordCase {
	wc := wordCase{lower: map[string]bool{}, upper: map[string]bool{}}
	for _, book := range b {
		for _, vs := range book {
			for _, t := range vs {
				ws := strings.Fields(t)
				for i, w := range ws {
					w = strings.Trim(w, ",.;:!?()“”„\"'")
					if i == 0 || w == "" || strings.ContainsAny(ws[i-1], ".!?:") {
						continue // a sentence's first word
					}
					r, _ := utf8.DecodeRuneInString(w)
					if unicode.IsUpper(r) {
						wc.upper[w] = true
					} else {
						wc.lower[w] = true
					}
				}
			}
		}
	}
	return wc
}

func bare(w string) string { return strings.Trim(w, ",.;:!?()“”„\"'") }

// verbLike: a word only ever written in lower case, not a particle.
func (wc wordCase) verbLike(w string) bool {
	w = bare(w)
	l := strings.ToLower(w)
	return wc.lower[l] && !particles[l]
}

// nounLike: a word written capitalised inside sentences.
func (wc wordCase) nounLike(w string) bool {
	w = bare(w)
	return w != "" && wc.upper[w] && !wc.lower[strings.ToLower(w)]
}

// lowerStart: the verse's first word in lower case, unless it is a noun.
func (wc wordCase) lowerStart(s string) string {
	if wc.nounLike(strings.SplitN(s, " ", 2)[0]) {
		return s
	}
	r, n := utf8.DecodeRuneInString(s)
	return string(unicode.ToLower(r)) + s[n:]
}

// particles: lower-case words that are not finite verbs.
var particles = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`aber nun also denn auch doch da und oder zu in im ins an am auf aus bei mit nach von vom vor zum zur
		über unter um durch gegen ohne für wider bis seit hin her nicht noch schon sehr wieder wohl dann so wie als wenn weil daß dass ob
		er sie es ihr ihm ihn ihnen wir uns euch ich mich mir du dich dir sich der die das den dem des ein eine einen einem einer eines
		sein seine seinen seinem seiner ihre ihren ihrem ihrer mein meine dein deine unser unsere euer eure alle allen aller etliche
		viele einer welche welcher welches dieser diese dieses jener jene selbst zween zwei drei gen siehe abermal alsbald heute`) {
		particles[w] = true
	}
}

var (
	speechVerb  = regexp.MustCompile(`\b(sprach|spricht|sagte|sagt|sagen|redete|antwortete|lehrte|rief|hob an|sagete)\b`)
	subordinate = map[string]bool{"Als": true, "Nachdem": true, "Wie": true, "Indem": true, "Da": true, "Wenn": true}
	adverbs     = map[string]bool{"Da": true, "Danach": true, "Darnach": true, "Darauf": true, "Hernach": true, "Nun": true}
	determiners = map[string]bool{"der": true, "die": true, "das": true, "ein": true, "eine": true, "einer": true, "etliche": true,
		"viele": true, "seine": true, "zween": true, "zwei": true}
	pronouns = map[string]bool{"er": true, "sie": true}
)

// joinIncipit joins formula f to Luther's first verse t; ok is false where
// the rules are not sure.
func joinIncipit(f *formula, jesus bool, t string, wc wordCase) (string, bool) {
	s, ok := joinIncipitRaw(f, jesus, t, wc)
	if !ok || f.kind != inverted {
		return s, ok
	}
	// «In jener Zeit forderte Jesus aber…»: the link to what went before goes;
	// «ging er aus» where the Slavonic names Jesus: «ging Jesus aus».
	head := strings.TrimPrefix(s, f.german)
	head = strings.TrimPrefix(head, ",")
	head = dropParticle(strings.TrimSpace(head), 4)
	if jesus {
		ws := strings.Fields(head)
		for i := 0; i < len(ws) && i < 3; i++ {
			if ws[i] == "er" {
				ws[i] = "Jesus"
				break
			}
		}
		head = strings.Join(ws, " ")
	}
	if strings.HasPrefix(s, f.german+",") {
		return f.german + ", " + head, true
	}
	return f.german + " " + head, true
}

func joinIncipitRaw(f *formula, jesus bool, t string, wc wordCase) (string, bool) {
	t = strings.TrimSpace(t)
	if r, _ := utf8.DecodeRuneInString(t); t == "" || unicode.IsLower(r) {
		return "", false // the verse goes on with a sentence begun before it
	}
	switch f.kind {
	case vocative:
		s := t
		if loc := f.address.FindStringSubmatchIndex(t); loc != nil {
			p, m := t[loc[2]:loc[3]], t[loc[0]:loc[1]]
			after := strings.Fields(t[loc[1]:] + " ")
			rep := ""
			switch {
			case p != ",": // «…, liebe Brüder.»: the sentence's end stays
				rep = p + " "
			case strings.HasPrefix(m, ",") && (len(after) == 0 || clauseStart[strings.ToLower(after[0])]):
				// the verse's end (its sentence goes on in the next) or a clause
				rep = ", " // «bitten wir euch, liebe Brüder, daß…»
			case strings.HasPrefix(m, ","):
				rep = " "
			}
			s = t[:loc[0]] + rep + t[loc[1]:]
		}
		s = strings.Join(strings.Fields(s), " ")
		s = strings.Replace(s, " .", ".", 1)
		for _, c := range []string{"Und ", "und ", "Aber ", "Denn ", "denn "} {
			s = strings.TrimPrefix(s, c)
		}
		if s == "" {
			return "", false
		}
		return f.german + " " + dropParticle(wc.lowerStart(s), 4), true
	case speech:
		head := t
		if len(head) > 160 {
			head = head[:160]
		}
		if i := strings.Index(head, ":"); i >= 0 && speechVerb.MatchString(head[:i]) {
			words := strings.TrimLeft(strings.TrimSpace(t[i+1:]), "“„\"")
			if words == "" {
				return f.german, true // the words begin with the next verse
			}
			return f.german + " " + upperFirst(strings.TrimPrefix(words, "Denn ")), true
		}
		first := bare(strings.Fields(t)[0])
		if first == "Und" || first == "Da" || first == "Es" || first == "Jesus" || wc.nounLike(first) && first != "Gott" {
			return "", false // narrative, not the Lord's words
		}
		return f.german + " " + upperFirst(strings.TrimPrefix(t, "Denn ")), true
	}
	// inverted
	ws := strings.Fields(t)
	if bare(ws[0]) == "Und" {
		ws = ws[1:]
	}
	if len(ws) < 3 {
		return "", false
	}
	join := func(parts ...string) string { return strings.Join(parts, " ") }
	rest := func(i int) string { return strings.Join(ws[i:], " ") }
	// A time the beginning already says: «Des andern Tages stand Johannes…»
	// → «In jener Zeit stand Johannes…».
	for _, p := range timePhrases {
		pw := strings.Fields(p)
		if len(ws) > len(pw)+1 && strings.Join(ws[:len(pw)], " ") == p && wc.verbLike(ws[len(pw)]) {
			return join(f.german, dropParticle(rest(len(pw)), 4)), true
		}
	}
	w0 := bare(ws[0])
	switch {
	case strings.EqualFold(w0, "es") && wc.verbLike(ws[1]):
		// «Es begab sich…» → «In jener Zeit begab es sich…»; «Es war
		// ein Mensch» → «In jener Zeit war ein Mensch».
		if v := bare(ws[1]); v == "begab" || v == "geschah" || v == "trug" {
			return join(f.german, dropTime(dropParticle(join(ws[1], "es", rest(2)), 4))), true
		}
		return join(f.german, dropParticle(rest(1), 3)), true
	case adverbs[upperFirst(w0)] && ws[0] == bare(ws[0]) && wc.verbLike(ws[1]):
		// «Da ging Jesus…» → «In jener Zeit ging Jesus…»
		return join(f.german, dropParticle(rest(1), 4)), true
	case subordinate[upperFirst(w0)] && ws[0] == bare(ws[0]):
		// «Als Jesus… sah, …» → «In jener Zeit, als Jesus… sah, …»
		clause := rest(1)
		if jesus && pronouns[bare(ws[1])] && bare(ws[1]) == "er" {
			clause = "Jesus" + strings.TrimPrefix(clause, "er")
		}
		if strings.HasPrefix(clause, "aber ") || strings.HasPrefix(clause, "nun ") {
			clause = clause[strings.Index(clause, " ")+1:]
		}
		return f.german + ", " + strings.ToLower(w0) + " " + dropParticle(clause, 3), true
	}
	// Subject, verb → verb, subject.
	n := 0 // the subject's words
	switch {
	case determiners[strings.ToLower(w0)]:
		for k := 1; k < len(ws) && k < 4; k++ {
			if ws[k] != bare(ws[k]) {
				return "", false
			}
			if wc.nounLike(ws[k]) {
				n = k + 1
				break
			}
		}
	case pronouns[strings.ToLower(w0)] && ws[0] == bare(ws[0]):
		if strings.ToLower(w0) != "er" || !jesus {
			return "", false
		}
		ws[0], n = "Jesus", 1
	case wc.nounLike(w0) && ws[0] == bare(ws[0]):
		n = 1
	}
	if n == 0 || n >= len(ws) {
		return "", false
	}
	v := n
	if p := strings.ToLower(bare(ws[v])); (p == "aber" || p == "nun" || p == "also") && ws[v] == bare(ws[v]) {
		v++
	}
	if v >= len(ws) || !wc.verbLike(ws[v]) {
		return "", false
	}
	subject := strings.Join(ws[:n], " ")
	if determiners[strings.ToLower(w0)] {
		subject = strings.ToLower(subject[:1]) + subject[1:]
	}
	verb := ws[v]
	if verb != bare(verb) { // «Jesus sprach:» — the subject goes before the mark
		mark := verb[len(bare(verb)):]
		return join(f.german, bare(verb), subject+mark, rest(v+1)), true
	}
	return join(f.german, verb, subject, rest(v+1)), true
}

// Incipits is data/german/incipits.yaml: the beginnings written by hand,
// by the reading's first verse («LUK 8:26»): text replaces the first verse
// with the formula; none keeps the verse as it is.
type Incipits struct {
	Verses map[string]struct {
		Text string `yaml:"text"`
		None bool   `yaml:"none"`
	} `yaml:"verses"`
}

// LoadIncipits reads data/german/incipits.yaml (a missing file: none).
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
	Luther   string // Luther's first verse
	Readings []string
}

func upperFirst(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r)) + s[n:]
}

// WriteIncipitTodo writes the worklist in the form of
// data/german/incipits.yaml: each entry's text is to be written (with the
// formula), or none: true set.
func WriteIncipitTodo(path string, todos []IncipitTodo) error {
	var b strings.Builder
	b.WriteString("# The readings whose German beginning the rules could not join to Luther's\n")
	b.WriteString("# first verse (internal/german/incipit.go). Write text (the formula and the\n")
	b.WriteString("# verse, joined) or set none: true, and move the entry to\n")
	b.WriteString("# data/german/incipits.yaml. Written by `liturgy-admin import`.\n")
	fmt.Fprintf(&b, "# %d entries.\nverses:\n", len(todos))
	q := func(s string) string { out, _ := yaml.Marshal(s); return strings.TrimSpace(string(out)) }
	for _, t := range todos {
		fmt.Fprintf(&b, "  # %s | %s\n  # Luther: %s\n  # %s\n", t.Formula, t.Slavonic, t.Luther, strings.Join(t.Readings, ", "))
		fmt.Fprintf(&b, "  %s:\n    text: \"\"\n", q(t.Verse))
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// clauseStart: the words that begin a subordinate clause (a comma before
// them stays when the address between is dropped).
var clauseStart = map[string]bool{"daß": true, "dass": true, "wie": true, "wenn": true, "weil": true, "ob": true,
	"damit": true, "auf": true, "so": true, "als": true, "der": true, "die": true, "das": true, "welche": true, "welcher": true}

// dropParticle drops the first «aber» or «nun» among the first n words of
// s: the liturgical beginning takes the place of the link to what went
// before («Es begab sich aber» → «… begab es sich»).
func dropParticle(s string, n int) string {
	ws := strings.Fields(s)
	for i := 1; i < len(ws) && i < n; i++ {
		if ws[i] == "aber" || ws[i] == "nun" || ws[i] == "aber," || ws[i] == "nun," {
			if strings.HasSuffix(ws[i], ",") {
				ws[i-1] += ","
			}
			return strings.Join(append(ws[:i:i], ws[i+1:]...), " ")
		}
	}
	return s
}

// dropTime drops the time already said by the beginning: «In jener Zeit
// begab es sich zu der Zeit, daß…» → «… begab es sich, daß…».
func dropTime(s string) string {
	for _, t := range []string{" zu der Zeit", " zur selben Zeit", " in denselben Tagen", " in den Tagen", " zu derselben Zeit"} {
		if i := strings.Index(s, t); i >= 0 && i < 60 {
			return s[:i] + s[i+len(t):]
		}
	}
	return s
}

// timePhrases: the beginnings of verses that the liturgical «In jener
// Zeit» replaces (the Slavonic drops them too).
var timePhrases = []string{"Des andern Tages", "Am andern Tage", "Am andern Tag", "Zu der Zeit", "Zu derselben Zeit",
	"Zur selben Zeit", "In der Zeit", "Um die Zeit", "Um dieselbe Zeit", "In diesen Tagen", "In den Tagen", "In denselben Tagen",
	"Nach diesem", "Danach", "Darnach", "Hernach", "Darauf"}
