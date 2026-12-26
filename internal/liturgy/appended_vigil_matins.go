package liturgy

import (
	"fmt"
	"strings"
)

// Matins of a day out of an afterfeast whose vigil is of the service printed
// after the day's in the Menaion (the service "<DD>a"): 08.02 блж. Василий
// Московский, 10.28 свт. Арсений Сербский, 10.29 прп. Авраамий Ростовский,
// 12.21 свт. Петр Московский. The vigil's vespers are the day's (gvespers.*),
// the Gospel and the hymns of matins are the appended service's:
//
//	«На утрени, на Бог Господь, тропарь дважды, Слава, и ныне, богородичен…
//	Канон Богородицы, со ирмосом на 6. И святаго на 8» (08.02).
//
// The order is that of a vigil (great_matins.go) over the appended service's
// hymns; its canon of the Theotokos is the Sunday Octoechos's.
//
// 12.21 is in the forefeast of the Nativity: «тропарь предпразднства дважды.
// Слава, стаго: И ныне, предпразднства… Канон предпразднства со ирмосом на
// 6, и стаго два на 8», the forefeast's canon being the day's; after the 3rd
// ode the forefeast's kontakion and ikos and the saint's sessional hymn,
// after the 6th the saint's.

// appendedVigil: the day's vigil is the appended service's.
func (f Facts) appendedVigil() bool {
	return f.MainPrefix == "" && f.Feast == nil && hasAppendedService(f) &&
		len(mainMenaion(f, "matins.gospel")) == 0 &&
		len(mainMenaion(f, "gvespers.paremia")) >= 3 && len(mainMenaion(f, "gvespers.litiya.sticheron")) > 0
}

// appendedVigilView: the facts with the appended service as the day's, its
// troparia and kontakia as the day's own.
func appendedVigilView(f Facts) (Facts, error) {
	v := appendedView(f)
	key := menaionKey(f)
	trop, kon := v.Menaion["matins.troparion"], v.Menaion["matins.kontakion"]
	if len(trop) == 0 || len(kon) == 0 {
		return f, fmt.Errorf("Menaion %s: no troparion or kontakion of the appended service", key)
	}
	if key == "10.28" {
		trop, kon = trop[:1], kon[:1] // the second ones are St Parasceve's
	}
	v.Menaion["troparion"], v.Menaion["kontakion"] = trop, kon
	v.Sign = "vigil"
	v.ForceTheotokosCanon = true
	if key == "08.02" { // «Катавасиа: Крест начертав» (1 August to the Transfiguration)
		v.Katavasia, v.KatavasiaFixed = canonIrmoi("me.09.14.matins.canon.1"), true
	}
	return v, nil
}

// canonIrmoi: the irmoi of a canon by ode, for the katavasia.
func canonIrmoi(canon string) map[int]string {
	m := map[int]string{}
	for _, o := range odeOrder {
		m[o] = fmt.Sprintf("%s.ode.%d.irmos", canon, o)
	}
	return m
}

func appendedVigilSlot(sel SlotSelector, f Facts) ([]SlotItem, error) {
	v, err := appendedVigilView(f)
	if err != nil {
		return nil, err
	}
	part := strings.TrimPrefix(sel.From, "av_")
	if menaionKey(f) == "12.21" {
		if items, ok, err := stPeterForefeast(part, sel.Section, f, v); ok || err != nil {
			return items, err
		}
	}
	if part == "kontakion" {
		return matinsKontakion(v)
	}
	sel.From = "gm_" + part
	return greatMatinsSlot(sel, v)
}

// stPeterForefeast: the slots of 12.21 that differ for the forefeast; ok is
// false for the others.
func stPeterForefeast(part, section string, f, v Facts) ([]SlotItem, bool, error) {
	forefeast := "me.12.21.troparion.2"
	saint := v.Menaion["troparion"]
	switch part {
	case "troparia":
		items := []SlotItem{{Ref: forefeast, Repeat: 2, Performer: Choir}, reader("common.glory")}
		for _, t := range saint {
			items = append(items, choir(t))
		}
		return append(items, reader("common.and_now"), choir(forefeast)), true, nil
	case "end_troparia":
		return []SlotItem{choir(saint[0]), reader("common.glory_now"), choir(forefeast)}, true, nil
	case "canon":
		// The day's first canon (the forefeast's), then the saint's two.
		c := v
		c.Menaion = map[string][]string{}
		for k, ids := range f.Menaion {
			if !strings.HasPrefix(k, "matins.canon.1.") {
				continue
			}
			for _, id := range ids {
				if strings.HasPrefix(id, "me.12.21.") {
					c.Menaion[k] = append(c.Menaion[k], id)
				}
			}
		}
		for n := 1; n <= 2; n++ {
			from, to := fmt.Sprintf("matins.canon.%d.", n), fmt.Sprintf("matins.canon.%d.", n+1)
			for k, ids := range v.Menaion {
				if strings.HasPrefix(k, from) {
					c.Menaion[to+strings.TrimPrefix(k, from)] = ids
				}
			}
		}
		kat := canonIrmoi("me.12.25.matins.canon.1")
		items, err := festalCanonKatavasia(c, section, func(o int) string { return kat[o] })
		return items, true, err
	case "sedalen":
		k, i := v.Menaion["kontakion"], v.Menaion["matins.ikos"]
		if len(k) < 2 || len(i) < 2 {
			return nil, true, fmt.Errorf("Menaion 12.21: no kontakion or ikos of the forefeast")
		}
		sed, err := matinsMenaionSedalen(v)
		return append([]SlotItem{reader(k[0]), reader(i[0])}, sed...), true, err
	case "kontakion":
		return []SlotItem{reader(v.Menaion["kontakion"][1]), reader(v.Menaion["matins.ikos"][1])}, true, nil
	case "exapostilaria":
		ex, now := v.Menaion["matins.exapostilarion"], firstMain(v, "matins.exapostilarion.theotokion")
		if len(ex) < 2 || now == "" {
			return nil, true, fmt.Errorf("Menaion 12.21: incomplete exapostilaria")
		}
		return []SlotItem{choir(ex[0]), reader("common.glory"), choir(ex[1]), reader("common.and_now"), choir(now)}, true, nil
	}
	return nil, false, nil
}
