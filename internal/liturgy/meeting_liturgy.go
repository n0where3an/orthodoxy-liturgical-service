package liturgy

import (
	"fmt"
	"time"
)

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

// meetingAfterfeastSlot: the liturgy in the afterfeast of the Meeting cut
// short by the preparatory weeks of the Triodion (part "meeting_afterfeast";
// the Menaion, 2 February; the Typikon, 2 February, «о указ о праздницех
// сретения»):
//
//   - a Sunday of the Publican, the Prodigal, meatfare: «блаженна гласа на
//     д, и триоди песнь ѕ-я на д, и праздника песнь рядовая на д. По входе
//     тропарь воскрсн, и праздника. Слава, кондак триоди: И ныне праздника.
//     Прокимен, апостол, аллилуиа, евангелие, и причастен дне»;
//   - the apodosis on such a Sunday (or cheesefare Sunday): «блаженна гласа
//     на д, и триоди песнь г-я на д, и праздника ѳ-я на д… Прокимен дне, и
//     праздника» (the Typikon breaks off here: the Apostle, alleluia, Gospel
//     and communion verse of the day and of the feast are taken, as on the
//     feast itself on such a Sunday);
//   - cheesefare Saturday: «блаженна праздника, песнь рядовая на д, и
//     отцев песнь ѕ-я. По входе тропарь праздника, и отцев, и храма
//     святаго. Таже кондак храма святаго: Слава, отцев: И ныне, праздника.
//     Прокимен, аллилуиа, и причастен праздника, и отцев. Апостол, и
//     евангелие дне, и отцев»; on its apodosis «блаженна праздника песнь ѳ-я
//     на д, и отцев песнь ѕ на д… тропарь праздника, и отцев. Слава, кондак
//     отцев: И ныне, праздника»;
//   - the apodosis moved to a weekday (Tuesday or Thursday of cheesefare, the
//     Friday of meatfare): «блаженна праздника, песнь ѳ-я на ѕ. По входе
//     тропарь праздника, Слава, и ныне, кондак праздника. Прокимен,
//     аллилуиа, и причастен праздника. Апостол, и евангелие дне».
//
// The entrance: the Sunday's on Sunday, else the afterfeast's; the
// zadostoinik is the feast's. The Meeting on the meatfare Saturday is left
// out («служба попразднства оставляется»): liturgy.triodion.saturday.
func meetingAfterfeastSlot(sel SlotSelector, f Facts) ([]SlotItem, error) {
	if f.Feast == nil || f.Feast.ID != "meeting" {
		return nil, fmt.Errorf("not in the afterfeast of the Meeting")
	}
	apodosis := f.Feast.IsApodosis(f.Day)
	sunday := f.Day.Weekday == time.Sunday
	fathers := f.TriodionDay == "sat_cheesefare"
	pr, triodion := triodionProfiles[f.TriodionDay]
	if (sunday || fathers) && !triodion {
		return nil, fmt.Errorf("the afterfeast of the Meeting on %q", f.TriodionDay)
	}
	tu := func(k string) string { return f.Triodion[k] }
	switch sel.From {
	case "lit_antiphon":
		if sel.Section != "3" {
			if sunday {
				return litAntiphon(f, sel.Section, "sunday")
			}
			return litAntiphon(f, sel.Section, "")
		}
		return meetingAfterfeastBeatitudes(f, sunday, fathers, apodosis)
	case "lit_entrance":
		if sunday {
			return liturgySlot(SlotSelector{From: "lit_entrance", Part: "sunday"}, f)
		}
		return []SlotItem{choir("lit.entrance.afterfeast.meeting")}, nil
	case "lit_troparia":
		feastT, feastK := f.Feast.Troparion, f.Feast.Kontakion
		switch {
		case sunday:
			res, k := first(f.Octoechos, "troparion"), tu("kontakion")
			if res == "" || k == "" {
				return nil, fmt.Errorf("the afterfeast of the Meeting on %s: no troparion or kontakion", f.TriodionDay)
			}
			return []SlotItem{choir(res), choir(feastT), choir("common.glory"), choir(k),
				choir("common.and_now"), choir(feastK)}, nil
		case fathers:
			t, k := tu("troparion"), tu("kontakion")
			if t == "" || k == "" {
				return nil, fmt.Errorf("cheesefare Saturday: no troparion or kontakion of the fathers")
			}
			items := []SlotItem{choir(feastT), choir(t)}
			if tm := litTemple(f, nil); tm != nil && !apodosis && tm.Troparion != feastT {
				items = append(items, choir(tm.Troparion), choir(tm.Kontakion))
			}
			return append(items, choir("common.glory"), choir(k), choir("common.and_now"), choir(feastK)), nil
		}
		return []SlotItem{choir(feastT), choir("common.glory_now"), choir(feastK)}, nil
	case "lit_trisagion":
		return liturgySlot(SlotSelector{From: "lit_trisagion"}, f)
	case "lit_prokeimena":
		p, v := feastMain(f, "lit.prokeimenon"), feastMain(f, "lit.prokeimenon.verse")
		if p == "" || f.Tones[p] == 0 {
			return nil, fmt.Errorf("no prokeimenon of the Meeting")
		}
		switch {
		case sunday && !apodosis: // «прокимен… дне»
			return triodionProkeimena(f, pr)
		case sunday:
			own, err := triodionProkeimena(f, pr)
			if err != nil {
				return nil, err
			}
			return append(own, prokeimenonOnce(f.Tones[p], p)...), nil
		case fathers:
			own := tu("lit.prokeimenon")
			if own == "" || f.Tones[own] == 0 {
				return nil, fmt.Errorf("cheesefare Saturday: no prokeimenon of the fathers")
			}
			return append(prokeimenonBlock(f.Tones[p], p, v), prokeimenonOnce(f.Tones[own], own)...), nil
		}
		return prokeimenonBlock(f.Tones[p], p, v), nil
	case "lit_alleluia":
		vs := feastAll(f, "lit.alleluia.verse")
		if len(vs) == 0 || f.Tones[vs[0]] == 0 {
			return nil, fmt.Errorf("no alleluia of the Meeting")
		}
		if sunday {
			own, err := triodionAlleluia(f, pr)
			if err != nil || !apodosis {
				return own, err
			}
			return append(own, reader(vs[0]), choir("common.alleluia.thrice")), nil
		}
		items := []SlotItem{reader(fmt.Sprintf("lit.alleluia.tone.%d", f.Tones[vs[0]])), choir("common.alleluia.thrice")}
		for _, v := range vs {
			items = append(items, reader(v), choir("common.alleluia.thrice"))
		}
		if fathers {
			if v := tu("lit.alleluia.verse.1"); v != "" {
				items = append(items, reader(v), choir("common.alleluia.thrice"))
			}
		}
		return items, nil
	case "lit_apostles", "lit_gospels":
		which := map[string]string{"lit_apostles": "apostle", "lit_gospels": "gospel"}[sel.From]
		if !sunday && !fathers { // «апостол, и евангелие дне»
			return triodionReadings(f, triodionProfile{}, which)
		}
		own, err := triodionReadings(f, pr, which)
		if err != nil || !(sunday && apodosis) {
			return own, err
		}
		men := feastMain(f, "lit."+which)
		if men == "" {
			return nil, fmt.Errorf("the Meeting: no %s", which)
		}
		if which == "apostle" {
			return append(own, reader(men)), nil
		}
		return append(own, litanist(men)), nil
	case "lit_kinonik":
		k := feastMain(f, "lit.kinonik")
		if k == "" {
			return nil, fmt.Errorf("the Meeting: no communion verse")
		}
		switch {
		case sunday && !apodosis:
			return triodionLiturgySlot(sel, f)
		case sunday:
			return []SlotItem{choir("sl.kinonik.sun"), choir(k), choir("common.alleluia.thrice")}, nil
		case fathers:
			return []SlotItem{choir(k), choir("sl.kinonik.sat"), choir("common.alleluia.thrice")}, nil
		}
		return []SlotItem{choir(k), choir("common.alleluia.thrice")}, nil
	case "lit_truly_meet":
		return afterfeastZadostoinik(f)
	}
	return nil, fmt.Errorf("unknown liturgy selector %q in the afterfeast of the Meeting", sel.From)
}

