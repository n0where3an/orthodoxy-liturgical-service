package liturgy

import (
	"fmt"
	"slices"
)

// The vespers of the Meatfare Saturday (of the departed) and the services of
// the Cheesefare Saturday (of all the venerable fathers), by the Triodion
// (sub_myas.hip, sub_syrn.hip) and the Menaion's chapters of 1, 2 and 24
// February (prepKind: what is sung with the Triodion; prep_sundays.go).
//
// Meatfare Saturday, also when it is moved a week earlier: on 6 the martyrs'
// stichera of the Octoechos and the Triodion's; «Аллилуиа» with its verses
// instead of the prokeimenon; the aposticha of the Octoechos, the martyrs' and
// two for the departed, with the same verses; «Глубиною мудрости». The
// panikhida with the canon for the departed follows in the narthex; at
// compline «Со святыми упокой».
//
// Cheesefare Saturday: the prophecy of Zechariah, the great bows and Psalm 33;
// matins with the great doxology, the canon of the Theotokos of the past
// Sunday on 6 and the fathers' on 8 with the 2nd ode. The day's saint is sung
// at Thursday's compline (cheesefare.go). With the Meeting, its forefeast or
// afterfeast or a great saint his canon stands for that of the Theotokos.

func departedVespersSlot(sel SlotSelector, f Facts) ([]SlotItem, error) {
	tp := func(k string) string { return f.Triodion[k] }
	oct := func(k string, n int) ([]string, error) {
		st := f.Octoechos["vespers."+k+".sticheron"]
		if len(st) < n {
			return nil, fmt.Errorf("Octoechos tone %d, Saturday: %d stichera (%s), want %d", f.Day.Tone, len(st), k, n)
		}
		return st[:n], nil
	}
	v1, v2 := tp("vespers.alleluia.verse.1"), tp("vespers.alleluia.verse.2")
	switch sel.Section {
	case "lic":
		martyrs, err := oct("lic", 3)
		own := numbered(f.Triodion, "vespers.lic.sticheron.")
		if err == nil && len(own) != 3 {
			err = fmt.Errorf("Meatfare Saturday: %d stichera of the Triodion", len(own))
		}
		if err != nil {
			return nil, err
		}
		var items []SlotItem
		for _, id := range append(slices.Clone(martyrs), own...) {
			items = append(items, choir(id))
		}
		return items, nil
	case "lic_glory_now":
		return present(gloryAndNow(tp("vespers.lic.glory"), bogorTheotokion(f.Day.Tone, "lic")))
	case "alleluia":
		a := "common.alleluia.thrice"
		return present([]SlotItem{reader("lit.alleluia.tone.8"), choir(a), reader(v1), choir(a), reader(v2), choir(a)})
	case "aposticha":
		st, err := oct("aposticha", 3)
		if err != nil {
			return nil, err
		}
		return present([]SlotItem{choir(st[0]), reader(v1), choir(st[1]), reader(v2), choir(st[2])})
	case "aposticha_glory_now":
		return present(gloryAndNow(tp("vespers.aposticha.glory"), tp("vespers.aposticha.now")))
	case "troparia":
		return present([]SlotItem{choir(tp("troparion")), reader("common.glory_now"), choir(tp("theotokion"))})
	}
	return nil, fmt.Errorf("unknown section %q of the Meatfare Saturday", sel.Section)
}

// present: the items, an error when the corpus lacks one.
func present(items []SlotItem) ([]SlotItem, error) {
	for i, it := range items {
		if it.Ref == "" {
			return nil, fmt.Errorf("hymn %d of %d is missing in the Triodion or the Menaion", i+1, len(items))
		}
	}
	return items, nil
}

