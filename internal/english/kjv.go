package english

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"gopkg.in/yaml.v3"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/bible"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/lection"
)

// KJVSource: the English readings of the Apostle and the Gospel.
var KJVSource = corpus.Source{
	ID:      "en.kjv",
	Title:   "King James Version",
	URL:     "https://github.com/typiconman/ponomar",
	License: "public-domain",
	Note: "The New Testament as Ponomar has it (languages/en/bible/kjv, the Orthodox verse numbering); " +
		"corrected by data/english/kjv.yaml (the Church's «elders» are presbyters); " +
		"the verses of each reading joined, with its liturgical beginning.",
}

// kjvFiles: USFM book code -> file of Ponomar's Bible (without .text).
var kjvFiles = map[string]string{
	"MAT": "Mt", "MRK": "Mk", "LUK": "Lk", "JHN": "Jn", "ACT": "Acts",
	"JAS": "Jas", "1PE": "I_Pet", "2PE": "II_Pet", "1JN": "I_Jn", "2JN": "II_Jn", "3JN": "III_Jn", "JUD": "Jude",
	"ROM": "Rom", "1CO": "I_Cor", "2CO": "II_Cor", "GAL": "Gal", "EPH": "Eph", "PHP": "Philip", "COL": "Col",
	"1TH": "I_Thess", "2TH": "II_Thess", "1TI": "I_Tim", "2TI": "II_Tim", "TIT": "Tit", "PHM": "Philemon", "HEB": "Heb",
}

// kjvBooks: the lectionary's book codes (orthlib) -> USFM, with the English
// announcement.
var kjvBooks = map[string]lection.Book{}

func init() {
	add := func(ref, code, announce string) {
		kjvBooks[ref] = lection.Book{Code: code, Announce: "The reading from the " + announce + "."}
	}
	add("Mt", "MAT", "Holy Gospel according to Matthew")
	add("Mk", "MRK", "Holy Gospel according to Mark")
	add("Lk", "LUK", "Holy Gospel according to Luke")
	add("Jn", "JHN", "Holy Gospel according to John")
	add("Acts", "ACT", "Acts of the Holy Apostles")
	add("Jas", "JAS", "Catholic Epistle of the holy Apostle James")
	add("I Pet", "1PE", "First Catholic Epistle of the holy Apostle Peter")
	add("II Pet", "2PE", "Second Catholic Epistle of the holy Apostle Peter")
	add("I Jn", "1JN", "First Catholic Epistle of the holy Apostle John")
	add("II Jn", "2JN", "Second Catholic Epistle of the holy Apostle John")
	add("III Jn", "3JN", "Third Catholic Epistle of the holy Apostle John")
	add("Jude", "JUD", "Catholic Epistle of the holy Apostle Jude")
	const paul = "pistle of the holy Apostle Paul to "
	add("Rom", "ROM", "E"+paul+"the Romans")
	add("I Cor", "1CO", "First E"+paul+"the Corinthians")
	add("II Cor", "2CO", "Second E"+paul+"the Corinthians")
	add("Gal", "GAL", "E"+paul+"the Galatians")
	add("Eph", "EPH", "E"+paul+"the Ephesians")
	add("Phil", "PHP", "E"+paul+"the Philippians")
	add("Philip", "PHP", "E"+paul+"the Philippians")
	add("Col", "COL", "E"+paul+"the Colossians")
	add("I Thess", "1TH", "First E"+paul+"the Thessalonians")
	add("II Thess", "2TH", "Second E"+paul+"the Thessalonians")
	add("I Tim", "1TI", "First E"+paul+"Timothy")
	add("II Tim", "2TI", "Second E"+paul+"Timothy")
	add("Tit", "TIT", "E"+paul+"Titus")
	add("Philem", "PHM", "E"+paul+"Philemon")
	add("Heb", "HEB", "E"+paul+"the Hebrews")
}

var (
	// Ponomar's marks of the readings within the verses: «** (12) Tuesday:
	// "In those days, …" **», «*(End for …)*», «*(Skip …)*», «(12)».
	reKJVMark   = regexp.MustCompile(`\*\*.*?\*\*`)
	reKJVRubric = regexp.MustCompile(`\*\s*\([^()]*(?:\([^()]*\)[^()]*)*\)\s*\*?`)
	reKJVNumber = regexp.MustCompile(`\(\d+[^()]*\)`)
)

