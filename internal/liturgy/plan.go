package liturgy

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

// Params are the request options that change the service (not its display).
type Params struct {
	// Priest: served with a priest; otherwise the reader's order
	// ("Молитвами святых отец наших…" instead of exclamations).
	Priest bool `json:"priest"`
	// Standalone: the hour is served on its own, with the usual beginning and
	// a dismissal. By default each hour is joined to its neighbours as in
	// parish practice: matins + 1st hour; 3rd + 6th hour before the liturgy;
	// 9th hour before vespers.
	Standalone bool `json:"standalone"`
	// Typikon: follow the Typikon instead of parish practice (as in the
	// «Богослужебные указания»), where the two differ.
	Typikon bool `json:"typikon"`
	// Litiya: the superior wishes the litiya where the Menaion leaves it to
	// him («аще изволит настоятель пети литию»): the service becomes a vigil.
	Litiya bool `json:"litiya,omitempty"`
	// Deacon: served with a deacon (litanies and some exclamations are his).
	Deacon bool `json:"deacon"`
	// Temple: the dedication of the church (an id of data/calendar/temples.yaml
	// or a Menaion day me.MM.DD); "" when not given.
	Temple string `json:"temple,omitempty"`
	// Psalmody: how the psalm verses before the stichera are done where the
	// beginning is sung («Господи, воззвах» from «Положи, Господи»; the
	// praises when the doxology is sung): "short" (straight to the verse of
	// the first sticheron; the default), "sung" or "read".
	Psalmody string `json:"psalmody,omitempty"`
}

// PsalmodyOrDefault returns Psalmody, "short" when not given.
func (p Params) PsalmodyOrDefault() string {
	switch p.Psalmody {
	case "sung", "read", "short":
		return p.Psalmody
	}
	return "short"
}

// SlotItem references one text unit placed into a slot.
type SlotItem struct {
	Heading   bool      `json:"heading,omitempty"`
	Ref       string    `json:"ref"`
	Repeat    int       `json:"repeat,omitempty"`
	Performer Performer `json:"performer,omitempty"` // overrides the slot node's performer
}

// Plan is the resolved service: what goes where, without texts. It depends
// on the date, service and parameters, not on language or display mode, and
// can be cached by (date, service, params).
type Plan struct {
	// What the page names as the day's commemoration: a feast (its name
	// in the page's language, Lang.Feasts) or the Menaion's title unit.
	commemorationRef   string
	commemorationFeast string
	Date               string `json:"date"`  // Julian, YYYY-MM-DD
	Civil              string `json:"civil"` // Gregorian
	Service            string `json:"service"`
	Rule               string `json:"rule"`
	// Template: data/templates/<template>.yaml (default: the service).
	Template string                `json:"template,omitempty"`
	Params   Params                `json:"params"`
	Day      DaySummary            `json:"day"`
	Slots    map[string][]SlotItem `json:"slots"`
}

// DaySummary is the part of the day context recorded in a plan.
type DaySummary struct {
	Weekday      string `json:"weekday"`
	Period       string `json:"period"`
	PaschaOffset int    `json:"pascha_offset"`
	Tone         int    `json:"tone"`
	Feast        string `json:"feast,omitempty"`
	// FeastDay: the day of the feast itself (not its forefeast, afterfeast).
	LentPolyeleos bool `json:"lent_polyeleos,omitempty"`
	FeastDay      bool `json:"feast_day,omitempty"`
	// Cheesefare: a weekday of the cheesefare week, mon … fri; ThreeBows: its
	// Wednesday or Friday with the Meeting, its forefeast or afterfeast.
	Cheesefare string `json:"cheesefare,omitempty"`
	ThreeBows  bool   `json:"three_bows,omitempty"`
}

// Planner builds plans.
type Planner struct {
	Rules     *Rules
	Feasts    *Feasts
	Temples   *Temples
	Katavasia *Katavasia
	Menaion   MenaionLister
}

// UnsupportedError reports a recognised case that is not implemented yet.
type UnsupportedError struct{ Rule, Reason string }

func (e *UnsupportedError) Error() string { return fmt.Sprintf("%s (rule %s)", e.Reason, e.Rule) }

// toneKinds: the Menaion units whose tones the selectors need (theotokia
// by the tone of «Слава», prokeimena).
var toneKinds = []string{"matins.troparion", "presanctified.glory", "gvespers.lic.glory", "gvespers.lic.now", "gvespers.litiya.glory", "gvespers.aposticha.glory", "gvespers.lic.sticheron",
	"gvespers.litiya.sticheron", "gvespers.aposticha.sticheron", "lit.prokeimenon", "lit.alleluia.verse", "matins.prokeimenon",
	"vespers.lic.glory", "vespers.lic.glory_now", "vespers.aposticha.glory"}

