package liturgy

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

// lentDay: the date of a weekday of Great Lent of 2027 (week 1–6, weekday
// 1 = Monday … 5 = Friday).
func lentDay(week, weekday int) calendar.JDate {
	return calendar.Pascha(2027).AddDays(-48 + 7*(week-1) + weekday - 1)
}

// lentVespersCorpus: the Triodion's vespers of a weekday (tp.<id>.vespers.*)
// with the given keys, the prokeimena and readings, and the Menaion's
// stichera of me (its vespers) and of the Octoechos's Saturday vespers of
// tone.
func lentVespersCorpus(id string, keys []string, me calendar.JDate, tone int) mapCorpus {
	tp := "tp." + id + ".vespers."
	c := mapCorpus{tones: map[string]int{}}
	for _, k := range append(keys, "prokeimenon.1", "prokeimenon.1.verse", "prokeimenon.2", "prokeimenon.2.verse",
		"reading.1", "reading.1.title", "reading.2", "reading.2.title") {
		c.ids = append(c.ids, tp+k)
	}
	c.tones[tp+"prokeimenon.1"], c.tones[tp+"prokeimenon.2"] = 4, 6
	day := calendar.NewDayContext(me)
	m := fmt.Sprintf("me.%02d.%02d.", int(day.Menaion.Month), day.Menaion.Day)
	c.ids = append(c.ids, m+"troparion.1", m+"vespers.lic.theotokion")
	c.tones[m+"troparion.1"] = 4
	for n := 1; n <= 3; n++ {
		c.ids = append(c.ids, m+"vespers.lic.sticheron."+itoa(n))
	}
	oc := fmt.Sprintf("oc.%d.sat.vespers.", tone)
	for n := 1; n <= 6; n++ {
		c.ids = append(c.ids, oc+"lic.sticheron."+itoa(n))
	}
	for n := 1; n <= 3; n++ {
		c.ids = append(c.ids, oc+"aposticha.sticheron."+itoa(n))
	}
	c.ids = append(c.ids, oc+"lic.theotokion", oc+"aposticha.theotokion")
	return c
}

func planLent(t *testing.T, c mapCorpus, d calendar.JDate, service string) (*Plan, error) {
	t.Helper()
	return (&Planner{Rules: mustRules(t), Feasts: mustFeasts(t), Menaion: c}).
		Plan(context.Background(), d, service, Params{Priest: true})
}

func TestLentenVespers(t *testing.T) {
	// Monday evening of the 2nd week: the vespers of Tuesday.
	d := lentDay(2, 2)
	tp := "tp.w2_mon.vespers."
	c := lentVespersCorpus("w2_mon", []string{"lic.prosomoion.1", "lic.prosomoion.2", "lic.prosomoion.3", "lic.glory_now",
		"aposticha.idiomelon", "aposticha.martyricon", "aposticha.glory_now"}, d, 1)
	p, err := planLent(t, c, d, "vespers")
	if err != nil {
		t.Fatal(err)
	}
	if p.Rule != "vespers.lenten_weekday" || p.Template != "lenten_vespers" {
		t.Fatalf("rule %s, template %s", p.Rule, p.Template)
	}
	day := calendar.NewDayContext(d)
	m := fmt.Sprintf("me.%02d.%02d.vespers.", int(day.Menaion.Month), day.Menaion.Day)
	check(t, p, map[string]string{
		"kathisma": "ps.kathisma.18.1,ps.kathisma.18.2,ps.kathisma.18.3",
		"aposticha": tp + "aposticha.idiomelon,ch.vespers.aposticha.verse.2," + tp + "aposticha.idiomelon,ch.vespers.aposticha.verse.3," +
			tp + "aposticha.martyricon,common.glory_now," + tp + "aposticha.glory_now",
	})
	lic := refs(p.Slots["lord_i_call"])
	want := "ch.vespers.lic.verse.25," + tp + "lic.prosomoion.1,ch.vespers.lic.verse.26," + tp + "lic.prosomoion.2," +
		"ch.vespers.lic.verse.27," + tp + "lic.prosomoion.3,ch.vespers.lic.verse.28," + m + "lic.sticheron.1," +
		"ch.vespers.lic.verse.29," + m + "lic.sticheron.2,ch.vespers.lic.verse.30," + m + "lic.sticheron.3," +
		"common.glory_now," + tp + "lic.glory_now"
	if !strings.HasSuffix(lic, want) {
		t.Errorf("lord_i_call:\n got %s\nwant …%s", lic, want)
	}
	r := refs(p.Slots["readings"])
	if !strings.HasPrefix(r, "lit.wisdom,"+tp+"reading.1.title,lit.let_us_attend,"+tp+"reading.1,lit.let_us_attend,") ||
		!strings.HasSuffix(r, "lit.wisdom,"+tp+"reading.2.title,lit.let_us_attend,"+tp+"reading.2") ||
		!strings.Contains(r, tp+"prokeimenon.2.verse") {
		t.Errorf("readings: %s", r)
	}

	// Tuesday evening of the 5th week: the 19th kathisma.
	d5 := lentDay(5, 3)
	c5 := lentVespersCorpus("w5_tue", []string{"lic.prosomoion.1", "lic.prosomoion.2", "lic.prosomoion.3", "lic.glory_now",
		"aposticha.idiomelon", "aposticha.idiomelon.2", "aposticha.martyricon", "aposticha.glory_now"}, d5, 1)
	p, err = planLent(t, c5, d5, "vespers")
	if err != nil {
		t.Fatal(err)
	}
	tp5 := "tp.w5_tue.vespers."
	check(t, p, map[string]string{
		"kathisma": "ps.kathisma.19.1,ps.kathisma.19.2,ps.kathisma.19.3",
		"aposticha": tp5 + "aposticha.idiomelon,ch.vespers.aposticha.verse.2," + tp5 + "aposticha.idiomelon.2,ch.vespers.aposticha.verse.3," +
			tp5 + "aposticha.martyricon,common.glory_now," + tp5 + "aposticha.glory_now",
	})

	// Wednesday evening: joined with the Presanctified.
	if _, err := planLent(t, c, lentDay(2, 4), "vespers"); err == nil || !strings.Contains(err.Error(), "vespers.lenten_presanctified") {
		t.Errorf("Thursday's vespers: %v", err)
	}
}

