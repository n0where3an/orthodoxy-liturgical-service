package german

import (
	"strings"
	"unicode"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

// RepeatedUnits fills gaps only when the complete Slavonic wording has
// one German rendering and one attribution. Keep short words and numbers,
// unlike the fuzzy matching used to locate partial psalm verses. The hours'
// own translations (GottesdienstSource, StundenSource) stand back: they are
// copied where no other book has the text, and are no second rendering of
// what the others have.
func RepeatedUnits(units, translations []corpus.Unit) []corpus.Unit {
	known := map[string]corpus.Unit{}
	for _, t := range translations {
		if t.Lang == "de" && (t.Version == "" || t.Version == "default") {
			known[t.ID] = t
		}
	}
	key := func(u corpus.Unit) string {
		switch u.Kind {
		case "title", "marker", "mark", "reading", "reading_title", "announcement":
			return ""
		}
		if strings.ContainsAny(u.Body, "…[]") || strings.Contains(u.Body, "...") {
			return ""
		}
		words := strings.FieldsFunc(hip.PlainString(u.Body), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
		if len(words) < 3 {
			return ""
		}
		return strings.Join(words, " ")
	}
	byText, byHours := map[string]corpus.Unit{}, map[string]corpus.Unit{}
	for _, u := range units {
		t, ok := known[u.ID]
		if !ok {
			continue
		}
		k := key(u)
		if k == "" {
			continue
		}
		m := byText
		if t.SourceID == GottesdienstSource.ID || t.SourceID == StundenSource.ID {
			m = byHours
		}
		if prev, ok := m[k]; ok && (prev.Body != t.Body || prev.SourceID != t.SourceID) {
			m[k] = corpus.Unit{}
			continue
		}
		m[k] = t
	}
	var out []corpus.Unit
	for _, u := range units {
		if _, ok := known[u.ID]; ok {
			continue
		}
		k := key(u)
		t, ok := byText[k]
		if !ok {
			t = byHours[k]
		}
		if t.Body != "" {
			out = append(out, corpus.Unit{ID: u.ID, Lang: "de", SourceID: t.SourceID, Body: t.Body})
		}
	}
	return out
}
