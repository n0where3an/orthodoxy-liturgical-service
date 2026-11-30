package orthlib

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

// The matins of the parental Saturdays (the meatfare Saturday; the 2nd, 3rd
// and 4th Saturdays of Great Lent): the hymns the Triodion prints in its
// rubrics rather than as a canon's or a section's text, under tp.<day>:
//
//	matins.troparion, .glory, .theotokion   the troparia at «Аллилуиа» (the
//	                                        Lenten Saturdays: «Апостоли,
//	                                        мученицы», «Помяни», «Мати святая»)
//	matins.evlogitaria.refrain, .<N>, .glory, .theotokion
//	                                        «Благословен еси, Господи» and
//	                                        «Святых лик» after «Непорочны»
//	matins.departed.sedalen, .theotokion    «Покой, Спасе наш», «От Девы»
//	matins.praises.sticheron.<N>, .glory, .theotokion
//	                                        the meatfare Saturday's praises
//	matins.aposticha.glory, .theotokion     its aposticha «Слава», «И ныне»
//
// The 3rd and 4th Saturdays refer to the 2nd («о сих всех указася в
// мимошедшую субботу»), the 2nd's evlogitaria to the meatfare Saturday's
// («Святых лик: и прочая»): the slots take them from there.
var parentalDays = []struct{ id, file string }{
	{"sat_meatfare", "sub_myas"},
	{"sat_lent2", "sub_2sedm"},
}

// ImportParentalMatins parses the parental Saturdays' matins hymns.
func ImportParentalMatins(root string) ([]corpus.Unit, []string) {
	var units []corpus.Unit
	var warnings []string
	for _, day := range parentalDays {
		path := filepath.Join(root, "triodion", "pt", day.file+".hip")
		d, err := LoadDoc(path)
		if err != nil {
			warnings = append(warnings, err.Error())
			continue
		}
		got := parseParentalMatins(d, "tp."+day.id, path)
		want := []string{"matins.departed.sedalen", "matins.departed.sedalen.theotokion"}
		switch day.id {
		case "sat_meatfare":
			want = append(want, "matins.evlogitaria.refrain", "matins.evlogitaria.6", "matins.evlogitaria.theotokion",
				"matins.praises.sticheron.4", "matins.praises.glory", "matins.praises.theotokion",
				"matins.aposticha.glory", "matins.aposticha.theotokion")
		case "sat_lent2":
			want = append(want, "matins.troparion", "matins.troparion.glory", "matins.troparion.theotokion")
		}
		have := map[string]bool{}
		for _, u := range got {
			have[strings.TrimPrefix(u.ID, "tp."+day.id+".")] = true
		}
		for _, k := range want {
			if !have[k] {
				warnings = append(warnings, fmt.Sprintf("%s: no %s", day.file, k))
			}
		}
		units = append(units, got...)
	}
	return units, warnings
}

