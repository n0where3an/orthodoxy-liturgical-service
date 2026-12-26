package liturgy

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

// Monday to Friday of the cheesefare week (the Triodion, sedm_syrn.hip;
// Типикон, гл. 48, 49). The days are sung from the Octoechos and the Menaion
// by the rules of the ordinary period, and the Triodion is put on top of what
// they give (cheesefareOverlay):
//
//   - vespers: the aposticha of the Triodion (the idiomelon twice, the
//     martyricon, «Слава» the saint's, «И ныне» the theotokion); on Wednesday
//     evening the prophecy of Joel;
//   - matins of Monday, Tuesday and Thursday, «Бог Господь»: the sessional
//     hymn of the Triodion after the 2nd kathisma, the two triodes in their
//     odes (the Octoechos left out there, the Menaion with its irmos on 6), the
//     Triodion's aposticha, the doxology read;
//   - Wednesday and Friday, a Lenten order: «Аллилуиа», the whole canon of the
//     Triodion besides the triodes, great compline, bows (rules
//     *.cheesefare.*, cf_* below).
//
// With a saint of the polyeleos (moved from Wednesday and Friday:
// transfers.go), the forefeast, the feast and the afterfeast of the Meeting:
// the Typikon's chapters of 30 January, 1 and 2 February. On the feast itself
// «триодь с праздником не поется» but for the idiomela at «Слава»: its triodes
// are sung at compline of another day (movedTriodes).
//
// The Typikon has nothing of the apodosis moved to Tuesday or Thursday. It is
// sung here as the afterfeast without a saint: the feast's canon with its
// irmos on 6 and the triodes on 8, the Triodion's sessional hymn after the 3rd
// ode and its aposticha, the doxology read.

// cheesefareDays: the ids of the days by their offset from Pascha.
var cheesefareDays = map[int]string{-55: "mon", -54: "tue", cheesefareWednesday: "wed", -52: "thu", cheesefareFriday: "fri"}

func cheesefareDay(day calendar.DayContext) string { return cheesefareDays[day.PaschaOffset] }

// lentenCheesefare: Wednesday or Friday, without the liturgy.
func (f Facts) lentenCheesefare() bool { return f.Cheesefare == "wed" || f.Cheesefare == "fri" }

// threeBows: Wednesday or Friday with the Meeting, its forefeast or
// afterfeast: «поклонов несть, точию по концех… по три поклоны великия».
func (f Facts) threeBows() bool {
	return f.lentenCheesefare() && (f.Feast != nil || f.forefeastDay())
}

// movedTriodes: the day whose compline takes the triodes of the day of the
// Meeting, by the offset of the feast (compline is dated by the day it
// begins: «в неделю на повечерии» is Monday's).
var movedTriodes = map[int]int{-55: -55, -54: -52, -53: -51, -52: -53, -51: -52}

// cheesefareUnits: one day's units of the Triodion under tp.cheesefare_<day>.
func (p *Planner) cheesefareUnits(ctx context.Context, f *Facts, day string) (map[string]string, error) {
	prefix := "tp.cheesefare_" + day + "."
	ids, err := p.Menaion.ListIDs(ctx, prefix)
	if err != nil {
		return nil, err
	}
	units := map[string]string{}
	for _, id := range ids {
		units[strings.TrimPrefix(id, prefix)] = id
	}
	return units, p.addTones(ctx, f, ids)
}

func (p *Planner) addTones(ctx context.Context, f *Facts, ids []string) error {
	tones, err := p.Menaion.UnitTones(ctx, ids)
	if err != nil {
		return err
	}
	for id, t := range tones {
		f.Tones[id] = t
	}
	return nil
}

