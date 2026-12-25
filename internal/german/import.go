package german

import (
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
)

// Source describes the German service books.
var Source = corpus.Source{
	ID:      "de.obkd",
	Title:   "Gottesdienstbücher der Orthodoxen Bischofskonferenz in Deutschland",
	URL:     "https://liturgie.obkd.de",
	License: "© OBKD; read from a local copy at import, not distributed with the project",
	Note:    "Cut out of the PDF books by the first and last words in data/german/units.yaml.",
}

// GottesdienstSource: the services of orthodoxer-gottesdienst.de.
var GottesdienstSource = corpus.Source{
	ID:      "de.orthodoxer-gottesdienst",
	Title:   "Orthodoxe Gottesdienste (feste Texte: Übersetzungskommission der OBKD; Wechseltexte: P. Plank, K. Kirchhoff u. a.)",
	URL:     "https://www.orthodoxer-gottesdienst.de",
	License: "not for commercial use; read from a local copy at import, not distributed with the project",
	Note:    "Cut out of the pages by the first and last words in data/german/units.yaml.",
}

// StundenSource: the booklet of the Third and the Sixth Hour.
var StundenSource = corpus.Source{
	ID:      "de.stunden-3-6",
	Title:   "Das Gebet zur Dritten Stunde (Terz), Das Gebet zur Sechsten Stunde (Sext)",
	License: "translator not named; read from a local copy at import, not distributed with the project",
	Note:    "3u6-Stunde.pdf, 2020; cut out by the first and last words in data/german/units.yaml.",
}

// Sources are the sources of the local books, OBKD's first.
var Sources = []corpus.Source{Source, GottesdienstSource, StundenSource}

// bookSource: the source of a book by its name (scripts/extract-german.sh).
func bookSource(book string) string {
	switch {
	case strings.HasPrefix(book, "orthodoxer-gottesdienst "):
		return GottesdienstSource.ID
	case book == "3u6-Stunde":
		return StundenSource.ID
	}
	return Source.ID
}

// Anchor locates the German text of a unit in a book: from its first words
// to its last, both inclusive and as they stand in the reading text of the
// book (Book.Text). After, when set, is a passage before it, to tell
// apart texts that recur in the book.
type Anchor struct {
	Key   string   `yaml:"key"`
	Book  string   `yaml:"book"`
	After string   `yaml:"after"`
	From  string   `yaml:"from"`
	To    string   `yaml:"to"`
	Drop  []string `yaml:"drop"` // passages left out (notes in brackets …)
	// Replace mends what the dropped rubrics leave behind (a comma where
	// a red "(oder …)," stood), applied after Drop.
	Replace map[string]string `yaml:"replace"`
}

// AnchorFile is data/german/units.yaml.
type AnchorFile struct {
	Units []Anchor `yaml:"units"`
}

// LoadAnchors reads the anchors.
func LoadAnchors(path string) (*AnchorFile, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var f AnchorFile
	if err := yaml.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	seen := map[string]bool{}
	for _, a := range f.Units {
		if a.Key == "" || a.Book == "" || a.From == "" || a.To == "" {
			return nil, fmt.Errorf("%s: %q: key, book, from and to are required", path, a.Key)
		}
		if seen[a.Key] {
			return nil, fmt.Errorf("%s: %s: duplicate key", path, a.Key)
		}
		seen[a.Key] = true
	}
	return &f, nil
}

// LoadBooks reads the books (*.xml, *.html; scripts/extract-german.sh) of
// dir by their names without the extension.
func LoadBooks(dir string) (map[string]*Book, error) {
	books := map[string]*Book{}
	for ext, parse := range map[string]func(string, io.Reader) (*Book, error){".xml": ParseBook, ".html": ParseHTML} {
		files, err := filepath.Glob(filepath.Join(dir, "*"+ext))
		if err != nil {
			return nil, err
		}
		for _, f := range files {
			r, err := os.Open(f)
			if err != nil {
				return nil, err
			}
			name := strings.TrimSuffix(filepath.Base(f), ext)
			b, err := parse(name, r)
			r.Close()
			if err != nil {
				return nil, err
			}
			books[name] = b
		}
	}
	if len(books) == 0 {
		return nil, fmt.Errorf("%s: no books (run scripts/extract-german.sh)", dir)
	}
	return books, nil
}

