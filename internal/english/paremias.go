package english

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"gopkg.in/yaml.v3"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/bible"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/lection"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/psalmverse"
)

// ParemiaFile is data/english/paremias.yaml: what the readings of vespers, of
// the sixth hour in Lent and of the Royal Hours are in English.
type ParemiaFile struct {
	Corrections lection.Corrections `yaml:"corrections"` // of Brenton's verses («Job 1:1»)
	Readings    []Paremia           `yaml:"readings"`
}

// Paremia is one reading. It has one of Lambertsen (a file of the Menaion,
// with the first words of the reading), Brenton (a book, with the verses) and
// KJV (a reference of the lectionary).
type Paremia struct {
	Ref   string   `yaml:"ref"`   // in the Slavonic Bible
	Units []string `yaml:"units"` // a unit of every Slavonic wording of it

	Lambertsen string            `yaml:"lambertsen"`
	Begins     string            `yaml:"begins"`
	Replace    map[string]string `yaml:"replace"` // misprints: from → to

	Brenton string       `yaml:"brenton"`
	Verses  []VersePiece `yaml:"verses"`

	KJV string `yaml:"kjv"`
}

// VersePiece: a range of verses («1:1-13», «6:9-7:5»), or a verse with the
// words of it that are read.
type VersePiece struct {
	Range bible.Range
	Words string
}

var reVerseRange = regexp.MustCompile(`^(\d+):(\d+)(?:-(?:(\d+):)?(\d+))?$`)

// UnmarshalYAML reads "1:1-13" or "1:1": "words".
func (p *VersePiece) UnmarshalYAML(n *yaml.Node) error {
	ref := n.Value
	if n.Kind == yaml.MappingNode && len(n.Content) == 2 {
		ref, p.Words = n.Content[0].Value, n.Content[1].Value
	}
	m := reVerseRange.FindStringSubmatch(ref)
	if m == nil || p.Words != "" && m[4] != "" {
		return fmt.Errorf("line %d: bad verses %q", n.Line, ref)
	}
	num := func(s string, dflt int) int {
		if s == "" {
			return dflt
		}
		v, _ := strconv.Atoi(s)
		return v
	}
	r := &p.Range
	r.FromChapter, r.FromVerse = num(m[1], 0), num(m[2], 0)
	r.ToChapter, r.ToVerse = num(m[3], r.FromChapter), num(m[4], r.FromVerse)
	return nil
}

// LoadParemias reads data/english/paremias.yaml.
func LoadParemias(path string) (*ParemiaFile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var f ParemiaFile
	if err := yaml.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if err := f.Corrections.Check(); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	for _, r := range f.Readings {
		n := 0
		for _, s := range []string{r.Lambertsen, r.Brenton, r.KJV} {
			if s != "" {
				n++
			}
		}
		if n != 1 || len(r.Units) == 0 || (r.Lambertsen != "") != (r.Begins != "") || (r.Brenton != "") != (len(r.Verses) > 0) {
			return nil, fmt.Errorf("%s: %s: units and one of lambertsen (with begins), brenton (with verses), kjv required", path, r.Ref)
		}
	}
	return &f, nil
}

// ParemiaTexts are what the readings are taken from; a nil Bible and an empty
// directory leave their readings without English.
type ParemiaTexts struct {
	Lambertsen string      // the checkout of english-md
	Brenton    bible.Bible // LoadBrenton
	KJV        bible.Bible // LoadKJV, corrected
	Incipits   *lection.Incipits
}

// paremiaUnit: the units of the readings (not their titles).
var paremiaUnit = regexp.MustCompile(`(\.paremia\.\d+(\.cont)?|\.reading(\.\d+)?|\.matins\.paremia)$`)

