package liturgy

import (
	"fmt"
	"time"
)

// Matins of a weekday or Saturday in the forefeast of a fixed twelve feast
// (the Menaion and the Typikon, гл. 48, on each day: «на утрени, на Бог Господь, тропарь
// предпразднства дважды. Слава, стаго: И ныне, предпразднства. По а-й
// стихологии седален… Канон предпразднства со ирмосом на 8: и стаго на 6»):
//
//   - «Бог Господь»: the forefeast's troparion twice, «Слава» the saint's,
//     «И ныне» the forefeast's; thrice where the saint has none (08.05,
//     08.14, 12.24, 01.05);
//   - the day's kathismata («обычныя кафисмы»), the Menaion's sessional hymns
//     after the first two;
//   - the Menaion's canons only, the forefeast's with its irmos first, the
//     Octoechos not sung; the katavasia after every ode;
//   - the kontakia and ikoi by the table below, after the 3rd ode with the
//     day's sessional hymn;
//   - the day's exapostilaria, «Слава, и ныне» the forefeast's; the stichera
//     at the praises where the Menaion has them; the aposticha the Menaion's;
//   - at the end the saint's troparion, «Слава, и ныне» the forefeast's.
//
// The doxology is read, but on 13 September (the Renewal of the church of
// the Resurrection: the great doxology, no aposticha).
//
// 21 December is not here: the vigil of St Peter of Moscow
// (appended_vigil_matins.go).

// forefeastOrder: what the Menaion of a forefeast day calls its hymns.
type forefeastOrder struct {
	// troparion: the forefeast's; saints: the numbers of the day's troparia
	// of the saints (troparion.<N>).
	troparion string
	saints    []int
	// ode3, ode6: the kontakion.<N> sung after the 3rd and the 6th ode, each
	// followed by the ikos of ikos3, ikos6 (matins.ikos.<N>; 0: none).
	ode3, ode6   []int
	ikos3, ikos6 int
	// canons: the order of the Menaion's canons when not 1, 2, 3.
	canons []int
}

const (
	nativityForefeast  = "me.12.20.forefeast.troparion"
	theophanyForefeast = "me.01.02.forefeast.troparion"
)

var forefeastDays = map[string]forefeastOrder{
	"08.05": {troparion: "me.08.05.troparion.1", ode6: []int{1}, ikos6: 1,
		canons: []int{1, 3, 2}}, // «канон предпразднства… и трипеснца на д: и стаго на д»
	// The prophet Micah has no troparion; troparion.2 is of St Theodosius of
	// the Caves, whose service is printed after the day's.
	"08.14": {troparion: "me.08.14.troparion.1", ode6: []int{1}, ikos6: 1},
	"09.07": {troparion: "me.09.07.forefeast.troparion", saints: []int{1}, ode3: []int{1}, ikos3: 1, ode6: []int{2}, ikos6: 2},
	// The Renewal's troparion for the forefeast's: forefeastTroparia.
	"09.13": {troparion: "me.09.13.renewal.troparion", saints: []int{2}, ode3: []int{1}, ode6: []int{2}, ikos6: 1},
	"11.20": {troparion: "me.11.20.forefeast.troparion", saints: []int{1, 2}, ode3: []int{1, 2}, ode6: []int{3}, ikos6: 1},
	"12.20": {troparion: nativityForefeast, saints: []int{1}, ode3: []int{1}, ikos3: 1, ode6: []int{2}, ikos6: 2},
	"12.22": {troparion: nativityForefeast, saints: []int{1}, ode3: []int{1}, ikos3: 1, ode6: []int{2}, ikos6: 2},
	"12.23": {troparion: nativityForefeast, saints: []int{1}, ode3: []int{1}, ikos3: 1, ode6: []int{2}, ikos6: 2},
	"12.24": {troparion: "me.12.24.troparion.1", ode6: []int{1}, ikos6: 1},
	"01.02": {troparion: theophanyForefeast, saints: []int{1}, ode3: []int{1}, ode6: []int{2}, ikos6: 1},
	"01.03": {troparion: theophanyForefeast, saints: []int{1}, ode3: []int{1, 2}, ode6: []int{3}, ikos6: 1},
	"01.04": {troparion: theophanyForefeast, saints: []int{1}, ode3: []int{1}, ikos3: 1, ode6: []int{2}, ikos6: 2},
	"01.05": {troparion: "me.01.05.troparion.1", ode3: []int{1}, ode6: []int{2}, ikos6: 1},
	"02.01": {troparion: "me.02.01.troparion.2", saints: []int{1}, ode3: []int{1}, ode6: []int{2}, ikos6: 1},
}

