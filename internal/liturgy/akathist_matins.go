package liturgy

import "fmt"

const akathistDay = "sat_akathist"

// akathistCanon: the odes of section of the Akathist Saturday's matins
// (the rule matins.triodion.akathist, Триодь постная, sub_akaf): odes 1–5
// the church's canon (the Theotokos's of the past Sunday) with its irmos,
// then the Akathist's «Радости приятелище» («зде престает канон стаго
// обители» after the 5th); odes 6–9 the Akathist's canon with its irmos and
// the Triodion's two triodes; the katavasia the Akathist canon's irmos
// («Отверзу уста моя»).
func akathistCanon(f Facts, section string) ([]SlotItem, error) {
	if f.TriodionDay != akathistDay || len(f.Triodion) == 0 {
		return nil, fmt.Errorf("not the Akathist Saturday (%q)", f.TriodionDay)
	}
	odes, err := parseOdes(section)
	if err != nil {
		return nil, err
	}
	tp := func(k string) string { return f.Triodion[k] }
	// The Akathist canon's irmos in full: its katavasia (odes 1, 3–5), else
	// the irmos of the day's canon as the book gives it in full.
	irmos := func(o int) string {
		if k := tp(fmt.Sprintf("akathist_canon.ode.%d.katavasia", o)); k != "" {
			return k
		}
		if k := tp(fmt.Sprintf("canon.ode.%d.katavasia", o)); k != "" {
			return k
		}
		return tp(fmt.Sprintf("canon.ode.%d.irmos", o))
	}
	var items []SlotItem
	for _, o := range odes {
		ak := numbered(f.Triodion, fmt.Sprintf("akathist_canon.ode.%d.troparion.", o))
		kat := irmos(o)
		if len(ak) == 0 || kat == "" {
			return nil, fmt.Errorf("%s: no Akathist canon, ode %d", akathistDay, o)
		}
		items = append(items, reader(fmt.Sprintf("ch.canon.ode.%d", o)))
		if o <= 5 {
			// The church's canon (else the Theotokos's of Sunday matins) with its
			// irmos. «Аще ли храм Богородицы, поем канон праздника Богородицы, со
			// ирмосом на 12»: the Akathist's alone.
			if f.templeForTheotokos() && f.Temple.Kind == TempleTheotokos {
				items = append(items, choir(kat))
			} else {
				ir, trop, th, err := f.churchOde(o)
				if err != nil {
					return nil, err
				}
				if ir != "" {
					items = append(items, choir(ir))
				}
				for _, t := range trop {
					items = append(items, choir(t))
				}
				if th != "" && f.templeForTheotokos() {
					items = append(items, choir(th))
				}
			}
			for _, t := range ak {
				items = append(items, choir(t))
			}
		} else {
			items = append(items, choir(kat))
			for _, t := range ak {
				items = append(items, choir(t))
			}
			// The triodes: the last's «Слава» (its triadikon) and «И ныне» (its
			// theotokion) before its further places.
			var tri [][]lentPlace
			for c := 1; c <= 3; c++ {
				if p := triode(f, c, o); len(p) > 0 {
					tri = append(tri, p)
				}
			}
			for i, places := range tri {
				last := i == len(tri)-1
				for j, p := range places {
					it := SlotItem{Ref: p.id, Performer: Choir}
					if p.kind == "refrain" {
						it.Performer = Reader
					}
					if last {
						switch {
						case p.kind == "triadikon" && (j == 0 || places[j-1].kind != "refrain"):
							items = append(items, reader("common.glory"))
						case p.kind == "theotokion":
							items = append(items, reader("common.and_now"))
						}
					}
					items = append(items, it)
				}
			}
		}
		items = append(items, reader("ch.canon.katavasia"), choir(kat))
	}
	return items, nil
}