// Plan resolves service on liturgical day d.
func (p *Planner) Plan(ctx context.Context, d calendar.JDate, service string, params Params) (*Plan, error) {
	day := liturgicalDay(d)
	// The Friday Presanctified contains the entire Saturday vespers.
	// Use Friday's plan, including its readings, litany and dismissal.
	if service == "vespers" && day.Weekday == time.Saturday && day.PaschaOffset >= -43 && day.PaschaOffset <= -8 {
		return p.Plan(ctx, d.AddDays(-1), "liturgy", params)
	}
	// So does the liturgy of the Annunciation on a weekday of the Fast the
	// vespers of the next day (liturgy.annunciation.lent_weekday).
	if eve := liturgicalDay(d.AddDays(-1)); service == "vespers" && eve.Menaion.Month == 3 && eve.Menaion.Day == 25 &&
		eve.PaschaOffset >= -48 && eve.PaschaOffset <= -9 && eve.Weekday >= time.Monday && eve.Weekday <= time.Friday {
		return p.Plan(ctx, d.AddDays(-1), "liturgy", params)
	}
	// In Holy Week vespers are dated by the day they are served on: the
	// Annunciation's on Great Monday to Wednesday and Great Friday are
	// joined with its liturgy (liturgy.annunciation.holy_week, .great_friday).
	if o := day.PaschaOffset; service == "vespers" && day.Menaion.Month == 3 && day.Menaion.Day == 25 &&
		(o >= -6 && o <= -4 || o == -2) {
		return p.Plan(ctx, d, "liturgy", params)
	}
	// The eve of the Annunciation on Thursday: the Wednesday Presanctified
	// (liturgy.presanctified.annunciation_wednesday).
	if service == "vespers" && day.Menaion.Month == 3 && day.Menaion.Day == 25 && day.Weekday == time.Thursday &&
		day.PaschaOffset >= -48 && day.PaschaOffset <= -9 {
		return p.Plan(ctx, d.AddDays(-1), "liturgy", params)
	}
	md, poly := lentSaintDay(day)
	nextPoly := false
	if service == "liturgy" && day.PaschaOffset >= -50 && day.PaschaOffset <= -10 {
		_, nextPoly = lentSaintDay(liturgicalDay(d.AddDays(1)))
	}
	if service == "vespers" && poly && (day.Weekday == time.Thursday || (day.Weekday == time.Friday && day.PaschaOffset == -16)) {
		return p.Plan(ctx, d.AddDays(-1), "liturgy", params)
	}
	men, err := MenaionFacts(ctx, p.Menaion, md)
	if err != nil {
		return nil, err
	}
	oct, err := OctoechosFacts(ctx, p.Menaion, day.Tone, day.Weekday)
	if err != nil {
		return nil, err
	}
	own, ownPrefix, council, err := sundayService(ctx, p.Menaion, day)
	if err != nil {
		return nil, err
	}
	if own != nil {
		men = own
	}
	temple, err := p.Temples.Find(params.Temple)
	if err != nil {
		return nil, err
	}
	local, localPrefix := map[string][]string(nil), ""
	if own == nil && md == day.Menaion {
		if local, localPrefix, err = localService(ctx, p.Menaion, temple, md); err != nil {
			return nil, err
		}
		if local != nil {
			men = local
		}
	}
	if params.Litiya || temple != nil && temple.IsFeastDay(int(md.Month), md.Day) {
		singOptionalLitiya(men)
	}
	f := Facts{Day: day, Menaion: men, Temple: temple, NewMartyrs: own != nil && council == "", Council: council, Octoechos: oct, LentSaint: poly, NextLentSaint: nextPoly, rules: p.Rules}
	if md != day.Menaion {
		f.MainPrefix = fmt.Sprintf("me.%02d.%02d.", md.Month, md.Day)
	}
	if own != nil {
		f.MainPrefix = ownPrefix
	}
	if local != nil {
		f.MainPrefix = localPrefix
	}
	toneIDs := append([]string{}, men["troparion"]...)
	for _, k := range toneKinds {
		toneIDs = append(toneIDs, men[k]...)
	}
	if tones, err := p.Menaion.UnitTones(ctx, toneIDs); err == nil {
		f.Tones = tones
	} else {
		return nil, err
	}
	if p.Feasts != nil {
		f.Feast = p.Feasts.At(day)
	}
	if ml, ok := p.Menaion.(metaLister); ok {
		ids := append(append([]string{}, men["troparion"]...), men["kontakion"]...)
		if f.Of, err = ml.UnitMeta(ctx, ids, "of"); err != nil {
			return nil, err
		}
		if f.CopiedFrom, err = ml.UnitMeta(ctx, ids, "copied_from"); err != nil {
			return nil, err
		}
	}
	if f.Feast != nil && f.Feast.Offset == nil && !f.Feast.IsFeastDay(day) {
		if f.FeastMenaion, err = MenaionFacts(ctx, p.Menaion, f.Feast.from); err != nil {
			return nil, err
		}
		var ids []string
		for _, k := range toneKinds {
			ids = append(ids, f.FeastMenaion[k]...)
		}
		tones, err := p.Menaion.UnitTones(ctx, ids)
		if err != nil {
			return nil, err
		}
		for id, t := range tones {
			f.Tones[id] = t
		}
	}
	f.TriodionDay = triodionDay(day)
	// Thomas Sunday evening and the two Compline transfers before All
	// Saints use the Menaion of the following liturgical day.
	if service == "vespers" && day.PaschaOffset == 7 ||
		service == "compline" && (day.PaschaOffset == 54 || day.PaschaOffset == 55) {
		if f.NextMenaion, err = MenaionFacts(ctx, p.Menaion, liturgicalDay(d.AddDays(1)).Menaion); err != nil {
			return nil, err
		}
	}
	if day.PaschaOffset == 0 && service == "midnight_office" {
		// The office before the Paschal procession still uses the Holy
		// Saturday canon. Its twelve troparia take the festal ode verses.
		f.TriodionDay = "great_sat"
		if params.Typikon {
			if f.OdeVerses, err = odeVerses(ctx, p.Menaion, "sunday"); err != nil {
				return nil, err
			}
		}
	}
	if day.Departed == calendar.DepartedTrinity {
		f.TriodionDay = "sat_trinity"
	}
	if h, ok := earlyHolyWeek[day.PaschaOffset]; ok && (HourPosition(service) > 0 || service == "matins" || service == "typika" || service == "vespers" || service == "liturgy" ||
		service == "compline") {
		// Compline: the evening before (Palm Sunday to Tuesday), with the
		// triode of the day (tp.<id>.compline.*).
		f.TriodionDay = h.id
	}
	// These Sundays have appointed resurrection Gospels before the
	// eleven-week cycle begins on All Saints.
	sunday, paschalSunday := pentecostarionSundays[day.PaschaOffset]
	prefix := "tp." + f.TriodionDay + "."
	weekdayBook, feastBook := paschalWeekdayBooks(day.PaschaOffset, WeekdayKey(day.Weekday))
	if weekdayBook != "" {
		f.TriodionDay = weekdayBook
		prefix = paschal + weekdayBook + "."
	}
	if paschalSunday {
		f.TriodionDay = sunday.name
		prefix = paschal + sunday.name + "."
	}
	if day.PaschaOffset == 63 {
		f.TriodionDay = "russian_saints"
		prefix = "me.russian_saints."
	}
	if f.TriodionDay != "" {
		ids, err := p.Menaion.ListIDs(ctx, prefix)
		if err != nil {
			return nil, err
		}
		f.Triodion = map[string]string{}
		for _, id := range ids {
			f.Triodion[strings.TrimPrefix(id, prefix)] = id
		}
		// Weekday propers and the Sunday or Mid-Pentecost canon share
		// the same slot scope. Keep a single corpus ID for each hymn.
		if feastBook != "" {
			base := paschal + feastBook + "."
			shared := ids
			if base != prefix {
				shared, err = p.Menaion.ListIDs(ctx, base)
				if err != nil {
					return nil, err
				}
				ids = append(ids, shared...)
			}
			for _, id := range shared {
				f.Triodion["feast."+strings.TrimPrefix(id, base)] = id
			}
		}
		// The Great Canon moved to Tuesday of the 5th week before the
		// Annunciation on Wednesday or Thursday (greatCanonMoved).
		if greatCanonMoved(day) {
			great, err := p.Menaion.ListIDs(ctx, "tp.w5_thu.great.")
			if err != nil {
				return nil, err
			}
			for _, id := range great {
				f.Triodion["great."+strings.TrimPrefix(id, "tp.w5_thu.great.")] = id
			}
			ids = append(ids, great...)
		}
		// The hymns the day takes from the Menaion (St Gregory's, St Mary's…): their tones.
		if pr, ok := triodionProfiles[f.TriodionDay]; ok {
			for _, k := range []string{pr.troparion, pr.kontakion, pr.saintKontakion} {
				if isUnitID(k) {
					ids = append(ids, k)
				}
			}
		}
		tones, err := p.Menaion.UnitTones(ctx, ids)
		if err != nil {
			return nil, err
		}
		for id, t := range tones {
			f.Tones[id] = t
		}
	}
	// The cheesefare week: the Triodion of the day beside the Menaion
	// (cheesefare.go), the prophecy of the 6th hour among it.
	if err := p.loadCheesefare(ctx, &f, service); err != nil {
		return nil, err
	}
	if f.Special = specialSunday(day); f.Special == "" {
		f.Special = specialSaturday(day)
	}
	if kinsmenMonday(day) {
		f.Special = "after_nativity"
	}
	if f.Special != "" {
		ids, err := p.Menaion.ListIDs(ctx, "ms."+f.Special+".")
		if err != nil {
			return nil, err
		}
		f.SpecialUnits = map[string]string{}
		for _, id := range ids {
			f.SpecialUnits[strings.TrimPrefix(id, "ms."+f.Special+".")] = id
		}
		tones, err := p.Menaion.UnitTones(ctx, ids)
		if err != nil {
			return nil, err
		}
		for id, t := range tones {
			f.Tones[id] = t
		}
	}
	f.EveOf = eveOf(day)
	eveFeastDay := day
	if f.EveOf != "" {
		eveFeastDay = liturgicalDay(d.AddDays(1))
	} else if service == "vespers" || service == "compline" {
		// The vespers and the great compline of the feast itself, served on
		// its eve.
		f.EveOf = eveOf(liturgicalDay(d.AddDays(-1)))
	}
	if f.EveOf != "" {
		f.Eve = map[string]string{}
		var ids []string
		for _, prefix := range []string{"ev." + f.EveOf + ".", "gc." + f.EveOf + "."} {
			list, err := p.Menaion.ListIDs(ctx, prefix)
			if err != nil {
				return nil, err
			}
			for _, id := range list {
				k := strings.TrimPrefix(id, prefix)
				if strings.HasPrefix(prefix, "gc.") {
					k = "gc." + k
				}
				f.Eve[k] = id
			}
			ids = append(ids, list...)
		}
		tones, err := p.Menaion.UnitTones(ctx, ids)
		if err != nil {
			return nil, err
		}
		for id, t := range tones {
			f.Tones[id] = t
		}
		if p.Feasts != nil {
			f.EveFeast = p.Feasts.At(eveFeastDay)
		}
	}
	if f.RoyalHours = royalHours(day); f.RoyalHours != "" {
		prefix := "rh." + f.RoyalHours + "."
		ids, err := p.Menaion.ListIDs(ctx, prefix)
		if err != nil {
			return nil, err
		}
		f.Royal = map[string]string{}
		for _, id := range ids {
			f.Royal[strings.TrimPrefix(id, prefix)] = id
		}
		tones, err := p.Menaion.UnitTones(ctx, ids)
		if err != nil {
			return nil, err
		}
		for id, t := range tones {
			f.Tones[id] = t
		}
	}
	if err := p.lentVespers(ctx, &f, d, service); err != nil {
		return nil, err
	}
	// On the Saturdays of the Pentecostarion the temple canon is
	// inserted between the feast and the day's saint. A temple may
	// designate a particular service within the Menaion (me.MM.DDp).
	if (weekdayBook != "" || f.TriodionDay == "sat_trinity") && day.Weekday == time.Saturday && service == "matins" && f.Temple != nil {
		base, err := templeCanonPrefix(ctx, p.Menaion, f.Temple)
		if err != nil {
			return nil, err
		}
		if base != "" {
			ids, err := p.Menaion.ListIDs(ctx, base)
			if err != nil {
				return nil, err
			}
			for _, id := range ids {
				f.Triodion["temple."+strings.TrimPrefix(id, base)] = id
			}
		}
	}
	if day.Weekday == time.Saturday && service == "matins" && weekdayBook == "" {
		if f.TempleCanon, err = loadTempleCanon(ctx, p.Menaion, f); err != nil {
			return nil, err
		}
	}
	if f.Sign, err = p.daySign(ctx, day.Menaion); err != nil {
		return nil, err
	}
	sign := f.Sign
	if f.Sign, err = p.lentSecondSign(ctx, day, sign); err != nil {
		return nil, err
	}
	// So also a service the Typikon gives no sign but the Menaion prints
	// with great vespers (St George of Vladimir, 4 February).
	lentWeekday := reLentWeekday.MatchString(lentWeekday(day.PaschaOffset))
	if (f.Sign != sign || lentWeekday && !f.LentSaint && f.Feast == nil && sign == "none") && signRank[f.Sign] < signRank["doxology"] {
		// The great vespers and the polyeleos of a second commemoration not
		// kept (lentSecondSign) are not sung either: St Demetrius of
		// Priluki (11 February), St Alexis (12 February), St Euthymius of
		// Suzdal (1 April).
		men := map[string][]string{}
		for k, v := range f.Menaion {
			if !reSecondFestal.MatchString(k) {
				men[k] = v
			}
		}
		f.Menaion = men
	}
	if own != nil {
		f.Sign = "saint_vigil"
	}
	if local != nil {
		f.Sign = localSign(local)
	}
	if f.Day.Departed, err = p.departed(ctx, d); err != nil {
		return nil, err
	}
	f.Typikon = params.Typikon
	f.Psalmody = params.PsalmodyOrDefault()
	if service == "vespers" {
		// «Егда прилучится празднество… глаголем на утрени две кафисмы, а
		// третию рядовую на вечерни» (Устав о Псалтири).
		eve := liturgicalDay(d.Eve())
		evm, err := MenaionFacts(ctx, p.Menaion, eve.Menaion)
		if err != nil {
			return nil, err
		}
		prefix := fmt.Sprintf("me.%02d.%02d.", int(eve.Menaion.Month), eve.Menaion.Day)
		if own, ownPrefix, _, err := sundayService(ctx, p.Menaion, eve); err != nil {
			return nil, err
		} else if own != nil {
			evm, prefix = own, ownPrefix
		} else if local, localPrefix, err := localService(ctx, p.Menaion, temple, eve.Menaion); err != nil {
			return nil, err
		} else if local != nil {
			evm, prefix = local, localPrefix
		}
		for _, kind := range []string{"vespers.great", "gvespers.paremia"} {
			for _, id := range evm[kind] {
				if strings.HasPrefix(id, prefix) {
					f.EveFestal = true
				}
			}
		}
		if ef := p.Feasts.At(eve); ef != nil && ef.IsFeastDay(eve) {
			f.EveFestal = true
		}
	}
	if service == "matins" && day.Weekday != time.Sunday { // the canon of the Theotokos
		if f.SundayOctoechos, err = OctoechosFacts(ctx, p.Menaion, day.Tone, time.Sunday); err != nil {
			return nil, err
		}
	}
	if service == "matins" {
		f.OdeSet = "weekday"
		switch {
		case day.Weekday == time.Sunday:
			f.OdeSet = "sunday"
		case f.LentSaint && reLentWeekday.MatchString(f.TriodionDay):
			f.OdeSet = "lent"
		case f.festalOdes():
			f.OdeSet = "feast"
		case reLentWeekday.MatchString(f.TriodionDay):
			f.OdeSet = "lent" // «Во стую и великую четыредесятницу стихословятся песни сице»
		}
		// «Песней во псалтири не глаголем» in the meatfare week and on Monday,
		// Tuesday and Thursday of the cheesefare week; on a feast the verses are
		// the Irmologion's.
		if params.Typikon && !(f.OdeSet == "weekday" && (meatfareWeek(day) || f.Cheesefare != "" && !f.lentenCheesefare())) {
			set := f.OdeSet
			if set == "feast" {
				set = "sunday" // «песней стихи, поемии в недели и праздники»
			}
			if f.OdeVerses, err = odeVerses(ctx, p.Menaion, set); err != nil {
				return nil, err
			}
		}
		// The 9th ode's refrains (ir.pripev.<set>.*): the feast's on the feast,
		// its apodosis, the synaxis after the Nativity and the Theophany («поем
		// припевы праздника, якоже и на самый праздник»); a day's own set.
		f.RefrainSet, f.RefrainThird = dayRefrains(day)
		var sets []string
		if f.RefrainSet != "" {
			sets = append(sets, f.RefrainSet)
		} else if f.Feast != nil && (f.Feast.IsFeastDay(day) || f.Feast.IsApodosis(day) || f.Feast.refrainsAfter(day)) {
			sets = append(sets, f.Feast.ID)
		}
		if f.RefrainThird != "" {
			sets = append(sets, f.RefrainThird)
		}
		for _, set := range sets {
			ids, err := p.Menaion.ListIDs(ctx, "ir.pripev."+set+".")
			if err != nil {
				return nil, err
			}
			for _, id := range ids {
				if f.Refrains == nil {
					f.Refrains = map[string]bool{}
				}
				f.Refrains[id] = true
			}
		}
	}
	afterfeast := f.Feast != nil && !f.Feast.IsFeastDay(day)
	if service == "matins" && (day.Weekday == time.Sunday || afterfeast) {
		// The seasonal katavasia: on Sunday, and in the afterfeast (sung
		// after every ode).
		if f.Katavasia, f.KatavasiaSeasonal, err = p.Katavasia.ForSeason(ctx, p.Menaion, day.Menaion); err != nil {
			return nil, err
		}
	}
	if service == "matins" && prepSundayIDs[f.TriodionDay] && p.Katavasia != nil {
		f.KatavasiaDefault = p.Katavasia.Default
	}
	if service == "matins" && day.Weekday == time.Sunday {
		f.Eothinon = day.Eothinon
		if paschalSunday && sunday.gospel != 0 {
			f.Eothinon = sunday.gospel
		}
		if f.Eothinon > 0 {
			ids := []string{fmt.Sprintf("oc.eothinon.%d.sticheron", f.Eothinon)}
			if tones, err := p.Menaion.UnitTones(ctx, ids); err == nil {
				for id, t := range tones {
					f.Tones[id] = t
				}
			}
		}
	}
	// The Saturdays of Great Lent with «Бог Господь» (St Theodore): the
	// Saturday order with the Triodion for the Menaion (triodionView).
	if service == "matins" && f.LentSaint && p.Katavasia != nil {
		f.Katavasia, f.KatavasiaFixed = p.Katavasia.Default, true
	}
	if service == "matins" && !f.LentSaint && triodionSaturdayMatins[f.TriodionDay] {
		f = triodionView(f)
		f.ForceTheotokosCanon = true
		if p.Katavasia != nil { // «катавасиа: отверзу уста моя»
			f.Katavasia, f.KatavasiaFixed = p.Katavasia.Default, true
		}
	}
	r, err := p.Rules.Match(service, f)
	if err != nil {
		return nil, err
	}
	if r.Unsupported != "" {
		return nil, &UnsupportedError{Rule: r.ID, Reason: r.Unsupported}
	}
	slots, err := r.Fill(f, service)
	if err != nil {
		return nil, fmt.Errorf("rule %s: %w", r.ID, err)
	}
	if lentFridayComplines[r.ID] {
		if err := p.lentFridayCompline(ctx, f, slots); err != nil {
			return nil, fmt.Errorf("rule %s: %w", r.ID, err)
		}
	}
	if lentMenaionComplines[r.ID] {
		if err := p.lentMenaionCompline(ctx, f, slots); err != nil {
			return nil, fmt.Errorf("rule %s: %w", r.ID, err)
		}
	}
	if service == "compline" && f.Day.Date.Month() == time.March {
		if err := p.annunciationCompline(ctx, f, slots); err != nil {
			return nil, fmt.Errorf("rule %s: %w", r.ID, err)
		}
	}
	if service == "vespers" && day.PaschaOffset == -2 && day.Date.Month() == time.March && day.Date.Day() == 24 {
		if err := annGreatFridayVespers(f, slots); err != nil {
			return nil, fmt.Errorf("rule %s: %w", r.ID, err)
		}
	}
	if annunciationDay(f) && day.PaschaOffset >= -6 && day.PaschaOffset <= 3 {
		if service == "liturgy" {
			if err := annMarkLiturgy(f, slots); err != nil {
				return nil, fmt.Errorf("rule %s: %w", r.ID, err)
			}
		} else if service == "matins" && day.PaschaOffset >= 0 {
			if err := annBrightMatins(f, slots); err != nil {
				return nil, err
			}
		} else if service == "midnight_office" && day.PaschaOffset == 0 {
			slots["canon_sedalen"] = []SlotItem{choir(f.Feast.Kontakion), reader(annFeast + "matins.ikos.1"), choir(f.Triodion["canon.sedalen"]), reader("common.glory_now"), choir(annFeast + "matins.sedalen.1")}
			slots["troparion"] = append(slots["troparion"], reader("common.glory_now"), choir(annTroparion))
		} else if HourPosition(service) > 0 && day.PaschaOffset < 0 {
			annMarkHours(f, service, slots)
		}
	}
	prepComposed := (service == "vespers" || service == "matins") && f.prepKind() != "" // prep_sundays.go
	if f.LentSaint && !prepComposed && (day.Weekday == time.Saturday || day.Weekday == time.Sunday) {
		if err := lentWeekend(f, service, slots); err != nil {
			return nil, fmt.Errorf("rule %s: %w", r.ID, err)
		}
	}
	if f.Joined != nil && f.forefeastDay() {
		if err := joinedForefeastOverlay(f, service, slots); err != nil {
			return nil, fmt.Errorf("rule %s: %w", r.ID, err)
		}
	}
	if f.Cheesefare != "" && len(f.Triodion) > 0 {
		if err := cheesefareOverlay(f, service, slots); err != nil {
			return nil, fmt.Errorf("rule %s: %w", r.ID, err)
		}
	}
	if err := p.Rules.FillSlotRules(service, f, slots); err != nil {
		return nil, err
	}
	templeSticheron := r.TempleLitiya && len(slots["litiya"]) == 0 ||
		paschalSunday && sunday.name != "myrrh" || f.Council != "" && service == "vespers" ||
		service == "vespers" && f.prepTempleLitiya()
	if templeSticheron && f.Typikon && f.Temple != nil && len(slots["vigil"]) > 0 {
		items, err := templeLitiya(ctx, p.Menaion, f.Temple, slots["litiya"])
		if err != nil {
			return nil, err
		}
		slots["litiya"] = items
		slots["loaves"] = []SlotItem{{Ref: "sl.vespers.loaves_prayer"}}
	}
	// The liturgy of St Basil the Great: «О Тебе радуется» instead of
	// «Достойно есть» (a feast's zadostoinik stays).
	if len(slots["basil"]) > 0 {
		for i, it := range slots["truly_meet"] {
			if it.Ref == "ch.lit.it_is_truly_meet" {
				slots["truly_meet"][i].Ref = "ch.lit.all_of_creation"
			}
		}
	}
	feast, titleRef := commemoration(day, f.Feast, men["title"])
	if f.TriodionDay == "russian_saints" || paschalSunday || weekdayBook == "midfeast" || weekdayBook == "leave" || f.TriodionDay == "sat_trinity" || weekdayBook == "spirit" {
		feast, titleRef = "", f.Triodion["title"]
	}
	y, m, dd := d.Date()
	return &Plan{
		commemorationRef: titleRef, commemorationFeast: feast,
		Date:     fmt.Sprintf("%04d-%02d-%02d", y, int(m), dd),
		Civil:    d.CivilString(),
		Service:  service,
		Rule:     r.ID,
		Template: r.Template,
		Params:   params,
		Day: DaySummary{
			Weekday: weekdayName(day.Weekday), Period: day.Period.String(),
			PaschaOffset: day.PaschaOffset, Tone: day.Tone, Feast: feastID(f.Feast),
			LentPolyeleos: (f.LentSaint || (service == "matins" || service == "vespers") && annunciationDay(f)) && reLentWeekday.MatchString(f.TriodionDay) ||
				service == "matins" && annunciationDay(f) && (earlyHolyWeek[f.Day.PaschaOffset].id != "" || f.Day.PaschaOffset == -3),
			FeastDay:   f.Feast != nil && f.Feast.IsFeastDay(f.Day),
			Cheesefare: f.Cheesefare,
			ThreeBows:  f.threeBows(),
		},
		Slots: slots,
	}, nil
}