func parseParentalMatins(d *Doc, prefix, path string) []corpus.Unit {
	var units []corpus.Unit
	seen := map[string]bool{}
	add := func(key, kind, body string, tone int) {
		body = strings.TrimSpace(CleanText(body))
		if body == "" || seen[key] {
			return
		}
		seen[key] = true
		units = append(units, corpus.Unit{ID: prefix + "." + key, Book: "triodion", Kind: kind, Tone: tone, Lang: "cu",
			Body: body, SourceID: "orthlib.triodion_postnaya", Meta: map[string]any{"file": filepath.Base(path)}})
	}
	type para struct{ text, plain string }
	var ps []para
	for _, p := range d.Paras {
		text := CleanText(pageRef.ReplaceAllString(p.Text(), ""))
		if plain := strings.ToLower(hip.PlainString(text)); plain != "" {
			ps = append(ps, para{text, plain})
		}
	}
	// rest: the text after the last colon of a heading («и ныне,
	// бгородичен: Мати святая…»), "" when the heading ends there.
	rest := func(p para) string {
		i := strings.Index(p.plain, ":")
		if i < 0 || len(strings.Fields(p.plain[i+1:])) < 4 {
			return ""
		}
		_, pos := hip.Plain(p.text)
		return uni(p.text, pos, p.plain, i+1, len(p.plain))
	}
	// body: the text of a paragraph, a leading rubric («мертвен:») cut off.
	body := func(p para) string {
		if m := reTPRubricHead.FindString(p.plain); m != "" {
			if i := strings.Index(p.plain, ":"); i > 0 && i < 20 {
				return rest(p)
			}
		}
		return p.text
	}
	words := func(s string) int { return len(strings.Fields(s)) }
	section := ""
	n, secTone := 0, 0
	matins := false // the vespers before print «на стиховне» too
	for i := 0; i < len(ps); i++ {
		p := ps[i]
		if !matins {
			matins = strings.Contains(p.plain, "на утрени")
			if !matins {
				continue
			}
		}
		switch {
		// The troparia at «Аллилуиа» (the Lenten Saturdays).
		case strings.HasPrefix(p.plain, "аллилуиа, и тропари") && i+1 < len(ps):
			// «…душам нашым. [дважды.]»: the repetition is the template's.
			t := ps[i+1]
			body := t.text
			if j := strings.LastIndex(t.plain, "[дважды"); j > 0 {
				_, pos := hip.Plain(t.text)
				body = uni(t.text, pos, t.plain, 0, j)
			}
			add("matins.troparion", "troparion", body, toneOf(p.text))
			section = "troparion"
			i++
			continue
		case section == "troparion" && strings.HasPrefix(p.plain, "слава"):
			add("matins.troparion.glory", "troparion", rest(p), 0)
			continue
		case section == "troparion" && strings.HasPrefix(p.plain, "и ныне"):
			add("matins.troparion.theotokion", "theotokion", rest(p), 0)
			section = ""
			continue
		// «Непорочны» with «Благословен еси, Господи» and «Святых лик».
		case strings.HasPrefix(p.plain, "и по них тропари мертвых"):
			section, n = "evlogitaria", 0
			continue
		case section == "evlogitaria":
			switch {
			case strings.HasPrefix(p.plain, "припев"):
				add("matins.evlogitaria.refrain", "refrain", rest(p), 0)
			case strings.HasPrefix(p.plain, "блгословен еси гдси") && words(p.plain) <= 4:
			case strings.HasPrefix(p.plain, "слава"):
				add("matins.evlogitaria.glory", "troparion", rest(p), 0)
			case strings.HasPrefix(p.plain, "и ныне"):
				add("matins.evlogitaria.theotokion", "theotokion", rest(p), 0)
				section = ""
			case words(p.plain) >= 8:
				n++
				add(fmt.Sprintf("matins.evlogitaria.%d", n), "troparion", p.text, 0)
			}
			continue
		// The sessional hymn after the litany for the departed.
		case strings.Contains(p.plain, "седален") && strings.Contains(p.plain, "глас е") &&
			(strings.HasPrefix(p.plain, "и по возгласе") || strings.HasPrefix(p.plain, "и абие")):
			if t := rest(p); t != "" {
				add("matins.departed.sedalen", "sedalen", t, 5)
			} else if i+1 < len(ps) {
				add("matins.departed.sedalen", "sedalen", ps[i+1].text, 5)
				i++
			}
			section = "departed"
			continue
		case section == "departed" && strings.Contains(p.plain, "бгородичен"):
			add("matins.departed.sedalen.theotokion", "theotokion", rest(p), 5)
			section = ""
			continue
		// The praises and the aposticha of the meatfare Saturday.
		case strings.HasPrefix(p.plain, "на хвалитех стихиры"):
			section, n, secTone = "praises", 0, toneOf(p.text)
			continue
		case strings.HasPrefix(p.plain, "на стиховне"):
			section = "aposticha"
			continue
		case section == "praises" || section == "aposticha":
			switch {
			case strings.HasPrefix(p.plain, "подобен"):
			case strings.HasPrefix(p.plain, "слава"):
				if t := rest(p); t != "" {
					add("matins."+section+".glory", "sticheron", t, toneOf(p.text))
				} else if i+1 < len(ps) {
					add("matins."+section+".glory", "sticheron", body(ps[i+1]), toneOf(p.text))
					i++
				}
			case strings.HasPrefix(p.plain, "и ныне"):
				if t := rest(p); t != "" {
					add("matins."+section+".theotokion", "theotokion", t, 0)
				} else if i+1 < len(ps) {
					add("matins."+section+".theotokion", "theotokion", ps[i+1].text, 0)
					i++
				}
				section = ""
			case section == "praises" && words(p.plain) >= 8:
				n++
				add(fmt.Sprintf("matins.praises.sticheron.%d", n), "sticheron", p.text, secTone)
			}
			continue
		}
	}
	return units
}
