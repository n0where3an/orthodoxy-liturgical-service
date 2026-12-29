package liturgy

import "fmt"

// The Sunday of the Publican and the Pharisee in the afterfeast of the
// Theophany (11–13 January; the Typikon, 11 January: «аще прилучится
// неделя, яже о мытари и фарисеи, ианнуариа в 11 число: и преподобнаго
// Феодосиа поется служба, егда екклисиарх разсудит во иный день»). The
// saint of the day is left out; the Sunday's, the feast's and the
// Triodion's are sung:
//
//   - vespers: «на Господи воззвах, стихиры воскресны 3: и анатолиев 1: и
//     праздника 3… и триоди самогласны две, повторяюще 1-ю. слава, триоди: и
//     ныне, богородичен… на стиховне стихиры воскресны… слава, праздника: и
//     ныне, триоди»; at compline «кондак праздника. слава, и ныне, триоди»;
//   - matins: «канон воскресен со ирмосом на 4, и праздника на 4: и триоди
//     на 6… по 3-й песни, кондак, и икос праздника, и седален: слава, и
//     ныне, триоди… светилен воскресен. слава, праздника: и ныне, триоди. на
//     хвалитех стихиры воскресны 3: и праздника 3, и триоди… с припевы:
//     Воскресни, Господи Боже мой: Мытаря и фарисеа… Исповемся тебе,
//     Господи: Фарисеа велехвальный глас: слава, От дел: и ныне,
//     Преблагословенна еси»;
//   - the hours: «тропарь воскресен. слава, праздника… кондак праздника… на
//     прочих часех… кондаки же пременяем»;
//   - the liturgy: «блаженна гласа, на 4: и праздника песнь рядовая на 4: и
//     триоди песнь 6-я на 4. по входе тропарь воскресен, и праздника. слава,
//     кондак праздника: и ныне, триоди. прокимен недели по просвещении,
//     таже праздника. апостол и евангелие, недели по просвещении, таже о
//     мытари и фарисеи: причастен: Хвалите Господа с небес: другий,
//     праздника». The alleluia (not named) is the Sunday after the
//     Theophany's; «Достойно есть», as on the Triodion's Sundays.

// publicanTheophany: the Sunday of the Publican in the afterfeast of the
// Theophany.
func (f Facts) publicanTheophany() bool {
	return f.TriodionDay == "publican" && f.Feast != nil && f.Feast.ID == "theophany" &&
		!f.Feast.IsFeastDay(f.Day) && !f.Feast.IsApodosis(f.Day)
}

// publicanTheophanyLiturgy: the liturgy of publicanTheophany.
func publicanTheophanyLiturgy(sel SlotSelector, f Facts) ([]SlotItem, error) {
	pr := triodionProfiles[f.TriodionDay]
	su := func(k string) string { return f.SpecialUnits[k] }
	k := f.Triodion["kontakion"]
	if k == "" {
		return nil, fmt.Errorf("Triodion publican: no kontakion")
	}
	switch sel.From {
	case "lit_antiphon":
		if sel.Section != "3" {
			return litAntiphon(f, sel.Section, "sunday")
		}
		oct, row := f.Octoechos["lit.beatitudes"], rowOde(f)
		var own []string
		for i := 1; f.Triodion[fmt.Sprintf("canon.ode.6.troparion.%d", i)] != ""; i++ {
			own = append(own, f.Triodion[fmt.Sprintf("canon.ode.6.troparion.%d", i)])
		}
		if len(oct) < 4 || len(row) == 0 || len(own) == 0 {
			return nil, fmt.Errorf("publican in the afterfeast: no beatitudes of the tone, the feast or the Triodion")
		}
		return beatitudesWithTroparia(append(append(append([]string{}, oct[:4]...), fill(row, 4)...), fill(own, 4)...)), nil
	case "lit_entrance":
		return liturgySlot(SlotSelector{From: "lit_entrance", Part: "sunday"}, f)
	case "lit_troparia":
		res := first(f.Octoechos, "troparion")
		if res == "" {
			return nil, fmt.Errorf("Octoechos tone %d: no resurrectional troparion", f.Day.Tone)
		}
		return []SlotItem{choir(res), choir(f.Feast.Troparion), choir("common.glory"), choir(f.Feast.Kontakion),
			choir("common.and_now"), choir(k)}, nil
	case "lit_trisagion":
		return liturgySlot(SlotSelector{From: "lit_trisagion"}, f)
	case "lit_prokeimena":
		own, verse, p := su("lit.prokeimenon"), su("lit.prokeimenon.verse"), feastMain(f, "lit.prokeimenon")
		if own == "" || f.Tones[own] == 0 || p == "" || f.Tones[p] == 0 {
			return nil, fmt.Errorf("publican in the afterfeast: no prokeimenon of the Sunday after the Theophany or of the feast")
		}
		return append(prokeimenonBlock(f.Tones[own], own, verse), prokeimenonOnce(f.Tones[p], p)...), nil
	case "lit_alleluia":
		v1, v2 := su("lit.alleluia.verse.1"), su("lit.alleluia.verse.2")
		if v1 == "" || f.Tones[v1] == 0 {
			return triodionAlleluia(f, pr)
		}
		items := []SlotItem{reader(fmt.Sprintf("lit.alleluia.tone.%d", f.Tones[v1])), choir("common.alleluia.thrice"),
			reader(v1), choir("common.alleluia.thrice")}
		if v2 != "" {
			items = append(items, reader(v2), choir("common.alleluia.thrice"))
		}
		return items, nil
	case "lit_apostles", "lit_gospels":
		which := map[string]string{"lit_apostles": "apostle", "lit_gospels": "gospel"}[sel.From]
		l, err := lection(f, which)
		if err != nil {
			return nil, err
		}
		key := map[string]string{"apostle": "ap", "gospel": "gos"}[which]
		return announcedReadings(which, []string{su("lit." + which), fmt.Sprintf("lect.%s.%d.%d", key, l.Week, int(l.Weekday))})
	case "lit_kinonik":
		kin := feastMain(f, "lit.kinonik")
		if kin == "" {
			return nil, fmt.Errorf("the Theophany: no communion verse")
		}
		return []SlotItem{choir("sl.kinonik.sun"), choir(kin), choir("common.alleluia.thrice")}, nil
	}
	return liturgySlot(SlotSelector{From: sel.From, Section: sel.Section}, f)
}

// publicanTheophanyHours: the hours of publicanTheophany; hour: 1..4 (the
// 1st, 3rd, 6th, 9th).
func publicanTheophanyHours(f Facts, part string, hour int) ([]SlotItem, error) {
	switch part {
	case "troparion_first":
		res := first(f.Octoechos, "troparion")
		if res == "" {
			return nil, fmt.Errorf("Octoechos tone %d: no resurrectional troparion", f.Day.Tone)
		}
		return []SlotItem{reader(res)}, nil
	case "troparion":
		return []SlotItem{reader(f.Feast.Troparion)}, nil
	case "kontakion":
		if hour%2 == 0 {
			return []SlotItem{reader(f.Triodion["kontakion"])}, nil
		}
		return []SlotItem{reader(f.Feast.Kontakion)}, nil
	}
	return nil, fmt.Errorf("unknown Triodion hours part %q", part)
}
