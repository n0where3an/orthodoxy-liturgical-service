package liturgy

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

// Holy Week, Palm Sunday to Wednesday evening (Типикон, гл. 49): St Andrew's
// triode of the next day, the kontakion of the Triodion; small compline with
// the bows on Sunday, great on Monday and Tuesday (the 9th ode's irmos for
// «Достойно», «Господи сил»), small without the bows on Wednesday and on
// Thursday (dated Great Friday).
func TestHolyWeekCompline(t *testing.T) {
	g := lentenCorpusGenerator(t)
	for _, c := range []struct {
		date             calendar.JDate
		rule             string
		slots            map[string]string // slot → prefix of its refs
		inText, notInTxt []string
	}{
		{calendar.MustJDate(2026, time.March, 24), "compline.holy_week.palm_evening", map[string]string{
			"canon":    "ch.canon.ode.1,tp.great_mon.compline.canon.ode.1.irmosx2,common.glory_to_thee_our_god,tp.great_mon.compline.canon.ode.1.troparion.1",
			"troparia": "tp.great_mon.kontakion",
		}, []string{"tp.great_mon.compline.sedalen", "ir.ode.8.weekday.refrain", "tp.great_mon.compline.canon.ode.9.theotokion,ch.canon.katavasia,tp.great_mon.compline.canon.ode.9.irmos",
			"ch.lit.it_is_truly_meet", "ch.gcompline.ephrem.1", "#lent_metania_1"}, []string{"#canon_rubric"}},
		{calendar.MustJDate(2027, time.April, 14), "compline.holy_week.monday_evening", map[string]string{
			"troparia_1":    "ch.gcompline.troparion.a.1",
			"canon":         "ch.canon.ode.2,tp.great_tue.compline.canon.ode.2.irmosx2",
			"truly_meet":    "tp.great_tue.compline.canon.ode.9.irmos",
			"day_kontakion": "tp.great_tue.kontakion",
		}, []string{"tp.great_tue.compline.canon.ode.2.theotokion,tp.great_tue.compline.canon.ode.2.2.irmos", "tp.great_tue.compline.canon.ode.2.2.theotokion",
			"tp.great_tue.compline.sedalen", "ch.gcompline.lord_of_hosts", "ch.gcompline.ephrem.1", "#truly_meet_prostration", "ch.gcompline.prayer.enemies"},
			[]string{"ch.lit.it_is_truly_meet", "tp.great_tue.compline.canon.ode.9.theotokion,ch.canon.katavasia"}},
		{calendar.MustJDate(2027, time.April, 15), "compline.holy_week.tuesday_evening", map[string]string{
			"troparia_1":    "ch.gcompline.troparion.b.1",
			"canon":         "ch.canon.ode.3,tp.great_wed.compline.canon.ode.3.irmosx2",
			"truly_meet":    "tp.great_wed.compline.canon.ode.9.irmos",
			"day_kontakion": "tp.great_wed.kontakion",
		}, []string{"ch.gcompline.lord_of_hosts"}, []string{"ch.lit.it_is_truly_meet"}},
		{calendar.MustJDate(2026, time.March, 27), "compline.holy_week.wednesday_evening", map[string]string{
			"canon":    "ch.canon.ode.4,tp.great_thu.compline.canon.ode.4.irmosx2",
			"troparia": "tp.great_thu.kontakion",
		}, []string{"ch.lit.it_is_truly_meet", "#holy_week_bows", "common.prayers_of_holy_fathers"}, []string{"ch.gcompline.ephrem.1", "#lent_metania_1"}},
		// The evening of the Annunciation (Типикон, гл. 48): on Great Monday
		// great compline with only the bows appointed; on Great Tuesday small
		// compline without the bows.
		{calendar.MustJDate(2031, time.March, 26), "compline.holy_week.monday_evening.annunciation", map[string]string{
			"canon":         "ch.canon.ode.2,tp.great_tue.compline.canon.ode.2.irmosx2",
			"truly_meet":    "tp.great_tue.compline.canon.ode.9.irmos",
			"day_kontakion": "tp.great_tue.kontakion",
		}, []string{"#ann_metania_1", "#ann_metania_2", "#ann_metania_3", "ch.gcompline.ephrem.1", "#canon_holy_week_rubric"},
			[]string{"#truly_meet_prostration", "#canon_rubric"}},
		{calendar.MustJDate(2026, time.March, 26), "compline.holy_week.tuesday_evening.annunciation", map[string]string{
			"canon":    "ch.canon.ode.3,tp.great_wed.compline.canon.ode.3.irmosx2",
			"troparia": "tp.great_wed.kontakion",
		}, []string{"ch.lit.it_is_truly_meet", "common.prayers_of_holy_fathers", "#canon_holy_week_rubric", "sl.dismissal.prefix.holy_week"},
			[]string{"ch.gcompline.ephrem.1", "#lent_metania_1", "#canon_rubric"}},
		// Great Thursday evening, dated Great Friday.
		{calendar.MustJDate(2027, time.April, 17), "compline.holy_week.thursday_evening", map[string]string{
			"canon":    "ch.canon.ode.5,tp.great_fri.compline.canon.ode.5.irmosx2",
			"troparia": "tp.great_fri.kontakion",
		}, []string{"ch.lit.it_is_truly_meet", "#canon_holy_week_rubric", "sl.dismissal.prefix.great_thursday",
			"tp.great_fri.compline.canon.ode.9.theotokion,ch.canon.katavasia,tp.great_fri.compline.canon.ode.9.irmos"},
			[]string{"ch.gcompline.ephrem.1", "#lent_metania_1", "sl.dismissal.prefix.holy_week"}},
		// The Annunciation on Great Thursday: «кондак дне: Слава, и ныне,
		// праздника».
		{calendar.MustJDate(2061, time.March, 26), "compline.holy_week.thursday_evening.annunciation", map[string]string{
			"canon":    "ch.canon.ode.5,tp.great_fri.compline.canon.ode.5.irmosx2",
			"troparia": "tp.great_fri.kontakion,common.glory_now,me.03.25.kontakion.1",
		}, nil, []string{"ch.gcompline.ephrem.1"}},
		// The Annunciation on Great Friday, Thursday evening's compline: the
		// same (Типикон, гл. 48).
		{calendar.MustJDate(2034, time.March, 25), "compline.holy_week.thursday_evening.annunciation", map[string]string{
			"canon":    "ch.canon.ode.5,tp.great_fri.compline.canon.ode.5.irmosx2",
			"troparia": "tp.great_fri.kontakion,common.glory_now,me.03.25.kontakion.1",
		}, nil, []string{"ch.gcompline.ephrem.1"}},
		// The Annunciation on Holy Saturday: «повечерие поем в келлии:
		// кондак дне: Слава, и ныне, праздника».
		{calendar.MustJDate(2029, time.March, 25), "compline.great_friday.annunciation", map[string]string{
			"canon":    "ch.canon.ode.1,tp.great_sat.compline.canon.ode.1.irmosx2",
			"troparia": "tp.great_sat.compline.kontakion,common.glory_now,me.03.25.kontakion.1",
		}, nil, []string{"ch.gcompline.ephrem.1"}},
	} {
		var b bytes.Buffer
		p, err := g.Generate(context.Background(), Request{Date: c.date, Service: "compline", Params: Params{Priest: true}, Mode: "kliros", Lang: "cu"}, &b)
		if err != nil {
			t.Errorf("%v: %v", c.date, err)
			continue
		}
		if p.Rule != c.rule {
			t.Errorf("%v: rule %s, want %s", c.date, p.Rule, c.rule)
		}
		for slot, want := range c.slots {
			if got := refs(p.Slots[slot]); !strings.HasPrefix(got, want) {
				t.Errorf("%v %s: %.300s, want %s…", c.date, slot, got, want)
			}
		}
		all := planRefs(t, p)
		for _, r := range c.inText {
			if !strings.Contains(all, r) {
				t.Errorf("%v: no %s", c.date, r)
			}
		}
		for _, r := range c.notInTxt {
			if strings.Contains(all, r) {
				t.Errorf("%v: %s", c.date, r)
			}
		}
	}
}
