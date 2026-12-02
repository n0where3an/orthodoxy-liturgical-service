package liturgy

import (
	"fmt"
	"time"
)

// annunciationHours: the troparia and kontakia of the hours on the
// Annunciation in the days of the Lenten Triodion (the Menaion, 25 March,
// «аще случится…»):
//
//   - a weekday of Great Lent: the Lenten hours with their kathismata, «без
//     поклонов», the feast's troparion and kontakion («тропарь и кондак
//     праздника»; at the 6th hour the Triodion's troparion of the prophecy
//     and the reading: hours.annunciation.lenten.*); part "lenten_troparion",
//     "lenten_kontakion";
//   - a Saturday (the 3rd, the 4th, the Akathist's): the feast's troparion
//     and kontakion;
//   - the Sunday of the Cross: the resurrectional troparion, «Слава» the
//     Cross's and the feast's, the kontakia of the Cross and of the feast,
//     alternating by the hour, the Cross's first («на а-м часе тропарь
//     воскресен: слава, крста… кондак крста… на г-м часе… слава,
//     праздника»);
//   - the 4th and the 5th Sundays: the resurrectional troparion, «Слава» the
//     feast's; the Triodion's kontakion and the feast's alternating;
//   - Lazarus Saturday, Palm Sunday: the feast's troparion, «Слава»
//     «Общее воскресение»; the kontakia of the feast and of the day
//     alternating («тропарь праздника: слава, общее воскрсние: и ныне,
//     бгородичен часов… кондаки пременяем»).
func annunciationHours(f Facts, part string, pos int) ([]SlotItem, error) {
	if f.Feast == nil || f.Feast.Troparion == "" || f.Feast.Kontakion == "" {
		return nil, fmt.Errorf("no Annunciation hymns")
	}
	fT, fK := f.Feast.Troparion, f.Feast.Kontakion
	alt := func(a, b string) string { // a at the 1st and 6th hours, b at the 3rd and 9th
		if pos%2 == 0 {
			return b
		}
		return a
	}
	pr := triodionProfiles[f.TriodionDay]
	day := func(k string) (string, error) {
		if id := pr.unit(f, k); id != "" {
			return id, nil
		}
		return "", fmt.Errorf("Triodion %q: no %s", f.TriodionDay, k)
	}
	var troparionFirst, troparion, kontakion string
	switch {
	case part == "lenten_troparion":
		return []SlotItem{choir(fT)}, nil
	case part == "lenten_kontakion":
		return []SlotItem{choir(fK)}, nil
	case f.TriodionDay == "lazarus" || f.TriodionDay == "palm":
		t, err := day("troparion")
		if err != nil {
			return nil, err
		}
		k, err := day("kontakion")
		if err != nil {
			return nil, err
		}
		troparionFirst, troparion, kontakion = fT, t, alt(fK, k)
	case f.Day.Weekday == time.Sunday:
		res := first(f.Octoechos, "troparion")
		if res == "" {
			return nil, fmt.Errorf("Octoechos tone %d: no resurrectional troparion", f.Day.Tone)
		}
		k, err := day("kontakion")
		if err != nil {
			return nil, err
		}
		troparionFirst, troparion, kontakion = res, fT, alt(k, fK)
		if f.TriodionDay == "lent3" {
			t, err := day("troparion")
			if err != nil {
				return nil, err
			}
			troparion = alt(t, fT)
		}
	default: // a Saturday
		troparion, kontakion = fT, fK
	}
	id := map[string]string{"troparion_first": troparionFirst, "troparion": troparion, "kontakion": kontakion}[part]
	if id == "" {
		return nil, nil
	}
	return []SlotItem{reader(id)}, nil
}
