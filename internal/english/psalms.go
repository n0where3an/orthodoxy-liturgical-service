package english

import (
	"fmt"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/bible"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/lection"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/psalmverse"
)

// PsalmVerses are the psalms (LXX) by verse, in Slavonic and in English, with
// the same numbers: those of the Elizabeth Bible.
type PsalmVerses struct {
	Slavonic, English map[int]map[int]string
	quotes            []quote
}

// quote: the English of a part of a verse where the clauses of the two
// translations do not answer to each other.
type quote struct {
	Slavonic string `yaml:"cu"`
	English  string `yaml:"en"`
}

// LoadPsalmVerses numbers the verses of the Coverdale Psalter (coverdale: the
// text of the edition) as the Slavonic psalter is (slavonic: Psalm.text of
// Ponomar's Elizabeth Bible), by the first words of the verses in starts
// (data/english/coverdale-verses.yaml).
func LoadPsalmVerses(coverdale, starts, slavonic string) (*PsalmVerses, []string, error) {
	ps, err := ParseCoverdale(coverdale)
	if err != nil {
		return nil, nil, err
	}
	data, err := os.ReadFile(starts)
	if err != nil {
		return nil, nil, err
	}
	var f struct {
		Starts map[int][]string `yaml:"starts"`
		Quotes []quote          `yaml:"quotes"`
	}
	if err := yaml.Unmarshal(data, &f); err != nil {
		return nil, nil, fmt.Errorf("%s: %w", starts, err)
	}
	cu, err := loadBook(slavonic, func(s string) string {
		// «ᲂу» there is «ѹ» in the corpus.
		return strings.TrimSpace(reNoteCu.ReplaceAllString(strings.ReplaceAll(s, "ᲂу", "ѹ"), ""))
	})
	if err != nil {
		return nil, nil, err
	}
	out := &PsalmVerses{Slavonic: map[int]map[int]string{}, English: map[int]map[int]string{}, quotes: f.Quotes}
	var warnings []string
	for n := 1; n <= 150; n++ {
		delete(cu[n], 0) // the superscription
		numbers := slices.Sorted(maps.Keys(cu[n]))
		verses, err := divide(ps.Psalms[n], f.Starts[n])
		if err == nil && len(verses) != len(numbers) {
			err = fmt.Errorf("%d verses, %d in Slavonic", len(verses), len(numbers))
		}
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("coverdale: psalm %d: %v (%s)", n, err, starts))
			continue
		}
		out.Slavonic[n], out.English[n] = cu[n], map[int]string{}
		for i, v := range numbers {
			out.English[n][v] = verses[i]
		}
	}
	return out, warnings, nil
}

// reNoteCu: the notes of the Elizabeth Bible («{Є҆вр.: …}»).
var reNoteCu = regexp.MustCompile(`\s*\{[^}]*\}`)

var reNoSpace = regexp.MustCompile(`([,;:.?!])([A-Za-z])`)

// divide: a psalm of the edition divided where the starts are, or as the
// edition divides it (none).
func divide(sentences, starts []string) ([]string, error) {
	var clean []string
	for _, s := range sentences {
		s = reSpaceMark.ReplaceAllString(strings.Join(strings.Fields(s), " "), "$1")
		s = reNoSpace.ReplaceAllString(s, "$1 $2")
		clean = append(clean, strings.ReplaceAll(s, "..", "."))
	}
	if len(starts) == 0 {
		return clean, nil
	}
	text := strings.Join(clean, " ")
	out := make([]string, len(starts))
	begun := -1 // the verse that text is the rest of
	for i, s := range starts {
		if s == "" {
			continue // the edition lacks the verse
		}
		from := min(1, len(text))
		if begun < 0 {
			from = 0
		}
		j := strings.Index(text[from:], s)
		if j < 0 || begun < 0 && j > 0 {
			return nil, fmt.Errorf("verse %d does not begin with %q", i+1, s)
		}
		if begun >= 0 {
			out[begun] = strings.TrimSpace(text[:from+j])
		}
		text, begun = text[from+j:], i
	}
	if begun >= 0 {
		out[begun] = strings.TrimSpace(text)
	}
	return out, nil
}

// Units: the English of the psalm-verse units without one (have): the verses
// of the Coverdale Psalter, and of the biblical songs, found by their Slavonic
// words (psalmverse). The songs of the Gospel are from the King James Version,
// those of the prophets from Brenton's Septuagint; either may be nil.
func (p *PsalmVerses) Units(units []corpus.Unit, have map[string]bool, kjv, brenton bible.Bible) ([]corpus.Unit, []string) {
	slav := maps.Clone(p.Slavonic)
	psalmverse.AddCanticles(slav)
	songs := psalmverse.NewPsalter(slav)
	var warnings []string
	quotes := map[psalmverse.Match]string{}
	for _, q := range p.quotes {
		m, ok := songs.Find(psalmverse.Words(q.Slavonic))
		if !ok {
			warnings = append(warnings, fmt.Sprintf("coverdale: no verse has the quotation %q", q.Slavonic))
			continue
		}
		quotes[m.Place()] = q.English
	}
	sources := map[string]string{} // text → its source, when not the Psalter
	out := psalmverse.Units(songs, units, have, "en", coverdaleSource, " Verse: ", func(m psalmverse.Match) string {
		var parts []string
		source := coverdaleSource
		for v := m.From; v <= m.To; v++ {
			t := p.English[m.Psalm][v]
			if m.Psalm > psalmverse.CanticleBase {
				c := psalmverse.Canticles[m.Psalm-psalmverse.CanticleBase-1]
				if t, source = kjv[c.Book][c.Chapter][c.First+v-1], KJVSource.ID; t == "" {
					t, source = brenton[brentonSongs[c.Book]][c.Chapter][c.First+v-1], BrentonSource.ID
				}
				t = strings.TrimPrefix(t, "And Mary said, ")
			}
			if t == "" {
				return ""
			}
			parts = append(parts, t)
		}
		if t := quotes[m.Place()]; t != "" {
			sources[t] = source
			return t
		}
		words := strings.Fields(strings.NewReplacer("(", "", ")", "").Replace(strings.Join(parts, " ")))
		from, to := psalmverse.Cut(m, words)
		t := lection.Sentence(strings.Join(words[from:to], " "))
		if s, ok := strings.CutSuffix(t, "."); ok && reQuestion.MatchString(t) && isQuestion(words[to-1:]) {
			t = s + "?"
		}
		sources[t] = source
		return t
	})
	for i := range out {
		if s := sources[out[i].Body]; s != "" {
			out[i].SourceID = s
		}
	}
	return out, warnings
}

// reQuestion: a word that asks.
var reQuestion = regexp.MustCompile(`(?i)\b(?:who|whom|what|why|how|wherefore)\b`)

// isQuestion: whether the sentence that the words are the rest of is a
// question («Lord, who shall dwell in thy tabernacle: or who shall rest…?»).
func isQuestion(words []string) bool {
	for _, w := range words {
		if i := strings.IndexAny(w, ".?!"); i >= 0 {
			return w[i] == '?'
		}
	}
	return false
}

// brentonSongs: the book of a canticle in Brenton's Septuagint.
var brentonSongs = map[string]string{"HAB": "Habak", "ISA": "Isa"}
