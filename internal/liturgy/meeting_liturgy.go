package liturgy

import "fmt"

// meetingTriodionLiturgySlot: the liturgy of the Meeting on a Sunday of the
// preparatory weeks (the Publican, the Prodigal, meatfare, cheesefare; part
// "meeting_triodion"), by the Menaion, 2 February, the 2nd Mark chapter:
//
//	«На литургии, блаженна гласа на д: и триоди песни г, на д: и
//	праздника ѕ-я, на д. Входное праздника, посем тропарь воскрсн и
//	праздника. Слава, кондак триоди: И ныне, праздника. Прокимен гласа, и
//	праздника. Аще ли неделя мясопустная: Прокимен триоди и праздника.
//	Апостол, Аллилуиа, евангелие, и причастен прежде дне, и праздника.»
//
// The entrance verse «Сказа Господь» is proclaimed (no «Приидите»); the
// Trisagion; the feast's zadostoinik (the rule's slot).
func meetingTriodionLiturgySlot(sel SlotSelector, f Facts) ([]SlotItem, error) {
	pr, ok := triodionProfiles[f.TriodionDay]
	if !ok || f.Feast == nil {
		return nil, fmt.Errorf("no liturgy of the Meeting on %q", f.TriodionDay)
	}
	feast := SlotSelector{From: sel.From, Section: sel.Section, Part: "feast"}
	switch sel.From {
	case "lit_antiphon":
		if sel.Section != "3" {
			return litAntiphon(f, sel.Section, "sunday")
		}
		return meetingTriodionBeatitudes(f)
	case "lit_entrance", "lit_truly_meet":
		return liturgySlot(feast, f)
	case "lit_troparia":
		res := first(f.Octoechos, "troparion")
		k := f.Triodion["kontakion"]
		if res == "" || k == "" || f.Feast.Troparion == "" || f.Feast.Kontakion == "" {
			return nil, fmt.Errorf("the Meeting on %s: no troparion or kontakion", f.TriodionDay)
		}
		return []SlotItem{choir(res), choir(f.Feast.Troparion), choir("common.glory"), choir(k),
			choir("common.and_now"), choir(f.Feast.Kontakion)}, nil
	case "lit_trisagion":
		return liturgySlot(SlotSelector{From: "lit_trisagion"}, f)
	case "lit_prokeimena":
		men, err := liturgySlot(feast, f)
		if err != nil {
			return nil, err
		}
		if f.TriodionDay != "meatfare" { // «прокимен гласа»
			pr.prokeimenon = "tone"
		}
		own, err := triodionProkeimena(f, pr)
		if err != nil {
			return nil, err
		}
		return append(own, once(men)...), nil
	case "lit_alleluia":
		men, err := liturgySlot(feast, f)
		if err != nil {
			return nil, err
		}
		own, err := triodionAlleluia(f, pr)
		if err != nil {
			return nil, err
		}
		return append(own, alleluiaVerse(men)...), nil
	case "lit_apostles", "lit_gospels":
		which := map[string]string{"lit_apostles": "apostle", "lit_gospels": "gospel"}[sel.From]
		men, err := liturgySlot(feast, f)
		if err != nil {
			return nil, err
		}
		own, err := triodionReadings(f, pr, which)
		if err != nil {
			return nil, err
		}
		return append(own, readingTexts(men)...), nil
	case "lit_kinonik":
		men := firstMain(f, "lit.kinonik")
		if men == "" {
			return nil, fmt.Errorf("the Meeting: no communion verse")
		}
		return []SlotItem{choir("sl.kinonik.sun"), choir(men), choir("common.alleluia.thrice")}, nil
	}
	return liturgySlot(SlotSelector{From: sel.From, Section: sel.Section}, f)
}

// meetingTriodionBeatitudes: on 12 from «Блажени нищии»: the tone's on 4,
// the Triodion's 3rd ode on 4, the feast's 6th ode on 4 (repeated; the last two at
// «Слава» and «И ныне»).
func meetingTriodionBeatitudes(f Facts) ([]SlotItem, error) {
	oct := f.Octoechos["lit.beatitudes"]
	if len(oct) < 4 {
		return nil, fmt.Errorf("Octoechos tone %d: no Sunday beatitudes", f.Day.Tone)
	}
	ode := func(get func(k int) string) []string {
		var out []string
		for k := 1; k <= 8; k++ {
			id := get(k)
			if id == "" {
				break
			}
			out = append(out, id)
		}
		return out
	}
	tri := ode(func(k int) string { return f.Triodion[fmt.Sprintf("canon.ode.3.troparion.%d", k)] })
	men := mainMenaion(f, "matins.canon.1.ode.6.troparion")
	if len(tri) == 0 || len(men) == 0 {
		return nil, fmt.Errorf("the Meeting on %s: no 3rd ode of the Triodion or 6th of the feast", f.TriodionDay)
	}
	troparia := append([]string{}, oct[:4]...)
	for i := 0; i < 4; i++ {
		troparia = append(troparia, tri[i%len(tri)])
	}
	for i := 0; i < 4; i++ {
		troparia = append(troparia, men[i%len(men)])
	}
	items := []SlotItem{choir("ch.typika.beatitudes.0")}
	for i := 1; i <= 10; i++ {
		items = append(items, choir(fmt.Sprintf("ch.typika.beatitudes.%d", i)), choir(troparia[i-1]))
	}
	return append(items, choir("common.glory"), choir(troparia[10]), choir("common.and_now"), choir(troparia[11])), nil
}