func menaionKey(f Facts) string {
	return fmt.Sprintf("%02d.%02d", int(f.Day.Menaion.Month), f.Day.Menaion.Day)
}

// forefeastDay: a weekday or Saturday of a forefeast served by the day's own
// Menaion (not a local service or that of another book). In the time of the
// Triodion (1 February) only where the Triodion has nothing (octoechosDay).
func (f Facts) forefeastDay() bool {
	_, ok := forefeastDays[menaionKey(f)]
	if !ok || f.Day.Weekday == time.Sunday || f.MainPrefix != "" || f.Feast != nil {
		return false
	}
	return octoechosDay(f.Day)
}

func forefeastMatinsSlot(sel SlotSelector, f Facts) ([]SlotItem, error) {
	key := menaionKey(f)
	order, ok := forefeastDays[key]
	if !ok {
		return nil, fmt.Errorf("no order of the forefeast for %s", key)
	}
	prefix := "me." + key + "."
	if key != "09.13" {
		// Only on 13 September is the great doxology sung; «славословие
		// великое» of the other days is of their Sunday or their saint's vigil.
		f = withoutGreatDoxology(f)
	}
	saints := make([]string, len(order.saints))
	for i, n := range order.saints {
		saints[i] = fmt.Sprintf("%stroparion.%d", prefix, n)
	}
	switch sel.From {
	case "ff_troparia":
		return forefeastTroparia(key, order.troparion, saints, true), nil
	case "ff_end_troparia":
		return forefeastTroparia(key, order.troparion, saints, false), nil
	case "ff_sedalny":
		k := map[string]int{"1": 1, "2": 2}[sel.Section]
		if len(mainMenaion(f, fmt.Sprintf("matins.k_sedalen.%d", k))) == 0 {
			return nil, fmt.Errorf("Menaion %s: no sessional hymn after kathisma %d", key, k)
		}
		return afSedalny(f, k)
	case "ff_canon":
		return forefeastCanon(f, key, order.canons, sel.Section)
	case "ff_sedalen":
		items := kontakiaIkos(prefix, order.ode3, order.ikos3)
		sed, err := matinsMenaionSedalen(f)
		if err != nil {
			return nil, err
		}
		return append(items, sed...), nil
	case "ff_kontakion":
		return kontakiaIkos(prefix, order.ode6, order.ikos6), nil
	case "ff_exapostilaria":
		return afExapostilaria(f)
	case "ff_praises":
		if len(mainMenaion(f, "matins.praises.on")) == 0 {
			return nil, nil // 08.14: the stichera of the saint's vigil
		}
		return gmPraises(f)
	case "ff_aposticha":
		if key == "09.13" {
			return nil, nil // after the great doxology
		}
		return matinsAposticha(f)
	}
	return nil, fmt.Errorf("unknown forefeast matins selector %q", sel.From)
}

