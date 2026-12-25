package lection

import (
	"fmt"
	"strings"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/bible"
)

// Correction changes one verse of a Bible: From → To (the exact words), or
// the whole verse (Text).
type Correction struct {
	Ref  string `yaml:"ref"` // "LUK 1:28"
	From string `yaml:"from"`
	To   string `yaml:"to"`
	Text string `yaml:"text"`
	Why  string `yaml:"why"`
}

// Corrections of a Bible's verses, applied in order.
type Corrections []Correction

// Check finds entries that cannot be applied.
func (cs Corrections) Check() error {
	for _, v := range cs {
		if _, _, _, err := ParseVerseRef(v.Ref); err != nil {
			return err
		}
		if v.Text == "" && (v.From == "" || v.From == v.To) {
			return fmt.Errorf("%s: from/to or text required", v.Ref)
		}
	}
	return nil
}

// Apply corrects the verses of b (called name in the warnings) in place, and
// returns the corrections that found nothing to change.
func (cs Corrections) Apply(b bible.Bible, name string) []string {
	var warnings []string
	for _, v := range cs {
		code, ch, n, _ := ParseVerseRef(v.Ref)
		t, ok := b[code][ch][n]
		switch {
		case !ok:
			warnings = append(warnings, fmt.Sprintf("%s correction %s: no such verse", name, v.Ref))
		case v.Text != "":
			b[code][ch][n] = v.Text
		case !strings.Contains(t, v.From):
			warnings = append(warnings, fmt.Sprintf("%s correction %s: %q not in %q", name, v.Ref, v.From, t))
		default:
			b[code][ch][n] = strings.Replace(t, v.From, v.To, 1)
		}
	}
	return warnings
}
