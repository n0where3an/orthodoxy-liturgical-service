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
