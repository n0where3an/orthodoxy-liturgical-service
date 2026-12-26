package liturgy

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

// Monday to Friday of the cheesefare week: the Triodion on top of the
// ordinary service, the Lenten order of Wednesday and Friday, the Meeting and
// the polyeleos in the week (Типикон, 30 January, 1 and 2 February).
func TestCheesefareWeekdays(t *testing.T) {
	c := importedCorpus(t)
	p := &Planner{Rules: mustRules(t), Feasts: mustFeasts(t), Menaion: c}
	checkPlans(t, p, Params{Priest: true}, []planCase{
		// Monday.
		{2011, 2, 15, "matins", "matins.weekday", map[string]string{
			"sedalny_2":      "tp.cheesefare_mon.matins.sedalen.k2.1,common.glory,tp.cheesefare_mon.matins.sedalen.k2.1,common.and_now,tp.cheesefare_mon.matins.sedalen.k2.theotokion",
			"canon_1_3":      "~me.02.15.matins.canon.1.ode.1.theotokion,tp.cheesefare_mon.canon.1.ode.1.1.troparion",
			"canon_7_8":      "!oc.7.mon.matins.canon.1.ode.8",
			"kathisma_3":     "",
			"great_doxology": "",
		}},
		{2011, 2, 15, "compline", "compline.cheesefare", map[string]string{"canon": "", "saturday_saint": ""}},
		// Wednesday evening (Thursday): Joel, the bows and Psalm 33.
		{2011, 2, 18, "vespers", "vespers.daily", map[string]string{
			"kathisma":         "ps.kathisma.12.1,ps.kathisma.12.2,ps.kathisma.12.3",
			"triodion_reading": "~tp.cheesefare_thu.vespers.reading.1",
			"thursday_end":     "ch.typika.blessed_be_the_namex3,ch.typika.psalm_33,ch.lit.it_is_truly_meet",
		}},
		{2011, 2, 18, "compline", "compline.cheesefare", map[string]string{"canon": "", "saturday_saint": "~me.02.20.matins.canon.1.ode.9."}},
		// Wednesday and Friday without a feast.
		{2010, 1, 28, "matins", "matins.cheesefare", map[string]string{
			"alleluia":  "*",
			"canon_1_3": "~me.01.28.matins.canon.1.ode.3.theotokion,tp.cheesefare_wed.canon.1.ode.1.1.troparion", // the 3rd ode joined to the 1st
			"canon_9":   "!me.01.28",
			"aposticha": "~me.01.28.matins.aposticha.glory,common.and_now,tp.cheesefare_wed.matins.aposticha.theotokion",
		}},
		{2010, 1, 28, "vespers", "vespers.cheesefare", map[string]string{
			"readings":  "",
			"aposticha": "~tp.cheesefare_wed.vespers.aposticha.idiomelon",
		}},
		{2010, 1, 28, "compline", "compline.cheesefare.great", map[string]string{"canon": "*"}},
		{2010, 1, 28, "first_hour", "hours.lenten.first", nil},
		// The polyeleos moved from Friday to Thursday.
		{2010, 1, 29, "matins", "matins.vigil", map[string]string{
			"sedalny_1":      "~tp.cheesefare_thu.matins.sedalen.k2.1",
			"aposticha":      "~common.glory,me.01.30.gvespers.litiya.glory",
			"great_doxology": "",
			"canon_4_6":      "~me.01.30.matins.canon.3.ode.4.theotokion,tp.cheesefare_thu.canon.1.ode.4.1.troparion",
		}},
		{2010, 1, 30, "matins", "matins.cheesefare", map[string]string{"canon_1_3": "!me.01.30"}},
		// The Meeting on Thursday, its forefeast and afterfeast.
		{2018, 2, 1, "matins", "matins.forefeast", map[string]string{
			"canon_1_3": "~tp.cheesefare_wed.canon.3.ode.3.1.troparion",
			"canon_9":   "!tp.cheesefare_wed.canon.2.",
		}},
		{2018, 2, 1, "third_hour", "hours.cheesefare.third", map[string]string{"troparion": "me.02.01.troparion.2,common.glory,me.02.01.troparion.1,common.and_now"}},
		{2018, 2, 1, "compline", "compline.cheesefare.great.feast", map[string]string{
			"compline_triode": "~tp.cheesefare_wed.canon.2.ode.3.1.troparion", "canon": "", "kontakion": "me.02.01.kontakion.1"}},
		{2018, 2, 2, "matins", "matins.feast", map[string]string{
			"canon_9": "!tp.cheesefare", "praises": "~common.glory,tp.cheesefare_thu.matins.aposticha.idiomelon,common.and_now,me.02.02.matins.praises.now"}},
		{2018, 2, 2, "vespers", "vespers.vigil.feast", map[string]string{
			"triodion_reading": "", "aposticha": "~common.glory,tp.cheesefare_thu.vespers.aposticha.idiomelon,common.and_now"}},
		{2034, 2, 2, "first_hour", "hours.cheesefare.first", nil},
		// The saint of the service printed after the day's.
		{2034, 2, 3, "matins", "matins.afterfeast.appended_vigil", map[string]string{"canon_4_6": "!me.02.04.matins.canon.2."}},
		// The apodosis moved to Thursday.
		{2015, 2, 6, "matins", "matins.apodosis.weekday", map[string]string{
			"sedalen":   "~tp.cheesefare_thu.matins.sedalen.k2.1",
			"canon_4_6": "~tp.cheesefare_thu.canon.2.ode.4.katavasia",
		}},
	})

	// Every weekday of the week has its matins, vespers and compline, wherever
	// the Meeting falls (29 February: the Menaion of the corpus has no canon).
	for _, y := range []int{2010, 2012, 2015, 2018, 2031, 2034} {
		for d := calendar.MustJDate(y, 1, 20); d.Year() == y; d = d.AddDays(1) {
			day := calendar.NewDayContext(d)
			if day.PaschaOffset > -51 {
				break
			}
			if _, m, dd := d.Date(); day.PaschaOffset < -55 || m == time.February && dd == 29 {
				continue
			}
			for _, service := range []string{"matins", "vespers", "compline", "midnight_office"} {
				_, err := p.Plan(t.Context(), d, service, Params{Priest: true})
				if err != nil && !strings.Contains(err.Error(), "не совершается") {
					t.Errorf("%v %s: %v", d, service, err)
				}
			}
		}
	}
}