// cleanKJV drops Ponomar's marks from a verse.
func cleanKJV(t string) string {
	for _, re := range []*regexp.Regexp{reKJVMark, reKJVRubric, reKJVNumber} {
		t = re.ReplaceAllString(t, " ")
	}
	t = strings.Join(strings.Fields(t), " ")
	t = strings.ReplaceAll(t, " ,", ",")
	// «LORD» (the divine Name, and the angel of the Lord) as elsewhere; «THERE
	// was» at the head of a chapter.
	t = strings.ReplaceAll(t, "LORD", "Lord")
	return strings.Replace(t, "THERE was", "There was", 1)
}

// LoadKJV reads the New Testament of Ponomar's KJV (languages/en/bible/kjv):
// one file a book, «#chapter» and «verse|text» lines.
func LoadKJV(dir string) (bible.Bible, error) {
	b := bible.Bible{}
	for code, name := range kjvFiles {
		chapters, err := loadBook(filepath.Join(dir, name+".text"), cleanKJV)
		if err != nil {
			return nil, err
		}
		b[code] = chapters
	}
	return b, nil
}

// loadBook reads a book of Ponomar's Bibles, each verse passed through clean.
func loadBook(file string, clean func(string) string) (map[int]map[int]string, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	out := map[int]map[int]string{}
	chapter := 0
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		line := strings.TrimSpace(strings.TrimPrefix(sc.Text(), "\ufeff"))
		if n, ok := strings.CutPrefix(line, "#"); ok {
			if chapter, err = strconv.Atoi(strings.TrimSpace(n)); err != nil {
				return nil, fmt.Errorf("%s: chapter %q", file, line)
			}
			out[chapter] = map[int]string{}
			continue
		}
		n, text, ok := strings.Cut(line, "|")
		verse, err := strconv.Atoi(strings.TrimSpace(n))
		if !ok || err != nil || chapter == 0 {
			continue
		}
		out[chapter][verse] = clean(text)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("%s: no chapters", file)
	}
	return out, sc.Err()
}

// LoadKJVCorrections reads data/english/kjv.yaml.
func LoadKJVCorrections(path string) (lection.Corrections, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var c struct {
		Verses lection.Corrections `yaml:"verses"`
	}
	if err := yaml.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if err := c.Verses.Check(); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return c.Verses, nil
}

// KJVReadings: the English text of the readings of the corpus
// (lection.Translation), and the beginnings still to be written by hand.
func KJVReadings(b bible.Bible, units []corpus.Unit, inc *lection.Incipits) ([]corpus.Unit, []string, []lection.IncipitTodo) {
	lower := lowerWords(b)
	tr := lection.Translation{Bible: b, Lang: "en", SourceID: KJVSource.ID, Books: kjvBooks, Incipits: inc,
		Formulas: kjvFormulas,
		Join: func(o *lection.Opening, jesus bool, verse string) (string, bool) {
			return joinKJV(o, jesus, verse, lower)
		},
		Speech: kjvSpeech,
	}
	return tr.Readings(units)
}

// kjvFormulas: the beginnings of the readings in English.
var kjvFormulas = map[string]string{
	lection.ToJews:      "The Lord said unto the Jews that came to him:",
	lection.ToDisciples: "The Lord said unto his disciples:",
	lection.Parable:     "The Lord spake this parable:",
	lection.Lord:        "The Lord said:",
	lection.ThatTime:    "At that time,",
	lection.ThoseDays:   "In those days,",
	lection.Brethren:    "Brethren,",
	lection.Timothy:     "My son Timothy,",
	lection.SonTimothy:  "My son Timothy,",
	lection.Titus:       "My son Titus,",
	lection.Beloved:     "Beloved,",
}

// lowerWords: the words the Bible writes in lower case somewhere.
func lowerWords(b bible.Bible) map[string]bool {
	out := map[string]bool{}
	for _, book := range b {
		for _, vs := range book {
			for _, t := range vs {
				for _, w := range strings.Fields(t) {
					if r, _ := utf8.DecodeRuneInString(w); unicode.IsLower(r) {
						out[strings.Trim(w, ",.;:!?()'")] = true
					}
				}
			}
		}
	}
	for _, w := range []string{"god", "lord", "i", "spirit", "father", "holy"} {
		delete(out, w)
	}
	return out
}

// lowerFirst: s with its first word in lower case, unless it is a name.
func lowerFirst(s string, lower map[string]bool) string {
	w, _, _ := strings.Cut(s, " ")
	if !lower[strings.ToLower(strings.Trim(w, ",.;:!?()'"))] {
		return s
	}
	r, n := utf8.DecodeRuneInString(s)
	return string(unicode.ToLower(r)) + s[n:]
}

