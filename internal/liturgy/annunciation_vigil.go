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

func annunciationVigil(name string, sel SlotSelector, f Facts) ([]SlotItem, error) {
	tp, d := f.Triodion, f.TriodionDay
	palm, cross, laz, ak := d == "palm", d == "lent3", d == "lazarus", d == "sat_akathist"
	sun := cross || d == "lent4" || d == "lent5"
	var out []SlotItem
	twice := func(id string) SlotItem { return SlotItem{Ref: id, Repeat: 2, Performer: Choir} }
	station := func(n string) ([]SlotItem, error) {
		return akathistMatinsSlot(SlotSelector{From: "ak_station", Part: n}, f)
	}
	if strings.HasPrefix(name, "canon_") {
		return annunciationCanon(f, sel.Section)
	}
	if sel.Part == "loaves" {
		last := annTroparion
		if palm || cross {
			last = tp["troparion"]
		}
		return []SlotItem{twice(annTroparion), choir(last)}, nil
	}
	switch name {
	case "paremias", "feast_readings":
		for i := 1; i <= 5; i++ {
			id := fmt.Sprintf("%sparemia.%d", annVigil, i)
			out = append(out, litanist("lit.wisdom"), reader(id+".title"), litanist("lit.let_us_attend"), reader(id))
		}
		if palm {
			v, e := palmVigilSlot(SlotSelector{From: "vv_paremias"}, f)
			return append(out, v...), e
		}
		return out, nil
	case "lord_i_call", "lord_i_call_glory_now":
		const lic = annFeast + "vespers.lic."
		feast := []string{lic + "sticheron.1", lic + "sticheron.2", lic + "sticheron.3"}
		var st []string
		glory := ""
		switch {
		case sel.Part == "friday":
			v := f.LentVespers
			st = []string{v["lic.idiomelon.1"], v["lic.idiomelon.1"]}
			if f.LentVespersDay == "w6_fri" {
				st = append(st, feast...)
				st = append(st, fill(numbered(v, "lic.own."), 5)...)
				glory = v["lic.now"]
			} else {
				st = append(st, fill(feast, 8)...)
			}
		case palm:
			st = append(fill(feast, 6), fill(numbered(tp, "vespers.lic.sticheron."), 4)...)
			glory = tp["vespers.lic.sticheron.1"]
		case cross:
			st = append(fill(f.Octoechos["gvespers.lic.sticheron"], 3), fill(numbered(tp, "gvespers.lic.sticheron."), 3)...)
			st = append(st, fill(feast, 4)...)
			glory = tp["gvespers.lic.glory"]
		default:
			st = append(fill(f.Octoechos["gvespers.lic.sticheron"], 4), fill(feast, 6)...)
		}
		end := annEnding(glory, lic+"glory_now")
		if name == "lord_i_call_glory_now" {
			return end, nil
		}
		if len(st) != 10 || st[0] == "" {
			return nil, fmt.Errorf("Annunciation: incomplete stichera for %s", d)
		}
		out = licWithVerses(f, st)
		if sel.Part == "friday" {
			out = append(out, end...)
		}
		return out, nil
	case "litiya":
		for i := 1; i <= 3; i++ {
			out = append(out, choir(fmt.Sprintf("%slitiya.%d", annVigil, i)))
		}
		g, n := annVigil+"litiya.glory", annVigil+"litiya.now"
		if ak {
			g = ""
		}
		if palm || cross || laz {
			key := "matins.praises.sticheron."
			if palm {
				key = "vespers.litiya.sticheron."
				g = tp["vespers.litiya.glory_now"]
			}
			if cross {
				n = tp["gvespers.lic.glory"]
			}
			for _, id := range fill(numbered(tp, key), 3) {
				out = append(out, choir(id))
			}
		}
		return append(out, annEnding(g, n)...), nil
	case "aposticha":
		const a = annFeast + "vespers.aposticha."
		glory := ""
		if palm {
			v, e := palmVigilSlot(SlotSelector{From: "vv_aposticha"}, f)
			if e != nil {
				return nil, e
			}
			v[len(v)-1] = choir(annVigil + "praises.now")
			return v, nil
		}
		if sun {
			v, e := svAposticha(Facts{Day: f.Day, Octoechos: f.Octoechos, Tones: f.Tones})
			if e != nil {
				return nil, e
			}
			out = v[:len(v)-2]
			if cross {
				glory = tp["gvespers.aposticha.glory_now"]
			}
		} else {
			out = []SlotItem{choir(a + "sticheron.1"), reader(a + "verse.2"), choir(a + "sticheron.2"), reader(a + "verse.3"), choir(a + "sticheron.3")}
			if laz {
				glory = "tp.w6_fri.vespers.lic.glory"
			}
		}
		return append(out, annEnding(glory, a+"glory_now")...), nil
	case "after_gospel":
		if laz {
			return []SlotItem{choir("oc.1.sun.matins.resurrection_beheld")}, nil
		}
		return nil, nil
	case "gospel", "ps50", "prokeimenon":
		if palm {
			return palmVigilSlot(SlotSelector{From: "vm_" + name}, f)
		}
		return greatMatinsSlot(SlotSelector{From: "gm_" + name, Part: "feast"}, f)
	case "troparia":
		t, g, n := annTroparion, "", annTroparion
		if sun {
			t = first(f.Octoechos, "troparion")
		}
		if cross || laz {
			g = tp["troparion"]
		}
		if palm {
			n = tp["troparion"]
		}
		if !sun && !laz && !palm {
			return []SlotItem{{Ref: t, Repeat: 3, Performer: Choir}}, nil
		}
		return append([]SlotItem{twice(t)}, annEnding(g, n)...), nil
	case "end_troparia":
		if laz {
			return append([]SlotItem{choir(annTroparion)}, annEnding("", tp["troparion"])...), nil
		}
		if palm {
			return append([]SlotItem{choir(tp["troparion"])}, annEnding("", annTroparion)...), nil
		}
		return []SlotItem{choir(annTroparion)}, nil
	case "sedalny_1", "sedalny_2", "sedalny_3":
		if ak {
			return station(sel.Section)
		}
		id := annVigil + "sedalen." + sel.Section
		s := choir(id)
		if palm || laz {
			s = choir(tp["matins.sedalen.k"+sel.Section])
			if laz {
				s = twice(s.Ref)
			}
		}
		return append([]SlotItem{s}, annEnding("", id)...), nil
	case "sedalny_p":
		if sun || ak {
			out = append(out, choir(annVigil+"sedalen.1"), choir(annVigil+"sedalen.2"))
		}
		return append(out, choir(annVigil+"sedalen.3"), reader("common.glory_now"), choir(annVigil+"sedalen.now")), nil
	case "sedalen":
		if ak {
			v, e := station("3")
			if e != nil {
				return nil, e
			}
			s, e := akathistMatinsSlot(SlotSelector{From: "ak_sedalen"}, f)
			return append(v, s...), e
		}
		if laz || cross || palm {
			s := tp["matins.sedalen.1"]
			if palm {
				s = tp["matins.hypakoe"]
			}
			return append([]SlotItem{reader(tp["kontakion"]), reader(tp["ikos"]), choir(s)}, annEnding("", annFeast+"matins.sedalen.1")...), nil
		}
		return greatMatinsSlot(SlotSelector{From: "gm_sedalen", Part: "feast"}, f)
	case "kontakion":
		if ak {
			return station("4")
		}
		return []SlotItem{reader(annFeast + "kontakion.1"), reader(annFeast + "matins.ikos.1")}, nil
	case "exapostilaria":
		const ex = annFeast + "matins.exapostilarion."
		s, g, n := twice(ex+"1"), "", ex+"2"
		if sun {
			s = choir(fmt.Sprintf("oc.eothinon.%d.exapostilarion", f.Eothinon))
			g = ex + "1"
		}
		if cross {
			g = tp["matins.exapostilarion.1"]
		}
		if laz {
			n = tp["matins.exapostilarion.1"]
		}
		return append([]SlotItem{s}, annEnding(g, n)...), nil
	case "praises":
		return annunciationPraises(f, sun)
	}
	return nil, fmt.Errorf("unknown Annunciation slot %q", name)
}