// loadCheesefare: the units of the Triodion of the day and what the day takes
// from others. TriodionDay stays "": the day is one of the Menaion.
func (p *Planner) loadCheesefare(ctx context.Context, f *Facts, service string) error {
	day := f.Day
	if service == "vespers" || service == "matins" {
		if joinedForefeast(day) {
			var err error
			if f.Joined, err = MenaionFacts(ctx, p.Menaion, calendar.MonthDay{Month: time.January, Day: 31}); err != nil {
				return err
			}
		}
	}
	f.Cheesefare = cheesefareDay(day)
	if f.Cheesefare == "" || service == "liturgy" || service == "typika" {
		return nil
	}
	var err error
	if f.Triodion, err = p.cheesefareUnits(ctx, f, f.Cheesefare); err != nil {
		return err
	}
	if service != "compline" {
		return nil
	}
	_, m, dd := day.Date.Date()
	meeting := day.PaschaOffset + calendar.MonthDay{Month: time.February, Day: 2}.Day - dd
	if m == time.January {
		meeting += 31
	}
	if at, ok := movedTriodes[meeting]; ok && at == day.PaschaOffset && (m == time.January || m == time.February) {
		id := cheesefareDays[meeting]
		units, err := p.cheesefareUnits(ctx, f, id)
		if err != nil {
			return err
		}
		canons := []int{1, 2}
		if id == "wed" || id == "fri" {
			canons = []int{1, 2, 3} // «канон… и с трипеснцем»
		}
		f.MovedTriode = readTriode(units, canons)
	}
	if f.Cheesefare == "thu" {
		// «Канон… святаго, егоже служба в субботу сырную»: the Saturday belongs
		// to the venerable fathers.
		saturday := liturgicalDay(day.Date.AddDays(2))
		if p.Feasts == nil || p.Feasts.At(saturday) == nil || !p.Feasts.At(saturday).IsFeastDay(saturday) {
			men, err := MenaionFacts(ctx, p.Menaion, saturday.Menaion)
			if err != nil {
				return err
			}
			v := *f
			v.Day, v.Menaion, v.MainPrefix = saturday, men, ""
			v.SaturdaySaint = nil
			f.SaturdaySaint = readSaintCanon(v, p.Feasts.At(saturday) != nil || forefeastDays[menaionKey(v)].troparion != "")
		}
	}
	return nil
}

// readTriode: canons of the Triodion read at compline, ode by ode.
func readTriode(units map[string]string, canons []int) []SlotItem {
	v := Facts{Triodion: units}
	var items []SlotItem
	for o := 1; o <= 9; o++ {
		start := len(items)
		for _, c := range canons {
			places := triode(v, c, o)
			if len(places) == 0 {
				continue
			}
			if ir := tpIrmos(v, c, o); ir != "" {
				items = append(items, reader(ir))
			}
			for i, pl := range places {
				switch {
				case pl.kind == "triadikon" && (i == 0 || places[i-1].kind != "refrain"):
					items = append(items, reader("common.glory"))
				case pl.kind == "theotokion":
					items = append(items, reader("common.and_now"))
				}
				items = append(items, reader(pl.id))
			}
		}
		if len(items) > start {
			items = slices.Insert(items, start, reader(fmt.Sprintf("ch.canon.ode.%d", o)))
		}
	}
	return items
}

// readSaintCanon: the saint's canon of the Menaion read at compline; in a
// forefeast or afterfeast the first canon is the feast's.
func readSaintCanon(f Facts, period bool) []SlotItem {
	first := 1
	if period {
		first = 2
	}
	var items []SlotItem
	for _, o := range odeOrder {
		start := len(items)
		for c := first; c <= 3; c++ {
			b := fmt.Sprintf("matins.canon.%d.ode.%d", c, o)
			trop := mainMenaion(f, b+".troparion")
			if len(trop) == 0 {
				continue
			}
			if ir := firstMain(f, b+".irmos"); ir != "" {
				items = append(items, reader(ir))
			}
			for i, t := range trop {
				if i == len(trop)-1 && i > 0 {
					items = append(items, reader("common.glory"))
				}
				items = append(items, reader(t))
			}
			if th := firstMain(f, b+".theotokion"); th != "" {
				items = append(items, reader("common.and_now"), reader(th))
			}
		}
		if len(items) > start {
			items = slices.Insert(items, start, reader(fmt.Sprintf("ch.canon.ode.%d", o)))
		}
	}
	return items
}

// --- Selectors of the rules *.cheesefare.* ---

