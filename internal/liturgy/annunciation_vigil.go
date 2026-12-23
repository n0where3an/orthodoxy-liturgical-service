package liturgy

import (
	"fmt"
	"strings"
)

// March 25, Mark chapters for the weekends of the Fast.
const (
	annFeast     = "me.03.25."
	annVigil     = annFeast + "vigil."
	annTroparion = annFeast + "troparion.1"
)

func annEnding(glory, now string) []SlotItem {
	if glory == "" {
		return []SlotItem{reader("common.glory_now"), choir(now)}
	}
	return []SlotItem{reader("common.glory"), choir(glory), reader("common.and_now"), choir(now)}
}

// annunciationVigil fills a slot of the Annunciation vigil. The order differs
// when the feast meets a day of the Triodion with its own service: Palm
// Sunday, Lazarus and Akathist Saturdays, and the Sundays of the Fast from
// the Cross (lent3) to St Mary of Egypt (lent5), which add the Octoechos.
func annunciationVigil(name string, sel SlotSelector, f Facts) ([]SlotItem, error) {
	triodion, day := f.Triodion, f.TriodionDay
	palmSunday, crossSunday, lazarusSat, akathistSat := day == "palm", day == "lent3", day == "lazarus", day == "sat_akathist"
	sunday := crossSunday || day == "lent4" || day == "lent5"
	var out []SlotItem
	twice := func(id string) SlotItem { return SlotItem{Ref: id, Repeat: 2, Performer: Choir} }
	station := func(part string) ([]SlotItem, error) {
		return f.ruleSlot("matins.triodion.akathist", "station_"+part, nil)
	}
	if strings.HasPrefix(name, "canon_") {
		return annunciationCanon(f, sel.Section)
	}
	if sel.Part == "loaves" {
		last := annTroparion
		if palmSunday || crossSunday {
			last = triodion["troparion"]
		}
		return []SlotItem{twice(annTroparion), choir(last)}, nil
	}
	switch name {
	case "paremias", "feast_readings":
		for i := 1; i <= 5; i++ {
			id := fmt.Sprintf("%sparemia.%d", annVigil, i)
			out = append(out, litanist("lit.wisdom"), reader(id+".title"), litanist("lit.let_us_attend"), reader(id))
		}
		if palmSunday {
			v, e := f.ruleSlot("vespers.triodion.palm", "paremias", nil)
			return append(out, v...), e
		}
		return out, nil
	case "lord_i_call", "lord_i_call_glory_now":
		const lic = annFeast + "vespers.lic."
		feast := []string{lic + "sticheron.1", lic + "sticheron.2", lic + "sticheron.3"}
		var stichera []string
		glory := ""
		switch {
		case sel.Part == "friday":
			v := f.LentVespers
			stichera = []string{v["lic.idiomelon.1"], v["lic.idiomelon.1"]}
			if f.LentVespersDay == "w6_fri" {
				stichera = append(stichera, feast...)
				stichera = append(stichera, fill(numbered(v, "lic.own."), 5)...)
				glory = v["lic.now"]
			} else {
				stichera = append(stichera, fill(feast, 8)...)
			}
		case palmSunday:
			stichera = append(fill(feast, 6), fill(numbered(triodion, "vespers.lic.sticheron."), 4)...)
			glory = triodion["vespers.lic.sticheron.1"]
		case crossSunday:
			stichera = append(fill(f.Octoechos["gvespers.lic.sticheron"], 3), fill(numbered(triodion, "gvespers.lic.sticheron."), 3)...)
			stichera = append(stichera, fill(feast, 4)...)
			glory = triodion["gvespers.lic.glory"]
		default:
			stichera = append(fill(f.Octoechos["gvespers.lic.sticheron"], 4), fill(feast, 6)...)
		}
		end := annEnding(glory, lic+"glory_now")
		if name == "lord_i_call_glory_now" {
			return end, nil
		}
		if len(stichera) != 10 || stichera[0] == "" {
			return nil, fmt.Errorf("Annunciation: incomplete stichera for %s", day)
		}
		out = licWithVerses(f, stichera)
		if sel.Part == "friday" {
			out = append(out, end...)
		}
		return out, nil
	case "litiya":
		for i := 1; i <= 3; i++ {
			out = append(out, choir(fmt.Sprintf("%slitiya.%d", annVigil, i)))
		}
		glory, now := annVigil+"litiya.glory", annVigil+"litiya.now"
		if akathistSat {
			glory = ""
		}
		if palmSunday || crossSunday || lazarusSat {
			key := "matins.praises.sticheron."
			if palmSunday {
				key = "vespers.litiya.sticheron."
				glory = triodion["vespers.litiya.glory_now"]
			}
			if crossSunday {
				now = triodion["gvespers.lic.glory"]
			}
			for _, id := range fill(numbered(triodion, key), 3) {
				out = append(out, choir(id))
			}
		}
		return append(out, annEnding(glory, now)...), nil
	case "aposticha":
		const aposticha = annFeast + "vespers.aposticha."
		glory := ""
		if palmSunday {
			v, e := f.ruleSlot("vespers.triodion.palm", "aposticha", nil)
			if e != nil {
				return nil, e
			}
			if len(v) == 0 {
				return nil, fmt.Errorf("annunciation: no Palm Sunday aposticha")
			}
			v[len(v)-1] = choir(annVigil + "praises.now")
			return v, nil
		}
		if sunday {
			v, e := svAposticha(Facts{Day: f.Day, Octoechos: f.Octoechos, Tones: f.Tones})
			if e != nil {
				return nil, e
			}
			if len(v) < 2 {
				return nil, fmt.Errorf("annunciation: incomplete Sunday aposticha")
			}
			out = v[:len(v)-2]
			if crossSunday {
				glory = triodion["gvespers.aposticha.glory_now"]
			}
		} else {
			out = []SlotItem{choir(aposticha + "sticheron.1"), reader(aposticha + "verse.2"), choir(aposticha + "sticheron.2"), reader(aposticha + "verse.3"), choir(aposticha + "sticheron.3")}
			if lazarusSat {
				glory = "tp.w6_fri.vespers.lic.glory"
			}
		}
		return append(out, annEnding(glory, aposticha+"glory_now")...), nil
	case "after_gospel":
		if lazarusSat {
			return []SlotItem{choir("oc.1.sun.matins.resurrection_beheld")}, nil
		}
		return nil, nil
	case "gospel", "ps50", "prokeimenon":
		if palmSunday {
			return f.ruleSlot("matins.triodion.palm", name, nil)
		}
		return greatMatinsSlot(SlotSelector{From: "gm_" + name, Part: "feast"}, f)
	case "troparia":
		troparion, glory, now := annTroparion, "", annTroparion
		if sunday {
			troparion = first(f.Octoechos, "troparion")
		}
		if crossSunday || lazarusSat {
			glory = triodion["troparion"]
		}
		if palmSunday {
			now = triodion["troparion"]
		}
		if !sunday && !lazarusSat && !palmSunday {
			return []SlotItem{{Ref: troparion, Repeat: 3, Performer: Choir}}, nil
		}
		return append([]SlotItem{twice(troparion)}, annEnding(glory, now)...), nil
	case "end_troparia":
		if lazarusSat {
			return append([]SlotItem{choir(annTroparion)}, annEnding("", triodion["troparion"])...), nil
		}
		if palmSunday {
			return append([]SlotItem{choir(triodion["troparion"])}, annEnding("", annTroparion)...), nil
		}
		return []SlotItem{choir(annTroparion)}, nil
	case "sedalny_1", "sedalny_2", "sedalny_3":
		if akathistSat {
			return station(sel.Section)
		}
		id := annVigil + "sedalen." + sel.Section
		s := choir(id)
		if palmSunday || lazarusSat {
			s = choir(triodion["matins.sedalen.k"+sel.Section])
			if lazarusSat {
				s = twice(s.Ref)
			}
		}
		return append([]SlotItem{s}, annEnding("", id)...), nil
	case "sedalny_p":
		if sunday || akathistSat {
			out = append(out, choir(annVigil+"sedalen.1"), choir(annVigil+"sedalen.2"))
		}
		return append(out, choir(annVigil+"sedalen.3"), reader("common.glory_now"), choir(annVigil+"sedalen.now")), nil
	case "sedalen":
		if akathistSat {
			v, e := station("3")
			if e != nil {
				return nil, e
			}
			s, e := f.ruleSlot("matins.triodion.akathist", "sedalen", nil)
			return append(v, s...), e
		}
		if lazarusSat || crossSunday || palmSunday {
			s := triodion["matins.sedalen.1"]
			if palmSunday {
				s = triodion["matins.hypakoe"]
			}
			return append([]SlotItem{reader(triodion["kontakion"]), reader(triodion["ikos"]), choir(s)}, annEnding("", annFeast+"matins.sedalen.1")...), nil
		}
		return greatMatinsSlot(SlotSelector{From: "gm_sedalen", Part: "feast"}, f)
	case "kontakion":
		if akathistSat {
			return station("4")
		}
		return []SlotItem{reader(annFeast + "kontakion.1"), reader(annFeast + "matins.ikos.1")}, nil
	case "exapostilaria":
		const ex = annFeast + "matins.exapostilarion."
		s, glory, now := twice(ex+"1"), "", ex+"2"
		if sunday {
			s = choir(fmt.Sprintf("oc.eothinon.%d.exapostilarion", f.Eothinon))
			glory = ex + "1"
		}
		if crossSunday {
			glory = triodion["matins.exapostilarion.1"]
		}
		if lazarusSat {
			now = triodion["matins.exapostilarion.1"]
		}
		return append([]SlotItem{s}, annEnding(glory, now)...), nil
	case "praises":
		return annunciationPraises(f, sunday)
	}
	return nil, fmt.Errorf("unknown Annunciation slot %q", name)
}

