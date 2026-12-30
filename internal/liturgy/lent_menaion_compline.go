package liturgy

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

// The Menaion's services at the complines of Great Lent (the slot
// moved_saint, read after the canon of the Theotokos; on Sunday evenings
// alone):
//
//   - «от сего понедельника 2-я седмицы поста, поются в повечериих каноны
//     минеи, имущих прилучитися святых, от субботы лазаревы до недели
//     фомины, с каноны богородичными» (Типикон, гл. 49): from Monday evening
//     of the 2nd week one day of them each evening, in their order, on the
//     evenings free of another service of the Menaion;
//   - Wednesday and Friday of the 4th week (the Cross's canon at matins):
//     «канон минеи святаго глаголем на повечерии» — the evening before;
//   - the 5th week: «на повечерии поем службу прилучившагося святаго в
//     четверток великаго канона» (Триодь, «в неделю 4-ю вечера»; the Typikon
//     has Tuesday), then the Akathist Saturday's and the 5th Sunday's saints,
//     whose Friday evening is in the cells; on Wednesday evening (the Great
//     Canon) no canons;
//   - the Annunciation's forefeast and leave-taking in Holy or Bright Week:
//     «поются стихиры и канон попразднства, и архангела на повечерии в
//     мимошедших днех шестыя недели» (Типикон, 26 марта) — Monday and
//     Tuesday evenings of the 6th week;
//   - St Cassian (29 February) in a common year: on the 28th at compline
//     (the calendar's transfer).
//
// The distribution follows the Богослужебные указания of 2026. Not here: the
// saints of these days with a sign (polyeleos, doxology), sung by the Mark
// chapters; the 1st Sunday's saint (the Friday evening before:
// lent_friday_compline.go).

// lentMenaionComplines: the rules whose compline takes the Menaion's service
// of the evening.
var lentMenaionComplines = map[string]bool{
	"compline.great.lent.mon_wed": true, "compline.great.lent.tue_thu": true, "compline.lent.sunday_evening": true,
	"compline.lent.annunciation_leave": true,                                            // Monday the 26th: the day's own canons
	"polyeleos.compline":               true, "polyeleos.sunday_evening_compline": true, // a saint with the polyeleos (24 February 2026: the 29 March's)
}

// lentComplineItem: a Menaion day sung at a compline; whole reads the day's
// canons regardless of its feast and sign (the Annunciation's days).
type lentComplineItem struct {
	md    calendar.MonthDay
	whole bool
}

// lentSchedules: the computed schedules, by planner and Pascha.
var lentSchedules sync.Map

type lentScheduleKey struct {
	p      *Planner
	pascha calendar.JDate
}

// lentComplineSchedule: the Lenten complines (by their dated offset from
// Pascha) with the Menaion days sung at them.
func (p *Planner) lentComplineSchedule(ctx context.Context, pascha calendar.JDate) (map[int][]lentComplineItem, error) {
	key := lentScheduleKey{p, pascha}
	if v, ok := lentSchedules.Load(key); ok {
		return v.(map[int][]lentComplineItem), nil
	}
	sched, err := p.computeLentSchedule(ctx, pascha)
	if err == nil {
		lentSchedules.Store(key, sched)
	}
	return sched, err
}