func cheesefareSlot(sel SlotSelector, f Facts) ([]SlotItem, error) {
	if f.Cheesefare == "" || len(f.Triodion) == 0 {
		return nil, fmt.Errorf("no Triodion of the cheesefare week on %v", f.Day.Date)
	}
	switch sel.From {
	case "cf_alleluia":
		return matinsAlleluia(f.Day.Tone), nil
	case "cf_troparia", "cf_exapostilaria":
		v := f
		v.TriodionDay = "w1_" + f.Cheesefare // the Lenten weekday's hymns of the tone
		return lentenMatinsSlot(SlotSelector{From: strings.Replace(sel.From, "cf_", "lm_", 1)}, v)
	case "cf_canon":
		return lentenCheesefareCanon(f, sel.Section)
	case "cf_kontakion":
		// «Кондак святаго; аще ли несть, мученичен гласа».
		if firstMain(f, "kontakion") != "" {
			return matinsKontakion(f)
		}
		return []SlotItem{reader(fmt.Sprintf("oc.%d.%s.matins.sedalen.2.3", f.Day.Tone, f.Cheesefare))}, nil
	case "cf_lic":
		st, err := vespersLIC(f)
		if err != nil {
			return nil, err
		}
		var refs []string
		for _, it := range st {
			refs = append(refs, it.Ref)
		}
		gn, err := vespersGloryNow("lic", f)
		return append(licWithVerses(f, refs), gn...), err
	case "cf_prokeimenon":
		p := "ch.vespers.prokeimenon." + f.Cheesefare
		return []SlotItem{choir(p), reader(p + ".verse"), choir(p)}, nil
	case "cf_vespers_aposticha":
		items, err := f.cheesefareAposticha("vespers")
		if err != nil {
			return nil, err
		}
		return append(items, gloryAndNow(first(f.Menaion, "vespers.aposticha.glory"), f.Triodion["vespers.aposticha.glory_now"])...), nil
	case "cf_sedalen":
		return f.cheesefareSedalen()
	case "cf_matins_aposticha":
		items, err := f.cheesefareAposticha("matins")
		if err != nil {
			return nil, err
		}
		return append(items, gloryAndNow(firstMain(f, "matins.aposticha.glory"), f.Triodion["matins.aposticha.theotokion"])...), nil
	case "cf_hours":
		return cheesefareHours(sel, f)
	}
	return nil, fmt.Errorf("unknown cheesefare selector %q", sel.From)
}

// cheesefareHours: the troparion (with its «Слава», «И ныне») and the
// kontakion of the hours of Wednesday and Friday with three bows.
func cheesefareHours(sel SlotSelector, f Facts) ([]SlotItem, error) {
	troparion, kontakion, saint := "", "", ""
	if f.Feast != nil {
		troparion, kontakion = f.Feast.Troparion, f.Feast.Kontakion
		if !f.Feast.IsFeastDay(f.Day) {
			saint = saintHymn(f, "troparion")
		}
	} else if order, ok := forefeastDays[menaionKey(f)]; ok {
		k := "me." + menaionKey(f) + "."
		troparion = order.troparion
		kontakion = fmt.Sprintf("%skontakion.%d", k, order.ode6[0])
		saint = fmt.Sprintf("%stroparion.%d", k, order.saints[0])
	}
	if troparion == "" {
		return nil, fmt.Errorf("no feast at the hours of %v", f.Day.Date)
	}
	if sel.Part == "kontakion" {
		return []SlotItem{reader(kontakion)}, nil
	}
	if saint == "" {
		return []SlotItem{reader(troparion), reader("common.glory_now")}, nil
	}
	return []SlotItem{reader(troparion), reader("common.glory"), reader(saint), reader("common.and_now")}, nil
}

// cheesefareSedalen: the Triodion's sessional hymn, «Слава, тойже», «И ныне»
// its theotokion.
func (f Facts) cheesefareSedalen() ([]SlotItem, error) {
	s, th := f.Triodion["matins.sedalen.k2.1"], f.Triodion["matins.sedalen.k2.theotokion"]
	if s == "" || th == "" {
		return nil, fmt.Errorf("cheesefare %s: no sessional hymn in the Triodion", f.Cheesefare)
	}
	return []SlotItem{choir(s), reader("common.glory"), choir(s), reader("common.and_now"), choir(th)}, nil
}

// cheesefareAposticha: the Triodion's aposticha of vespers or matins without
// «Слава, и ныне».
func (f Facts) cheesefareAposticha(service string) ([]SlotItem, error) {
	id, mart := f.Triodion[service+".aposticha.idiomelon"], f.Triodion[service+".aposticha.martyricon"]
	if id == "" || mart == "" {
		return nil, fmt.Errorf("cheesefare %s: incomplete aposticha of %s in the Triodion", f.Cheesefare, service)
	}
	v := "ch." + service + ".aposticha.verse."
	return []SlotItem{choir(id), reader(v + "2"), choir(id), reader(v + "3"), choir(mart)}, nil
}

// gloryAndNow: «Слава» g, «И ныне» n, or «Слава, и ныне» n.
func gloryAndNow(g, n string) []SlotItem {
	if g == "" || g == n {
		return []SlotItem{reader("common.glory_now"), choir(n)}
	}
	return []SlotItem{reader("common.glory"), choir(g), reader("common.and_now"), choir(n)}
}