var (
	// The links to what went before, which the beginning takes the place of.
	reLink = regexp.MustCompile(`^(?:And|But|Now|Then|For|Therefore|Wherefore|So|Moreover|Howbeit)\b,?\s+(?:then|therefore)?,?\s*`)
	// The time the beginning already says (the Slavonic drops it too).
	reTime = regexp.MustCompile(`^(?:the (?:next )?day (?:following|after)|the (?:same|next|third) day|on the (?:next day|morrow)|` +
		`after (?:these things|this|that)|(?:in|at) (?:those days|that time|that day)|(?:the )?same time|about that time)\b,?\s*`)
	// The verse's own address.
	reAddress = regexp.MustCompile(`(?i)(^|,\s*|\s)(?:(?:my |dearly |dear )*(?:beloved brethren|beloved|brethren)|(?:my )?son timothy|o timothy|men and brethren)\s*([,.:;])\s*`)
	// «he said unto them,»: the Lord's words begin with the next capital.
	reSaid = regexp.MustCompile(`^[^.;?!]*?\b(?:said|saith|saying|answered|spake)\b[^.;?!]*?[,:]\s+([A-Z])`)
	// Narrative, not the Lord's words.
	reTold = regexp.MustCompile(`^(?:(?:And|Then|Now) )?(?:Jesus|(?:he|He) [^t]|it came|there|the Jews|The Jews|they|They|in the|when he)\b`)
	reAnd  = regexp.MustCompile(`^(?:And|Then|But) `)
	// What follows the address after a comma that stays: a clause.
	reClause = regexp.MustCompile(`^(?:that|lest|how|if|wherein|whether|by|mark|warn|be|have|let|do|I|we|ye|for|as|though)\b`)
	reName   = regexp.MustCompile(`\b[A-Z][a-z]+`)
	rePron   = regexp.MustCompile(`\b(?:he|him|his)\b`)
)

// kjvSpeech: the Lord's words after the colon.
func kjvSpeech(words string) string {
	return lection.UpperFirst(strings.TrimPrefix(words, "For "))
}

// joinKJV joins a beginning to the KJV's first verse; ok is false where the
// rules are not sure.
func joinKJV(o *lection.Opening, jesus bool, t string, lower map[string]bool) (string, bool) {
	f := kjvFormulas[o.Slavonic]
	t = strings.TrimSpace(t)
	if r, _ := utf8.DecodeRuneInString(t); t == "" || unicode.IsLower(r) {
		return "", false // the verse goes on with a sentence begun before it
	}
	switch o.Kind {
	case lection.Speech:
		if loc := reSaid.FindStringSubmatchIndex(t); loc != nil {
			return f + " " + kjvSpeech(t[loc[2]:]), true
		}
		if reTold.MatchString(t) {
			return "", false
		}
		return f + " " + kjvSpeech(reAnd.ReplaceAllString(t, "")), true
	case lection.Vocative:
		if !strings.HasPrefix(t, "For this cause ") {
			t = reLink.ReplaceAllString(t, "")
		}
		if loc := reAddress.FindStringSubmatchIndex(t); loc != nil {
			before, mark := t[:loc[0]], t[loc[4]:loc[5]]
			switch {
			case before == "":
				t = t[loc[1]:]
			case mark != ",":
				t = before + mark + " " + t[loc[1]:]
			case strings.HasPrefix(t[loc[0]:], ",") && reClause.MatchString(t[loc[1]:]):
				t = before + ", " + t[loc[1]:]
			default:
				t = before + " " + t[loc[1]:]
			}
		}
		if t = strings.TrimSpace(t); t == "" {
			return "", false
		}
		return f + " " + lowerFirst(t, lower), true
	}
	// Narrative.
	t = lowerFirst(reLink.ReplaceAllString(t, ""), lower)
	t = lowerFirst(reTime.ReplaceAllString(t, ""), lower)
	t = strings.TrimPrefix(t, "and ")
	if t == "" {
		return "", false
	}
	head := t
	if len(head) > 60 {
		head = head[:60]
	}
	j := strings.Index(head, "Jesus")
	if loc := rePron.FindStringIndex(head); loc != nil && (j < 0 || loc[0] < j) {
		if !jesus {
			// «Then Peter opened his mouth»: somebody is named before the pronoun.
			return f + " " + t, reName.MatchString(t[:loc[0]])
		}
		name := map[string]string{"he": "Jesus", "him": "Jesus", "his": "Jesus'"}[t[loc[0]:loc[1]]]
		t = t[:loc[0]] + name + t[loc[1]:]
	}
	return f + " " + t, true
}