// forefeastTroparia: at «Бог Господь» the forefeast's twice (thrice alone),
// «Слава» the saints', «И ныне» the forefeast's; at the end the saints',
// «Слава, и ныне» the forefeast's. 13 September: the Renewal's twice, «Слава»
// the saint's, «И ныне» the Cross's.
func forefeastTroparia(key, forefeast string, saints []string, beginning bool) []SlotItem {
	var items []SlotItem
	switch {
	case key == "09.13":
		renewal := choir("me.09.13.troparion.1")
		if beginning {
			renewal.Repeat = 2
		}
		return []SlotItem{renewal, reader("common.glory"), choir(saints[0]), reader("common.and_now"), choir(forefeast)}
	case len(saints) == 0 && beginning:
		return []SlotItem{{Ref: forefeast, Repeat: 3, Performer: Choir}}
	case len(saints) == 0:
		return []SlotItem{choir(forefeast)}
	case beginning:
		items = append(items, SlotItem{Ref: forefeast, Repeat: 2, Performer: Choir}, reader("common.glory"))
		for _, s := range saints {
			items = append(items, choir(s))
		}
		return append(items, reader("common.and_now"), choir(forefeast))
	case len(saints) > 1:
		return []SlotItem{choir(saints[0]), reader("common.glory"), choir(saints[1]), reader("common.and_now"), choir(forefeast)}
	}
	return []SlotItem{choir(saints[0]), reader("common.glory_now"), choir(forefeast)}
}

func kontakiaIkos(prefix string, kontakia []int, ikos int) []SlotItem {
	var items []SlotItem
	for _, n := range kontakia {
		items = append(items, reader(fmt.Sprintf("%skontakion.%d", prefix, n)))
	}
	if ikos > 0 {
		items = append(items, reader(fmt.Sprintf("%smatins.ikos.%d", prefix, ikos)))
	}
	return items
}

// withoutGreatDoxology: the facts of a day whose doxology is read.
func withoutGreatDoxology(f Facts) Facts {
	v := f
	v.Sign = "none"
	v.Menaion = map[string][]string{}
	for k, ids := range f.Menaion {
		if k != "matins.great_doxology" && k != "vespers.great" && k != "gvespers.paremia" {
			v.Menaion[k] = ids
		}
	}
	return v
}

// forefeastCanon: the Menaion's canons in the given order (else 1, 2, 3), the
// first with its irmos, each hymn once; the katavasia after every ode — the
// irmos of the last canon, on 13 September «Крест начертав».
func forefeastCanon(f Facts, key string, canons []int, section string) ([]SlotItem, error) {
	odes, err := parseOdes(section)
	if err != nil {
		return nil, err
	}
	if canons == nil {
		canons = []int{1, 2, 3}
	}
	var items []SlotItem
	for _, o := range odes {
		items = append(items, reader(fmt.Sprintf("ch.canon.ode.%d", o)))
		start, last := len(items), ""
		for i, c := range canons {
			b := fmt.Sprintf("matins.canon.%d.ode.%d", c, o)
			trop := mainMenaion(f, b+".troparion")
			if len(trop) == 0 {
				if i == 0 {
					return nil, fmt.Errorf("Menaion %s: canon %s: no troparia", key, b)
				}
				continue
			}
			if ir := firstMain(f, b+".irmos"); ir != "" {
				last = ir
				if i == 0 {
					items = append(items, SlotItem{Ref: ir})
				}
			}
			for _, t := range trop {
				items = append(items, SlotItem{Ref: t})
			}
			if th := theotokionFor(f, b); th != "" {
				items = append(items, SlotItem{Ref: th})
			}
		}
		if len(f.OdeVerses) > 0 { // -typikon: the verses of the biblical ode
			items = append(items[:start], withOdeVerses(f, f.OdeSet, o, append([]SlotItem(nil), items[start:]...))...)
		}
		if key == "09.13" {
			last = fmt.Sprintf("me.09.14.matins.canon.1.ode.%d.irmos", o)
		}
		if last != "" {
			items = append(items, reader("ch.canon.katavasia"), SlotItem{Ref: last})
		}
	}
	return items, nil
}
