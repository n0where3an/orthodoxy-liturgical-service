package liturgy

import (
	"fmt"
	"time"
)

// The Annunciation in the days of the Triodion (the Menaion, 25 March, «аще
// случится…»; orthlib.ImportAnnunciation, ImportTriodionLentVespers):
//
//   - a weekday of Great Lent: the vespers joined to the liturgy of St John
//     Chrysostom (from: annunciation, the liturgy template's eve_vespers
//     group): «на гдси, воззвах, поем триоди самогласен дне, дважды, без
//     мученична: и подобны триоди три: и праздника три: и архаггла три»,
//     «Слава, и ныне» «Послан бысть»; the entrance with the Gospel, «Свете
//     тихий»; «прокимен, и чтения дне, и праздника две: а-я, вниде моисей:
//     в-я, гдсь созда мя»; the small litany, the Trisagion; the liturgy with
//     the feast's prokeimenon, Apostle, alleluia, Gospel, «вместо достойна…
//     яко одушевленному», the communion verse (the feast_slots);
//   - the Saturdays (3rd, 4th, the Akathist): «и на литургии все праздника»,
//     the beatitudes from the feast's canon, odes 3 and 6 (the feast_slots);
//   - the 3rd, 4th, 5th Sundays (St Basil's liturgy) and Palm Sunday: part
//     "annunciation" (annunciationLiturgySlot).
//
// annunciationVespersSlot: the weekday vespers (parts lord_i_call,
// prokeimenon, readings).
func annunciationVespersSlot(sel SlotSelector, f Facts) ([]SlotItem, error) {
	tu := func(k string) string { return f.Triodion["vespers."+k] }
	switch sel.Part {
	case "lord_i_call":
		idiomelon := tu("aposticha.idiomelon")
		if idiomelon == "" {
			idiomelon = tu("lic.idiomelon.1")
		}
		if idiomelon == "" {
			return nil, fmt.Errorf("Triodion %s: no idiomelon of the day for the vespers", f.TriodionDay)
		}
		st := []string{idiomelon, idiomelon} // «дважды»
		for k := 1; k <= 3; k++ {
			if p := tu(fmt.Sprintf("lic.prosomoion.%d", k)); p != "" {
				st = append(st, p)
			}
		}
		for _, k := range []string{"lent.lic.1", "lent.lic.2", "lent.lic.3",
			"lent.lic.archangel.1", "lent.lic.archangel.2", "lent.lic.archangel.3"} {
			id := annID(f, k)
			if id == "" {
				return nil, fmt.Errorf("Menaion 03.25: no %s", k)
			}
			st = append(st, id)
		}
		glory := annID(f, "vespers.lic.glory_now")
		if glory == "" {
			return nil, fmt.Errorf("Menaion 03.25: no «Слава, и ныне» at «Господи, воззвах»")
		}
		// The stichera on as many verses, the last «Аще беззакония назриши».
		var items []SlotItem
		for i, id := range st {
			items = append(items, reader(fmt.Sprintf("ch.vespers.lic.verse.%d", 31-len(st)+i)), choir(id))
		}
		return append(items, choir("common.glory_now"), choir(glory)), nil
	case "prokeimenon":
		return lentVespersProkeimenon(f, 1)
	case "readings":
		var items []SlotItem
		read := func(title, text string) {
			items = append(items, litanist("lit.wisdom"))
			if title != "" {
				items = append(items, reader(title))
			}
			items = append(items, litanist("lit.let_us_attend"), reader(text))
		}
		for n := 1; n <= 2; n++ {
			r := tu(fmt.Sprintf("reading.%d", n))
			if r == "" {
				return nil, fmt.Errorf("Triodion %s: no vespers reading %d", f.TriodionDay, n)
			}
			if n == 2 {
				p, err := lentVespersProkeimenon(f, 2)
				if err != nil {
					return nil, err
				}
				items = append(items, litanist("lit.wisdom"))
				items = append(items, p...)
			}
			read(tu(fmt.Sprintf("reading.%d.title", n)), r)
		}
		for n := 1; n <= 2; n++ {
			r := annID(f, fmt.Sprintf("lent.paremia.%d", n))
			if r == "" {
				return nil, fmt.Errorf("Menaion 03.25: no paremia %d", n)
			}
			read(annID(f, fmt.Sprintf("lent.paremia.%d.title", n)), r)
		}
		return items, nil
	}
	return nil, fmt.Errorf("unknown annunciation vespers part %q", sel.Part)
}

