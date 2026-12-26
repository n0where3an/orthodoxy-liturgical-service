package liturgy

import (
	"fmt"
	"time"
)

// 1 September: the beginning of the indiction (the new year), St Symeon the
// Stylite, the Theotokos of Miasinae and the forty martyred women (Минея and
// Типикон, гл. 48). The Menaion's units mix them: of the canons the 1st is
// the indiction's, the 2nd the women's, the 3rd St Symeon's; of the troparia,
// the kontakia and the exapostilaria the 1st is the indiction's, the 2nd his.
//
// On a weekday (matins without the polyeleos and the Gospel, which the
// Menaion gives «аще есть храм прп. Симеона»):
//
//   - «Бог Господь»: the indiction's troparion twice, «Слава, преподобнаго: И
//     ныне, Богородицы, Радуйся, обрадованная»;
//   - the canon: the indiction's with its irmos, the women's, the saint's,
//     the katavasia «Крест начертав» after every ode;
//   - the liturgy: the hymns and the readings of the indiction, then the
//     saint's (the day's readings are read beforehand).
//
// On Sunday «оставляется служба святых жен»:
//
//   - «Господи, воззвах»: the Sunday's 3 and 1 of Anatolius, the indiction's
//     3, the saint's 3; at the litiya the indiction's aposticha, «Слава» the
//     saint's, «И ныне» the indiction's of the praises; at the aposticha the
//     Sunday's with the Menaion's «Слава» and «И ныне»; at the loaves
//     «Богородице Дево» twice and the indiction's troparion;
//   - the canon: the Sunday's on 4, the Theotokos's on 2, the indiction's on
//     4, the saint's on 4; after the 3rd ode both kontakia, the saint's
//     sessional hymn twice, «Слава, и ныне» the indiction's;
//   - the praises: the Sunday's 4, the indiction's 3 and the saint's «От
//     корене благаго» with their verses;
//   - the liturgy: the Sunday's readings «под зачало» of the indiction's.
const (
	indictionTheotokos       = "me.09.01.miasenae.troparion"
	indictionProkeimenon     = "me.09.01.indiction.prokeimenon"
	indictionPraisesVerse    = "me.09.01.gvespers.aposticha.verse.4" // «Благословиши венец лета»
	symeonProkeimenon        = "me.09.01.lit.prokeimenon"            // «Честна пред Господем»
	symeonAlleluia           = "om.monk.lit.alleluia.verse.1"        // «Блажен муж, бояйся Господа»
	symeonKinonik            = "om.monk.lit.kinonik"                 // «В память вечную»
	symeonApostle            = "lect.zach.ap.258"
	symeonGospel             = "lect.zach.mt.43"
	symeonProkeimenonTone    = 7
	indictionProkeimenonTone = 3
	indictionAlleluiaTone    = 4
)

