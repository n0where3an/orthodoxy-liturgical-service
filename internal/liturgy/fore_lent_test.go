package liturgy

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

// The weekdays after the Sundays of the Publican and of the Prodigal Son, and
// the weekday apodoses, on which the feast alone is sung.
func TestWeekdaysBeforeLentAndApodoses(t *testing.T) {
	c := importedCorpus(t)
	p := &Planner{Rules: mustRules(t), Feasts: mustFeasts(t), Menaion: c}
	for _, tc := range []struct {
		year          int
		month         time.Month
		day           int
		service, rule string
		want          map[string]string // "*": something
	}{
		{2012, 1, 26, "matins", "matins.weekday", nil},
		{2013, 2, 14, "vespers", "vespers.daily", map[string]string{
			"kathisma": "ps.kathisma.18.1,ps.kathisma.18.2,ps.kathisma.18.3",
		}},
		{2013, 2, 14, "compline", "compline.daily", map[string]string{
			"canon": "*",
		}},
		{2013, 2, 20, "matins", "matins.weekday", map[string]string{
			"kathisma_1": "ps.kathisma.7.1,ps.kathisma.7.2,ps.kathisma.7.3",
			"kathisma_2": "ps.kathisma.8.1,ps.kathisma.8.2,ps.kathisma.8.3",
			"kathisma_3": "",
			"sedalny_3":  "",
		}},
		{2013, 2, 20, "vespers", "vespers.daily", map[string]string{
			"kathisma": "ps.kathisma.6.1,ps.kathisma.6.2,ps.kathisma.6.3",
		}},
		{2013, 2, 20, "compline", "compline.meatfare_week", map[string]string{
			"canon": "",
		}},
		{2012, 1, 29, "matins", "matins.saturday", map[string]string{
			"kathisma_1": "ps.kathisma.16.1,ps.kathisma.16.2,ps.kathisma.16.3",
			"kathisma_2": "ps.kathisma.17.1,ps.kathisma.17.2,ps.kathisma.17.3",
		}},
		{2012, 2, 1, "matins", "matins.forefeast", map[string]string{
			"kathisma_2": "ps.kathisma.8.1,ps.kathisma.8.2,ps.kathisma.8.3",
			"kathisma_3": "",
			"sedalny_3":  "",
		}},
		{2024, 2, 24, "vespers", "vespers.polyeleos", map[string]string{
			"lord_i_call":           "ch.vespers.lic.verse.25,me.02.24.vespers.lic.sticheron.1,ch.vespers.lic.verse.26,me.02.24.vespers.lic.sticheron.2,ch.vespers.lic.verse.27,me.02.24.vespers.lic.sticheron.3,ch.vespers.lic.verse.28,me.02.24.vespers.lic.sticheron.1,ch.vespers.lic.verse.29,me.02.24.vespers.lic.sticheron.2,ch.vespers.lic.verse.30,me.02.24.vespers.lic.sticheron.3",
			"lord_i_call_glory_now": "common.glory,me.02.24.vespers.lic.glory,common.and_now,me.bogor.6.lic",
			"aposticha":             "me.02.24.vespers.aposticha.sticheron.1,me.02.24.vespers.aposticha.verse.2,me.02.24.vespers.aposticha.sticheron.2,me.02.24.vespers.aposticha.verse.3,me.02.24.vespers.aposticha.sticheron.3,common.glory,me.02.24.vespers.aposticha.glory,common.and_now,me.bogor.2.aposticha",
		}},
		{2011, 2, 9, "vespers", "vespers.apodosis", map[string]string{
			"lord_i_call":           "me.02.02.gvespers.lic.sticheron.1,me.02.02.gvespers.lic.sticheron.1,me.02.02.gvespers.lic.sticheron.4,me.02.02.gvespers.lic.sticheron.4,me.02.02.gvespers.lic.sticheron.7,me.02.02.gvespers.lic.sticheron.7",
			"lord_i_call_glory_now": "common.glory_now,me.02.02.gvespers.lic.now",
			"aposticha":             "me.02.02.gvespers.aposticha.sticheron.1,me.02.02.gvespers.aposticha.verse.2,me.02.02.gvespers.aposticha.sticheron.2,me.02.02.gvespers.aposticha.verse.3,me.02.02.gvespers.aposticha.sticheron.3",
			"aposticha_glory_now":   "common.glory_now,me.02.02.gvespers.aposticha.now",
			"troparia":              "me.02.02.troparion.1",
		}},
		{2014, 2, 8, "vespers", "vespers.apodosis", map[string]string{
			"troparia": "me.02.02.troparion.1",
		}},
		{2010, 9, 12, "vespers", "vespers.apodosis", map[string]string{
			"lord_i_call_glory_now": "common.glory,me.09.08.gvespers.lic.now,common.and_now,me.bogor.8.lic",
		}},
		{2013, 12, 31, "vespers", "vespers.apodosis", map[string]string{
			"lord_i_call":           "ev.nativity.lic.1,ev.nativity.lic.1,ev.nativity.lic.2,ev.nativity.lic.2,ev.nativity.lic.3,ev.nativity.lic.4",
			"lord_i_call_glory_now": "common.glory_now,ev.nativity.lic.glory_now",
			"aposticha_glory_now":   "common.glory,me.12.25.gvespers.aposticha.glory,common.and_now,me.12.25.gvespers.aposticha.now",
		}},
		{2011, 2, 9, "compline", "compline.meatfare_week", map[string]string{
			"troparia": "me.02.02.kontakion.1",
		}},
		{2011, 2, 9, "matins", "matins.apodosis.weekday", map[string]string{
			"troparia":   "me.02.02.troparion.1x3",
			"kathisma_3": "",
			"kontakion":  "me.02.02.kontakion.1,me.02.02.matins.ikos.1",
		}},
		{2011, 2, 9, "third_hour", "hours.apodosis", map[string]string{
			"troparion": "me.02.02.troparion.1",
			"kontakion": "me.02.02.kontakion.1",
		}},
		{2011, 2, 9, "liturgy", "liturgy.meeting.moved_apodosis", map[string]string{
			"troparia": "me.02.02.troparion.1,common.glory_now,me.02.02.kontakion.1",
		}},
		{2011, 11, 25, "vespers", "vespers.daily", nil},
	} {
		d := calendar.MustJDate(tc.year, tc.month, tc.day)
		plan, err := p.Plan(t.Context(), d, tc.service, Params{Priest: true})
		if err != nil {
			t.Errorf("%v %s: %v", d, tc.service, err)
			continue
		}
		if plan.Rule != tc.rule {
			t.Errorf("%v %s: rule %s, want %s", d, tc.service, plan.Rule, tc.rule)
		}
		for slot, w := range tc.want {
			if got := refs(plan.Slots[slot]); got != w && (w != "*" || got == "") {
				t.Errorf("%v %s %s:\n got %s\nwant %s", d, tc.service, slot, got, w)
			}
		}
	}

	// The verses of the biblical odes (-typikon): in the first week, not in the
	// meatfare week.
	for o := 1; o <= 9; o++ {
		for n := 1; n <= 16; n++ {
			c.ids = append(c.ids, fmt.Sprintf("ir.ode.%d.weekday.%d", o, n))
		}
	}
	p.Menaion = c
	for d, want := range map[calendar.JDate]bool{
		calendar.MustJDate(2012, 1, 26): true, calendar.MustJDate(2013, 2, 20): false,
	} {
		plan, err := p.Plan(t.Context(), d, "matins", Params{Priest: true, Typikon: true})
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Contains(refs(plan.Slots["canon_1_3"]), "ir.ode.1.weekday."); got != want {
			t.Errorf("%v: verses of the biblical odes %v", d, got)
		}
	}
}
