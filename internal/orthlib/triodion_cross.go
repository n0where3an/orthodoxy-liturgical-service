package orthlib

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

// The matins of Wednesday and Friday of the Cross week (Триодь постная,
// 4sedm.hip; Типикон, гл. 49: «Канон Креста со ирмосом на 6 и трипеснец
// по обычаю»; the Menaion's canon is sung at compline). The triodes are
// imported with the Annunciation (annunciationTriodes), the sessional hymns
// after the kathismata and the aposticha there and in lentPolyeleosEvenings.
// Units tp.<day>.*:
//
//	cross.ode.<o>.irmos                — the irmos of the Cross's canon (its
//	                                     first words; SupplementIrmoi)
//	cross.ode.<o>.troparion.<n>, .triadikon, .theotokion
//	cross.ode.<o>.katavasia            — the irmos printed whole (6th ode)
//	cross.kontakion, cross.ikos
//	matins.sedalen.ode3.1, .glory, .now — after the 3rd ode
//	matins.exapostilarion, .theotokion — «и настоящий ексапостиларий»
//	                                     (Wednesday)
//	matins.aposticha.glory, .theotokion — Wednesday: «Слава, глас тойже…
//	                                     И ныне, паки тойже»
var crossWeekDays = []struct{ id, heading string }{
	{"w4_wed", "в среду средния седмицы на утрени"},
	{"w4_fri", "в пяток средния седмицы на утрени"},
}

// The odes of the Cross's canon (no 2nd).
var crossOdes = []int{1, 3, 4, 5, 6, 7, 8, 9}

var reCrossOde = regexp.MustCompile(`^песнь \S+\.?$`)

// The irmoi whose first words the Triodion gives otherwise than the
// Irmologion: Friday's 3rd ode, «Утверждей нбса» — the 8th tone's
// «Утверждей в начале небеса разумом» (the Friday canon follows the 8th
// tone's Sunday irmoi).
var crossIrmosCues = map[string]string{
	"w4_fri.3": "Ѹ҆твержде́й въ нача́лѣ нб҃са̀:",
}

// ImportCrossWeekMatins parses the Cross's canon of the Cross week's
// Wednesday and Friday matins.
func ImportCrossWeekMatins(root string) ([]corpus.Unit, []string, error) {
	path := filepath.Join(root, "triodion", "pt", "4sedm.hip")
	d, err := LoadDoc(path)
	if err != nil {
		return nil, nil, err
	}
	var units []corpus.Unit
	var warnings []string
	for _, day := range crossWeekDays {
		start := -1
		for i, p := range d.Paras {
			if strings.HasPrefix(strings.ToLower(hip.PlainString(CleanText(p.Text()))), day.heading) {
				start = i
				break
			}
		}
		if start < 0 {
			return nil, warnings, fmt.Errorf("%s: no matins of %s", path, day.id)
		}
		got, w := parseCrossMatins(d, start, day.id, path)
		units = append(units, got...)
		warnings = append(warnings, w...)
	}
	return units, warnings, nil
}