// secondServiceDays: the days whose second commemoration has a whole service
// of its own in the Menaion (me.MM.DDm, sung with -temple).
var secondServiceDays = map[calendar.MonthDay]bool{
	{Month: 6, Day: 27}:  true, // the thanksgiving for the victory at Poltava
	{Month: 7, Day: 28}:  true, // the Smolensk icon
	{Month: 8, Day: 24}:  true, // St Peter of Moscow
	{Month: 10, Day: 19}: true, // St John of Rila
}

// daySign: the sign of the day in the Typikon's calendar (the highest of its
// commemorations); "" without the Typikon in the corpus.
func (p *Planner) daySign(ctx context.Context, md calendar.MonthDay) (string, error) {
	ml, ok := p.Menaion.(metaLister)
	if !ok {
		return "", nil
	}
	ids, err := p.Menaion.ListIDs(ctx, fmt.Sprintf("ty.%02d.%02d.sign.", int(md.Month), md.Day))
	if err != nil || len(ids) == 0 {
		return "", err
	}
	if secondServiceDays[md] {
		ids = ids[:1] // the second sign is that of the local service (me.MM.DDm)
	}
	signs, err := ml.UnitMeta(ctx, ids, "sign")
	if err != nil {
		return "", err
	}
	sign := "none"
	for _, s := range signs {
		if signRank[s] > signRank[sign] {
			sign = s
		}
	}
	return sign, nil
}