// splitGloryNow: the hymns at «Слава» and «И ныне» of a slot's end (the same
// for «Слава, и ныне»: g is "").
func splitGloryNow(items []SlotItem) (g, n string) {
	for i, it := range items {
		if i+1 == len(items) {
			break
		}
		switch it.Ref {
		case "common.glory":
			g = items[i+1].Ref
		case "common.and_now", "common.glory_now":
			n = items[i+1].Ref
		}
	}
	return g, n
}

// hasTriode: the odes of the day with triodes.
func (f Facts) hasTriode(o int) bool {
	c := 1
	if f.lentenCheesefare() {
		c = 2 // the 1st is the whole canon
	}
	return len(triode(f, c, o)) > 0
}

// displacedOdes: Wednesday and Friday without a feast: in the odes with
// triodes the Menaion is not sung, its odes are joined to others («в среду…
// песнь г-ю поем с первою, осмую с шестою, девятую с седмою»; on Friday the
// 5th with the 4th).
var displacedOdes = map[string]map[int]int{"wed": {1: 3, 6: 8, 7: 9}, "fri": {4: 5, 6: 8, 7: 9}}

// lentenCheesefareCanon: Wednesday and Friday without a feast. The odes
// without triodes: the Octoechos's canon of the Cross with its irmos on 6, the
// Menaion's on 4, the Triodion's on 4 (each hymn once, as at daily matins);
// with them: the Triodion's canon with its irmos on 6, the triodes on 8.
func lentenCheesefareCanon(f Facts, section string) ([]SlotItem, error) {
	odes, err := parseOdes(section)
	if err != nil {
		return nil, err
	}
	men := func(o int) ([]SlotItem, error) {
		var items []SlotItem
		for c := 1; c <= 3; c++ {
			b := fmt.Sprintf("matins.canon.%d.ode.%d", c, o)
			for _, t := range mainMenaion(f, b+".troparion") {
				items = append(items, SlotItem{Ref: t})
			}
			if th := theotokionFor(f, b); th != "" {
				items = append(items, SlotItem{Ref: th})
			}
		}
		if len(items) == 0 {
			return nil, fmt.Errorf("Menaion %s: no canon at ode %d", menaionKey(f), o)
		}
		return items, nil
	}
	tri := func(o int) []SlotItem {
		var items []SlotItem
		for _, p := range triode(f, 1, o) {
			items = append(items, SlotItem{Ref: p.id})
		}
		return items
	}
	var items []SlotItem
	for _, o := range odes {
		items = append(items, reader(fmt.Sprintf("ch.canon.ode.%d", o)))
		irmos := tpIrmos(f, 1, o)
		if len(tri(o)) == 0 || irmos == "" {
			return nil, fmt.Errorf("cheesefare %s: the Triodion's canon has no ode %d", f.Cheesefare, o)
		}
		if f.hasTriode(o) {
			head := append([]SlotItem{{Ref: irmos}}, tri(o)...)
			items = append(items, triodeOde(f, o, head, []int{2, 3})...)
			continue
		}
		b := fmt.Sprintf("matins.canon.1.ode.%d", o)
		trop := f.Octoechos[b+".troparion"]
		if len(trop) == 0 {
			return nil, fmt.Errorf("Octoechos tone %d, %v: canon %s: no troparia", f.Day.Tone, f.Day.Weekday, b)
		}
		var ode []SlotItem
		if ir := first(f.Octoechos, b+".irmos"); ir != "" {
			ode = append(ode, SlotItem{Ref: ir})
		}
		for _, t := range trop {
			ode = append(ode, SlotItem{Ref: t})
		}
		th := first(f.Octoechos, b+".cross_theotokion")
		if th == "" {
			th = first(f.Octoechos, b+".theotokion")
		}
		if th != "" {
			ode = append(ode, SlotItem{Ref: th})
		}
		for _, n := range []int{o, displacedOdes[f.Cheesefare][o]} {
			if n == 0 {
				continue
			}
			m, err := men(n)
			if err != nil {
				return nil, err
			}
			ode = append(ode, m...)
		}
		ode = append(ode, tri(o)...)
		if len(f.OdeVerses) > 0 {
			ode = withOdeVerses(f, f.OdeSet, o, ode)
		}
		items = append(items, ode...)
		if o == 3 || o == 6 {
			items = append(items, reader("ch.canon.katavasia"), SlotItem{Ref: irmos})
		}
	}
	return items, nil
}

// --- The Triodion over the rules of the Octoechos and the Menaion ---

