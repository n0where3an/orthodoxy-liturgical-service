package orthlib

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

// Canons of the Triodion sung at compline. A compline is planned for the day
// it begins (internal/liturgy), so its units are that day's,
// tp.<day>.compline.*:
//
//   - the evening of the Sunday of Orthodoxy (ned_1sedm.hip: «На повечерии
//     поем канон святым пророком… Феофаново, глас 5»; Типикон, гл. 49: «в
//     сию же 1-ю неделю на повечерии поем канон святых пророков»), then
//     «стихиры пророком, глас 1» — tp.w2_mon.compline.*;
//   - the evening of Friday before Lazarus Saturday (sedm_vayi.hip: «на
//     повечерии поем настоящий канон, творение… Андреа Критскаго… Глас 1»,
//     with the 2nd ode; «вместо Достойно, ирмос: Сотвори державу») —
//     tp.lazarus.compline.*;
//   - Holy Week (Типикон, гл. 49: «трипеснец господина Андреа Критскаго.
//     Ирмос по дважды… и последи ирмос оба лика вкупе»), each in the file of
//     the day after the evening: Palm Sunday evening (pn_vel.hip, odes 1, 8,
//     9) — tp.great_mon.compline.*; Monday evening (vt_vel.hip, odes 2, 8, 9;
//     the 2nd ode twice, «Иный»: canon.ode.2.2.*) — tp.great_tue; Tuesday
//     evening (sr_vel.hip, odes 3, 8, 9) — tp.great_wed; Wednesday evening
//     (cht_vel.hip, odes 4, 8, 9) — tp.great_thu, each of these with a
//     sedalen after its first ode; Thursday evening (pt_vel.hip, odes 5, 8,
//     9; Типикон, гл. 49: «трипеснец поется, глас 8, песнь 5, ирмос: Мрак
//     души моея») — tp.great_fri.
//
// Units:
//
//	canon.ode.<o>.irmos              — whole, or its first words (SupplementIrmoi)
//	canon.ode.<o>.troparion.<n>, .glory (or the triadikon), .theotokion
//	sedalen                          — after the 6th ode (the prophets), the 1st (Holy Week)
//	sticheron.<n>, sticheron.theotokion — the prophets', glas 1
var triodionComplines = []struct {
	day, file, start, canon string
	odes                    []int
	glory                   bool // every ode has «Слава» and «И ныне»
}{
	{"w2_mon", "ned_1sedm.hip", "на повечерии", "поем канон", crossOdes, true},
	{"lazarus", "sedm_vayi.hip", "на повечерии поем настоящий канон", "на повечерии поем настоящий канон", []int{1, 2, 3, 4, 5, 6, 7, 8, 9}, true},
	// The compline stands at the head of the file ("" — its first paragraph).
	{"great_mon", "pn_vel.hip", "", "повечерие глаголем", []int{1, 8, 9}, true},
	{"great_tue", "vt_vel.hip", "", "повечерие глаголем", []int{2, 8, 9}, true},
	{"great_wed", "sr_vel.hip", "", "на немже поем", []int{3, 8, 9}, true},
	{"great_thu", "cht_vel.hip", "", "на немже поем", []int{4, 8, 9}, true},
	{"great_fri", "pt_vel.hip", "", "повечерие глаголем", []int{5, 8, 9}, true},
}

// reTriadikon: «Троичен:» (Holy Week).
var reTriadikon = regexp.MustCompile(`^тр\S*чен:`)

// ImportTriodionCompline parses the canons of the Triodion sung at compline.
func ImportTriodionCompline(root string) ([]corpus.Unit, []string, error) {
	var units []corpus.Unit
	var warnings []string
	for _, c := range triodionComplines {
		path := filepath.Join(root, "triodion", "pt", c.file)
		d, err := LoadDoc(path)
		if err != nil {
			return nil, nil, err
		}
		start := -1
		for i, p := range d.Paras {
			if strings.HasPrefix(strings.ToLower(hip.PlainString(CleanText(p.Text()))), c.start) {
				start = i
				break
			}
		}
		if start < 0 {
			return nil, nil, fmt.Errorf("%s: no compline", path)
		}
		got, w := parseTriodionCompline(d, start, c.day, c.canon, c.odes, c.glory, path)
		units = append(units, got...)
		warnings = append(warnings, w...)
	}
	return units, warnings, nil
}

func parseTriodionCompline(d *Doc, start int, day, canonHead string, odes []int, glory bool, path string) ([]corpus.Unit, []string) {
	var units []corpus.Unit
	var warnings []string
	seen := map[string]bool{}
	tone := 0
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
		units = append(units, corpus.Unit{ID: "tp." + day + ".compline." + key, Body: body, Kind: kind, Tone: tone, Lang: "cu",
			SourceID: "orthlib.triodion_postnaya", Book: "triodion", Meta: map[string]any{"file": filepath.Base(path), "paragraph": i}})
	}
	const (
		before = iota
		canon
		sedalen
		stichera
	)
	state, ode, nOde, nTrop, nSt, canonTone := before, 0, 0, 0, 0, 0
	odeKey := ""     // "2", or "2.2" for the second canon of the ode («Иный»)
	trinity := false // after «Благословим Отца»: the triadikon follows
	irmos := func(text string, i int) {
		_, body, _ := strings.Cut(text, ":")
		add("canon.ode."+odeKey+".irmos", "irmos", strings.TrimSpace(body), i)
	}
	last := func() bool { return nOde == len(odes) }