func parseCrossMatins(d *Doc, start int, day, path string) ([]corpus.Unit, []string) {
	var units []corpus.Unit
	var warnings []string
	seen := map[string]bool{}
	tone, own := 0, 0 // the canon's tone; a hymn's own (sessional hymns, kontakion)
	add := func(key, kind, body string, i int) {
		if body == "" {
			warnings = append(warnings, fmt.Sprintf("%s %s: empty %s", path, day, key))
			return
		}
		if seen[key] {
			warnings = append(warnings, fmt.Sprintf("%s %s: duplicate %s", path, day, key))
			return
		}
		seen[key] = true
		t := tone
		if own > 0 && (strings.HasPrefix(key, "matins.sedalen.") || strings.HasPrefix(key, "cross.kontakion")) {
			t = own
		}
		units = append(units, corpus.Unit{ID: "tp." + day + "." + key, Body: body, Kind: kind, Tone: t, Lang: "cu",
			SourceID: "orthlib.triodion_postnaya", Book: "triodion", Meta: map[string]any{"file": filepath.Base(path), "paragraph": i}})
	}
	const (
		before = iota
		canon
		triodeMode
		sedalen
		exapostilarion
	)
	state, ode, nOde, nTrop := before, 0, 0, 0
	prevTriode := false // the previous paragraph opened a triode
	for i := start + 1; i < len(d.Paras); i++ {
		text := CleanText(d.Paras[i].Text())
		plain := strings.ToLower(hip.PlainString(text))
		if strings.HasPrefix(plain, "на стиховне") {
			if day == "w4_wed" && i+3 < len(d.Paras) {
				// «Слава, глас тойже: Преполовивше пучину… И ныне, паки тойже».
				g := CleanText(d.Paras[i+3].Text())
				if strings.HasPrefix(strings.ToLower(hip.PlainString(g)), "слава") {
					body := afterColon(g, 1)
					add("matins.aposticha.glory", "sticheron", body, i+3)
					add("matins.aposticha.theotokion", "sticheron", body, i+3)
				} else {
					warnings = append(warnings, fmt.Sprintf("%s %s: no «Слава» at the aposticha", path, day))
				}
			}
			break
		}
		wasTriode := prevTriode
		prevTriode = false
		switch {
		case strings.HasPrefix(plain, "канон крста") || strings.Contains(plain, "канон честнаго крста"):
			state = canon
			tone = toneOf(plain)
			continue
		case state == before:
			continue
		case strings.HasPrefix(plain, "трипеснец") || strings.HasPrefix(plain, "иный"):
			state, prevTriode = triodeMode, true
			continue
		case reCrossOde.MatchString(plain):
			if wasTriode {
				continue // the triode's own heading
			}
			if nOde >= len(crossOdes) {
				warnings = append(warnings, fmt.Sprintf("%s %s: too many odes", path, day))
				continue
			}
			state, ode, nTrop = canon, crossOdes[nOde], 0
			nOde++
			continue
		case strings.HasPrefix(plain, "седальны") || strings.HasPrefix(plain, "седален"):
			state, own = sedalen, toneOf(plain)
			if body := afterColon(text, 3); body != "" {
				add("matins.sedalen.ode3.1", "sedalen", body, i)
			}
			continue
		case strings.HasPrefix(plain, "кондак"):
			own = toneOf(plain)
			body := afterColon(text, 1)
			if strings.HasPrefix(strings.ToLower(hip.PlainString(body)), "глас") {
				body = afterColon(body, 1)
			}
			if body == "" && i+1 < len(d.Paras) {
				i++
				body = CleanText(d.Paras[i].Text())
			}
			add("cross.kontakion", "kontakion", body, i)
			continue
		case strings.HasPrefix(plain, "икос"):
			add("cross.ikos", "ikos", afterColon(text, 1), i)
			continue
		case strings.HasPrefix(plain, "светилен"):
			state = exapostilarion
			continue
		}
		switch state {
		case sedalen:
			switch {
			case strings.HasPrefix(plain, "слава, конец, и ныне") || strings.HasPrefix(plain, "и ныне"):
				add("matins.sedalen.ode3.now", "sedalen", afterColon(text, 1), i)
			case strings.HasPrefix(plain, "слава"):
				add("matins.sedalen.ode3.glory", "sedalen", afterColon(text, 1), i)
			default:
				add("matins.sedalen.ode3.1", "sedalen", text, i)
			}
		case exapostilarion:
			switch {
			case strings.HasPrefix(plain, "подобен"):
			case strings.HasPrefix(plain, "крстобгородичен"):
				add("matins.exapostilarion.theotokion", "theotokion", afterColon(text, 1), i)
			default:
				add("matins.exapostilarion", "exapostilarion", text, i)
			}
		case canon:
			if ode == 0 {
				continue
			}
			base := fmt.Sprintf("cross.ode.%d.", ode)
			switch {
			case strings.HasPrefix(plain, "ирмос:"):
				body := afterColon(text, 1)
				if nTrop == 0 && !seen[base+"irmos"] {
					if cue, ok := crossIrmosCues[fmt.Sprintf("%s.%d", day, ode)]; ok {
						body = cue
					}
					add(base+"irmos", "irmos", body, i)
				} else {
					add(base+"katavasia", "irmos", body, i)
				}
			case strings.HasPrefix(plain, "трочен"):
				add(base+"triadikon", "triadikon", afterColon(text, 1), i)
			case strings.HasPrefix(plain, "бгородичен"):
				body := afterColon(text, 1)
				if !strings.HasPrefix(plain, "бгородичен:") {
					_, rest, _ := strings.Cut(text, " ")
					body = capitalizeFirst(strings.TrimSpace(rest))
				}
				add(base+"theotokion", "theotokion", body, i)
			default:
				nTrop++
				add(fmt.Sprintf("%stroparion.%d", base, nTrop), "troparion", text, i)
			}
		}
	}
	for _, o := range crossOdes {
		if !seen[fmt.Sprintf("cross.ode.%d.irmos", o)] || !seen[fmt.Sprintf("cross.ode.%d.troparion.1", o)] {
			warnings = append(warnings, fmt.Sprintf("%s %s: incomplete ode %d of the Cross's canon", path, day, o))
		}
	}
	for _, k := range []string{"cross.kontakion", "cross.ikos", "matins.sedalen.ode3.1"} {
		if !seen[k] {
			warnings = append(warnings, fmt.Sprintf("%s %s: no %s", path, day, k))
		}
	}
	return units, warnings
}
