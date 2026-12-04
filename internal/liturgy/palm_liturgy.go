package liturgy

import "fmt"

// palmLiturgySlot: the liturgy of Palm Sunday (the Triodion, ned_vayi.hip,
// orthlib.ImportTriodionPalm; St John Chrysostom's): the festal antiphons
// (Pss 114, 115, 117 with «Молитвами Богородицы», «Спаси ны, Сыне Божий,
// возседый на жребя», «Общее воскресение»); the entrance verse
// «Благословен грядый во имя Господне»; «Общее воскресение», «Слава»
// «Спогребшеся», «И ныне» the kontakion «На престоле на небеси» (no temple's,
// no resurrectional hymns); the Trisagion; the prokeimenon «Благословен
// грядый», the Apostle (Phil 4:4–9), the alleluia «Воспойте Господеви песнь
// нову», the Gospel (John 12:1–18); instead of «Достойно есть» the irmos of
// the 9th ode «Бог Господь, и явися нам»; the communion verse «Благословен
// грядый».
func palmLiturgySlot(sel SlotSelector, f Facts) ([]SlotItem, error) {
	pr := triodionProfiles["palm"]
	tu := func(k string) (string, error) {
		if id := f.Triodion[k]; id != "" {
			return id, nil
		}
		return "", fmt.Errorf("Triodion palm: no %s", k)
	}
	one := func(k string) ([]SlotItem, error) {
		id, err := tu(k)
		if err != nil {
			return nil, err
		}
		return []SlotItem{choir(id)}, nil
	}
	switch sel.From {
	case "lit_antiphon":
		var items []SlotItem
		for k := 1; ; k++ {
			id := f.Triodion[fmt.Sprintf("lit.antiphon.%s.%d", sel.Section, k)]
			if id == "" {
				break
			}
			items = append(items, choir(id))
		}
		if len(items) == 0 {
			return nil, fmt.Errorf("Triodion palm: no antiphon %s", sel.Section)
		}
		return items, nil
	case "lit_entrance": // proclaimed by the deacon, as a feast's own verse
		id, err := tu("lit.entrance")
		if err != nil {
			return nil, err
		}
		return []SlotItem{litanist(id)}, nil
	case "lit_troparia":
		var ids []string
		for _, k := range []string{"troparion", "troparion.2", "kontakion"} {
			id, err := tu(k)
			if err != nil {
				return nil, err
			}
			ids = append(ids, id)
		}
		return []SlotItem{choir(ids[0]), choir("common.glory"), choir(ids[1]), choir("common.and_now"), choir(ids[2])}, nil
	case "lit_prokeimena":
		return triodionProkeimena(f, pr)
	case "lit_alleluia":
		return triodionAlleluia(f, pr)
	case "lit_apostles", "lit_gospels":
		which := map[string]string{"lit_apostles": "apostle", "lit_gospels": "gospel"}[sel.From]
		return triodionReadings(f, pr, which)
	case "lit_truly_meet":
		return one("lit.zadostoinik")
	case "lit_kinonik":
		id, err := tu("lit.kinonik")
		if err != nil {
			return nil, err
		}
		return []SlotItem{choir(id), choir("common.alleluia.thrice")}, nil
	}
	return liturgySlot(SlotSelector{From: sel.From, Section: sel.Section}, f)
}

// lazarusLiturgySlot: the liturgy of Lazarus Saturday (the Triodion,
// sub_lasar.hip; the Typikon, гл. 49): «На литургии блаженна, песнь г-я и
// ѕ, на и. По входе тропарь празднику. Слава, и ныне, кондак. Вместо
// тристаго поем: Елицы во Христа крестистеся… Прокимен, глас г: Господь
// просвещение мое… Апостол ко евреем, зачало тлг, от полу… Аллилуиа, глас
// е: Господь воцарися… Евангелие от Иоанна, зачало лѳ… Причастен: Из уст
// младенец».
//
// The beatitudes on 8: the 3rd ode of the first canon (4) and the 6th of
// both (2 + 2), «Слава» and «И ныне» the glory and theotokion of the 3rd
// ode (the second canon's; the 6th has none). The typical antiphons, the
// entrance verse of Sunday («воскресый из мертвых»: the day is «образ
// воскресения»), «Достойно есть».
func lazarusLiturgySlot(sel SlotSelector, f Facts) ([]SlotItem, error) {
	pr := triodionProfiles["lazarus"]
	tu := func(k string) (string, error) {
		if id := f.Triodion[k]; id != "" {
			return id, nil
		}
		return "", fmt.Errorf("Triodion lazarus: no %s", k)
	}
	switch sel.From {
	case "lit_antiphon":
		if sel.Section != "3" {
			return litAntiphon(f, sel.Section, "")
		}
		return lazarusBeatitudes(f)
	case "lit_entrance":
		return []SlotItem{choir("ch.lit.come_let_us_worship.sunday")}, nil
	case "lit_troparia":
		t, err := tu("troparion")
		if err != nil {
			return nil, err
		}
		k, err := tu("kontakion")
		if err != nil {
			return nil, err
		}
		return []SlotItem{choir(t), choir("common.glory_now"), choir(k)}, nil
	case "lit_trisagion":
		return []SlotItem{{Ref: pr.trisagion, Repeat: 3, Performer: Choir}, choir("common.glory_now"), choir(pr.trisagion)}, nil
	case "lit_prokeimena":
		return triodionProkeimena(f, pr)
	case "lit_alleluia":
		return triodionAlleluia(f, pr)
	case "lit_apostles", "lit_gospels":
		which := map[string]string{"lit_apostles": "apostle", "lit_gospels": "gospel"}[sel.From]
		return triodionReadings(f, pr, which)
	case "lit_kinonik":
		k, err := tu("lit.kinonik")
		if err != nil {
			return nil, err
		}
		return []SlotItem{choir(k), choir("common.alleluia.thrice")}, nil
	}
	return liturgySlot(SlotSelector{From: sel.From, Section: sel.Section}, f)
}

func lazarusBeatitudes(f Facts) ([]SlotItem, error) {
	var troparia []string
	for _, prefix := range []string{"canon.ode.3", "canon.ode.6", "canon2.ode.6"} {
		for k := 1; ; k++ {
			id := f.Triodion[fmt.Sprintf("%s.troparion.%d", prefix, k)]
			if id == "" {
				break
			}
			troparia = append(troparia, id)
		}
	}
	glory, now := f.Triodion["canon2.ode.3.glory"], f.Triodion["canon2.ode.3.theotokion"]
	if len(troparia) != 8 || glory == "" || now == "" {
		return nil, fmt.Errorf("Triodion lazarus: %d troparia of the 3rd and 6th odes for the beatitudes (want 8, glory, theotokion)", len(troparia))
	}
	var items []SlotItem
	for i := 0; i < 3; i++ {
		items = append(items, choir(fmt.Sprintf("ch.typika.beatitudes.%d", i)))
	}
	for i, t := range troparia {
		items = append(items, choir(fmt.Sprintf("ch.typika.beatitudes.%d", 3+i)), choir(t))
	}
	return append(items, choir("common.glory"), choir(glory), choir("common.and_now"), choir(now)), nil
}
