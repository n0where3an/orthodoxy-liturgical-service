package liturgy

import (
	"fmt"
	"strconv"
)

// The matins of the Akathist Saturday («Похвала Пресвятой Богородицы», the
// 5th Saturday of Great Lent; Триодь постная, sub_akaf; Типикон, гл. 49):
//
//   - «Бог Господь» in the 8th tone, the troparion «Повеленное тайно»
//     thrice;
//   - kathisma 16, the small litany, then the first station of the
//     Akathist: the kontakion «Взбранной Воеводе» sung, the ikoi (read by
//     the priest) and kontakia 1–3 / 2–4, «Взбранной Воеводе» again;
//     kathisma 17 («Непорочны»), the small litany, the second station (ikoi
//     4–6, kontakia 5–7);
//   - Psalm 50 and the canon: odes 1–5 the church's (the Theotokos's of the
//     past Sunday) with its irmos, then the Akathist's canon «Радости
//     приятелище» («зде престает канон стаго обители» after the 5th); odes
//     6–9 the Akathist's canon with its irmos and the Triodion's two
//     triodes; the katavasia the Akathist canon's irmos («Отверзу уста моя»);
//   - after the 3rd ode the small litany, the third station (ikoi 7–9,
//     kontakia 8–10), the sessional hymn «Великий воин» twice; after the
//     6th the fourth (ikoi 10–12, kontakia 11–13, the 13th thrice), the
//     first ikos again and «Взбранной Воеводе»;
//   - the exapostilarion «Еже от века»; the praises on 4 (three stichera,
//     the first twice), «Слава, и ныне» the idiomelon «Языка, егоже не
//     ведяше»; the great doxology, the troparion; the litanies; the
//     dismissal (the first hour).
//
// The readings of the homily on the Akathist and the synaxarion are left
// out.

const akathistDay = "sat_akathist"

// akathistStations: the ikoi and kontakia of each station (ikos N is
// followed by kontakion N+1).
var akathistStations = map[int][2]int{1: {1, 3}, 2: {4, 6}, 3: {7, 9}, 4: {10, 12}}

func akathistMatinsSlot(sel SlotSelector, f Facts) ([]SlotItem, error) {
	if f.TriodionDay != akathistDay || len(f.Triodion) == 0 {
		return nil, fmt.Errorf("not the Akathist Saturday (%q)", f.TriodionDay)
	}
	tp := func(k string) string { return f.Triodion[k] }
	need := func(ks ...string) error {
		for _, k := range ks {
			if tp(k) == "" {
				return fmt.Errorf("%s: no %s in the corpus", akathistDay, k)
			}
		}
		return nil
	}
	const vozbrannoy = "tp.akathist.kontakion.1"
	switch sel.From {
	case "ak_troparia", "ak_end_troparia":
		if err := need("troparion"); err != nil {
			return nil, err
		}
		if sel.From == "ak_end_troparia" {
			return []SlotItem{choir(tp("troparion"))}, nil
		}
		return []SlotItem{{Ref: tp("troparion"), Repeat: 3, Performer: Choir}}, nil
	case "ak_station":
		st, err := strconv.Atoi(sel.Part)
		if err != nil || akathistStations[st] == [2]int{} {
			return nil, fmt.Errorf("station %q", sel.Part)
		}
		items := []SlotItem{choir(vozbrannoy)}
		r := akathistStations[st]
		for n := r[0]; n <= r[1]; n++ {
			ik, ko := fmt.Sprintf("akathist.ikos.%d", n), fmt.Sprintf("akathist.kontakion.%d", n+1)
			if err := need(ik, ko); err != nil {
				return nil, err
			}
			it := SlotItem{Ref: tp(ko), Performer: Choir}
			if n == 12 { // «сей кондак глаголи трижды»
				it.Repeat = 3
			}
			items = append(items, SlotItem{Ref: tp(ik), Performer: Priest}, it)
		}
		if st == 4 { // «и паки чтется а-й икос»
			items = append(items, SlotItem{Ref: tp("akathist.ikos.1"), Performer: Priest})
		}
		return append(items, choir(vozbrannoy)), nil
	case "ak_canon":
		return akathistCanon(f, sel.Section)
	case "ak_sedalen": // «слава, и ныне, тойже»
		if err := need("matins.akathist.sedalen"); err != nil {
			return nil, err
		}
		s := tp("matins.akathist.sedalen")
		return []SlotItem{choir(s), reader("common.glory_now"), choir(s)}, nil
	case "ak_exapostilaria":
		if err := need("matins.exapostilarion.1"); err != nil {
			return nil, err
		}
		e := tp("matins.exapostilarion.1")
		return []SlotItem{{Ref: e, Repeat: 2, Performer: Choir}, reader("common.glory_now"), choir(e)}, nil
	case "ak_praises":
		var st []string
		for n := 1; tp(fmt.Sprintf("matins.praises.sticheron.%d", n)) != ""; n++ {
			st = append(st, tp(fmt.Sprintf("matins.praises.sticheron.%d", n)))
		}
		if len(st) == 0 || tp("matins.praises.glory_now") == "" {
			return nil, fmt.Errorf("%s: incomplete praises", akathistDay)
		}
		items := praisesOnFour(f, st, "", "")
		items = items[:len(items)-4] // praisesOnFour closes with «Слава» and «И ныне»
		return append(items, reader("common.glory_now"), choir(tp("matins.praises.glory_now"))), nil
	}
	return nil, fmt.Errorf("unknown Akathist matins selector %q", sel.From)
}

// akathistCanon: the odes of section; see akathistMatinsSlot.
func akathistCanon(f Facts, section string) ([]SlotItem, error) {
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
			// The church's canon (the Theotokos's of Sunday matins) with its irmos.
			b := fmt.Sprintf("matins.canon.3.ode.%d", o)
			trop := f.SundayOctoechos[b+".troparion"]
			if len(trop) == 0 {
				return nil, fmt.Errorf("Octoechos tone %d: no canon of the Theotokos, ode %d", f.Day.Tone, o)
			}
			if ir := first(f.SundayOctoechos, b+".irmos"); ir != "" {
				items = append(items, choir(ir))
			}
			for _, t := range trop {
				items = append(items, choir(t))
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
