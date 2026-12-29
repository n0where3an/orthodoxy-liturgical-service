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
		// A weekday's eve of the Fast: the day's readings and the feast's
		// first three («чтения дне, и праздника 3»); the other two are read
		// at the vespers of the feast itself (annunciation_liturgy.go).
		count := 5
		if sel.Part == "lent_eve" {
			count = 3
		}
		for i := 1; i <= count; i++ {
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
		case sel.Part == "lent_eve" || sel.Part == "wednesday":
			// «Аще же несть преждеосвященных… подобны 3, Триоди: и праздника
			// 5»; with the Presanctified the idiomelon of the day twice
			// before them, on 10.
			v := f.LentVespers
			prosomoia := numbered(v, "lic.prosomoion.")
			if len(prosomoia) < 3 {
				return nil, fmt.Errorf("Annunciation: Triodion %s has %d prosomoia at «Господи, воззвах»", f.LentVespersDay, len(prosomoia))
			}
			if sel.Part == "wednesday" {
				// Two different idiomela (the 5th week) each once.
				stichera = []string{v["lic.idiomelon.1"], v["lic.idiomelon.1"]}
				if second := v["lic.idiomelon.2"]; second != "" {
					stichera[1] = second
				}
			}
			stichera = append(stichera, prosomoia[:3]...)
			stichera = append(stichera, fill(feast, 5)...)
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
		want := 10
		if sel.Part == "lent_eve" {
			want = 8
		}
		if len(stichera) != want || stichera[0] == "" {
			return nil, fmt.Errorf("Annunciation: incomplete stichera for %s", day)
		}
		out = licWithVerses(f, stichera)
		if sel.Part == "friday" || sel.Part == "wednesday" || sel.Part == "lent_eve" {
			out = append(out, end...)
		}
		return out, nil
	case "litiya":
		for i := 1; i <= 3; i++ {
			out = append(out, choir(fmt.Sprintf("%slitiya.%d", annVigil, i)))
		}
		glory, now := annVigil+"litiya.glory", annVigil+"litiya.now"
		// «Аще суббота или неделя, Слава… Да веселятся небеса: И ныне…
		// Благовествует Гавриил: Аще же день постен, Слава, и ныне:
		// Благовествует Гавриил».
		fastDay := f.Day.Weekday >= 1 && f.Day.Weekday <= 5 && f.Day.PaschaOffset >= -48 && f.Day.PaschaOffset < 0
		if akathistSat || fastDay {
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
		if sel.Part == "lent_eve" {
			// «На стиховне самогласен дне, дважды: и мученичен. Слава, и
			// ныне: Днесь радость».
			v, e := lentenVespersSlot(SlotSelector{Part: "aposticha"}, f)
			if e != nil {
				return nil, e
			}
			for i, it := range v {
				if it.Ref == "common.glory" || it.Ref == "common.glory_now" {
					return append(v[:i:i], annEnding("", aposticha+"glory_now")...), nil
				}
			}
			return nil, fmt.Errorf("annunciation: incomplete aposticha of %s", f.LentVespersDay)
		}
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

// annunciationHolyWeek: the matins of the Annunciation on Great Monday,
// Tuesday or Wednesday (Типикон, гл. 48, «Аще случится благовещение во
// святую и великую неделю»): «по обою кафисмах седальны Триоди… По 3-й
// кафисме… седальны праздника… По 3-й песни, кондак дне, и икос: и седален
// праздника… Светилен праздника: Слава, дне: И ныне, праздника. На
// хвалитех стихиры… праздника на 4. Слава, дне… И ныне, праздника: Еже от
// века таинство: На стиховне самогласны дне с припевы их… Слава,
// праздника. Да веселятся небеса: И ныне, дне». «Дне» at the praises and
// the aposticha: Tuesday «Душевною леностию», «Егда приидеши во славе»;
// Wednesday «Днесь Христос приходит», «Господи, яже во многия грехи»;
// Monday (not given) the Triodion's «Слава, и ныне».
func annunciationHolyWeek(name string, sel SlotSelector, f Facts) ([]SlotItem, error) {
	t := f.Triodion
	if strings.HasPrefix(name, "canon_") {
		return annHolyWeekCanon(f, sel.Section)
	}
	need := func(keys ...string) error {
		for _, k := range keys {
			if t[k] == "" {
				return fmt.Errorf("Triodion %s: no %s", f.TriodionDay, k)
			}
		}
		return nil
	}
	praisesGlory, apostichaNow := t["matins.praises.glory_now"], t["matins.aposticha.glory_now"]
	switch f.TriodionDay {
	case "great_tue":
		praisesGlory, apostichaNow = t["matins.praises.sticheron.2"], t["matins.aposticha.sticheron.2"]
	case "great_wed":
		praisesGlory = t["matins.aposticha.sticheron.1"]
	}
	switch name {
	case "sedalny_1", "sedalny_2":
		k := "matins.sedalen." + name[len(name)-1:]
		if err := need(k); err != nil {
			return nil, err
		}
		return []SlotItem{choir(t[k]), reader("common.glory_now"), choir(t[k])}, nil
	case "sedalny_3":
		return []SlotItem{choir(annVigil + "sedalen.1"), reader("common.glory_now"), choir(annVigil + "sedalen.2")}, nil
	case "sedalen":
		if err := need("kontakion", "ikos"); err != nil {
			return nil, err
		}
		s, err := greatMatinsSlot(SlotSelector{From: "gm_sedalen", Part: "feast"}, f)
		return append([]SlotItem{reader(t["kontakion"]), reader(t["ikos"])}, s...), err
	case "exapostilaria":
		if err := need("matins.exapostilarion"); err != nil {
			return nil, err
		}
		const ex = annFeast + "matins.exapostilarion."
		return []SlotItem{choir(ex + "1"), reader("common.glory"), choir(t["matins.exapostilarion"]), reader("common.and_now"), choir(ex + "2")}, nil
	case "praises":
		p, err := annunciationPraises(f, false)
		if err != nil || len(p) < 2 {
			return nil, fmt.Errorf("Annunciation: incomplete praises: %v", err)
		}
		if praisesGlory == "" {
			return nil, fmt.Errorf("Triodion %s: no «Слава» at the praises", f.TriodionDay)
		}
		return append(p[:len(p)-2:len(p)-2], reader("common.glory"), choir(praisesGlory), reader("common.and_now"), choir(annVigil+"praises.now")), nil
	case "aposticha":
		st := numbered(t, "matins.aposticha.sticheron.")
		if len(st) < 3 || apostichaNow == "" {
			return nil, fmt.Errorf("Triodion %s: incomplete aposticha", f.TriodionDay)
		}
		var out []SlotItem
		for i, s := range st {
			if i > 0 {
				out = append(out, reader(fmt.Sprintf("ch.matins.aposticha.verse.%d", i+1)))
			}
			out = append(out, choir(s))
		}
		return append(out, reader("common.glory"), choir(annVigil+"praises.glory"), reader("common.and_now"), choir(apostichaNow)), nil
	}
	return nil, fmt.Errorf("unknown Annunciation Holy Week slot %q", name)
}

// annHolyWeekCanon: «А идеже трипеснец, поем канон праздника со ирмосом на
// 6: и трипеснец на 8. Катавасиа, ирмос Триоди»: the feast's ode, then the
// troparia of the day's triode (diode on Monday; the whole canon on Great
// Thursday and Saturday, its irmos sung too) with «Слава Тебе, Боже наш»
// (the feast's refrain at the 9th), the katavasia its irmos; the feast's
// katavasia where the day has no ode.
func annHolyWeekCanon(f Facts, section string) ([]SlotItem, error) {
	odes, err := parseOdes(section)
	if err != nil {
		return nil, err
	}
	// Great Thursday and Saturday: «и дне со ирмосом на 8».
	withIrmos := f.TriodionDay == "great_thu" || f.TriodionDay == "great_sat"
	var out []SlotItem
	for _, o := range odes {
		num := fmt.Sprint(o)
		a, err := festalCanon(f, num, true)
		if err != nil {
			return nil, err
		}
		i := 0
		for i < len(a) && a[i].Ref != "ch.canon.katavasia" {
			i++
		}
		out = append(out, a[:i]...)
		k := "canon.ode." + num + "."
		tr := numbered(f.Triodion, k+"troparion.")
		if len(tr) == 0 || f.Triodion[k+"irmos"] == "" {
			out = append(out, a[i:]...)
			continue
		}
		ir := f.Triodion[k+"irmos"]
		if withIrmos {
			out = append(out, choir(ir))
		}
		// «На 9-й песни, Честнейшую не поем: но поем припев праздника».
		ref := reader("common.glory_to_thee_our_god")
		rf := refrain(f, 1, "irmos")
		if o == 9 && rf != "" {
			ref = choir(rf)
		}
		for _, t := range tr {
			out = append(out, ref, choir(t))
		}
		out = append(out, reader("ch.canon.katavasia"), choir(ir))
		if o == 9 && withIrmos && rf != "" {
			// «последи ирмос: Странствия владычня: таже припев праздника, и
			// ирмос» (Great Thursday; «Не рыдай мене Мати» on Saturday).
			out = append(out, choir(rf), choir(ir))
		}
	}
	return out, nil
}
