package liturgy

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

// canonOrder: the canons of an ode as they are sung («me.12.06.matins.canon.2»),
// the katavasia left out; the Octoechos's without the tone («oc.sat.matins.canon.1»).
func canonOrder(plan *Plan, ode string) []string {
	var out []string
	cur := ""
	for _, slot := range []string{"canon_1_3", "canon_4_6", "canon_7_8", "canon_9"} {
		for _, it := range plan.Slots[slot] {
			if rest, ok := strings.CutPrefix(it.Ref, "ch.canon.ode."); ok {
				cur = rest
			}
			if it.Ref == "ch.canon.katavasia" {
				cur = ""
			}
			book, _, ok := strings.Cut(it.Ref, ".ode.")
			if !ok || cur != ode || strings.HasPrefix(it.Ref, "ch.") {
				continue
			}
			if rest, ok := strings.CutPrefix(book, "oc."); ok {
				book = "oc." + rest[2:]
			}
			if !slices.Contains(out, book) {
				out = append(out, book)
			}
		}
	}
	return out
}

// The church's canon on Saturdays: Типикон, гл. 11–13 and 49.
func TestSaturdayTempleCanon(t *testing.T) {
	p := prepPlanner(t)
	const nicholas, protection = "me.12.06.matins.canon.2", "me.10.01a.matins.canon.1"
	for _, tc := range []struct {
		year, month, day int
		temple, rule     string
		want             []string
	}{
		{2010, 6, 27, "", "matins.saturday", []string{"me.06.27.matins.canon.1", "oc.sat.matins.canon.1"}},
		{2010, 6, 27, "nicholas", "matins.saturday", []string{"me.06.27.matins.canon.1", nicholas, "oc.sat.matins.canon.1"}},
		{2010, 6, 27, "protection", "matins.saturday", []string{protection, "me.06.27.matins.canon.1", "oc.sat.matins.canon.1"}},
		// The six-fold saint: any church's first.
		{2010, 9, 5, "nicholas", "matins.saturday", []string{nicholas, "me.09.05.matins.canon.1", "oc.sat.matins.canon.1"}},
		{2010, 5, 30, "nicholas", "matins.saturday.alleluia", []string{"me.05.30.matins.canon.1", nicholas, "oc.sat.matins.canon.1"}},
		// The great doxology: a church of the Theotokos in place of «канон бцды».
		{2010, 5, 23, "protection", "matins.saturday.doxology", []string{protection, "me.05.23.matins.canon.1"}},
		{2010, 5, 23, "nicholas", "matins.saturday.doxology", []string{"oc.sun.matins.canon.3", "me.05.23.matins.canon.1"}},
		{2010, 1, 31, "nicholas", "matins.cheesefare_saturday", []string{nicholas, "tp.sat_cheesefare.canon"}},
	} {
		d := calendar.MustJDate(tc.year, time.Month(tc.month), tc.day)
		plan, err := p.Plan(t.Context(), d, "matins", Params{Priest: true, Temple: tc.temple})
		if err != nil {
			t.Errorf("%v %s: %v", d, tc.temple, err)
			continue
		}
		if plan.Rule != tc.rule {
			t.Errorf("%v %s: rule %s, want %s", d, tc.temple, plan.Rule, tc.rule)
		}
		if got := canonOrder(plan, "3"); !slices.Equal(got, tc.want) {
			t.Errorf("%v %s:\n got %v\nwant %v", d, tc.temple, got, tc.want)
		}
	}
}

// The Sunday after the Nativity: the kinsmen of the Lord with the Sunday and
// the feast.
func TestKinsmenSunday(t *testing.T) {
	p := prepPlanner(t)
	const kin, feast = "ms.after_nativity.matins.canon.1", "me.12.25.matins.canon."
	for _, tc := range []struct {
		year, day int
		want      []string
	}{
		{2011, 26, []string{"oc.sun.matins.canon.1", feast + "1", feast + "2", kin}},
		{2010, 27, []string{"oc.sun.matins.canon.1", "oc.sun.matins.canon.3", feast + "1", kin}},
		{2015, 28, []string{"oc.sun.matins.canon.1", "oc.sun.matins.canon.3", feast + "2", kin}},
		{2012, 31, []string{"oc.sun.matins.canon.1", kin, feast + "1", feast + "2"}},
	} {
		d := calendar.MustJDate(tc.year, time.December, tc.day)
		plan, err := p.Plan(t.Context(), d, "matins", Params{Priest: true})
		if err != nil {
			t.Errorf("%v: %v", d, err)
			continue
		}
		if got := canonOrder(plan, "1"); plan.Rule != "matins.sunday.kinsmen" || !slices.Equal(got, tc.want) {
			t.Errorf("%v %s:\n got %v\nwant %v", d, plan.Rule, got, tc.want)
		}
	}
	checkPlans(t, p, Params{Priest: true}, []planCase{
		{2010, 12, 27, "matins", "matins.sunday.kinsmen", map[string]string{
			"troparia":  "oc.8.sun.troparionx2,common.glory,ms.after_nativity.troparion,common.and_now,me.12.25.troparion.1",
			"kontakion": "ms.after_nativity.kontakion,ms.after_nativity.matins.ikos.1",
			"canon_1_3": "~ch.canon.katavasia,me.12.25.matins.canon.1.ode.1.irmos",
			"praises":   "~common.glory,ms.after_nativity.matins.praises.glory"}},
		{2012, 12, 31, "matins", "matins.sunday.kinsmen", map[string]string{
			"kontakion": "me.12.25.kontakion.1,me.12.25.matins.ikos.1",
			"sedalen":   "~ms.after_nativity.kontakion,ms.after_nativity.matins.ikos.1"}},
	})
}