// meetingAfterfeastBeatitudes: see meetingAfterfeastSlot. The feast's ode
// of the day («рядовая») is the first ode of the day's beatitudes in the
// Menaion, else the 3rd of its canon of the afterfeast; at the apodosis the
// 9th of the feast's canon. The last two troparia are sung at «Слава» and «И
// ныне».
func meetingAfterfeastBeatitudes(f Facts, sunday, fathers, apodosis bool) ([]SlotItem, error) {
	var feast []string
	if apodosis {
		feast = feastAll(f, "matins.canon.1.ode.9.troparion")
	} else {
		feast = rowOde(f)
	}
	if len(feast) == 0 {
		return nil, fmt.Errorf("the Meeting: no ode of the feast for the beatitudes")
	}
	tri := func(n int) []string {
		var out []string
		for k := 1; ; k++ {
			id := f.Triodion[fmt.Sprintf("canon.ode.%d.troparion.%d", n, k)]
			if id == "" {
				return out
			}
			out = append(out, id)
		}
	}
	fill := func(dst, src []string, n int) []string {
		for i := 0; i < n; i++ {
			dst = append(dst, src[i%len(src)])
		}
		return dst
	}
	var troparia []string
	switch {
	case sunday:
		oct := f.Octoechos["lit.beatitudes"]
		n := 6
		if apodosis {
			n = 3
		}
		own := tri(n)
		if len(oct) < 4 || len(own) == 0 {
			return nil, fmt.Errorf("the Meeting on %s: no beatitudes of the tone or ode %d of the Triodion", f.TriodionDay, n)
		}
		troparia = fill(fill(append(troparia, oct[:4]...), own, 4), feast, 4)
	case fathers:
		own := tri(6)
		if len(own) == 0 {
			return nil, fmt.Errorf("cheesefare Saturday: no 6th ode of the fathers")
		}
		troparia = fill(fill(troparia, feast, 4), own, 4)
	default:
		troparia = fill(troparia, feast, 6)
	}
	return beatitudesWithTroparia(troparia), nil
}