// lentVespersProkeimenon: the Triodion's n-th prokeimenon of the day's vespers.
func lentVespersProkeimenon(f Facts, n int) ([]SlotItem, error) {
	p := f.Triodion[fmt.Sprintf("vespers.prokeimenon.%d", n)]
	if p == "" || f.Tones[p] == 0 {
		return nil, fmt.Errorf("Triodion %s: no vespers prokeimenon %d", f.TriodionDay, n)
	}
	return prokeimenonBlock(f.Tones[p], p, f.Triodion[fmt.Sprintf("vespers.prokeimenon.%d.verse", n)]), nil
}

// annID: the Menaion's unit me.03.25.<k> of the day, "" when there is none.
func annID(f Facts, k string) string {
	id := "me.03.25." + k
	for _, l := range f.Menaion {
		for _, x := range l {
			if x == id {
				return id
			}
		}
	}
	return ""
}

// annunciationLiturgySlot: the liturgy of the Annunciation on the Sundays of
// Great Lent and Palm Sunday (the Menaion, 25 March):
//
//   - the Cross Sunday: «блаженна гласа, на д, и праздника песнь г-я, на д,
//     и крста песнь з-я, на д. по входе тропарь воскрсн и крста, и
//     праздника. слава, кондак крста: и ныне, праздника. вместо же тристаго
//     поем: крсту твоему… прокимен, апсл, аллилуиа, еиглие, и причастен
//     прежде праздника, таже крста. вместо достойна, поем ирмос: яко
//     одушевленному: литургиа же великаго василиа»;
//   - the 4th and 5th Sundays: «блаженна гласа на з: и праздника песнь г-я
//     на д. по входе тропарь воскрсн, и праздника. слава, и ныне, кондак
//     праздника. прокимен, апсл, аллилуиа, еиглие и причастен, прежде
//     недели, и потом праздника» (the zadostoinik: the feast's);
//   - Palm Sunday (St John Chrysostom's): «блженна праздника, песнь г-я, на
//     д: и ваий песнь з, на д. по входе глаголем стих: блговестите день от
//     дне спасение бга нашего. тропарь праздника, и ваий: общее воскресение:
//     слава, кондак ваий: на престоле на нбси: и ныне, праздника: взбранной:
//     таже прокимен, ваий, и праздника. апсл, аллилуиа, еиглие, и причастен
//     праздника, и ваий… за достойно, ирмос ваий: бг гдсь, и явися нам».
//
// The beatitudes «на N» count «Слава» and «И ныне» (as litBeatitudes): on
// 12 from «Блажени нищии», on 10 from «Блажени кротцыи», on 8 from
// «Блажени милостивии».
func annunciationLiturgySlot(sel SlotSelector, f Facts) ([]SlotItem, error) {
	day := f.TriodionDay
	pr, ok := triodionProfiles[day]
	if !ok || f.Feast == nil || (day != "lent3" && day != "lent4" && day != "lent5" && day != "palm" && day != "lazarus") {
		return nil, fmt.Errorf("no liturgy of the Annunciation on %q", day)
	}
	feast := SlotSelector{From: sel.From, Section: sel.Section, Part: "feast"}
	switch sel.From {
	case "lit_antiphon":
		if sel.Section != "3" {
			return litAntiphon(f, sel.Section, "sunday")
		}
		return annunciationBeatitudes(f)
	case "lit_entrance":
		if day == "palm" { // «Благовестите день от дне спасение Бога нашего» (the prokeimenon's words)
			if p := annID(f, "lit.prokeimenon"); p != "" {
				return []SlotItem{litanist(p)}, nil // «глаголем стих»
			}
			return nil, fmt.Errorf("Menaion 03.25: no prokeimenon for the entrance verse")
		}
		return liturgySlot(SlotSelector{From: "lit_entrance", Part: "sunday"}, f)
	case "lit_troparia":
		return annunciationTroparia(f, pr)
	case "lit_trisagion":
		if pr.trisagion != "" { // «Кресту Твоему»
			return triodionLiturgySlot(sel, f)
		}
		return liturgySlot(SlotSelector{From: "lit_trisagion"}, f)
	case "lit_prokeimena":
		men, err := liturgySlot(feast, f)
		if err != nil {
			return nil, err
		}
		own, err := triodionProkeimena(f, pr)
		if err != nil {
			return nil, err
		}
		switch day {
		case "lent3", "lazarus": // the feast's, then the Cross's once
			return append(men, once(own)...), nil
		case "palm": // Palm's, then the feast's
			return append(own, once(men)...), nil
		}
		return append(own, once(men)...), nil // the Sunday's, then the feast's
	case "lit_alleluia":
		men, err := liturgySlot(feast, f)
		if err != nil {
			return nil, err
		}
		own, err := triodionAlleluia(f, pr)
		if err != nil {
			return nil, err
		}
		if day == "lent4" || day == "lent5" {
			return append(own, alleluiaVerse(men)...), nil
		}
		return append(men, alleluiaVerse(own)...), nil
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
		if day == "lent4" || day == "lent5" {
			return append(own, readingTexts(men)...), nil
		}
		return append(men, readingTexts(own)...), nil
	case "lit_truly_meet":
		if day == "palm" { // «Бог Господь, и явися нам»
			return triodionLiturgySlot(SlotSelector{From: "lit_truly_meet"}, f)
		}
		return liturgySlot(feast, f) // «Яко одушевленному»
	case "lit_kinonik":
		men := firstMain(f, "lit.kinonik")
		if men == "" {
			return nil, fmt.Errorf("Menaion 03.25: no communion verse")
		}
		var own []string
		switch day {
		case "palm", "lazarus":
			if k := f.Triodion["lit.kinonik"]; k != "" {
				own = []string{k}
			}
		default:
			own = pr.kinonik
		}
		if len(own) == 0 {
			return nil, fmt.Errorf("Triodion %s: no communion verse", day)
		}
		var items []SlotItem
		if day == "lent4" || day == "lent5" {
			items = append(items, choir(own[0]), choir(men))
		} else {
			items = append(items, choir(men), choir(own[0]))
		}
		return append(items, choir("common.alleluia.thrice")), nil
	}
	return liturgySlot(SlotSelector{From: sel.From, Section: sel.Section}, f)
}

