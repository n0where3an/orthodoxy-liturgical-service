package german

import (
	"fmt"
	"os"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/bible"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/lection"
)

// LutherSource: the German readings of the Apostle and the Gospel.
var LutherSource = corpus.Source{
	ID:      "de.luther1912",
	Title:   "Lutherbibel 1912",
	URL:     "https://ebible.org/details.php?id=deu1912",
	License: "public-domain",
	Note: "USFM from eBible.org; corrected to the Orthodox reading where it departs from it (data/german/luther.yaml); " +
		"the verses of each reading joined, without the liturgical incipit.",
}

// usfmBooks: the lectionary's book codes (orthlib) -> USFM, with the
// German announcement («Lesung aus…»).
var usfmBooks = map[string]lection.Book{
	"Mt":       {Code: "MAT", Announce: "Lesung aus dem heiligen Evangelium nach Matthäus."},
	"Mk":       {Code: "MRK", Announce: "Lesung aus dem heiligen Evangelium nach Markus."},
	"Lk":       {Code: "LUK", Announce: "Lesung aus dem heiligen Evangelium nach Lukas."},
	"Jn":       {Code: "JHN", Announce: "Lesung aus dem heiligen Evangelium nach Johannes."},
	"Acts":     {Code: "ACT", Announce: "Lesung aus der Apostelgeschichte."},
	"Jas":      {Code: "JAS", Announce: "Lesung aus dem Brief des heiligen Apostels Jakobus."},
	"I Pet":    {Code: "1PE", Announce: "Lesung aus dem ersten Brief des heiligen Apostels Petrus."},
	"II Pet":   {Code: "2PE", Announce: "Lesung aus dem zweiten Brief des heiligen Apostels Petrus."},
	"I Jn":     {Code: "1JN", Announce: "Lesung aus dem ersten Brief des heiligen Apostels Johannes."},
	"II Jn":    {Code: "2JN", Announce: "Lesung aus dem zweiten Brief des heiligen Apostels Johannes."},
	"III Jn":   {Code: "3JN", Announce: "Lesung aus dem dritten Brief des heiligen Apostels Johannes."},
	"Jude":     {Code: "JUD", Announce: "Lesung aus dem Brief des heiligen Apostels Judas."},
	"Rom":      {Code: "ROM", Announce: "Lesung aus dem Brief des heiligen Apostels Paulus an die Römer."},
	"I Cor":    {Code: "1CO", Announce: "Lesung aus dem ersten Brief des heiligen Apostels Paulus an die Korinther."},
	"II Cor":   {Code: "2CO", Announce: "Lesung aus dem zweiten Brief des heiligen Apostels Paulus an die Korinther."},
	"Gal":      {Code: "GAL", Announce: "Lesung aus dem Brief des heiligen Apostels Paulus an die Galater."},
	"Eph":      {Code: "EPH", Announce: "Lesung aus dem Brief des heiligen Apostels Paulus an die Epheser."},
	"Phil":     {Code: "PHP", Announce: "Lesung aus dem Brief des heiligen Apostels Paulus an die Philipper."},
	"Philip":   {Code: "PHP", Announce: "Lesung aus dem Brief des heiligen Apostels Paulus an die Philipper."},
	"Col":      {Code: "COL", Announce: "Lesung aus dem Brief des heiligen Apostels Paulus an die Kolosser."},
	"I Thess":  {Code: "1TH", Announce: "Lesung aus dem ersten Brief des heiligen Apostels Paulus an die Thessalonicher."},
	"II Thess": {Code: "2TH", Announce: "Lesung aus dem zweiten Brief des heiligen Apostels Paulus an die Thessalonicher."},
	"I Tim":    {Code: "1TI", Announce: "Lesung aus dem ersten Brief des heiligen Apostels Paulus an Timotheus."},
	"II Tim":   {Code: "2TI", Announce: "Lesung aus dem zweiten Brief des heiligen Apostels Paulus an Timotheus."},
	"Tit":      {Code: "TIT", Announce: "Lesung aus dem Brief des heiligen Apostels Paulus an Titus."},
	"Philem":   {Code: "PHM", Announce: "Lesung aus dem Brief des heiligen Apostels Paulus an Philemon."},
	"Heb":      {Code: "HEB", Announce: "Lesung aus dem Brief des heiligen Apostels Paulus an die Hebräer."},
}

