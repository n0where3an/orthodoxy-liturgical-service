package german

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
)

// MaltzewSource: the variable parts of the Liturgy in Maltzew's translation
// (data/german/maltzew.yaml).
var MaltzewSource = corpus.Source{
	ID:      "de.maltzew1911",
	Title:   "A. Maltzew, Die göttlichen Liturgien unserer Väter unter den Heiligen, 4. Ausgabe, Berlin 1911 (Anhang I–III)",
	URL:     "https://www.orthodoxe-bibliothek.de",
	License: "public domain (A. P. Maltzew, † 1915)",
	Note:    "Read off the scan into data/german/maltzew.yaml; used where the OBKD books have no text.",
}

// MaltzewText is one text of data/german/maltzew.yaml.
type MaltzewText struct {
	Key  string `yaml:"key"`
	Page int    `yaml:"page"`
	Text string `yaml:"text"`
	Note string `yaml:"note"`
}

// LoadMaltzew reads data/german/maltzew.yaml.
func LoadMaltzew(path string) ([]MaltzewText, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var f struct {
		Units []MaltzewText `yaml:"units"`
	}
	if err := yaml.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	seen := map[string]bool{}
	for _, t := range f.Units {
		if t.Key == "" || strings.TrimSpace(t.Text) == "" {
			return nil, fmt.Errorf("%s: %q: key and text are required", path, t.Key)
		}
		if seen[t.Key] {
			return nil, fmt.Errorf("%s: %s twice", path, t.Key)
		}
		seen[t.Key] = true
	}
	return f.Units, nil
}

// MaltzewUnits: the German units of Maltzew's texts, and of the units copied
// from them (meta copied_from, possibly of copies), leaving out the units
// that have a text already (have: the OBKD units). A key not in the corpus
// is a warning.
func MaltzewUnits(texts []MaltzewText, units []corpus.Unit, have map[string]bool) ([]corpus.Unit, []string) {
	known := map[string]bool{}
	for _, u := range units {
		known[u.ID] = true
	}
	de := map[string]string{}
	var warnings []string
	for _, t := range texts {
		if !known[t.Key] {
			warnings = append(warnings, fmt.Sprintf("maltzew.yaml: %s: no such unit", t.Key))
			continue
		}
		de[t.Key] = strings.Join(strings.Fields(t.Text), " ")
	}
	for changed := true; changed; {
		changed = false
		for _, u := range units {
			from, _ := u.Meta["copied_from"].(string)
			if from == "" || de[u.ID] != "" {
				continue
			}
			if t := de[from]; t != "" {
				de[u.ID], changed = t, true
			}
		}
	}
	var out []corpus.Unit
	done := map[string]bool{}
	for _, u := range units { // corpus order, for a stable result
		if body := de[u.ID]; body != "" && !have[u.ID] && !done[u.ID] {
			done[u.ID] = true
			out = append(out, corpus.Unit{ID: u.ID, Lang: "de", Body: body, SourceID: MaltzewSource.ID})
		}
	}
	return out, warnings
}