func (p *Planner) computeLentSchedule(ctx context.Context, pascha calendar.JDate) (map[int][]lentComplineItem, error) {
	at := func(o int) calendar.JDate { return pascha.AddDays(o) }
	mdAt := func(o int) calendar.MonthDay {
		_, m, d := at(o).Date()
		return calendar.MonthDay{Month: m, Day: d}
	}
	annDays := func(md calendar.MonthDay) bool { return md.Month == time.March && md.Day >= 24 && md.Day <= 26 }
	// The evenings, dated: Sunday evening (Monday) to Thursday evening (Friday).
	var evenings []int
	for w := 2; w <= 6; w++ {
		mon := -48 + 7*(w-1)
		if w > 2 {
			evenings = append(evenings, mon)
		}
		for d := 1; d <= 4; d++ {
			evenings = append(evenings, mon+d)
		}
	}
	greatCanon := -17
	if greatCanonMoved(calendar.NewDayContext(at(-19))) {
		greatCanon = -19
	}
	// free: a compline with the canon of the Theotokos (no feast or vigil
	// on its day — a polyeleos keeps it —, not the Annunciation's days nor
	// the Great Canon's).
	free := map[int]bool{}
	for _, o := range evenings {
		if o == greatCanon || annDays(mdAt(o)) {
			continue
		}
		day := liturgicalDay(at(o))
		if p.Feasts != nil && p.Feasts.At(day) != nil {
			continue
		}
		sign, err := p.daySign(ctx, day.Menaion)
		if err != nil {
			return nil, err
		}
		if signRank[sign] >= signRank["saint_vigil"] {
			continue
		}
		// The Menaion's litiya (menaion_litiya): no compline before it.
		lit, err := p.Menaion.ListIDs(ctx, fmt.Sprintf("me.%02d.%02d.gvespers.litiya.sticheron.", int(day.Menaion.Month), day.Menaion.Day))
		if err != nil {
			return nil, err
		}
		if len(lit) > 0 {
			continue
		}
		free[o] = true
	}
	sched := map[int][]lentComplineItem{}
	take := func(o int, it lentComplineItem) {
		sched[o] = append(sched[o], it)
		delete(free, o)
	}
	movable := func(o int) (bool, error) {
		day := liturgicalDay(at(o))
		if annDays(day.Menaion) {
			return false, nil
		}
		_, ok, err := p.movedSaint(ctx, Facts{}, day)
		return ok, err
	}
	// St Cassian.
	if y, _, _ := at(-40).Date(); !calendar.IsLeap(y) {
		for _, o := range evenings {
			if md := mdAt(o); md.Month == time.February && md.Day == 28 && free[o] {
				take(o, lentComplineItem{md: calendar.MonthDay{Month: time.February, Day: 29}})
			}
		}
	}
	// The 4th week's Wednesday and Friday: their own saint.
	for _, o := range []int{-25, -23} {
		if !free[o] {
			continue
		}
		ok, err := movable(o)
		if err != nil {
			return nil, err
		}
		delete(free, o)
		if ok {
			take(o, lentComplineItem{md: liturgicalDay(at(o)).Menaion})
		}
	}
	// The 5th week: the Great Canon's Thursday, the Akathist Saturday, the
	// 5th Sunday — from Sunday evening of the 4th week on.
	var block []calendar.MonthDay
	for _, o := range []int{greatCanon, -15, -14} {
		if o == -19 {
			continue // the Annunciation in the 5th week: its own chapters
		}
		ok, err := movable(o)
		if err != nil {
			return nil, err
		}
		if ok {
			block = append(block, liturgicalDay(at(o)).Menaion)
		}
	}
	for _, o := range evenings {
		if len(block) == 0 {
			break
		}
		if o >= -20 && free[o] {
			take(o, lentComplineItem{md: block[0]})
			block = block[1:]
		}
	}
	// The Annunciation's forefeast (24 March) in Holy Week, its leave-taking
	// with the Archangel (26 March) from Lazarus Saturday to Thomas Sunday:
	// Monday and Tuesday evenings of the 6th week.
	var ann []lentComplineItem
	for o := -8; o <= 7; o++ {
		md := mdAt(o)
		if md.Month == time.March && (md.Day == 24 && o >= -6 && o <= -1 || md.Day == 26) {
			ann = append(ann, lentComplineItem{md: md, whole: true})
		}
	}
	for _, o := range []int{-12, -11} {
		if len(ann) > 0 && free[o] {
			take(o, ann[0])
			ann = ann[1:]
		}
	}
	// The saints from Lazarus Saturday to Thomas Sunday, one day an evening.
	var queue []calendar.MonthDay
	for o := -8; o <= 7; o++ {
		md := mdAt(o)
		if annDays(md) {
			continue
		}
		// The fixed feasts only: no movable one is sung ahead (the offset
		// far from Pascha).
		_, ok, err := p.movedSaint(ctx, Facts{}, calendar.DayContext{Date: at(o), Menaion: md, PaschaOffset: -1000})
		if err != nil {
			return nil, err
		}
		if ok {
			queue = append(queue, md)
		}
	}
	for _, o := range evenings {
		if len(queue) == 0 {
			break
		}
		if free[o] {
			take(o, lentComplineItem{md: queue[0]})
			queue = queue[1:]
		}
	}
	return sched, nil
}

// lentMenaionCompline: the Menaion's services of a Lenten compline
// (moved_saint).
func (p *Planner) lentMenaionCompline(ctx context.Context, f Facts, slots map[string][]SlotItem) error {
	o := f.Day.PaschaOffset
	sched, err := p.lentComplineSchedule(ctx, f.Day.Date.AddDays(-o))
	if err != nil {
		return err
	}
	items := sched[o]
	if _, m, d := f.Day.Date.Date(); f.Day.Weekday == time.Monday && m == time.March && d == 26 {
		// The Annunciation on the Sunday: «на немже глаголем канон рядовый
		// минеи» (Типикон, гл. 48, 25 марта).
		items = []lentComplineItem{{md: calendar.MonthDay{Month: time.March, Day: 26}, whole: true}}
	}
	var saints []Facts
	for _, it := range items {
		var v Facts
		ok := true
		if it.whole {
			men, err := MenaionFacts(ctx, p.Menaion, it.md)
			if err != nil {
				return err
			}
			v = f
			v.Day.Menaion, v.Menaion, v.MainPrefix, v.Feast = it.md, men, "", nil
			ok = len(readSaintCanon(v, false)) > 0
		} else {
			day := calendar.NewDayContext(f.Day.Date)
			day.Menaion = it.md
			if v, ok, err = p.movedSaint(ctx, f, day); err != nil {
				return err
			}
		}
		if !ok {
			return fmt.Errorf("Menaion %v: no canon for compline", it.md)
		}
		saints = append(saints, v)
	}
	setComplineSaints(f, slots, saints)
	return nil
}