func indictionSlot(sel SlotSelector, f Facts) ([]SlotItem, error) {
	sunday := f.Day.Weekday == time.Sunday
	troparia, kontakia := mainMenaion(f, "troparion"), mainMenaion(f, "kontakion")
	if len(troparia) != 2 || len(kontakia) != 2 {
		return nil, fmt.Errorf("1 September: %d troparia and %d kontakia, want the indiction's and St Symeon's", len(troparia), len(kontakia))
	}
	var missing string
	men := func(kind string, n int) string { // the n-th hymn of a kind, from 1
		if ids := mainMenaion(f, kind); len(ids) >= n {
			return ids[n-1]
		}
		missing = kind
		return ""
	}
	gloryNow := func(items []SlotItem, glory, now string) ([]SlotItem, error) {
		if missing != "" || glory == "" || now == "" {
			return nil, fmt.Errorf("1 September: no %s in the Menaion", missing)
		}
		return append(items, reader("common.glory"), choir(glory), reader("common.and_now"), choir(now)), nil
	}
	res := func(kind string) (string, error) {
		if id := first(f.Octoechos, kind); id != "" {
			return id, nil
		}
		return "", fmt.Errorf("Octoechos tone %d: no resurrectional %s", f.Day.Tone, kind)
	}
	switch sel.Part {
	case "troparia": // vespers, the end of matins
		return gloryNow([]SlotItem{choir(troparia[0])}, troparia[1], indictionTheotokos)
	case "matins_troparia":
		if sunday {
			r, err := res("troparion")
			if err != nil {
				return nil, err
			}
			return gloryNow([]SlotItem{{Ref: r, Repeat: 2, Performer: Choir}}, troparia[1], troparia[0])
		}
		return gloryNow([]SlotItem{{Ref: troparia[0], Repeat: 2, Performer: Choir}}, troparia[1], indictionTheotokos)
	case "loaves_troparia":
		return []SlotItem{{Ref: "ch.theotokos_rejoice", Repeat: 2}, {Ref: troparia[0]}}, nil
	case "lic":
		oct, own := f.Octoechos["gvespers.lic.sticheron"], mainMenaion(f, "gvespers.lic.sticheron")
		if len(oct) < 4 || len(own) < 6 {
			return nil, fmt.Errorf("«Господи, воззвах»: %d stichera of the Octoechos and %d of the Menaion, want 4 and 6", len(oct), len(own))
		}
		return licWithVerses(f, append(append([]string{}, oct[:4]...), own[:6]...)), nil
	case "litiya":
		var items []SlotItem
		for _, s := range mainMenaion(f, "gvespers.aposticha.sticheron") {
			items = append(items, choir(s))
		}
		return gloryNow(items, men("matins.praises.glory", 1), men("matins.praises.now", 1))
	case "aposticha":
		items, err := svOctoechosAposticha(f)
		if err != nil {
			return nil, err
		}
		return gloryNow(items, men("gvespers.aposticha.glory", 1), men("gvespers.aposticha.now", 1))
	case "sedalny_1":
		s := men("matins.k_sedalen.1", 1)
		return gloryNow([]SlotItem{choir(s)}, men("matins.k_sedalen.1.glory", 1), s)
	case "canon":
		return indictionCanon(f, sel.Section)
	case "sedalen":
		s, sym := men("matins.sedalen", 1), men("matins.sedalen", 2)
		if sunday {
			if missing != "" {
				return nil, fmt.Errorf("1 September: no %s in the Menaion", missing)
			}
			return []SlotItem{reader(kontakia[0]), reader(kontakia[1]), {Ref: sym, Repeat: 2}, reader("common.glory_now"), {Ref: s}}, nil
		}
		return gloryNow([]SlotItem{reader(kontakia[0]), choir(s), choir(sym)}, men("matins.sedalen.glory", 1), men("matins.sedalen.theotokion", 1))
	case "kontakion":
		k, ikos := kontakia[1], men("matins.ikos", 1) // St Symeon's
		if sunday {
			var err error
			if k, err = res("kontakion"); err != nil {
				return nil, err
			}
			if ikos, err = res("matins.ikos"); err != nil {
				return nil, err
			}
		}
		if ikos == "" {
			return nil, fmt.Errorf("1 September: no ikos of St Symeon")
		}
		return []SlotItem{reader(k), reader(ikos)}, nil
	case "exapostilaria":
		if sunday {
			if f.Eothinon < 1 {
				return nil, fmt.Errorf("no eothinon on %v", f.Day.Date)
			}
			return gloryNow([]SlotItem{choir(fmt.Sprintf("oc.eothinon.%d.exapostilarion", f.Eothinon))},
				men("matins.exapostilarion", 2), men("matins.exapostilarion", 1))
		}
		return gloryNow([]SlotItem{choir(men("matins.exapostilarion", 1))}, men("matins.exapostilarion", 2), men("matins.exapostilarion.theotokion", 1))
	case "praises": // Sunday
		oct, own := f.Octoechos["matins.praises.sticheron"], mainMenaion(f, "matins.praises.sticheron")
		if len(oct) < 4 || len(own) < 3 || f.Eothinon < 1 {
			return nil, fmt.Errorf("praises: %d stichera of the Octoechos and %d of the Menaion", len(oct), len(own))
		}
		st := append(append(append([]string{}, oct[:4]...), own[:3]...), men("matins.praises.glory", 1))
		verses := append(append([]string{}, praisesVerses[len(praisesVerses)-6:]...), indictionPraisesVerse, symeonProkeimenon)
		var items []SlotItem
		for i, s := range st {
			items = append(items, reader(verses[i]), choir(s))
		}
		return gloryNow(items, fmt.Sprintf("oc.eothinon.%d.sticheron", f.Eothinon), "oc.sun.praises.now")
	case "beatitudes":
		var hymns []string
		if sunday {
			oct := f.Octoechos["lit.beatitudes"]
			if len(oct) < 4 {
				return nil, fmt.Errorf("Octoechos tone %d: incomplete Sunday beatitudes", f.Day.Tone)
			}
			hymns = append(hymns, oct[:4]...)
		}
		for _, c := range [][2]int{{1, 3}, {3, 6}} {
			ode, err := canonFour(f, c[0], c[1], false)
			if err != nil {
				return nil, err
			}
			hymns = append(hymns, ode...)
		}
		return beatitudesWithTroparia(hymns), nil
	case "lit_troparia":
		if sunday {
			t, err := res("troparion")
			if err != nil {
				return nil, err
			}
			k, err := res("kontakion")
			if err != nil {
				return nil, err
			}
			return gloryNow([]SlotItem{choir(t), choir(troparia[0]), choir(troparia[1]), choir(k)}, kontakia[1], kontakia[0])
		}
		items := []SlotItem{choir(troparia[0]), choir(indictionTheotokos), choir(troparia[1])}
		if t := f.Temple; t != nil && t.Kind == TempleTheotokos {
			// «Аще же храм Богородицы: И ныне, храма, индикта же кондак в начале».
			return gloryNow(append([]SlotItem{choir(kontakia[0])}, items...), kontakia[1], t.Kontakion)
		}
		return gloryNow(items, kontakia[1], kontakia[0])
	case "prokeimena":
		return append(prokeimenonBlock(indictionProkeimenonTone, indictionProkeimenon, indictionProkeimenon+".verse"),
			prokeimenonOnce(symeonProkeimenonTone, symeonProkeimenon)...), nil
	case "apostle", "gospel":
		own := men("lit."+sel.Part, 1)
		if own == "" {
			return nil, fmt.Errorf("1 September: no %s in the Menaion", missing)
		}
		list := []string{own}
		if sunday {
			l, err := lection(f, sel.Part)
			if err != nil {
				return nil, err
			}
			list = append(list, fmt.Sprintf("lect.%s.%d.%d", map[string]string{"apostle": "ap", "gospel": "gos"}[sel.Part], l.Week, int(l.Weekday)))
		}
		return announcedReadings(sel.Part, append(list, map[string]string{"apostle": symeonApostle, "gospel": symeonGospel}[sel.Part]))
	case "alleluia":
		items := []SlotItem{reader(fmt.Sprintf("lit.alleluia.tone.%d", indictionAlleluiaTone)), choir("common.alleluia.thrice")}
		for _, v := range []string{men("lit.alleluia.verse", 1), indictionPraisesVerse, symeonAlleluia} {
			items = append(items, reader(v), choir("common.alleluia.thrice"))
		}
		if missing != "" {
			return nil, fmt.Errorf("1 September: no %s in the Menaion", missing)
		}
		return items, nil
	case "kinonik":
		k := men("lit.kinonik", 1)
		if k == "" {
			return nil, fmt.Errorf("1 September: no %s in the Menaion", missing)
		}
		return []SlotItem{choir(k), choir(symeonKinonik), choir("common.alleluia.thrice")}, nil
	}
	return nil, fmt.Errorf("unknown part %q of the service of 1 September", sel.Part)
}