// cheesefareOverlay changes the slots a rule of the ordinary period has given.
func cheesefareOverlay(f Facts, service string, slots map[string][]SlotItem) error {
	switch service {
	case "vespers":
		return cheesefareVespers(f, slots)
	case "matins":
		return cheesefareMatins(f, slots)
	case "compline":
		if f.threeBows() && !f.Feast.isDay(f.Day) {
			slots["compline_triode"] = readTriode(f.Triodion, []int{2}) // «трипеснец утренний, первый»
		}
		slots["compline_triode"] = append(slots["compline_triode"], f.MovedTriode...)
		slots["saturday_saint"] = f.SaturdaySaint
	}
	return nil
}

// isDay: IsFeastDay of a feast that may be nil.
func (f *Feast) isDay(day calendar.DayContext) bool { return f != nil && f.IsFeastDay(day) }

func cheesefareVespers(f Facts, slots map[string][]SlotItem) error {
	if f.Feast.isDay(f.Day) {
		// «Слава, триоди, самогласен дне. И ныне, праздника».
		return idiomelonAtGlory(f, "vespers", slots, "aposticha")
	}
	if f.Cheesefare == "thu" {
		if err := thursdayReading(f, slots); err != nil {
			return err
		}
	}
	if f.lentenCheesefare() && !f.threeBows() {
		return nil // the rule's own
	}
	ap, err := f.cheesefareAposticha("vespers")
	if err != nil {
		return err
	}
	theotokion := f.Triodion["vespers.aposticha.glory_now"]
	period := f.Feast != nil || f.forefeastDay()
	if gn, daily := slots["aposticha_glory_now"]; daily {
		slots["aposticha"] = ap
		if g, _ := splitGloryNow(gn); !period {
			slots["aposticha_glory_now"] = gloryAndNow(g, theotokion)
		}
		return nil
	}
	g, n := splitGloryNow(slots["aposticha"])
	switch {
	case f.Feast != nil:
		n = firstMain(feastView(f), "gvespers.aposticha.now")
	case g != "":
		if n = bogorTheotokion(f.Tones[g], "aposticha"); n == "" {
			return fmt.Errorf("unknown tone of «Слава» %s", g)
		}
	default:
		n = theotokion
	}
	slots["aposticha"] = append(ap, gloryAndNow(g, n)...)
	return nil
}

// thursdayReading: Wednesday evening: after the prokeimenon the prophecy of
// Joel and the prokeimenon «Да уповает Израиль»; at the end three great
// bows, «Буди имя Господне», Psalm 33.
func thursdayReading(f Facts, slots map[string][]SlotItem) error {
	r, p := f.Triodion["vespers.reading.1"], f.Triodion["vespers.prokeimenon.2"]
	if r == "" || p == "" || f.Tones[p] == 0 {
		return fmt.Errorf("cheesefare thu: no reading or 2nd prokeimenon of vespers in the Triodion")
	}
	items := []SlotItem{litanist("lit.wisdom")}
	if t := f.Triodion["vespers.reading.1.title"]; t != "" {
		items = append(items, reader(t))
	}
	items = append(items, litanist("lit.let_us_attend"), reader(r), litanist("lit.let_us_attend"))
	slots["triodion_reading"] = append(items, prokeimenonBlock(f.Tones[p], p, f.Triodion["vespers.prokeimenon.2.verse"])...)
	// With a saint or in a feast's days «Всесвятая Троице» comes first.
	var end []SlotItem
	if f.Feast != nil || f.forefeastDay() || f.withTheotokosCanon() {
		end = append(end, reader("ch.typika.all_holy_trinity"))
	}
	slots["thursday_end"] = append(end, SlotItem{Ref: "ch.typika.blessed_be_the_name", Repeat: 3, Performer: Choir},
		reader("ch.typika.psalm_33"), choir("ch.lit.it_is_truly_meet"))
	return nil
}

// idiomelonAtGlory: on the day of the Meeting the Triodion's idiomelon at
// «Слава» of a slot that ends with the feast's «Слава, и ныне».
func idiomelonAtGlory(f Facts, service string, slots map[string][]SlotItem, slot string) error {
	id := f.Triodion[service+".aposticha.idiomelon"]
	items := slots[slot]
	n := len(items)
	if id == "" || n < 2 || items[n-2].Ref != "common.glory_now" {
		return fmt.Errorf("cheesefare %s: no place for the idiomelon of the Triodion at «Слава» (%s)", f.Cheesefare, slot)
	}
	slots[slot] = append(slices.Clone(items[:n-2]), gloryAndNow(id, items[n-1].Ref)...)
	return nil
}