// firstSign: the sign of the day's first commemoration in the Typikon's
// calendar.
// reSecondFestal: the Menaion parts of a festal (doxology, polyeleos)
// service that a «рядовая» service does not use.
var reSecondFestal = regexp.MustCompile(`^(gvespers\.|vespers\.great$|lit\.|matins\.(polyeleos|great_doxology|magnification|gospel|prokeimenon|k_sedalen|ps50|praises))`)

// lentSecondSign: on a weekday of the Fast the sign of a second (Russian)
// commemoration is not kept — the doxology of St Euthymius of Novgorod (11
// March) and St Macarius of Kalyazin (17 March), the polyeleos of St Alexis
// (12 February, «могут быть перенесены на субботу») and St Cyril (14
// February): «рядовая» services (Богослужебные указания, 25 и 27 февраля,
// 24 и 30 марта 2026). The sign of the first service stays (24 February,
// 9 March).
func (p *Planner) lentSecondSign(ctx context.Context, day calendar.DayContext, sign string) (string, error) {
	if !reLentWeekday.MatchString(lentWeekday(day.PaschaOffset)) || sign != "doxology" && sign != "polyeleos" {
		return sign, nil
	}
	first, err := p.firstSign(ctx, day.Menaion)
	if err != nil || signRank[first] >= signRank[sign] {
		return sign, err
	}
	return first, nil
}