// Units: the English of the readings of the corpus and of their titles
// («Прⷪ҇ро́чества и҆са́їина чте́нїе»). A reading is known by its Slavonic words,
// so one entry serves every service that has it.
func (f *ParemiaFile) Units(units []corpus.Unit, src ParemiaTexts) ([]corpus.Unit, []string) {
	warnings := f.Corrections.Apply(src.Brenton, "Brenton")
	body := map[string]string{}
	for _, u := range units {
		body[u.ID] = u.Body
	}
	type text struct{ body, source string }
	byWords := map[string]text{}
	var kjv []corpus.Unit // the readings of the lectionary, with their references
	for i := range f.Readings {
		r := &f.Readings[i]
		var t, source string
		var err error
		switch {
		case r.KJV != "":
			for _, id := range r.Units {
				kjv = append(kjv, corpus.Unit{ID: id, Body: body[id], Meta: map[string]any{"ref": r.KJV}})
			}
			continue
		case r.Lambertsen != "" && src.Lambertsen != "":
			t, err = r.lambertsen(src.Lambertsen)
			source = lambertsenSource
		case r.Brenton != "" && src.Brenton != nil:
			t, err = r.brenton(src.Brenton)
			source = BrentonSource.ID
		default:
			continue
		}
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("paremia %s (en): %v", r.Ref, err))
			continue
		}
		for _, id := range r.Units {
			if body[id] == "" {
				warnings = append(warnings, fmt.Sprintf("paremia %s (en): no unit %s", r.Ref, id))
				continue
			}
			byWords[paremiaKey(body[id])] = text{beginParemia(body[id], t), source}
		}
	}
	if src.KJV != nil {
		en, w, todo := KJVReadings(src.KJV, kjv, src.Incipits)
		warnings = append(warnings, w...)
		for _, t := range todo {
			warnings = append(warnings, fmt.Sprintf("%s (en): the beginning %q is to be written in data/english/incipits.yaml (%s)", t.Readings[0], t.Formula, t.Verse))
		}
		for _, u := range en {
			byWords[paremiaKey(body[u.ID])] = text{lection.UpperFirst(reParemiaLink.ReplaceAllString(u.Body, "")), u.SourceID}
		}
	}
	keys := slices.Sorted(maps.Keys(byWords))
	var out []corpus.Unit
	for _, u := range units {
		id, isTitle := strings.CutSuffix(u.ID, ".title")
		if !paremiaUnit.MatchString(id) || u.Body == "" {
			continue
		}
		if isTitle {
			if t, source := paremiaTitle(u.Body); t != "" {
				out = append(out, corpus.Unit{ID: u.ID, Lang: "en", Body: t, SourceID: source})
			}
			continue
		}
		t := byWords[paremiaKey(u.Body)]
		if t.body == "" {
			t = byWords[nearestParemia(paremiaKey(u.Body), keys)]
		}
		if t.body != "" {
			out = append(out, corpus.Unit{ID: u.ID, Lang: "en", Body: t.body, SourceID: t.source})
		} else if src.Lambertsen != "" && src.Brenton != nil && src.KJV != nil {
			warnings = append(warnings, fmt.Sprintf("%s: no English reading: add it to data/english/paremias.yaml", u.ID))
		}
	}
	return out, warnings
}

var reChapterNote = regexp.MustCompile(`\[[^\]]*\]`)

// paremiaKey: the words of a Slavonic reading, without «[Глава̀ г҃]».
func paremiaKey(cu string) string {
	return psalmverse.Key(reChapterNote.ReplaceAllString(cu, " "))
}

// nearestParemia: the reading of keys that differs from key only in the
// spelling of a few words («дꙋ́ши» «дꙋ́шы», «млⷭ҇ть» «ми́лость», «ꙗ҆зы̑къ»
// «ꙗ҆зы́кѡвъ»): one of forty at most, the others being the same in the same
// order. "" when there is none.
func nearestParemia(key string, keys []string) string {
	words := strings.Fields(key)
	best, fewest := "", len(words)/40+1
	for _, k := range keys {
		other := strings.Fields(k)
		if len(other) != len(words) {
			continue
		}
		n := 0
		for i, w := range words {
			if w == other[i] {
				continue
			}
			if n++; n >= fewest || !spelledAlike(w, other[i]) {
				n = fewest
				break
			}
		}
		if n < fewest {
			best, fewest = k, n
		}
	}
	return best
}

// spelledAlike: an abbreviation, or the same word with another ending.
func spelledAlike(a, b string) bool {
	ra, rb := []rune(a), []rune(b)
	return psalmverse.SameWord(a, b) || len(ra) >= 4 && len(rb) >= 4 && string(ra[:4]) == string(rb[:4])
}