func cheesefareMatins(f Facts, slots map[string][]SlotItem) error {
	if f.Feast.isDay(f.Day) {
		return idiomelonAtGlory(f, "matins", slots, "praises")
	}
	if f.lentenCheesefare() && !f.threeBows() {
		return nil // the rule's own
	}
	ap, err := f.cheesefareAposticha("matins")
	if err != nil {
		return err
	}
	sed, err := f.cheesefareSedalen()
	if err != nil {
		return err
	}
	festal := f.withTheotokosCanon() // the polyeleos or a vigil
	forefeast, alone := f.forefeastDay(), feastAlone(f)
	theotokion := f.Triodion["matins.aposticha.theotokion"]

	// The sessional hymns.
	switch {
	case f.Feast != nil:
		// After the kathismata the feast's; the Triodion's after the 3rd ode.
		slots["sedalen"] = sedalenWithTriodion(slots["sedalen"], sed[0].Ref)
	case festal:
		var both []string
		for _, k := range []string{"1", "2"} {
			b := "matins.k_sedalen." + k
			both = append(both, mainMenaion(f, b)...)
			if g := firstMain(f, b+".glory"); g != "" {
				both = append(both, g)
			}
		}
		if n := len(both); n > 1 {
			var items []SlotItem
			for _, s := range both[:n-1] {
				items = append(items, choir(s))
			}
			items = append(items, reader("common.glory"), choir(both[n-1]))
			if th := firstMain(f, "matins.k_sedalen.2.theotokion"); th != "" {
				items = append(items, reader("common.and_now"), choir(th))
			}
			slots["sedalny_2"] = items
		}
		slots["sedalny_1"] = sed
	default: // the forefeast's after the 1st
		slots["sedalny_2"] = sed
	}

	// The canon.
	for name, odes := range map[string][]int{"canon_1_3": {1, 2, 3}, "canon_4_6": {4, 5, 6}, "canon_7_8": {7, 8}, "canon_9": {9}} {
		var items []SlotItem
		for _, o := range odes {
			base := odeOfSlot(slots[name], o)
			if !f.hasTriode(o) {
				items = append(items, base...)
				continue
			}
			head, err := cheesefareHead(f, o)
			if err != nil {
				return err
			}
			canons := []int{1, 2}
			if f.lentenCheesefare() {
				canons = []int{1, 3} // the 2nd (the first triode) is sung at compline
			}
			items = append(items, reader(fmt.Sprintf("ch.canon.ode.%d", o)))
			items = append(items, triodeOde(f, o, head, canons)...)
		}
		slots[name] = items
	}
	if alone { // the 9th ode is not the feast's with its refrains
		slots["magnificat"] = []SlotItem{choir("ch.matins.magnificat.1")}
	}

	// The praises of the afterfeast: «стиховныя тогo дне».
	if f.Feast != nil && !alone && len(slots["praises"]) == 0 {
		if st := mainMenaion(f, "matins.aposticha.sticheron"); len(st) > 0 {
			v := f
			v.Menaion = map[string][]string{"matins.praises.sticheron": st}
			now := firstMain(f, "matins.aposticha.glory_now")
			if now == "" {
				now = firstMain(f, "matins.aposticha.now")
			}
			if now != "" {
				v.Menaion["matins.praises.now"] = []string{now}
			}
			if slots["praises"], err = gmPraises(v); err != nil {
				return err
			}
		}
	}

	// The aposticha, the doxology read before them.
	g, n := "", theotokion
	switch {
	case forefeast:
		_, n = splitGloryNow(slots["aposticha"])
	case f.Feast != nil:
		if base := slots["aposticha"]; len(base) > 0 {
			g, n = splitGloryNow(base)
		} else {
			g, n = firstMain(f, "matins.aposticha.glory"), firstMain(f, "matins.aposticha.now")
			if n == "" {
				n = firstMain(f, "matins.aposticha.glory_now")
			}
		}
		if n == "" {
			n = firstMain(feastView(f), "gvespers.aposticha.now")
		}
	case festal:
		// «Слава, святых: и ныне богородичен» — of the litiya (30 January).
		for _, k := range []string{"matins.aposticha.", "gvespers.litiya.", "gvespers.aposticha.", "vespers.aposticha."} {
			if g = firstMain(f, k+"glory"); g == "" {
				continue
			}
			if n = firstMain(f, k+"now"); n == "" {
				n = bogorTheotokion(f.Tones[g], "aposticha")
			}
			break
		}
	default:
		g = firstMain(f, "matins.aposticha.glory")
	}
	if n == "" {
		return fmt.Errorf("cheesefare %s: no «Слава, и ныне» of the aposticha", f.Cheesefare)
	}
	slots["aposticha"] = append(ap, gloryAndNow(g, n)...)
	slots["great_doxology"] = []SlotItem{}
	return nil
}