// once: a prokeimenon block (prokeimenonBlock) cut to its announcement and
// the first singing (prokeimenonOnce).
func once(block []SlotItem) []SlotItem {
	if len(block) > 3 {
		return block[:3]
	}
	return block
}

// alleluiaVerse: the verses of an alleluia block without its announcement
// and first «Аллилуиа» (the second's verse after the first's).
func alleluiaVerse(block []SlotItem) []SlotItem {
	if len(block) >= 4 {
		return block[2:4]
	}
	return nil
}

// readingTexts: the reading(s) of a block without its announcement (only
// the first is announced: litReadings, triodionReadings).
func readingTexts(block []SlotItem) []SlotItem {
	if len(block) < 4 {
		return nil
	}
	return block[3:]
}

func annunciationBeatitudes(f Facts) ([]SlotItem, error) {
	ode := func(prefix string, max int) []string {
		var out []string
		for k := 1; k <= max; k++ {
			id := f.Triodion[fmt.Sprintf("%s.%d", prefix, k)]
			if id == "" {
				break
			}
			out = append(out, id)
		}
		return out
	}
	fill := func(l []string, n int) []string {
		var out []string
		for i := 0; i < n && len(l) > 0; i++ {
			out = append(out, l[i%len(l)])
		}
		return out
	}
	var feast3 []string // the feast's 3rd ode (lit.beatitudes.1–4)
	for k := 1; k <= 4; k++ {
		if id := annID(f, fmt.Sprintf("lit.beatitudes.%d", k)); id != "" {
			feast3 = append(feast3, id)
		}
	}
	if len(feast3) == 0 {
		return nil, fmt.Errorf("Menaion 03.25: no beatitudes")
	}
	oct := f.Octoechos["lit.beatitudes"]
	var troparia []string
	switch f.TriodionDay {
	case "lent3":
		cross := ode("canon.ode.6.troparion", 4)
		if len(oct) < 4 || len(cross) == 0 {
			return nil, fmt.Errorf("lent3: no beatitudes of the tone or of the Cross's 6th ode")
		}
		troparia = append(append(append(troparia, oct[:4]...), fill(feast3, 4)...), fill(cross, 4)...)
	case "lent4", "lent5":
		if len(oct) < 6 {
			return nil, fmt.Errorf("Octoechos tone %d: no Sunday beatitudes on 6", f.Day.Tone)
		}
		troparia = append(append(troparia, oct[:6]...), fill(feast3, 4)...)
	case "lazarus":
		sixth := append(ode("canon.ode.6.troparion", 2), ode("canon2.ode.6.troparion", 2)...)
		if len(sixth) != 4 {
			return nil, fmt.Errorf("Triodion lazarus: incomplete sixth ode")
		}
		troparia = append(fill(feast3, 4), sixth...)
	case "palm":
		palm := ode("canon.ode.6.troparion", 4)
		if len(palm) == 0 {
			return nil, fmt.Errorf("Triodion palm: no 6th ode for the beatitudes")
		}
		troparia = append(fill(feast3, 4), fill(palm, 4)...)
	}
	// The last two at «Слава» and «И ныне».
	start := 11 - (len(troparia) - 2)
	var items []SlotItem
	for i := 0; i < start; i++ {
		items = append(items, choir(fmt.Sprintf("ch.typika.beatitudes.%d", i)))
	}
	k := 0
	for i := start; i <= 10; i++ {
		items = append(items, choir(fmt.Sprintf("ch.typika.beatitudes.%d", i)), choir(troparia[k]))
		k++
	}
	return append(items, choir("common.glory"), choir(troparia[k]), choir("common.and_now"), choir(troparia[k+1])), nil
}