func (p *Planner) firstSign(ctx context.Context, md calendar.MonthDay) (string, error) {
	ml, ok := p.Menaion.(metaLister)
	if !ok {
		return "", nil
	}
	signs, err := ml.UnitMeta(ctx, []string{fmt.Sprintf("ty.%02d.%02d.sign.1", int(md.Month), md.Day)}, "sign")
	if err != nil {
		return "", err
	}
	sign := "none"
	for _, s := range signs {
		sign = s
	}
	return sign, nil
}

// greatFeast: a twelve feast, a sign of the polyeleos or higher in the
// Typikon, or great vespers in the Menaion (feasts added after the Typikon,
// as «Всех скорбящих Радость», 24 October).
func (p *Planner) greatFeast(ctx context.Context, d calendar.JDate) (bool, error) {
	return p.greatFeastOf(ctx, d, true)
}

// greatFeastOf is greatFeast; without appendix, the great vespers of the
// supplementary services (files DDp, the appendix of the Menaion: St
// Cornelius of Pskov-Pechery, 20 February; St Hermogenes, 17 February) do
// not count, the Typikon having no sign for them.
func (p *Planner) greatFeastOf(ctx context.Context, d calendar.JDate, appendix bool) (bool, error) {
	day := liturgicalDay(d)
	if p.Feasts != nil {
		if fe := p.Feasts.At(day); fe != nil && fe.IsFeastDay(day) {
			return true, nil
		}
	}
	sign, err := p.daySign(ctx, day.Menaion)
	if err != nil {
		return false, err
	}
	if kept, err := p.lentSecondSign(ctx, day, sign); err != nil || kept != sign {
		return false, err // its great vespers not sung either
	}
	if signRank[sign] >= signRank["polyeleos"] {
		return true, nil
	}
	if reLentWeekday.MatchString(lentWeekday(day.PaschaOffset)) && !appendix {
		return false, nil // a great vespers without the sign is not sung in the Fast (above)
	}
	// Include supplementary services (e.g. me.10.24p for the icon).
	ids, err := p.Menaion.ListIDs(ctx, fmt.Sprintf("me.%02d.%02d", int(day.Menaion.Month), day.Menaion.Day))
	if err != nil {
		return false, err
	}
	for _, id := range ids {
		if parts := strings.Split(id, "."); strings.HasSuffix(parts[2], "m") || !appendix && len(parts[2]) > 2 {
			continue // a local service (localService), or the appendix
		}
		if strings.HasSuffix(id, ".vespers.great") || strings.HasSuffix(id, ".gvespers.paremia.1") {
			return true, nil
		}
	}
	return false, nil
}

