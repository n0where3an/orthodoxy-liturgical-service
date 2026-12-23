package liturgy

import (
	"fmt"
	"strconv"
	"strings"
)

// greatSaturdayCanon: the odes (section "1,3") of the canon «Волною морскою»
// of Great Saturday's matins (the rule matins.triodion.great_saturday;
// Триодь постная, sub_vel.hip): the irmos twice, the troparia with «Слава
// Тебе, Боже наш, слава Тебе», the katavasia the irmos («оба лика»). The
// midnight office before the Paschal procession (pascha.midnight) sings it
// too: with the Annunciation's odes when the feast falls on that day, else
// on 12 with the festal ode verses in the full order.
func greatSaturdayCanon(sel SlotSelector, f Facts, service string) ([]SlotItem, error) {
	if f.TriodionDay != "great_sat" || len(f.Triodion) == 0 {
		return nil, fmt.Errorf("not great_sat (%q)", f.TriodionDay)
	}
	tp := func(k string) string { return f.Triodion[k] }
	refrain := reader("common.glory_to_thee_our_god")
	var items []SlotItem
	for _, o := range strings.Split(sel.Section, ",") {
		b := "canon.ode." + o + "."
		if tp(b+"irmos") == "" {
			return nil, fmt.Errorf("Triodion great_sat: no %sirmos in the corpus", b)
		}
		items = append(items, reader("ch.canon.ode."+o))
		ann := service == "midnight_office" && annunciationDay(f)
		if ann {
			key := "matins.canon.1.ode." + o
			ir := firstMain(f, key+".irmos")
			trops := mainMenaion(f, key+".troparion")
			if ir == "" || len(trops) == 0 {
				return nil, fmt.Errorf("Annunciation: no midnight ode %s", o)
			}
			items = append(items, SlotItem{Ref: ir, Repeat: 2, Performer: Choir})
			for _, id := range fill(trops, 4) {
				items = append(items, choir("sl.vespers.most_holy_theotokos_save_us"), choir(id))
			}
		}
		items = append(items, SlotItem{Ref: tp(b + "irmos"), Repeat: 2, Performer: Choir})
		tr := numbered(f.Triodion, b+"troparion.")
		ode, _ := strconv.Atoi(o)
		if ann {
			for _, t := range fill(tr, 6) {
				items = append(items, refrain, choir(t))
			}
		} else if service == "midnight_office" && len(f.OdeVerses[ode]) > 0 {
			var hymns []SlotItem
			for _, t := range fill(tr, 12) {
				hymns = append(hymns, choir(t))
			}
			items = append(items, versesBefore(f.OdeVerses[ode], hymns, "")...)
		} else {
			for _, t := range tr {
				items = append(items, refrain, choir(t))
			}
		}
		items = append(items, reader("ch.canon.katavasia"), choir(tp(b+"irmos"))) // «ирмос оба лика вкупе»
	}
	return items, nil
}