var (
	reSpaceBeforePunct = regexp.MustCompile(` +([,.;:!?»“])`)
	reRule             = regexp.MustCompile(`\s*-{5,}\s*`)
	reInnerBreak       = regexp.MustCompile(`\s*\n\s*([a-zäöüß,;:.])`)
)

// Extract cuts the text of a out of book.
func Extract(book *Book, a Anchor) (string, error) {
	text := book.Text
	start := 0
	if a.After != "" {
		i := strings.Index(text, a.After)
		if i < 0 {
			return "", fmt.Errorf("%s: after %q not found in %s", a.Key, a.After, book.Name)
		}
		start = i + len(a.After)
	}
	i := strings.Index(text[start:], a.From)
	if i < 0 {
		return "", fmt.Errorf("%s: from %q not found in %s", a.Key, a.From, book.Name)
	}
	i += start
	j := strings.Index(text[i:], a.To)
	if j < 0 {
		return "", fmt.Errorf("%s: to %q not found after from in %s", a.Key, a.To, book.Name)
	}
	body := text[i : i+j+len(a.To)]
	for _, d := range a.Drop {
		if !strings.Contains(body, d) {
			return "", fmt.Errorf("%s: drop %q not in the text", a.Key, d)
		}
		body = strings.ReplaceAll(body, d, "")
	}
	for _, from := range slices.Sorted(maps.Keys(a.Replace)) {
		to := a.Replace[from]
		if !strings.Contains(body, from) {
			return "", fmt.Errorf("%s: replace %q not in the text", a.Key, from)
		}
		body = strings.ReplaceAll(body, from, to)
	}
	// A break before a lower-case word or punctuation is a rubric inside
	// a sentence ("Für diese Stadt (oder …)"): the sentence goes on.
	body = reInnerBreak.ReplaceAllString(body, " $1")
	return Clean(body), nil
}

// Clean tidies a cut-out text: spaces before punctuation, rules,
// empty paragraphs.
func Clean(s string) string {
	var paras []string
	for _, p := range strings.Split(s, "\n") {
		p = reRule.ReplaceAllString(p, " ")
		p = reSpaces.ReplaceAllString(p, " ")
		p = reSpaceBeforePunct.ReplaceAllString(p, "$1")
		p = strings.TrimSpace(p)
		if p != "" {
			paras = append(paras, p)
		}
	}
	return strings.Join(paras, "\n")
}

// Import returns the German translations of the units anchored in
// anchorsPath, cut out of the books in dir.
func Import(dir, anchorsPath string) ([]corpus.Unit, []string, error) {
	books, err := LoadBooks(dir)
	if err != nil {
		return nil, nil, err
	}
	f, err := LoadAnchors(anchorsPath)
	if err != nil {
		return nil, nil, err
	}
	var units []corpus.Unit
	var warnings []string
	missing := map[string]int{}
	for _, a := range f.Units {
		b, ok := books[a.Book]
		if !ok {
			missing[a.Book]++
			continue
		}
		body, err := Extract(b, a)
		if err != nil {
			warnings = append(warnings, "german: "+err.Error())
			continue
		}
		units = append(units, corpus.Unit{ID: a.Key, Lang: "de", Body: body, SourceID: bookSource(a.Book)})
	}
	for book, n := range missing {
		warnings = append(warnings, fmt.Sprintf("german: no book %q in %s: %d texts left out (scripts/extract-german.sh)", book, dir, n))
	}
	sort.Strings(warnings)
	return units, warnings, nil
}