loop:
	for i := start; i < len(d.Paras); i++ {
		text := CleanText(d.Paras[i].Text())
		plain := strings.ToLower(hip.PlainString(text))
		switch {
		case plain == "":
			continue
		case state == before && strings.HasPrefix(plain, canonHead):
			state, tone = canon, toneOf(plain)
			canonTone = tone
			continue
		case state == before:
			continue
		case strings.HasPrefix(plain, "вместо достойно"),
			strings.Contains(plain, "на утрени"), strings.HasPrefix(plain, "ведомо"),
			strings.HasPrefix(plain, "последование"):
			break loop
		case strings.HasPrefix(plain, "песнь "):
			if nOde >= len(odes) {
				warnings = append(warnings, fmt.Sprintf("%s %s: too many odes", path, day))
				continue
			}
			state, ode, nTrop, trinity = canon, odes[nOde], 0, false
			odeKey = fmt.Sprint(ode)
			nOde++
			// «Песнь 7. Ирмос: Превозносимый отцев:» — one paragraph.
			if k := strings.Index(text, "."); k >= 0 && strings.Contains(plain, "ирмос:") {
				irmos(text[k+1:], i)
			}
			continue
		case strings.HasPrefix(plain, "седален"):
			state, tone = sedalen, toneOf(plain)
			continue
		case strings.HasPrefix(plain, "таже стихиры"):
			state, tone = stichera, toneOf(plain)
			continue
		case strings.HasPrefix(plain, "припев"),
			strings.HasPrefix(plain, "хвалим"), strings.HasPrefix(plain, "таже: хвалим"):
			continue
		case state == canon && (strings.HasPrefix(plain, "иный") || strings.HasPrefix(plain, "ин, глас")):
			odeKey, nTrop = fmt.Sprintf("%d.2", ode), 0
			continue
		case state == canon && (strings.HasPrefix(plain, "благословим отца") || strings.HasPrefix(plain, "блгословим оца")):
			trinity = true
			continue
		// The irmos again, «оба лика вкупе» (Holy Week): «И паки ирмос»,
		// «Таже ирмос», «Ирмос: <incipit>:» a second time; the last ode's
		// ends the triode, as «Ирмос 9-я песни… за Достойно».
		case state == canon && (strings.HasPrefix(plain, "и паки ирмос") || strings.HasPrefix(plain, "таже ирмос") ||
			strings.HasPrefix(plain, "ирмос ") ||
			strings.HasPrefix(plain, "ирмос:") && seen["canon.ode."+odeKey+".irmos"]):
			if last() {
				break loop
			}
			continue
		}
		switch state {
		case canon:
			switch {
			case strings.HasPrefix(plain, "ирмос:"):
				irmos(text, i)
			case strings.HasPrefix(plain, "слава:") || strings.HasPrefix(plain, "слава, тр") || reTriadikon.MatchString(plain):
				add("canon.ode."+odeKey+".glory", "troparion", afterColon(text, 1), i)
			case trinity:
				add("canon.ode."+odeKey+".glory", "troparion", text, i)
			case strings.HasPrefix(plain, "бгородичен:") || strings.HasPrefix(plain, "и ныне, бгородичен:") ||
				strings.HasPrefix(plain, "и ныне:"):
				add("canon.ode."+odeKey+".theotokion", "theotokion", afterColon(text, 1), i)
			default:
				nTrop++
				add(fmt.Sprintf("canon.ode.%s.troparion.%d", odeKey, nTrop), "troparion", text, i)
			}
			trinity = false
		case sedalen:
			if strings.HasPrefix(plain, "подобен") {
				continue
			}
			add("sedalen", "sedalen", text, i)
			state, tone = canon, canonTone
		case stichera:
			switch {
			case strings.HasPrefix(plain, "подобен") || strings.HasPrefix(plain, "прехвальнии:"):
			case strings.HasPrefix(plain, "слава, и ныне"):
				add("sticheron.theotokion", "theotokion", afterColon(text, 1), i)
				break loop
			default:
				nSt++
				add(fmt.Sprintf("sticheron.%d", nSt), "sticheron", text, i)
			}
		}
	}
	want := []string{"irmos", "troparion.1"}
	if glory {
		want = append(want, "glory", "theotokion")
	}
	for _, o := range odes {
		for _, k := range want {
			if o == 2 && (k == "glory" || k == "theotokion") {
				continue // the Lazarus canon's 2nd ode has neither
			}
			if !seen[fmt.Sprintf("canon.ode.%d.%s", o, k)] {
				warnings = append(warnings, fmt.Sprintf("%s %s: no canon.ode.%d.%s", path, day, o, k))
			}
		}
	}
	if day == "w2_mon" && (!seen["sedalen"] || !seen["sticheron.theotokion"]) {
		warnings = append(warnings, fmt.Sprintf("%s: no sedalen or stichera of the prophets", path))
	}
	if strings.HasPrefix(day, "great_") && day != "great_fri" && !seen["sedalen"] {
		warnings = append(warnings, fmt.Sprintf("%s: no sedalen", path))
	}
	if day == "great_tue" {
		for _, k := range []string{"irmos", "troparion.1", "glory", "theotokion"} {
			if !seen["canon.ode.2.2."+k] {
				warnings = append(warnings, fmt.Sprintf("%s %s: no canon.ode.2.2.%s", path, day, k))
			}
		}
	}
	return units, warnings
}