// annunciationTroparia: the hymns after the entrance (see
// annunciationLiturgySlot); no temple's (the feast of the Lord's Theotokos
// and the day's own fill them).
func annunciationTroparia(f Facts, pr triodionProfile) ([]SlotItem, error) {
	ft, fk := f.Feast.Troparion, f.Feast.Kontakion
	if ft == "" || fk == "" {
		return nil, fmt.Errorf("the Annunciation: no troparion or kontakion")
	}
	if f.Day.Weekday != time.Sunday && f.TriodionDay != "lazarus" {
		return nil, fmt.Errorf("the Annunciation: not a Sunday")
	}
	t, k := pr.unit(f, pr.troparion), pr.unit(f, pr.kontakion)
	switch f.TriodionDay {
	case "palm", "lazarus": // the feast's, «Общее воскресение»; «Слава» «На престоле»; «И ныне» «Взбранной»
		if t == "" || k == "" {
			return nil, fmt.Errorf("Triodion %s: no troparion or kontakion", f.TriodionDay)
		}
		return []SlotItem{choir(ft), choir(t), choir("common.glory"), choir(k), choir("common.and_now"), choir(fk)}, nil
	}
	res := first(f.Octoechos, "troparion")
	if res == "" {
		return nil, fmt.Errorf("Octoechos tone %d: no resurrectional troparion", f.Day.Tone)
	}
	if f.TriodionDay == "lent3" { // the resurrectional, the Cross's, the feast's; «Слава» the Cross's kontakion
		if t == "" || k == "" {
			return nil, fmt.Errorf("Triodion lent3: no troparion or kontakion")
		}
		return []SlotItem{choir(res), choir(t), choir(ft), choir("common.glory"), choir(k), choir("common.and_now"), choir(fk)}, nil
	}
	// The 4th and 5th: «тропарь воскрсн, и праздника. слава, и ныне, кондак праздника».
	return []SlotItem{choir(res), choir(ft), choir("common.glory_now"), choir(fk)}, nil
}
