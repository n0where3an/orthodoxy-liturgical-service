package liturgy

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

// The compline in the days of the Annunciation in Great Lent (Типикон, гл.
// 48, 24 и 25 марта, the Mark chapters):
//
//   - the feast on Wednesday or Friday of the 5th week: «предпразднства
//     благовещения поем службу, стихиры и канон в понедельник (напреди в
//     среду) на ряду, минеи же святаго поем на повечерии» — the 23rd's
//     saint, moved to the 24th (transfers.go), read after the Octoechos's
//     canon at the compline of that day;
//   - the feast or its leave-taking on a Saturday with a four-ode canon of
//     the Triodion (the 3rd and 4th Saturdays, the Akathist): «четверопеснца
//     же зде не поем, но поем напреди, в четверток на повечерии» — read at
//     Thursday evening's compline (dated Friday); with the feast on Friday
//     that is the great compline of its eve, before the litiya;
//   - the forefeast on the Akathist Saturday: «четверопеснец же триоди поем
//     на повечерии» — at the small compline of Friday evening.
//
// Not here: the Archangel «во ин день, или на повечерии» (left to the
// rector).
func (p *Planner) annunciationCompline(ctx context.Context, f Facts, slots map[string][]SlotItem) error {
	_, m, dd := f.Day.Date.Date()
	if m == time.March && dd == 24 && f.Day.Menaion == (calendar.MonthDay{Month: time.March, Day: 23}) {
		saint := readSaintCanon(f, false)
		if len(saint) == 0 {
			return fmt.Errorf("Menaion 03.23: no canon of the saint for compline")
		}
		slots["moved_saint"] = saint
	}
	// The forefeast on the Akathist Saturday: «четверопеснец же триоди поем
	// на повечерии» — Friday evening's (compline.lent.akathist_eve).
	if f.Day.Weekday == time.Saturday && m == time.March && dd == 24 && triodionDay(f.Day) == "sat_akathist" {
		return p.fourOdeCompline(ctx, "sat_akathist", slots)
	}
	if f.Day.Weekday != time.Friday {
		return nil
	}
	sat := liturgicalDay(f.Day.Date.AddDays(1))
	_, sm, sd := sat.Date.Date()
	id := triodionDay(sat)
	if sm != time.March || sd != 25 && sd != 26 || !fourOdeSaturdays[id] {
		return nil
	}
	return p.fourOdeCompline(ctx, id, slots)
}

// fourOdeCompline: the four-ode canon(s) of the Saturday id read at compline.
func (p *Planner) fourOdeCompline(ctx context.Context, id string, slots map[string][]SlotItem) error {
	prefix := "tp." + id + ".canon."
	ids, err := p.Menaion.ListIDs(ctx, prefix)
	if err != nil {
		return err
	}
	units := map[string]string{}
	for _, x := range ids {
		units[strings.TrimPrefix(x, "tp."+id+".")] = x
	}
	var items []SlotItem
	if id == "sat_akathist" {
		// The two four-ode canons (canon.1, canon.2: odes 6–9); canon.ode.*
		// is the Akathist's own canon.
		items = readTriode(units, []int{1, 2})
	} else {
		items = readFourOde(units)
	}
	if len(items) == 0 {
		return fmt.Errorf("Triodion %s: no four-ode canon in the corpus", id)
	}
	slots["four_ode"] = items
	return nil
}

// fourOdeSaturdays: the Saturdays of Lent whose matins have a four-ode canon
// of the Triodion (the 2nd Saturday is never the Annunciation's).
var fourOdeSaturdays = map[string]bool{"sat_lent3": true, "sat_lent4": true, "sat_akathist": true}

// readFourOde: a four-ode canon of the Triodion (canon.ode.<o>.irmos,
// .troparion.N, .theotokion) read at compline.
func readFourOde(units map[string]string) []SlotItem {
	var items []SlotItem
	for o := 1; o <= 9; o++ {
		b := fmt.Sprintf("canon.ode.%d.", o)
		trop := numbered(units, b+"troparion.")
		if len(trop) == 0 {
			continue
		}
		start := len(items)
		if ir := units[b+"irmos"]; ir != "" {
			items = append(items, reader(ir))
		}
		for i, t := range trop {
			if i == len(trop)-1 && i > 0 {
				items = append(items, reader("common.glory"))
			}
			items = append(items, reader(t))
		}
		if th := units[b+"theotokion"]; th != "" {
			items = append(items, reader("common.and_now"), reader(th))
		}
		items = slices.Insert(items, start, reader(fmt.Sprintf("ch.canon.ode.%d", o)))
	}
	return items
}