// The services moved from the Meatfare Saturday, Wednesday and Friday.
func TestTransfersBeforeLent(t *testing.T) {
	md := func(m time.Month, d int) calendar.MonthDay { return calendar.MonthDay{Month: m, Day: d} }
	for _, tc := range []struct {
		year       int
		month      time.Month
		day        int
		menaion    calendar.MonthDay
		departed   string
		paschaDays int
	}{
		{2031, 2, 2, md(2, 2), "", -57}, // the Meeting on the Meatfare Saturday
		{2031, 1, 26, md(1, 26), string(calendar.DepartedMeatfare), -64},
		{2015, 1, 31, md(2, 1), "", -58}, // its forefeast
		{2015, 2, 1, md(2, 1), string(calendar.DepartedMeatfare), -57},
		{2013, 2, 23, md(2, 24), "", -58}, // the Finding of the Head of the Forerunner
		{2010, 1, 29, md(1, 30), "", -52}, // the Three Hierarchs on Friday
		{2010, 1, 30, md(1, 29), "", -51},
	} {
		day := liturgicalDay(calendar.MustJDate(tc.year, tc.month, tc.day))
		if day.Menaion != tc.menaion || string(day.Departed) != tc.departed || day.PaschaOffset != tc.paschaDays {
			t.Errorf("%v: Menaion %v, departed %q, %d days", day.Date, day.Menaion, day.Departed, day.PaschaOffset)
		}
	}

	c := importedCorpus(t)
	p := &Planner{Rules: mustRules(t), Feasts: mustFeasts(t), Menaion: c}
	plan, err := p.Plan(t.Context(), calendar.MustJDate(2015, 1, 31), "matins", Params{Priest: true})
	if err != nil {
		t.Fatal(err)
	}
	if got := refs(plan.Slots["troparia"]); plan.Rule != "matins.forefeast" || !strings.Contains(got, "me.01.31.troparion.1") || !strings.Contains(got, "me.02.01.troparion.") {
		t.Errorf("the forefeast with Ss. Cyrus and John: %s, %s", plan.Rule, got)
	}
}