func indictionCanon(f Facts, section string) ([]SlotItem, error) {
	odes, err := parseOdes(section)
	if err != nil {
		return nil, err
	}
	sunday := f.Day.Weekday == time.Sunday
	type part struct {
		canon int
		oct   bool
		irmos bool
		on    int // 0: the irmos and every troparion once
	}
	parts := []part{{canon: 1, irmos: true}, {canon: 2}, {canon: 3}}
	set := "feast"
	if sunday {
		parts = []part{{canon: 1, oct: true, irmos: true, on: 4}, {canon: 3, oct: true, on: 2}, {canon: 1, on: 4}, {canon: 3, on: 4}}
		set = "sunday"
	}
	var items []SlotItem
	for _, o := range odes {
		items = append(items, reader(fmt.Sprintf("ch.canon.ode.%d", o)))
		start := len(items)
		for _, p := range parts {
			get := func(kind string) []string { return mainMenaion(f, kind) }
			if p.oct {
				get = func(kind string) []string { return f.Octoechos[kind] }
			}
			b := fmt.Sprintf("matins.canon.%d.ode.%d.", p.canon, o)
			troparia := get(b + "troparion")
			if len(troparia) == 0 {
				return nil, fmt.Errorf("1 September: no troparia of canon %d, ode %d (Octoechos: %v)", p.canon, o, p.oct)
			}
			irmos, theotokion := "", ""
			if ids := get(b + "irmos"); p.irmos && len(ids) > 0 {
				irmos = ids[0]
			}
			if ids := get(b + "theotokion"); len(ids) > 0 {
				theotokion = ids[0]
			}
			on := p.on
			if on == 0 {
				on = len(troparia)
				if irmos != "" {
					on++
				}
				if theotokion != "" {
					on++
				}
			}
			items = append(items, odeOn(irmos, troparia, theotokion, on)...)
		}
		if len(f.OdeVerses) > 0 { // -typikon: the verses of the biblical ode
			items = append(items[:start], withOdeVerses(f, set, o, append([]SlotItem(nil), items[start:]...))...)
		}
		k := fmt.Sprintf("me.09.14.matins.canon.1.ode.%d.irmos", o) // «Крест начертав»
		items = append(items, reader("ch.canon.katavasia"), SlotItem{Ref: k})
	}
	return items, nil
}