// brenton: the verses of the reading.
func (r *Paremia) brenton(b bible.Bible) (string, error) {
	var parts []string
	for _, p := range r.Verses {
		t := p.Words
		if t == "" {
			var err error
			if t, err = brentonRange(b[r.Brenton], p.Range); err != nil {
				return "", fmt.Errorf("%s %w", r.Brenton, err)
			}
		} else if _, ok := b[r.Brenton][p.Range.FromChapter][p.Range.FromVerse]; !ok {
			return "", fmt.Errorf("%s: no verse %d:%d", r.Brenton, p.Range.FromChapter, p.Range.FromVerse)
		}
		// A sentence cut short before another.
		if n := len(parts); n > 0 {
			if c, _ := utf8.DecodeRuneInString(t); unicode.IsUpper(c) {
				if e := strings.TrimRight(parts[n-1], ",;"); e != parts[n-1] {
					parts[n-1] = e + "."
				}
			}
		}
		parts = append(parts, t)
	}
	return strings.Join(parts, " "), nil
}

func brentonRange(book map[int]map[int]string, r bible.Range) (string, error) {
	var out []string
	ch, v := r.FromChapter, r.FromVerse
	for ch < r.ToChapter || ch == r.ToChapter && v <= r.ToVerse {
		t, ok := book[ch][v]
		if !ok {
			if ch < r.ToChapter && v > 1 {
				ch, v = ch+1, 1
				continue
			}
			return "", fmt.Errorf("no verse %d:%d", ch, v)
		}
		if t != "" {
			out = append(out, t)
		}
		v++
	}
	return strings.Join(out, " "), nil
}

var reMDClass = regexp.MustCompile(`\{\{[^}]*\}\}`)