// LutherReadings: the German text of the readings of the corpus
// (lection.Translation), and the beginnings still to be written by hand.
func LutherReadings(b bible.Bible, units []corpus.Unit, inc *lection.Incipits) ([]corpus.Unit, []string, []lection.IncipitTodo) {
	wc := newWordCase(b)
	tr := lection.Translation{Bible: b, Lang: "de", SourceID: LutherSource.ID, Books: usfmBooks, Incipits: inc,
		Formulas: map[string]string{},
		Join: func(o *lection.Opening, jesus bool, verse string) (string, bool) {
			return joinIncipit(formulaOfOpening(o), jesus, verse, wc)
		},
		Speech:   func(words string) string { return lection.UpperFirst(strings.TrimPrefix(words, "Denn ")) },
		Renumber: slavonicToLuther,
	}
	for _, f := range formulas {
		tr.Formulas[f.slavonic] = f.german
	}
	return tr.Readings(units)
}

// slavonicToLuther: where the Slavonic verse numbering differs from
// Luther's. Romans 14:24–26 (the doxology) is Luther's 16:25–27.
func slavonicToLuther(code string, r bible.Range) []bible.Range {
	if code == "ROM" && r.FromChapter == 14 && r.ToChapter == 14 && r.ToVerse > 23 {
		var out []bible.Range
		if r.FromVerse <= 23 {
			out = append(out, bible.Range{FromChapter: 14, FromVerse: r.FromVerse, ToChapter: 14, ToVerse: 23})
		}
		from := max(r.FromVerse, 24)
		return append(out, bible.Range{FromChapter: 16, FromVerse: from + 1, ToChapter: 16, ToVerse: r.ToVerse + 1})
	}
	return []bible.Range{r}
}

// LutherCorrections is data/german/luther.yaml: where the Lutherbibel is
// brought to the Orthodox reading of the New Testament.
type LutherCorrections struct {
	Verses lection.Corrections `yaml:"verses"`
	// Kirche: «Gemeinde» → «Kirche» in these books, but for the verses except.
	Kirche struct {
		Books  []string `yaml:"books"`
		Except []string `yaml:"except"`
	} `yaml:"kirche"`
	// Lord: «HERR», «HERRN» → «Herr», «Herrn» in these books.
	Lord struct {
		Books []string `yaml:"books"`
	} `yaml:"lord"`
}

// LoadLutherCorrections reads data/german/luther.yaml.
func LoadLutherCorrections(path string) (*LutherCorrections, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var c LutherCorrections
	if err := yaml.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if err := c.Verses.Check(); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &c, nil
}

var (
	reGemeinde = regexp.MustCompile(`\bGemeinde(n?)\b`)
	reLord     = regexp.MustCompile(`\bHERR(N|E|EN)?\b`)
)

// Apply corrects the verses of b in place: the verses first, then
// «Gemeinde» and «HERR». It returns the corrections that found nothing to
// change.
func (c *LutherCorrections) Apply(b bible.Bible) []string {
	warnings := c.Verses.Apply(b, "Luther")
	except := map[string]bool{}
	for _, r := range c.Kirche.Except {
		except[r] = true
	}
	for _, code := range c.Kirche.Books {
		for ch, vs := range b[code] {
			for n, t := range vs {
				if !except[fmt.Sprintf("%s %d:%d", code, ch, n)] {
					vs[n] = reGemeinde.ReplaceAllString(t, "Kirche$1")
				}
			}
		}
	}
	for _, code := range c.Lord.Books {
		for _, vs := range b[code] {
			for n, t := range vs {
				vs[n] = reLord.ReplaceAllStringFunc(t, func(s string) string { return "Herr" + strings.ToLower(s[4:]) })
			}
		}
	}
	return warnings
}