// sedalenWithTriodion: after the 3rd ode the saint's kontakion, the Triodion's
// sessional hymn, «Слава» the saint's, «И ныне» the feast's.
func sedalenWithTriodion(base []SlotItem, triodion string) []SlotItem {
	var kontakia, items []SlotItem
	var hymns []string
	for _, it := range base {
		switch {
		case strings.HasPrefix(it.Ref, "common."):
		case strings.Contains(it.Ref, "kontakion") || strings.Contains(it.Ref, "ikos"):
			kontakia = append(kontakia, it)
		case !slices.Contains(hymns, it.Ref):
			hymns = append(hymns, it.Ref)
		}
	}
	items = append(kontakia, choir(triodion))
	n := len(hymns)
	if n == 0 {
		return items
	}
	g := ""
	if n > 1 {
		g = hymns[n-2]
		for _, h := range hymns[:n-2] {
			items = append(items, choir(h))
		}
	}
	return append(items, gloryAndNow(g, hymns[n-1])...)
}

// odeOfSlot: the items of ode o in a canon's slot, with its heading.
func odeOfSlot(items []SlotItem, o int) []SlotItem {
	head := fmt.Sprintf("ch.canon.ode.%d", o)
	for i, it := range items {
		if it.Ref != head {
			continue
		}
		end := i + 1
		for end < len(items) && !strings.HasPrefix(items[end].Ref, "ch.canon.ode.") {
			end++
		}
		return items[i:end]
	}
	return nil
}

// cheesefareHead: what is sung before the triodes in their odes, with the
// first irmos: without a feast the Menaion's canons on 6; in the forefeast
// and afterfeast the feast's on 4 and three stanzas of the saint's on 2; on the
// moved apodosis the feast's on 6. The 2nd ode has the triodes only.
func cheesefareHead(f Facts, o int) ([]SlotItem, error) {
	if o == 2 {
		return nil, nil
	}
	v, on := f, 4
	switch {
	case feastAlone(f):
		v, on = feastView(f), 6
	case f.Feast == nil && !f.forefeastDay():
		skip := 0
		if firstMain(f, "matins.canon.1.theotokos") != "" || menaionKey(f) == "01.30" {
			skip = 1 // the canon of the Theotokos
		}
		var items []SlotItem
		for c := 1 + skip; c <= 3; c++ {
			b := fmt.Sprintf("matins.canon.%d.ode.%d", c, o)
			trop := mainMenaion(f, b+".troparion")
			if len(trop) == 0 {
				continue
			}
			if ir := firstMain(f, b+".irmos"); ir != "" && len(items) == 0 {
				items = append(items, SlotItem{Ref: ir})
			}
			for _, t := range trop {
				items = append(items, SlotItem{Ref: t})
			}
			if th := firstMain(f, b+".theotokion"); th != "" {
				items = append(items, SlotItem{Ref: th})
			}
		}
		if len(items) == 0 {
			return nil, fmt.Errorf("Menaion %s: no canon at ode %d", menaionKey(f), o)
		}
		return items, nil
	}
	b := func(c int) string { return fmt.Sprintf("matins.canon.%d.ode.%d", c, o) }
	trop := mainMenaion(v, b(1)+".troparion")
	if len(trop) == 0 {
		return nil, fmt.Errorf("Menaion %s: no canon of the feast at ode %d", menaionKey(v), o)
	}
	items := odeOn(firstMain(v, b(1)+".irmos"), trop, firstMain(v, b(1)+".theotokion"), on)
	if feastAlone(f) {
		return items, nil
	}
	saint := mainMenaion(f, b(2)+".troparion")
	if hasAppendedService(f) && !f.threeBows() { // the saint of the appended service
		cv, err := canonView(f, menaionKey(f))
		if err != nil {
			return nil, err
		}
		saint = mainMenaion(cv, b(2)+".troparion")
	}
	for i, t := range saint {
		if i < 3 {
			items = append(items, SlotItem{Ref: t})
		}
	}
	return items, nil
}