// lambertsen: the paragraph of the Menaion that begins with r.Begins.
func (r *Paremia) lambertsen(root string) (string, error) {
	data, err := os.ReadFile(filepath.Join(root, r.Lambertsen))
	if err != nil {
		return "", err
	}
	for p := range strings.SplitSeq(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n\n") {
		p = strings.TrimSpace(reSpaces.ReplaceAllString(reMDClass.ReplaceAllString(p, ""), " "))
		if !strings.HasPrefix(p, r.Begins) {
			continue
		}
		p = strings.NewReplacer(`\`, "", "*", "", "[", "", "]", "").Replace(p)
		for from, to := range r.Replace {
			if !strings.Contains(p, from) {
				return "", fmt.Errorf("%s: %q is not in it", r.Lambertsen, from)
			}
			p = strings.ReplaceAll(p, from, to)
		}
		return p, nil
	}
	return "", fmt.Errorf("%s: no reading begins %q", r.Lambertsen, r.Begins)
}

// The beginnings a Slavonic reading may have or not before the same verses.
var paremiaOpenings = []struct {
	slavonic *regexp.Regexp // hip.PlainString, lower case
	english  string
	has      *regexp.Regexp
	speech   bool // the Lord's words follow
}{
	{regexp.MustCompile(`^(?:тако|сице|сия) гл[аго]*лет г`), "Thus saith the Lord:", regexp.MustCompile(`^Thus saith the Lord(:|\b)`), true},
	{regexp.MustCompile(`^во (?:дни оны|днех онех)`), "In those days,", regexp.MustCompile(`^(?:(?:And )?[Ii]t came to pass )?[Ii]n those days,?`), false},
	{regexp.MustCompile(`^братие`), "Brethren:", regexp.MustCompile(`^(?:My (?:beloved )?b|B)rethren[:,]`), true},
	{regexp.MustCompile(`^возлюбленнии`), "Beloved:", regexp.MustCompile(`^(?:My b|B)eloved[:,]`), true},
}

// reParemiaLink: the link to what goes before in the Bible, which a reading
// begins without (the Slavonic drops it too).
var reParemiaLink = regexp.MustCompile(`^(?:And|But|For|Therefore|Now therefore|Now)\b,?\s+`)

// reBeforeSong: «…and said:», after which the song is sung.
var reBeforeSong = regexp.MustCompile(`(?:said|saying):$`)

// beginParemia: the English text with the beginning of the Slavonic reading
// (cu), and the end of a whole one.
func beginParemia(cu, en string) string {
	plain := strings.ToLower(strings.Join(strings.Fields(hip.PlainString(reChapterNote.ReplaceAllString(cu, " "))), " "))
	en = lection.UpperFirst(reParemiaLink.ReplaceAllString(en, ""))
	for _, o := range paremiaOpenings {
		in, has := o.slavonic.MatchString(plain), o.has.FindString(en)
		switch {
		case in && has == "" && o.speech:
			en = o.english + " " + en
		case in && has == "":
			en = o.english + " " + en
		case !in && strings.HasSuffix(has, ":"):
			en = strings.TrimSpace(en[len(has):])
			// The quotation the opening introduced.
			if t, ok := strings.CutPrefix(en, "“"); ok && !strings.Contains(strings.TrimSuffix(t, "”"), "”") {
				en = strings.TrimSuffix(t, "”")
			}
			en = lection.UpperFirst(en)
		}
	}
	switch open, closed := strings.Count(en, "“"), strings.Count(en, "”"); {
	case closed == open+1 && strings.HasSuffix(en, "”"): // of a speech begun before the reading
		en = strings.TrimSuffix(en, "”")
	case open == closed+1: // of a speech that goes on after it
		en = strings.TrimRight(en, " ,;:")
		if !strings.ContainsAny(en[len(en)-1:], ".!?") {
			en += "."
		}
		en += "”"
	}
	if strings.HasSuffix(en, "”") || reBeforeSong.MatchString(en) {
		return en
	}
	return lection.Sentence(en)
}

// paremiaTitles: a word of the Slavonic title (plain, lower case) → the book; of
// the New Testament (from the Acts on) its name in the lectionary (kjvBooks),
// or its title when the Slavonic does not tell which epistle.
var paremiaTitles = []struct{ slavonic, english string }{
	{"быти", "Genesis"}, {"исход", "Exodus"}, {"числ", "Numbers"}, {"втора", "Deuteronomy"},
	{"исуса наи", "Joshua, the son of Nun"}, {"иисуса наи", "Joshua, the son of Nun"}, {"иисуса нав", "Joshua, the son of Nun"}, {"исуса нав", "Joshua, the son of Nun"},
	{"суд", "Judges"}, {"царств трет", "the Third Book of Kings"}, {"царств четв", "the Fourth Book of Kings"},
	{"иова", "Job"}, {"притч", "Proverbs"},
	{"премудрости иисуса", "the Wisdom of Jesus, the son of Sirach"}, {"премудрости исуса", "the Wisdom of Jesus, the son of Sirach"},
	{"премудрости", "the Wisdom of Solomon"},
	{"исаи", "the Prophecy of Isaiah"}, {"иереми", "the Prophecy of Jeremiah"}, {"варух", "the Prophecy of Baruch"},
	{"иезеки", "the Prophecy of Ezekiel"}, {"дании", "the Prophecy of Daniel"}, {"иоил", "the Prophecy of Joel"}, {"ионин", "the Prophecy of Jonah"},
	{"михе", "the Prophecy of Micah"}, {"софон", "the Prophecy of Zephaniah"}, {"захари", "the Prophecy of Zechariah"}, {"малахи", "the Prophecy of Malachi"},
	{"деян", "Acts"}, {"галат", "Gal"}, {"римлян", "Rom"}, {"к титу", "Tit"}, {"евре", "Heb"}, {"еире", "Heb"}, {"еѵре", "Heb"},
	{"петров", "the Catholic Epistle of the holy Apostle Peter"}, {"иаковл", "Jas"},
	{"иоаннов", "the Catholic Epistle of the holy Apostle John"}, {"иудин", "Jude"},
	{"матфе", "Mt"}, {"марк", "Mk"}, {"лук", "Lk"}, {"иоанна", "Jn"},
}

// newTestament: where the New Testament begins in paremiaTitles.
var newTestament = slices.IndexFunc(paremiaTitles, func(t struct{ slavonic, english string }) bool { return t.slavonic == "деян" })

// paremiaTitle: «Бытїѧ̀ чте́нїе.» → «The reading from Genesis.»; "" where the
// book is not known. (Its source is the Bible the book is quoted from.)
func paremiaTitle(cu string) (title, source string) {
	p := strings.NewReplacer("ѐ", "е", "ѝ", "и", "й", "и").Replace(strings.ToLower(hip.PlainString(cu)))
	if !strings.Contains(p, "чтени") {
		return "", ""
	}
	i := slices.IndexFunc(paremiaTitles, func(t struct{ slavonic, english string }) bool { return strings.Contains(p, t.slavonic) })
	if i < 0 {
		return "", ""
	}
	if b, ok := kjvBooks[paremiaTitles[i].english]; ok {
		return b.Announce, KJVSource.ID
	}
	source = BrentonSource.ID
	if i >= newTestament {
		source = KJVSource.ID
	}
	return "The reading from " + paremiaTitles[i].english + ".", source
}