func annunciationPraises(f Facts, sunday bool) ([]SlotItem, error) {
	triodion := f.Triodion
	const p = annVigil + "praises."
	stichera := []string{p + "1", p + "2", p + "3", p + "4"}
	var out []SlotItem
	glory, now := "", p+"now"
	switch f.TriodionDay {
	case "lazarus", "palm":
		stichera = append(stichera[:3], fill(numbered(triodion, "matins.praises.sticheron."), 3)...)
		glory = triodion["matins.praises.glory"]
		if f.TriodionDay == "palm" {
			glory, now = annVigil+"litiya.glory", triodion["vespers.litiya.glory_now"]
		}
	case "sat_akathist":
		now = annVigil + "litiya.glory"
	default:
		if sunday {
			stichera = append(fill(f.Octoechos["matins.praises.sticheron"], 4), append(stichera[:3], now)...)
			glory, now = triodion["matins.praises.glory"], "oc.sun.praises.now"
		}
	}
	for i, v := range praisesVerses[len(praisesVerses)-len(stichera):] {
		if f.TriodionDay == "lazarus" && i >= 4 {
			v = triodion[fmt.Sprintf("matins.praises.verse.%d", i+3)]
		}
		out = append(out, reader(v), choir(stichera[i]))
	}
	if sunday {
		out = append(out, reader("tp.lent2.matins.praises.extra_verse"), choir(glory))
	}
	return append(out, annEnding(glory, now)...), nil
}