// joinedForefeastOverlay: the Friday of the meatfare week with the forefeast
// of the Meeting (joinedForefeast): «служба предпразднства… со стым Киром и
// Иоанном и Трифоном вкупе»: at vespers the unmercenaries' stichera and «Слава»,
// at matins St Tryphon's canon and theirs, at the praises St Tryphon's on 4 (his
// stichera of vespers, the Menaion having no others).
func joinedForefeastOverlay(f Facts, service string, slots map[string][]SlotItem) error {
	j := f
	j.Menaion = f.Joined
	j.MainPrefix = "me.01.31." // the whole map is that day's
	troparia := j.Menaion["troparion"]
	switch service {
	case "vespers":
		fore, their := mainMenaion(f, "vespers.lic.sticheron"), firstN(j.Menaion["vespers.lic.sticheron"], 3)
		g, ap := first(j.Menaion, "vespers.lic.glory"), first(j.Menaion, "vespers.aposticha.glory")
		now, apNow := firstMain(f, "vespers.lic.theotokion"), firstMain(f, "vespers.aposticha.glory_now")
		if len(fore) < 3 || len(their) < 3 || g == "" || ap == "" || now == "" || apNow == "" {
			return fmt.Errorf("incomplete vespers of the forefeast with Ss. Cyrus and John")
		}
		var items []SlotItem
		for _, id := range append(slices.Clone(fore[:3]), their...) {
			items = append(items, SlotItem{Ref: id})
		}
		slots["lord_i_call"] = items
		slots["lord_i_call_glory_now"] = gloryAndNow(g, now)
		slots["aposticha_glory_now"] = gloryAndNow(ap, apNow)
		slots["troparia"] = joinedTroparia(slots["troparia"], troparia)
	case "matins":
		for _, name := range []string{"canon_1_3", "canon_4_6", "canon_7_8", "canon_9"} {
			var items []SlotItem
			for i, it := range slots[name] {
				if it.Ref == "ch.canon.katavasia" {
					// Before the katavasia of the ode the heading was i back.
					o := 0
					for k := i; k >= 0 && o == 0; k-- {
						fmt.Sscanf(slots[name][k].Ref, "ch.canon.ode.%d", &o)
					}
					b := fmt.Sprintf("matins.canon.1.ode.%d", o)
					for _, t := range j.Menaion[b+".troparion"] {
						items = append(items, SlotItem{Ref: t})
					}
					if th := theotokionFor(j, b); th != "" {
						items = append(items, SlotItem{Ref: th})
					}
				}
				items = append(items, it)
			}
			slots[name] = items
		}
		var sed []SlotItem
		if k := first(j.Menaion, "kontakion"); k != "" {
			sed = append(sed, reader(k))
		}
		base := slots["sedalen"]
		g, n := splitGloryNow(base)
		if their := first(j.Menaion, "matins.sedalen"); g == "" && their != "" {
			slots["sedalen"] = append(append(slices.Clone(base[:1]), sed...), append(slices.Clone(base[1:len(base)-2]), gloryAndNow(their, n)...)...)
		}
		slots["troparia"] = joinedTroparia(slots["troparia"], troparia)
		slots["end_troparia"] = joinedTroparia(slots["end_troparia"], troparia)
		if ex := first(j.Menaion, "matins.exapostilarion"); ex != "" {
			g, n := splitGloryNow(slots["exapostilaria"])
			if g == "" && n != "" {
				slots["exapostilaria"] = append([]SlotItem{slots["exapostilaria"][0]}, gloryAndNow(ex, n)...)
			}
		}
		v := f
		v.Menaion = map[string][]string{
			"matins.praises.sticheron": mainMenaion(f, "vespers.lic.sticheron")[3:],
			"matins.praises.glory":     mainMenaion(f, "vespers.lic.glory"),
			"matins.praises.now":       mainMenaion(f, "vespers.lic.theotokion"),
		}
		var err error
		slots["praises"], err = gmPraises(withoutGreatDoxology(v))
		return err
	}
	return nil
}

// joinedTroparia: the troparion of Ss. Cyrus and John after St Tryphon's.
func joinedTroparia(items []SlotItem, theirs []string) []SlotItem {
	if len(theirs) == 0 {
		return items
	}
	for i, it := range items {
		if it.Ref == "me.02.01.troparion.1" {
			return slices.Insert(slices.Clone(items), i+1, choir(theirs[0]))
		}
	}
	return items
}

func firstN(ids []string, n int) []string { return ids[:min(n, len(ids))] }