// departed: the parental Saturday on d. Dimitrievskaya, when it falls on a
// great feast, is moved a Saturday earlier (and again, while that one is a
// great feast too).
func (p *Planner) departed(ctx context.Context, d calendar.JDate) (string, error) {
	day := liturgicalDay(d)
	if day.Weekday != time.Saturday || day.Departed != "" && day.Departed != calendar.DepartedDemetrius {
		return day.Departed, nil
	}
	for k := 0; k <= 3; k++ {
		c := d.AddDays(7 * k)
		if liturgicalDay(c).Departed != calendar.DepartedDemetrius {
			continue
		}
		for i := 0; i < 4; i++ {
			great, err := p.greatFeast(ctx, c)
			if err != nil {
				return "", err
			}
			if !great {
				break
			}
			c = c.AddDays(-7)
		}
		if c == d {
			return calendar.DepartedDemetrius, nil
		}
		return "", nil
	}
	return "", nil
}

// reLentPresanctified: the days of the liturgy of the Presanctified Gifts
// (Wednesday, Friday; Thursday of the 5th week, after the Great Canon).
var reLentPresanctified = regexp.MustCompile(`^(w[1-6]_(wed|fri)|w5_thu)$`)

// lentVespers loads the Triodion's vespers of a weekday of Great Lent: at
// vespers the eve's («в понедельник вечера» is the vespers of Tuesday), at
// the liturgy of the Presanctified the day's own, with the next day's
// Menaion and Octoechos.
func (p *Planner) lentVespers(ctx context.Context, f *Facts, d calendar.JDate, service string) error {
	// These vespers are part of the same day's Presanctified.
	if h, ok := earlyHolyWeek[f.Day.PaschaOffset]; ok && (service == "vespers" || service == "liturgy") {
		f.LentVespersDay = h.id
		f.LentVespers = map[string]string{}
		for key, id := range f.Triodion {
			if part, ok := strings.CutPrefix(key, "vespers."); ok {
				f.LentVespers[part] = id
			}
		}
		return nil
	}
	switch service {
	case "vespers":
		if eve := triodionDay(liturgicalDay(d.AddDays(-1))); reLentWeekday.MatchString(eve) {
			f.LentVespersDay = eve
		} else if reLentSundayEve.MatchString(f.TriodionDay) {
			// A Sunday evening: the Menaion's headings for «Слава, и ныне».
			return p.lentHeadings(ctx, f, f.Menaion)
		}
	case "liturgy":
		if reLentPresanctified.MatchString(f.TriodionDay) || f.LentSaint && reLentWeekday.MatchString(f.TriodionDay) {
			f.LentVespersDay = f.TriodionDay
		}
	}
	if f.LentVespersDay == "" {
		return nil
	}
	prefix := "tp." + f.LentVespersDay + ".vespers."
	ids, err := p.Menaion.ListIDs(ctx, prefix)
	if err != nil {
		return err
	}
	f.LentVespers = map[string]string{}
	for _, id := range ids {
		f.LentVespers[strings.TrimPrefix(id, prefix)] = id
	}
	tones, err := p.Menaion.UnitTones(ctx, ids)
	if err != nil {
		return err
	}
	for id, t := range tones {
		f.Tones[id] = t
	}
	if service != "liturgy" {
		return p.lentHeadings(ctx, f, f.Menaion)
	}
	next := liturgicalDay(d.AddDays(1))
	nextMD, _ := lentSaintDay(next)
	if f.NextMenaion, err = MenaionFacts(ctx, p.Menaion, nextMD); err != nil {
		return err
	}
	if f.NextOctoechos, err = OctoechosFacts(ctx, p.Menaion, next.Tone, next.Weekday); err != nil {
		return err
	}
	var tids []string
	for _, k := range toneKinds {
		tids = append(tids, f.NextMenaion[k]...)
	}
	if tones, err = p.Menaion.UnitTones(ctx, tids); err != nil {
		return err
	}
	for id, t := range tones {
		f.Tones[id] = t
	}
	if err = p.lentHeadings(ctx, f, f.NextMenaion); err != nil {
		return err
	}
	// The services of the Menaion's appendix are sung with great vespers in
	// a church dedicated to the saint; elsewhere they do not displace the
	// Presanctified (Wednesday of the 2nd week of 2026: St Cornelius).
	appendix := f.Temple.IsFeastDay(int(next.Menaion.Month), next.Menaion.Day)
	f.NextFestal, err = p.greatFeastOf(ctx, d.AddDays(1), appendix)
	// A fixed saint's service is displaced by the Saturdays with their
	// own hymns (Theodore, the Akathist and Lazarus), but not the Annunciation.
	ownSaturday := slices.Contains([]int{theodoreSaturday, akathistSaturday, lazarusSaturday}, next.PaschaOffset)
	annunciation := next.Menaion.Month == time.March && next.Menaion.Day == 25
	// So does a parental Saturday a saint without the polyeleos (1 April
	// 2040: St Euthymius of Suzdal's doxology).
	if slices.Contains([]int{-36, -29, -22}, next.PaschaOffset) { // the 2nd, 3rd and 4th Saturdays of the Fast
		if _, polyeleos := lentSaintDay(next); !polyeleos {
			ownSaturday = true
		}
	}
	if ownSaturday && !annunciation {
		f.NextFestal = false
	}
	return err
}

