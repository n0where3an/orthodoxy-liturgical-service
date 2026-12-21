package liturgy

import (
	"fmt"
	"time"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

// Days of the Fast that take the polyeleos of 24 February or 9 March
// when it is transferred, by their offset from Pascha.
const (
	forgivenessSunday  = -49
	cleanMonday        = -48
	firstWeekFriday    = -44
	theodoreSaturday   = -43
	crossWeekTuesday   = -26
	crossWednesday     = -25
	fifthWeekTuesday   = -19
	greatCanonThursday = -17
	akathistSaturday   = -15
	fifthSunday        = -14
	lazarusEve         = -9 // the Friday before Lazarus Saturday
)

// lazarusSaturday: its own service displaces the Menaion's.
const lazarusSaturday = -8

// Typikon ch. 48, 24 February and 9 March. For the alternative on
// Tuesday–Friday of week one use St Theodore's Saturday.
func lentSaintDay(day calendar.DayContext) (calendar.MonthDay, bool) {
	o := day.PaschaOffset
	if o < forgivenessSunday || o > lazarusEve {
		return day.Menaion, false
	}
	for _, delta := range []int{0, 1, 2, -1, -2, -3, -4, -5} {
		// Only the days that receive a transferred feast look at their neighbours.
		if delta != 0 && o != forgivenessSunday && o != theodoreSaturday && o != crossWeekTuesday && o != fifthWeekTuesday && o != fifthSunday {
			break
		}
		md := day.Menaion
		if delta != 0 {
			md = calendar.NewDayContext(day.Date.AddDays(delta)).Menaion
		}
		john := md.Month == time.February && md.Day == 24
		martyrs := md.Month == time.March && md.Day == 9
		if !john && !martyrs {
			continue
		}
		from := o + delta
		target := from
		switch {
		case from == cleanMonday && john:
			target = forgivenessSunday
		case from >= cleanMonday && from <= firstWeekFriday:
			target = theodoreSaturday
		case martyrs && from == crossWednesday:
			target = crossWeekTuesday
		case martyrs && from == greatCanonThursday:
			target = fifthWeekTuesday
		case martyrs && from == akathistSaturday:
			target = fifthSunday
		}
		if target == o && from >= cleanMonday {
			return md, true
		}
	}
	return day.Menaion, false
}

func lentSaintSlot(name string, f Facts) ([]SlotItem, error) {
	t, k := firstMain(f, "troparion"), firstMain(f, "kontakion")
	switch name {
	case "troparion":
		return []SlotItem{reader("common.glory"), reader(t)}, nil
	case "kontakion":
		return []SlotItem{reader(k)}, nil
	case "troparia_1", "end_troparia", "troparia":
		th, err := resurrectionalTheotokion(f, t)
		if err != nil {
			return nil, err
		}
		return []SlotItem{choir(t), choir("common.glory_now"), choir(th)}, nil
	case "sedalny_1", "sedalny_2":
		section := "2"
		if name == "sedalny_2" {
			section = "3"
		}
		return lentenMatinsSlot(SlotSelector{From: "lm_sedalny", Section: section}, f)
	case "sedalny_3":
		return []SlotItem{choir(firstMain(f, "matins.k_sedalen.1")), reader("common.glory"), choir(firstMain(f, "matins.k_sedalen.2")), reader("common.and_now"), choir(firstMain(f, "matins.k_sedalen.2.theotokion"))}, nil
	case "aposticha":
		out, err := lentenMatinsSlot(SlotSelector{From: "lm_aposticha"}, f)
		if err != nil {
			return nil, err
		}
		if len(out) < 6 {
			return nil, fmt.Errorf("lent saint: incomplete aposticha")
		}
		g, th := firstMain(f, "matins.aposticha.glory"), firstMain(f, "matins.aposticha.theotokion")
		if g == "" {
			g = firstMain(f, "vespers.aposticha.glory")
			th = out[len(out)-1].Ref
		}
		return append(out[:5], reader("common.glory"), choir(g), reader("common.and_now"), choir(th)), nil
	case "lord_i_call":
		return lentSaintLIC(f)
	case "feast_readings":
		f.Menaion = f.NextMenaion
		f.MainPrefix = "me"
		return gvParemias(f)
	case "gospel":
		p := firstMain(f, "lit.prokeimenon")
		a, g := firstMain(f, "lit.apostle"), firstMain(f, "lit.gospel")
		if p == "" || g == "" || a == "" || f.Tones[p] == 0 {
			return nil, fmt.Errorf("incomplete polyeleos readings for %v", f.Day.Date)
		}
		out := prokeimenonBlock(f.Tones[p], p, p+".verse")
		ap, err := announcedReadings("apostle", []string{a})
		if err != nil {
			return nil, err
		}
		out = append(out, ap...)
		out = append(out, reader("lit.alleluia.tone.4"), choir("common.alleluia.thrice"))
		for _, v := range mainMenaion(f, "lit.alleluia.verse") {
			out = append(out, reader(v), choir("common.alleluia.thrice"))
		}
		return append(out, holyWeekGospel(g)...), nil
	case "kinonik":
		return []SlotItem{choir(firstMain(f, "lit.kinonik")), choir("common.alleluia.thrice")}, nil
	}
	return nil, fmt.Errorf("unknown polyeleos slot %q", name)
}

func lentSaintLIC(f Facts) ([]SlotItem, error) {
	v := f.LentVespers
	st := numbered(v, "lic.idiomelon.")
	if len(st) == 0 && v["aposticha.idiomelon"] != "" {
		st = []string{v["aposticha.idiomelon"]}
	}
	if len(st) == 0 {
		return nil, fmt.Errorf("%s: missing idiomelon", f.LentVespersDay)
	}
	st = fill(st, 2)
	if f.NextLentSaint && f.LentVespersDay == "w1_fri" {
		st = append(st, fill(numbered(v, "lic.own."), 4)...)
	} else if f.Day.Weekday == time.Friday {
		st = append(st, fill(f.NextOctoechos["vespers.lic.sticheron"], 4)...)
	} else {
		m := v["lic.martyricon"]
		if m == "" {
			m = v["aposticha.martyricon"]
		}
		if m == "" {
			return nil, fmt.Errorf("%s: missing martyricon", f.LentVespersDay)
		}
		st = append(st, m)
		st = append(st, fill(numbered(v, "lic.prosomoion."), 3)...)
	}
	men := f.Menaion
	if f.NextLentSaint {
		men = f.NextMenaion
	}
	base := "vespers.lic."
	if !f.NextLentSaint && len(men["presanctified.sticheron"]) > 0 {
		base = "presanctified."
	}
	h := men[base+"sticheron"]
	g := first(men, base+"glory")
	if len(h) == 0 || g == "" || len(st) != 6 {
		return nil, fmt.Errorf("%s: incomplete polyeleos stichera", f.LentVespersDay)
	}
	st = append(st, fill(h, 4)...)
	tone := f.Tones[g]
	if f.Day.Weekday == time.Friday {
		tone = f.Day.Tone
	}
	th := bogorTheotokion(tone, "lic")
	if th == "" {
		return nil, fmt.Errorf("unknown tone for %s", g)
	}
	return append(licWithVerses(f, st), reader("common.glory"), choir(g), reader("common.and_now"), choir(th)), nil
}

func lentMondayVespers(name string, f Facts) ([]SlotItem, error) {
	eve := func(s string) string { return f.Triodion["eve."+s] }
	prok := "tp.w4_mon.eve."
	if f.TriodionDay == "w3_mon" || f.TriodionDay == "w5_mon" {
		prok = "tp.w3_mon.eve."
	}
	switch name {
	case "lord_i_call":
		st := fill(numbered(f.Triodion, "eve.lic."), 4)
		st = append(st, fill(mainMenaion(f, "vespers.lic.sticheron"), 6)...)
		if len(st) != 10 {
			return nil, fmt.Errorf("incomplete Sunday evening stichera for %s", f.TriodionDay)
		}
		return licWithVerses(f, st), nil
	case "lord_i_call_glory_now":
		g := firstMain(f, "vespers.lic.glory")
		return []SlotItem{reader("common.glory"), choir(g), reader("common.and_now"), choir(bogorTheotokion(f.Tones[g], "lic"))}, nil
	case "prokeimenon":
		return []SlotItem{choir(prok + "prok")}, nil
	case "prokeimenon_verse":
		return []SlotItem{reader(prok + "verse.1"), choir(prok + "prok"), reader(prok + "verse.2"), choir(prok + "prok"), reader(prok + "verse.3")}, nil
	case "aposticha":
		g := firstMain(f, "vespers.aposticha.glory")
		return []SlotItem{choir(eve("idiomelon")), reader("ch.vespers.aposticha.verse.2"), choir(eve("second")), reader("ch.vespers.aposticha.verse.3"), choir(eve("martyr")), reader("common.glory"), choir(g), reader("common.and_now"), choir(bogorTheotokion(f.Tones[g], "aposticha"))}, nil
	}
	return nil, fmt.Errorf("unknown Sunday evening slot %q", name)
}

// On ordinary Lenten Sundays the commemoration of the ascetic gives way
// to the polyeleos. Keep the Sunday of Orthodoxy, Cross and Theodore propers.
func lentWeekend(f Facts, service string, slots map[string][]SlotItem) error {
	d := f.TriodionDay
	theodore := d == "sat_lent1"
	sun := f.Day.Weekday == time.Sunday
	special := d == "lent1" || d == "lent3"
	t, k := firstMain(f, "troparion"), firstMain(f, "kontakion")
	pr := triodionProfiles[d]
	dayT, dayK := pr.unit(f, pr.troparion), pr.unit(f, pr.kontakion)
	if HourPosition(service) > 0 {
		if theodore {
			slots["troparion_first"] = []SlotItem{reader(t)}
			slots["troparion"] = []SlotItem{reader(dayT)}
		}
		if theodore || special {
			if HourPosition(service)%2 == 0 {
				slots["kontakion"] = []SlotItem{reader(dayK)}
			} else {
				slots["kontakion"] = []SlotItem{reader(k)}
			}
		}
		return nil
	}
	switch service {
	case "vespers":
		oct := f.Octoechos["gvespers.lic.sticheron"]
		men := mainMenaion(f, "vespers.lic.sticheron")
		if special {
			st := fill(oct, 3)
			st = append(st, fill(numbered(f.Triodion, "gvespers.lic.sticheron."), 4)...)
			st = append(st, fill(men, 3)...)
			if len(st) != 10 {
				return fmt.Errorf("%s: incomplete combined Sunday stichera", d)
			}
			slots["lord_i_call"] = licWithVerses(f, st)
			if g := f.Triodion["gvespers.lic.glory"]; g != "" {
				slots["lord_i_call_glory_now"] = []SlotItem{reader("common.glory"), choir(g), reader("common.and_now"), choir(first(f.Octoechos, "gvespers.lic.dogmatikon"))}
			}
		} else if len(oct) >= 4 && len(men) > 0 {
			slots["lord_i_call"] = licWithVerses(f, append(fill(oct, 4), fill(men, 6)...))
		}
	case "matins":
		if sun {
			slots["ps50"] = []SlotItem{reader("ch.psalm.50"), choir("common.glory"), choir("tp.ps50.glory"), choir("common.and_now"), choir("tp.ps50.now"), choir("ch.matins.ps50.verse"), choir("tp.ps50.sticheron")}
			if special {
				slots["troparia"] = []SlotItem{{Ref: first(f.Octoechos, "troparion"), Repeat: 2, Performer: Choir}, reader("common.glory"), choir(t), reader("common.and_now"), choir(dayT)}
				slots["kontakion"] = []SlotItem{reader(dayK)}
				if ik := f.Triodion["ikos"]; ik != "" {
					slots["kontakion"] = append(slots["kontakion"], reader(ik))
				}
			}
		} else if theodore {
			th := "ch.theotokion.dismissal.2.sun"
			slots["troparia"] = []SlotItem{{Ref: t, Repeat: 2, Performer: Choir}, choir("common.glory"), choir(dayT), choir("common.and_now"), choir(th)}
			slots["end_troparia"] = []SlotItem{choir(t), choir("common.glory"), choir(dayT), choir("common.and_now"), choir(th)}
		}
	case "liturgy", "typika":
		menOde := func(o int) []string {
			b := fmt.Sprintf("matins.canon.1.ode.%d.", o)
			h := fill(mainMenaion(f, b+"troparion"), 3)
			if th := firstMain(f, b+"theotokion"); th != "" {
				return append(h, th)
			}
			return fill(h, 4)
		}
		triOde := func(o int) []string {
			b := fmt.Sprintf("canon.ode.%d.", o)
			h := numbered(f.Triodion, b+"troparion.")
			for _, key := range []string{"glory", "theotokion"} {
				if id := f.Triodion[b+key]; id != "" {
					h = append(h, id)
				}
			}
			return fill(h, 4)
		}
		var h []string
		switch {
		case theodore:
			h = append(menOde(3), triOde(6)...)
		case !sun:
			h = append(menOde(3), menOde(6)...)
		case special:
			h = append(fill(f.Octoechos["lit.beatitudes"], 4), triOde(3)...)
			h = append(h, menOde(6)...)
		default:
			h = append(fill(f.Octoechos["lit.beatitudes"], 6), menOde(3)...)
		}
		if len(h) < 8 {
			return fmt.Errorf("%s: incomplete polyeleos beatitudes", d)
		}
		if service == "typika" {
			slots["beatitudes"] = beatitudesWithTroparia(h)
			return nil
		}
		slots["antiphon_3"] = beatitudesWithTroparia(h)
		if theodore {
			slots["troparia"] = []SlotItem{choir(t), choir(dayT), choir(dayK), choir("common.glory"), choir(k), choir("common.and_now"), choir("ch.kontakion.protection")}
			for slot, which := range map[string]string{"apostles": "apostle", "gospels": "gospel"} {
				a, e := triodionReadings(f, pr, which)
				if e != nil {
					return e
				}
				id := firstMain(f, "lit."+which)
				if id == "" {
					return fmt.Errorf("missing %s of polyeleos", which)
				}
				if which == "apostle" {
					slots[slot] = append(a, reader(id))
				} else {
					slots[slot] = append(a, litanist(id))
				}
			}
		}
		if special {
			slots["troparia"] = []SlotItem{choir(first(f.Octoechos, "troparion")), choir(dayT), choir(t), choir(first(f.Octoechos, "kontakion")), choir("common.glory"), choir(k), choir("common.and_now"), choir(dayK)}
			if d == "lent3" {
				slots["trisagion"] = []SlotItem{{Ref: pr.trisagion, Repeat: 3, Performer: Choir}, choir("common.glory_now"), choir(pr.trisagion)}
			}
			if p := f.Triodion["lit.prokeimenon"]; p != "" && f.Tones[p] > 0 {
				m := firstMain(f, "lit.prokeimenon")
				slots["prokeimena"] = append(prokeimenonBlock(f.Tones[p], p, p+".verse"), prokeimenonOnce(f.Tones[m], m)...)
			}
			slots["kinonik"] = []SlotItem{choir(pr.kinonik[0]), choir(firstMain(f, "lit.kinonik")), choir("common.alleluia.thrice")}
		}
	}
	return nil
}