// The Sunday apodosis of the Nativity and of the Theophany, whose stichera
// are in the vespers of the eve.
func TestSundayApodosisOfEveFeasts(t *testing.T) {
	c := importedCorpus(t)
	for _, k := range []string{"vespers.lic.sticheron.1", "vespers.lic.sticheron.2", "vespers.lic.sticheron.3", "vespers.lic.glory", "vespers.aposticha.glory", "vespers.aposticha.now", "troparion"} {
		c.ids = append(c.ids, "ms.after_nativity."+k)
	}
	for _, tone := range []int{1, 7} { // the Sunday vespers of the Octoechos
		k := fmt.Sprintf("oc.%d.sun.gvespers.", tone)
		for n := 1; n <= 7; n++ {
			c.ids = append(c.ids, fmt.Sprintf("%slic.sticheron.%d", k, n))
		}
		c.ids = append(c.ids, k+"lic.dogmatikon", k+"aposticha.sticheron.1", k+"aposticha.sticheron.2")
	}
	p := &Planner{Rules: mustRules(t), Feasts: mustFeasts(t), Menaion: c}
	for d, want := range map[calendar.JDate]map[string]string{
		calendar.MustJDate(2012, 12, 31): {
			"lord_i_call":           "ev.nativity.lic.4,ch.vespers.lic.verse.28,ms.after_nativity.vespers.lic.sticheron.1",
			"lord_i_call_glory_now": "common.glory,ms.after_nativity.vespers.lic.glory,common.and_now,ev.nativity.lic.glory_now",
			"litiya":                "me.12.25.gvespers.litiya.sticheron.1",
			"aposticha":             "common.glory,ms.after_nativity.vespers.aposticha.glory,common.and_now,ms.after_nativity.vespers.aposticha.now",
			"troparia":              "ch.theotokos_rejoicex2,ms.after_nativity.troparion",
		},
		calendar.MustJDate(2013, 1, 14): {
			"lord_i_call":           "ev.theophany.lic.4",
			"lord_i_call_glory_now": "common.glory,ev.theophany.lic.glory_now,common.and_now,oc.1.sun.gvespers.lic.dogmatikon",
			"litiya":                "gc.theophany.litiya.glory,common.and_now,gc.theophany.litiya.now",
			"aposticha":             "common.glory_now,me.01.06.vespers.aposticha.glory_now",
			"troparia":              "ch.theotokos_rejoicex2,me.01.06.troparion.",
		},
	} {
		plan, err := p.Plan(t.Context(), d, "vespers", Params{Priest: true})
		if err != nil {
			t.Errorf("%v: %v", d, err)
			continue
		}
		for slot, w := range want {
			if got := refs(plan.Slots[slot]); !strings.Contains(got, w) {
				t.Errorf("%v %s:\n got %s\nwant %s", d, slot, got, w)
			}
		}
	}
}

// planCase: the rule and the slots of one service.
type planCase struct {
	year          int
	month         time.Month
	day           int
	service, rule string
	want          map[string]string // "*": something; "~x": contains x; "!x": does not
}

func checkPlans(t *testing.T, p *Planner, params Params, cases []planCase) {
	t.Helper()
	for _, tc := range cases {
		d := calendar.MustJDate(tc.year, tc.month, tc.day)
		plan, err := p.Plan(t.Context(), d, tc.service, params)
		if err != nil {
			t.Errorf("%v %s: %v", d, tc.service, err)
			continue
		}
		if plan.Rule != tc.rule {
			t.Errorf("%v %s: rule %s, want %s", d, tc.service, plan.Rule, tc.rule)
		}
		for slot, w := range tc.want {
			got, ok := refs(plan.Slots[slot]), false
			switch {
			case w == "*":
				ok = got != ""
			case strings.HasPrefix(w, "~"):
				ok = strings.Contains(got, w[1:])
			case strings.HasPrefix(w, "!"):
				ok = got != "" && !strings.Contains(got, w[1:])
			default:
				ok = got == w
			}
			if !ok {
				t.Errorf("%v %s %s:\n got %s\nwant %s", d, tc.service, slot, got, w)
			}
		}
	}
}