// lentHeadings loads the headings of the Menaion's theotokion at «Господи,
// воззвах» (is it a prosomoion?) into f.Headings.
func (p *Planner) lentHeadings(ctx context.Context, f *Facts, men map[string][]string) error {
	ml, ok := p.Menaion.(metaLister)
	if !ok {
		return nil
	}
	h, err := ml.UnitMeta(ctx, append(slices.Clone(men["vespers.lic.theotokion"]), men["vespers.lic.glory_now"]...), "heading")
	if f.Headings == nil {
		f.Headings = map[string]string{}
	}
	for k, v := range h {
		f.Headings[k] = v
	}
	if err != nil {
		return err
	}
	// The afterfeast of the Meeting is not sung in the Fast (Feast.
	// shortenedEnd): of «стихиры праздника г, и святаго г» (3–6 February)
	// only the saint's.
	st := men["vespers.lic.sticheron"]
	sh, err := ml.UnitMeta(ctx, st, "heading")
	if err != nil {
		return err
	}
	var own []string
	for _, id := range st {
		if !reFeastStichera.MatchString(strings.ToLower(hip.PlainString(sh[id]))) {
			own = append(own, id)
		}
	}
	if len(own) > 0 && len(own) < len(st) {
		men["vespers.lic.sticheron"] = own
	}
	// Their tones: the minor theotokion in the tone of the last
	// (lentLicGloryNow).
	tones, err := p.Menaion.UnitTones(ctx, own)
	for id, t := range tones {
		f.Tones[id] = t
	}
	return err
}

// reFeastStichera: the heading of the afterfeast's stichera in a Menaion
// day («Стихиры праздника, глас 1»; «На Господи, воззвах, стихиры
// праздника…»; «Аще несть поста… На Господи, воззвах, стихиры праздника г»).
var reFeastStichera = regexp.MustCompile(`(^|воззвах,? )стихиры праздника`)

// commemoration: the feast the day is named after (an id of Lang.Feasts),
// or else the Menaion's title unit of the day.
func commemoration(day calendar.DayContext, feast *Feast, titles []string) (feastID, titleRef string) {
	switch {
	case day.PaschaOffset == 0:
		return "pascha", ""
	case day.PaschaOffset == -7:
		return "palm_sunday", ""
	case feast != nil && feast.IsFeastDay(day):
		return feast.ID, ""
	case len(titles) > 0:
		return "", titles[0]
	}
	return "", ""
}
