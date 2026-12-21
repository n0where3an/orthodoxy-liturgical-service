package german

import (
	"strings"
	"unicode"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

// RepeatedUnits fills gaps only when the complete Slavonic wording has
// one German rendering and one attribution. Keep short words and numbers,
// unlike the fuzzy matching used to locate partial psalm verses.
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
	byText := map[string]corpus.Unit{}
	for _, u := range units {
		t, ok := known[u.ID]
		if !ok {
			continue
		}
		k := key(u)
		if k == "" {
			continue
		}
		if prev, ok := byText[k]; ok && (prev.Body != t.Body || prev.SourceID != t.SourceID) {
			byText[k] = corpus.Unit{}
			continue
		}
		byText[k] = t
	}
	var out []corpus.Unit
	for _, u := range units {
		if _, ok := known[u.ID]; ok {
			continue
		}
		if t := byText[key(u)]; t.Body != "" {
			out = append(out, corpus.Unit{ID: u.ID, Lang: "de", SourceID: t.SourceID, Body: t.Body})
		}
	}
	return out
}