func annunciationPraises(f Facts, sun bool) ([]SlotItem, error) {
	tp := f.Triodion
	const p = annVigil + "praises."
	st := []string{p + "1", p + "2", p + "3", p + "4"}
	var out []SlotItem
	g, n := "", p+"now"
	switch f.TriodionDay {
	case "lazarus", "palm":
		st = append(st[:3], fill(numbered(tp, "matins.praises.sticheron."), 3)...)
		g = tp["matins.praises.glory"]
		if f.TriodionDay == "palm" {
			g, n = annVigil+"litiya.glory", tp["vespers.litiya.glory_now"]
		}
	case "sat_akathist":
		n = annVigil + "litiya.glory"
	default:
		if sun {
			st = append(fill(f.Octoechos["matins.praises.sticheron"], 4), append(st[:3], n)...)
			g, n = tp["matins.praises.glory"], "oc.sun.praises.now"
		}
	}
	for i, v := range praisesVerses[len(praisesVerses)-len(st):] {
		if f.TriodionDay == "lazarus" && i >= 4 {
			v = tp[fmt.Sprintf("matins.praises.verse.%d", i+3)]
		}
		out = append(out, reader(v), choir(st[i]))
	}
	if sun {
		out = append(out, reader("tp.lent2.matins.praises.extra_verse"), choir(g))
	}
	return append(out, annEnding(g, n)...), nil
}

// A single heading per ode. On Sunday the resurrectional canon supplies
// the irmos, and the Magnificat replaces the festal ninth-ode refrains.
func annunciationCanon(f Facts, section string) ([]SlotItem, error) {
	d := f.TriodionDay
	if d == "sat_lent3" || d == "sat_lent4" {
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
		switch d {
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
			if d == "sat_akathist" {
				for _, t := range numbered(f.Triodion, "akathist_canon.ode."+num+".troparion.") {
					if o == 9 {
						out = append(out, choir("sl.vespers.most_holy_theotokos_save_us"))
					}
					out = append(out, choir(t))
				}
				out = append(out, a[i:]...)
				continue
			}
			canon, start := palmCanon, 1
			if d == "lazarus" {
				canon, start = lazarusCanon, 2
			}
			other, e := canon(f, num)
			if e != nil {
				return nil, e
			}
			for _, item := range other[start : len(other)-2] {
				if o == 9 && strings.Contains(item.Ref, ".troparion.") {
					out = append(out, choir("common.glory_to_thee_our_god"))
				}
				out = append(out, item)
			}
			if d == "palm" {
				out = append(out, a[i:]...)
			}
			out = append(out, other[len(other)-2:]...)
			if d == "lazarus" && o == 9 {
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