func beatitudesWithTroparia(troparia []string) []SlotItem {
	start := 13 - len(troparia) // the last two at «Слава» and «И ныне»
	var items []SlotItem
	for i := 0; i < start; i++ {
		items = append(items, choir(fmt.Sprintf("ch.typika.beatitudes.%d", i)))
	}
	for i := start; i <= 10; i++ {
		items = append(items, choir(fmt.Sprintf("ch.typika.beatitudes.%d", i)), choir(troparia[i-start]))
	}
	n := len(troparia)
	return append(items, choir("common.glory"), choir(troparia[n-2]), choir("common.and_now"), choir(troparia[n-1]))
}

// rowOde: the feast's ode of the day in the afterfeast («песнь рядовая»):
// the beatitudes of the day's Menaion (the feast's come first: up to 4,
// else the first half),
// else the 3rd ode of its first canon (the afterfeast's).
func rowOde(f Facts) []string {
	if b := mainMenaion(f, "lit.beatitudes"); len(b) > 0 {
		if len(b) > 4 { // the feast's and the saint's
			b = b[:len(b)/2]
		}
		return b
	}
	return mainMenaion(f, "matins.canon.1.ode.3.troparion")
}

// meetingAfterfeastHours: the hours on a Sunday or the cheesefare Saturday
// in the shortened afterfeast of the Meeting. Sunday (the Menaion, 2
// February; the Typikon for the apodosis): «на часех тропарь воскрсн: Слава,
// праздника: И ныне богородичен часов. По Отче наш кондак триоди, и
// праздника, пременяюще» (at the apodosis «кондак праздника, и триоди»).
// The feast itself on a Sunday of the preparatory weeks (the Publican's to
// the cheesefare; on Clean Monday it is moved to the cheesefare): «на а-м
// часе, и на прочих тропарь воскрсн: слава, праздника: и ныне, бгородичен
// часов. по оче наш, кондак праздника и триоди, пременяюще глаголем».
// Cheesefare Saturday: «на часех тропарь праздника, и отцев. Кондак
// праздника, и отцев, пременяюще». hour: 1..4 (the 1st, 3rd, 6th, 9th).
func meetingAfterfeastHours(f Facts, pr triodionProfile, part string, hour int) ([]SlotItem, error) {
	if hour < 1 {
		hour = 1
	}
	alt := func(a, b string) []SlotItem {
		if hour%2 == 0 {
			a = b
		}
		return []SlotItem{reader(a)}
	}
	k := pr.unit(f, pr.kontakion)
	if k == "" {
		return nil, fmt.Errorf("Triodion %s: no kontakion", f.TriodionDay)
	}
	feastT, feastK := f.Feast.Troparion, f.Feast.Kontakion
	if f.Day.Weekday == time.Sunday {
		switch part {
		case "troparion_first":
			res := first(f.Octoechos, "troparion")
			if res == "" {
				return nil, fmt.Errorf("Octoechos tone %d: no resurrectional troparion", f.Day.Tone)
			}
			return []SlotItem{reader(res)}, nil
		case "troparion":
			return []SlotItem{reader(feastT)}, nil
		case "kontakion":
			if f.Feast.IsApodosis(f.Day) || f.Feast.IsFeastDay(f.Day) {
				return alt(feastK, k), nil
			}
			return alt(k, feastK), nil
		}
		return nil, fmt.Errorf("unknown Triodion hours part %q", part)
	}
	switch part {
	case "troparion_first":
		return nil, nil
	case "troparion":
		t := pr.unit(f, pr.troparion)
		if t == "" {
			return nil, fmt.Errorf("Triodion %s: no troparion", f.TriodionDay)
		}
		return alt(feastT, t), nil
	case "kontakion":
		return alt(feastK, k), nil
	}
	return nil, fmt.Errorf("unknown Triodion hours part %q", part)
}