// 1 September, 20 July, 13 December, the days with a second service, and those
// whose canon the Menaion does not print whole.
func TestDaysOfTheMenaionOutOfOrder(t *testing.T) {
	p := prepPlanner(t)
	checkPlans(t, p, Params{Priest: true}, []planCase{
		{2015, 9, 1, "vespers", "vespers.indiction", map[string]string{
			"paremias": "~me.09.01.gvespers.paremia.3",
			"troparia": "me.09.01.troparion.1,common.glory,me.09.01.troparion.2,common.and_now,me.09.01.miasenae.troparion"}},
		{2015, 9, 1, "matins", "matins.indiction", map[string]string{
			"troparia":  "me.09.01.troparion.1x2,common.glory,me.09.01.troparion.2,common.and_now,me.09.01.miasenae.troparion",
			"canon_1_3": "~ch.canon.katavasia,me.09.14.matins.canon.1.ode.1.irmos"}},
		{2015, 9, 1, "liturgy", "liturgy.indiction", map[string]string{
			"prokeimena": "~me.09.01.indiction.prokeimenon.verse", "gospels": "~me.09.01.lit.gospel,lect.zach.mt.43"}},
		{2014, 9, 1, "vespers", "vespers.sunday.indiction", nil},
		{2014, 9, 1, "matins", "matins.sunday.indiction", map[string]string{
			"troparia":  "oc.5.sun.troparionx2,common.glory,me.09.01.troparion.2,common.and_now,me.09.01.troparion.1",
			"canon_1_3": "!me.09.01.matins.canon.2."}},
		{2014, 9, 1, "liturgy", "liturgy.sunday.indiction", nil},

		{2016, 7, 20, "vespers", "vespers.polyeleos", map[string]string{"paremias": "~me.07.20.gvespers.paremia.3"}},
		{2016, 7, 20, "matins", "matins.polyeleos", nil},
		{2012, 12, 13, "vespers", "vespers.polyeleos", map[string]string{"paremias": "~me.12.13.gvespers.paremia.3"}},
		{2012, 12, 13, "matins", "matins.polyeleos", nil},

		{2017, 6, 27, "matins", "matins.weekday", nil},
		{2017, 7, 28, "matins", "matins.weekday", map[string]string{"canon_1_3": "~me.07.28.matins.canon.1.ode.1.troparion.1"}},
		{2017, 8, 24, "matins", "matins.weekday", map[string]string{"canon_7_8": "~me.08.24.matins.canon.1.ode.8.troparion.1"}},
		{2012, 5, 30, "matins", "matins.weekday", map[string]string{"canon_1_3": "~me.05.30.matins.canon.1.ode.3.troparion.1"}},
		{2012, 10, 10, "matins", "matins.weekday", map[string]string{"canon_7_8": "~me.10.10.matins.canon.1.ode.8.troparion.1"}},
		{2040, 2, 29, "matins", "matins.weekday", map[string]string{"canon_1_3": "~me.02.29.matins.canon.1.ode.1.troparion.1"}},
	})
	checkPlans(t, p, Params{Priest: true, Litiya: true}, []planCase{
		{2016, 7, 20, "vespers", "vespers.vigil", map[string]string{"litiya": "~me.07.20.gvespers.litiya_optional.sticheron.1"}},
	})
	checkPlans(t, p, Params{Priest: true, Temple: "elijah"}, []planCase{
		{2016, 7, 20, "vespers", "vespers.vigil", map[string]string{"litiya": "~me.07.20.gvespers.litiya_optional.sticheron.1"}},
	})
	for temple, day := range map[string]calendar.JDate{
		"me.06.27m": calendar.MustJDate(2017, 6, 27), "me.07.28m": calendar.MustJDate(2017, 7, 28), "me.08.24m": calendar.MustJDate(2017, 8, 24),
	} {
		for _, service := range []string{"vespers", "matins", "liturgy"} {
			plan, err := p.Plan(t.Context(), day, service, Params{Priest: true, Temple: temple})
			if err != nil {
				t.Errorf("%s %s: %v", temple, service, err)
				continue
			}
			if service == "matins" && !strings.Contains(refs(plan.Slots["troparia"]), temple+".troparion.1") {
				t.Errorf("%s: troparia %s", temple, refs(plan.Slots["troparia"]))
			}
		}
	}
}

// The katavasiae of the year: Типикон, гл. 19.
func TestKatavasiaOfTheTypikon(t *testing.T) {
	p := prepPlanner(t)
	for _, tc := range []struct {
		year, month, day int // Sundays
		want             string
	}{
		{2014, 7, 28, "me.03.26.matins.canon.2"}, // «Отверзу уста моя»
		{2015, 8, 24, "me.09.14.matins.canon.1"}, // «Крест начертав»
		{2014, 9, 1, "me.09.14.matins.canon.1"},
		{2013, 1, 21, "me.02.02.matins.canon.1"}, // «Сушу глубородительную»
	} {
		d := calendar.MustJDate(tc.year, time.Month(tc.month), tc.day)
		plan, err := p.Plan(t.Context(), d, "matins", Params{Priest: true})
		if err != nil {
			t.Errorf("%v: %v", d, err)
			continue
		}
		if got := refs(plan.Slots["canon_1_3"]); !strings.Contains(got, "ch.canon.katavasia,"+tc.want+".ode.1.irmos") {
			t.Errorf("%v: no katavasia %s: %s", d, tc.want, got)
		}
	}
}