func TestPresanctified(t *testing.T) {
	t.Run("Wednesday", func(t *testing.T) {
		d := lentDay(2, 3)
		tp := "tp.w2_wed.vespers."
		c := lentVespersCorpus("w2_wed", []string{"lic.idiomelon.1", "lic.martyricon", "lic.prosomoion.1", "lic.prosomoion.2",
			"lic.prosomoion.3", "lic.glory_now"}, d.AddDays(1), 1)
		p, err := planLent(t, c, d, "liturgy")
		if err != nil {
			t.Fatal(err)
		}
		if p.Rule != "liturgy.presanctified" || p.Template != "presanctified" {
			t.Fatalf("rule %s, template %s", p.Rule, p.Template)
		}
		next := calendar.NewDayContext(d.AddDays(1))
		m := fmt.Sprintf("me.%02d.%02d.vespers.", int(next.Menaion.Month), next.Menaion.Day)
		var want []string
		for i, st := range []string{tp + "lic.idiomelon.1", tp + "lic.idiomelon.1", tp + "lic.martyricon", tp + "lic.prosomoion.1",
			tp + "lic.prosomoion.2", tp + "lic.prosomoion.3", m + "lic.sticheron.1", m + "lic.sticheron.1", m + "lic.sticheron.2",
			m + "lic.sticheron.3"} {
			want = append(want, fmt.Sprintf("ch.vespers.lic.verse.%d", 21+i), st)
		}
		check(t, p, map[string]string{
			"lord_i_call":   strings.Join(want, ",") + ",common.glory_now," + tp + "lic.glory_now",
			"kathisma":      "ps.kathisma.18.1,ps.kathisma.18.2,ps.kathisma.18.3",
			"illumined":     "",
			"theodore":      "",
			"reading_2":     tp + "reading.2.title,lit.let_us_attend," + tp + "reading.2",
			"prokeimenon_1": refs(prokeimenonBlock(4, tp+"prokeimenon.1", tp+"prokeimenon.1.verse")),
		})
	})
	t.Run("Wednesday, Menaion glory", func(t *testing.T) {
		// «Слава» of the saint, a samoglasen: «И ныне» – the minor theotokion
		// of its tone, not the Menaion's prosomoion (Богослужебные указания,
		// 12 February 2026).
		d := lentDay(2, 3)
		c := lentVespersCorpus("w2_wed", []string{"lic.idiomelon.1", "lic.martyricon", "lic.prosomoion.1", "lic.prosomoion.2",
			"lic.prosomoion.3"}, d.AddDays(1), 1)
		next := calendar.NewDayContext(d.AddDays(1))
		m := fmt.Sprintf("me.%02d.%02d.vespers.", int(next.Menaion.Month), next.Menaion.Day)
		c.ids = append(c.ids, m+"lic.glory")
		c.tones[m+"lic.glory"] = 2
		c.heads = map[string]string{m + "lic.theotokion": "И҆ ны́нѣ, бг҃оро́диченъ, и҆лѝ крⷭ҇тобг҃оро́диченъ. Подо́бенъ: Є҆гда̀ ѿ дре́ва:"}
		p, err := planLent(t, c, d, "liturgy")
		if err != nil {
			t.Fatal(err)
		}
		lic := refs(p.Slots["lord_i_call"])
		want := "common.glory," + m + "lic.glory,common.and_now,oc.2.thu.vespers.aposticha.theotokion"
		if !strings.HasSuffix(lic, want) {
			t.Errorf("«Слава, и ныне»: %s\nwant suffix %s", lic, want)
		}
		// Without a prosomoion heading the Menaion's own theotokion stays.
		c.heads = nil
		if p, err = planLent(t, c, d, "liturgy"); err != nil {
			t.Fatal(err)
		}
		if lic := refs(p.Slots["lord_i_call"]); !strings.HasSuffix(lic, "common.and_now,"+m+"lic.theotokion") {
			t.Errorf("«Слава, и ныне»: %s", lic)
		}
	})
	t.Run("Friday", func(t *testing.T) {
		d := lentDay(2, 5)
		tp := "tp.w2_fri.vespers."
		tone := calendar.NewDayContext(d.AddDays(1)).Tone
		c := lentVespersCorpus("w2_fri", []string{"lic.idiomelon.1"}, d.AddDays(1), tone)
		p, err := planLent(t, c, d, "liturgy")
		if err != nil {
			t.Fatal(err)
		}
		oc := fmt.Sprintf("oc.%d.sat.vespers.", tone)
		lic := refs(p.Slots["lord_i_call"])
		mid := "ch.vespers.lic.verse.23," + oc + "lic.sticheron.1,ch.vespers.lic.verse.24," + oc + "lic.sticheron.2," +
			"ch.vespers.lic.verse.25," + oc + "lic.sticheron.3,ch.vespers.lic.verse.26," + oc + "lic.sticheron.4,"
		end := ",common.glory," + oc + "aposticha.sticheron.2,common.and_now," + oc + "lic.theotokion"
		if !strings.HasPrefix(lic, "ch.vespers.lic.verse.21,"+tp+"lic.idiomelon.1,ch.vespers.lic.verse.22,"+tp+"lic.idiomelon.1,"+mid) ||
			!strings.HasSuffix(lic, end) {
			t.Errorf("lord_i_call: %s", lic)
		}
	})
	t.Run("from the Wednesday of the 4th week: the illumined", func(t *testing.T) {
		// 2027: that Wednesday is the Annunciation; its Friday.
		d := lentDay(4, 5)
		c := lentVespersCorpus("w4_fri", []string{"lic.idiomelon.1"}, d.AddDays(1), calendar.NewDayContext(d.AddDays(1)).Tone)
		p, err := planLent(t, c, d, "liturgy")
		if err != nil {
			t.Fatal(err)
		}
		if refs(p.Slots["illumined"]) == "" {
			t.Error("no litany of the illumined")
		}
	})
	t.Run("St Theodore", func(t *testing.T) {
		d := lentDay(1, 5)
		tone := calendar.NewDayContext(d.AddDays(1)).Tone
		c := lentVespersCorpus("w1_fri", []string{"lic.idiomelon.1", "lic.own.1", "lic.own.2", "lic.own.3", "lic.own.4", "lic.glory"},
			d.AddDays(1), tone)
		p, err := planLent(t, c, d, "liturgy")
		if err != nil {
			t.Fatal(err)
		}
		tp := "tp.w1_fri.vespers."
		lic := refs(p.Slots["lord_i_call"])
		if refs(p.Slots["theodore"]) == "" || !strings.Contains(lic, tp+"lic.own.4,common.glory,"+tp+"lic.glory,common.and_now,") {
			t.Errorf("theodore %q, lord_i_call %s", refs(p.Slots["theodore"]), lic)
		}
	})
	t.Run("Wednesday of the 5th week", func(t *testing.T) {
		d := lentDay(5, 3)
		c := lentVespersCorpus("w5_wed", []string{"lic.idiomelon.1"}, d.AddDays(1), 1)
		if _, err := planLent(t, c, d, "liturgy"); err == nil || !strings.Contains(err.Error(), "liturgy.presanctified.unsupported") {
			t.Errorf("%v", err)
		}
	})
}