func prepSaturdaySlot(sel SlotSelector, f Facts) ([]SlotItem, error) {
	if f.TriodionDay != "sat_cheesefare" {
		return nil, fmt.Errorf("no Cheesefare Saturday on %v", f.Day.Date)
	}
	h, err := f.prepCompanion()
	if err != nil {
		return nil, err
	}
	items, err := prepSaturdayItems(sel, f, f.prepKind(), h)
	if err == nil {
		items, err = present(items)
	}
	if err != nil {
		return nil, fmt.Errorf("Cheesefare Saturday (%s), %s: %w", f.prepKind(), sel.Section, err)
	}
	return items, nil
}

func prepSaturdayItems(sel SlotSelector, f Facts, kind string, h prepHymns) ([]SlotItem, error) {
	const (
		resurrectional = "ch.theotokion.dismissal.4.sun" // «Еже от века утаенное»
		vine           = "ch.terce.theotokion"           // «Богородице, Ты еси лоза истинная»
	)
	tp := func(k string) string { return f.Triodion[k] }
	feast := kind == prepFeast || kind == prepAfterfeast || kind == prepApodosis
	fathers := tp("troparion")
	choirs := func(ids ...string) []SlotItem {
		var items []SlotItem
		for _, id := range ids {
			items = append(items, choir(id))
		}
		return items
	}
	// «И ныне» of the feast or the forefeast, else other.
	now := func(theirs, other string) string {
		if feast || kind == prepForefeast {
			return theirs
		}
		return other
	}
	third := ""
	if len(h.sedalen) > 0 {
		third = h.sedalen[0]
	}
	switch sel.Section {
	case "lic":
		own := numbered(f.Triodion, "vespers.lic.sticheron.")
		if len(own) != 3 {
			return nil, fmt.Errorf("%d stichera of the Triodion", len(own))
		}
		switch kind {
		case prepPlain:
			return choirs(fill(own, 6)...), nil
		case prepAfterfeast, prepApodosis:
			return choirs(append(fill(h.lic, 3), own...)...), nil
		case prepFeast:
			return licWithVerses(f, append(fill(h.lic, 6), fill(own, 4)...)), nil
		}
		if len(h.lic) == 0 {
			return nil, fmt.Errorf("no stichera of the Menaion")
		}
		return licWithVerses(f, append(fill(h.lic, 3), own...)), nil
	case "lic_glory_now":
		dogmatikon := bogorTheotokion(f.Day.Tone, "lic")
		switch {
		case feast:
			return gloryAndNow(tp("vespers.lic.glory"), h.licNow), nil
		case kind == prepSaint && h.licGlory != "":
			return gloryAndNow(h.licGlory, dogmatikon), nil
		}
		return gloryAndNow(tp("vespers.lic.glory"), dogmatikon), nil
	case "reading":
		if kind == prepFeast { // at the vigil the feast's only
			return nil, nil
		}
		p := tp("vespers.prokeimenon.2")
		items := []SlotItem{litanist("lit.wisdom"), reader(tp("vespers.reading.1.title")), litanist("lit.let_us_attend"),
			reader(tp("vespers.reading.1")), litanist("lit.let_us_attend")}
		return append(items, prokeimenonBlock(f.Tones[p], p, tp("vespers.prokeimenon.2.verse"))...), nil
	case "paremias":
		if kind == prepFeast || kind == prepSaint {
			return gvParemias(h.view)
		}
		return nil, nil
	case "aposticha", "aposticha_glory_now", "great_aposticha":
		end := gloryAndNow(tp("vespers.aposticha.glory"), now(h.apoNow, tp("vespers.aposticha.now")))
		if sel.Section == "aposticha_glory_now" {
			return end, nil
		}
		var items []SlotItem
		if kind == prepFeast {
			v := festalAposticha(h.view)
			verses := mainMenaion(v, "vespers.aposticha.verse")
			for i, id := range mainMenaion(v, "vespers.aposticha.sticheron") {
				if i > 0 && i <= len(verses) {
					items = append(items, reader(verses[i-1]))
				}
				items = append(items, choir(id))
			}
			return append(items, end...), nil
		}
		id, verse := tp("vespers.aposticha.idiomelon"), "ch.vespers.aposticha.verse."
		items = []SlotItem{choir(id), reader(verse + "2"), choir(id), reader(verse + "3"), choir(tp("vespers.aposticha.martyricon"))}
		if x := firstMain(h.view, "matins.ps50.sticheron"); kind == prepSaint && x != "" {
			items = append(items, reader("sl.prokeimenon.tue"), choir(x)) // «Возвеселится праведник»
		}
		if sel.Section == "great_aposticha" {
			items = append(items, end...)
		}
		return items, nil
	case "vespers_troparia":
		switch kind {
		case prepPlain:
			return []SlotItem{choir(fathers), reader("common.glory_now"), choir(resurrectional)}, nil
		case prepSaint:
			return append(choirs(h.troparion), gloryAndNow(fathers, resurrectional)...), nil
		case prepFeast: // at the blessing of the loaves
			return []SlotItem{{Ref: h.troparion, Repeat: 2, Performer: Choir}, choir(fathers)}, nil
		}
		return []SlotItem{choir(fathers), reader("common.glory_now"), choir(h.troparion)}, nil
	case "end": // «г поклоны великия. Буди имя Господне: трижды. Благословлю Господа: Достойно есть»
		var end []SlotItem
		if kind == prepSaint {
			end = append(end, reader("ch.typika.all_holy_trinity"))
		}
		return append(end, SlotItem{Ref: "ch.typika.blessed_be_the_name", Repeat: 3, Performer: Choir},
			reader("ch.typika.psalm_33"), choir("ch.lit.it_is_truly_meet")), nil

	// --- Matins ---
	case "troparia", "end_troparia":
		repeat := 2
		if sel.Section == "end_troparia" {
			repeat = 0
		}
		if kind == prepPlain {
			return []SlotItem{{Ref: fathers, Repeat: repeat, Performer: Choir}, reader("common.glory_now"), choir(resurrectional)}, nil
		}
		return append([]SlotItem{{Ref: h.troparion, Repeat: repeat, Performer: Choir}},
			gloryAndNow(fathers, now(h.troparion, resurrectional))...), nil
	case "sedalny_1", "sedalny_2":
		k := sel.Section[len("sedalny_"):]
		if kind == prepFeast || kind == prepApodosis {
			return gmSedalny(h.view, k)
		}
		b := "matins.sedalen.k" + k
		theirs := first(h.view.Menaion, "matins.k_sedalen."+k)
		return append(choirs(tp(b)), gloryAndNow(tp(b+".glory"), now(theirs, tp(b+".theotokion")))...), nil
	case "canon":
		return fathersCanon(f, sel.Part, kind, h)
	case "sedalen":
		own := []string{tp("matins.sedalen.1"), tp("matins.sedalen.2")}
		switch kind {
		case prepPlain:
			return append(choirs(own...), gloryAndNow(tp("matins.sedalen.glory"), tp("matins.sedalen.theotokion"))...), nil
		case prepForefeast:
			return append(append(readers(h.kontakion, h.ikos), choir(own[0])), gloryAndNow("", third)...), nil
		case prepSaint:
			items := append(readers(h.kontakion, h.ikos), choirs(h.sedalen...)...)
			return append(items, gloryAndNow(own[0], tp("matins.sedalen.theotokion"))...), nil
		case prepAfterfeast:
			return append(append(readers(h.kontakion, h.ikos), choirs(own...)...), gloryAndNow("", third)...), nil
		}
		return append(append(readers(tp("kontakion"), tp("ikos")), choirs(own...)...), gloryAndNow("", third)...), nil
	case "kontakion":
		if kind == prepFeast || kind == prepApodosis {
			return readers(h.kontakion, h.ikos), nil
		}
		return readers(tp("kontakion"), tp("ikos")), nil
	case "exapostilaria":
		own, th := tp("matins.exapostilarion.1"), tp("matins.exapostilarion.theotokion")
		switch kind {
		case prepFeast, prepApodosis:
			return append(choirs(h.exapostilarion), gloryAndNow(own, h.exapostilarion)...), nil
		case prepSaint:
			if h.exapostilarion != "" {
				return append(choirs(h.exapostilarion), gloryAndNow(own, th)...), nil
			}
		}
		return append(choirs(own), gloryAndNow("", now(h.exapostilarion, th))...), nil
	case "praises":
		own := numbered(f.Triodion, "matins.praises.sticheron.")
		if len(own) != 4 {
			return nil, fmt.Errorf("%d stichera of the praises in the Triodion", len(own))
		}
		var st []versed
		if (feast || kind == prepSaint) && len(h.praises) > 0 {
			for _, id := range fill(onceEach(h), 3) {
				st = append(st, versed{"", id})
			}
			own = own[:3]
		}
		for _, id := range own {
			st = append(st, versed{"", id})
		}
		n := vine
		if feast {
			n = h.praisesNow
		} else if kind == prepForefeast {
			n = h.litiyaNow
		}
		return append(versedPraises(f, st), gloryAndNow(tp("matins.praises.glory"), n)...), nil
	}
	return nil, fmt.Errorf("unknown section")
}