// A single heading per ode. On Sunday the resurrectional canon supplies
// the irmos, and the Magnificat replaces the festal ninth-ode refrains.
func annunciationCanon(f Facts, section string) ([]SlotItem, error) {
	day := f.TriodionDay
	if day == "sat_lent3" || day == "sat_lent4" {
		return festalCanon(f, section, true)
	}
	odes, e := parseOdes(section)
	if e != nil {
		return nil, e
	}
	var out []SlotItem
	for _, o := range odes {
		num := fmt.Sprint(o)
		key := "matins.canon.1.ode." + num
		switch day {
		case "palm", "lazarus", "sat_akathist":
			a, e := festalCanon(f, num, true)
			if e != nil {
				return nil, e
			}
			i := 0
			for i < len(a) && a[i].Ref != "ch.canon.katavasia" {
				i++
			}
			out = append(out, a[:i]...)
			if day == "sat_akathist" {
				for _, t := range numbered(f.Triodion, "akathist_canon.ode."+num+".troparion.") {
					if o == 9 {
						out = append(out, choir("sl.vespers.most_holy_theotokos_save_us"))
					}
					out = append(out, choir(t))
				}
				out = append(out, a[i:]...)
				continue
			}
			rule, start := "matins.triodion.palm", 1
			if day == "lazarus" {
				rule, start = "matins.triodion.lazarus", 2
			}
			other, e := f.ruleSlot(rule, "canon_1_3", map[string]any{"odes": []int64{int64(o)}})
			if e != nil {
				return nil, e
			}
			if len(other) < start+2 {
				return nil, fmt.Errorf("annunciation: incomplete %s canon, ode %s", day, num)
			}
			for _, item := range other[start : len(other)-2] {
				if o == 9 && strings.Contains(item.Ref, ".troparion.") {
					out = append(out, choir("common.glory_to_thee_our_god"))
				}
				out = append(out, item)
			}
			if day == "palm" {
				out = append(out, a[i:]...)
			}
			out = append(out, other[len(other)-2:]...)
			if day == "lazarus" && o == 9 {
				out = append(out, a[i:]...)
			}
		default:
			out = append(out, reader("ch.canon.ode."+num))
			out = append(out, odeOn(first(f.Octoechos, key+".irmos"), f.Octoechos[key+".troparion"], first(f.Octoechos, key+".theotokion"), 4)...)
			k := "canon.ode." + num + "."
			t := numbered(f.Triodion, k+"troparion.")
			if g := f.Triodion[k+"glory"]; g != "" {
				t = append(t, g)
			}
			out = append(out, odeOn("", t, f.Triodion[k+"theotokion"], 4)...)
			out = append(out, odeOn("", mainMenaion(f, key+".troparion"), firstMain(f, key+".theotokion"), 6)...)
			out = append(out, reader("ch.canon.katavasia"), choir(firstMain(f, key+".irmos")))
		}
	}
	return out, nil
}