// fathersCanon: the church's canon (churchOde) on 6 (the feast's,
// the forefeast's or the saint's instead) and the Triodion's on 8, with the
// 2nd ode («вторыя же песни во Псалтири не глаголем, но припеваем: Преподобнии
// отцы, молите Бога о нас»); on the feast and its apodosis on 8 and 6.
func fathersCanon(f Facts, section, kind string, h prepHymns) ([]SlotItem, error) {
	odes, err := fathersOdes(section)
	if err != nil {
		return nil, err
	}
	n, own := 6, 8
	if kind == prepFeast || kind == prepApodosis {
		n, own = 8, 6
	}
	var items []SlotItem
	for _, o := range odes {
		items = append(items, reader(fmt.Sprintf("ch.canon.ode.%d", o)))
		tri := triodionOde(f, o, own)
		if len(tri) == 0 {
			return nil, fmt.Errorf("no ode %d of the fathers' canon", o)
		}
		if o == 2 {
			b := "canon.ode.2."
			items = append(items, choir(f.Triodion[b+"irmos"]))
			for _, id := range numbered(f.Triodion, b+"troparion.") {
				items = append(items, reader(fathersVerse), choir(id))
			}
			items = append(items, gloryAndNow(f.Triodion[b+"glory"], f.Triodion[b+"theotokion"])...)
			items = append(items, reader("ch.canon.katavasia"), choir(f.Triodion[b+"irmos"]))
			continue
		}
		start := len(items)
		if kind == prepPlain {
			irmos, trop, th, err := f.churchOde(o)
			if err != nil {
				return nil, err
			}
			items = append(items, odeOn(irmos, trop, th, n)...)
		} else {
			for i, c := range h.canons {
				places := n / len(h.canons)
				if i < n%len(h.canons) {
					places++
				}
				b := fmt.Sprintf("%s.ode.%d.", c, o)
				irmos := ""
				if i == 0 {
					irmos = firstMain(h.view, b+"irmos")
				}
				items = append(items, odeOn(irmos, mainMenaion(h.view, b+"troparion"), firstMain(h.view, b+"theotokion"), places)...)
			}
		}
		items = append(items, tri...)
		if len(f.OdeVerses) > 0 {
			items = append(items[:start], withOdeVerses(f, f.OdeSet, o, slices.Clone(items[start:]))...)
		}
		k := triodionKatavasia(f, o)
		if kind == prepFeast || kind == prepAfterfeast || kind == prepApodosis {
			k = firstMain(h.view, fmt.Sprintf("matins.canon.1.ode.%d.irmos", o))
		}
		items = append(items, reader("ch.canon.katavasia"), SlotItem{Ref: k})
	}
	return items, nil
}
