package liturgy

import (
	"context"
	"fmt"
	"reflect"
	"slices"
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
	t.Run("a service of the Menaion's appendix the next day", func(t *testing.T) {
		// St Cornelius of Pskov-Pechery (me.02.20p, great vespers) does not
		// displace the Presanctified, except in a church dedicated to him.
		d := lentDay(2, 3)
		c := lentVespersCorpus("w2_wed", []string{"lic.idiomelon.1", "lic.martyricon", "lic.prosomoion.1", "lic.prosomoion.2",
			"lic.prosomoion.3", "lic.glory_now"}, d.AddDays(1), 1)
		next := calendar.NewDayContext(d.AddDays(1))
		app := fmt.Sprintf("me.%02d.%02dp", int(next.Menaion.Month), next.Menaion.Day)
		c.ids = append(c.ids, app+".vespers.great", app+".gvespers.paremia.1", app+".troparion.1")
		p, err := planLent(t, c, d, "liturgy")
		if err != nil {
			t.Fatal(err)
		}
		if p.Rule != "liturgy.presanctified" {
			t.Errorf("rule %s", p.Rule)
		}
		temples, err := LoadTemples(dataDir())
		if err != nil {
			t.Fatal(err)
		}
		_, err = (&Planner{Rules: mustRules(t), Feasts: mustFeasts(t), Temples: temples, Menaion: c}).
			Plan(context.Background(), d, "liturgy", Params{Priest: true, Temple: app})
		if err == nil || !strings.Contains(err.Error(), "liturgy.presanctified.unsupported") {
			t.Errorf("temple %s: %v", app, err)
		}
	})
	t.Run("Wednesday of the 5th week", func(t *testing.T) {
		d := lentDay(5, 3)
		tp := "tp.w5_wed.vespers."
		keys := []string{"lic.idiomelon.1", "lic.martyricon", "lic.prosomoion.1", "lic.prosomoion.2", "lic.prosomoion.3",
			"lic.glory", "lic.now"}
		for i := 1; i <= 23; i++ {
			keys = append(keys, fmt.Sprintf("lic.andrew.%d", i), fmt.Sprintf("lic.andrew.%d.verse", i))
		}
		c := lentVespersCorpus("w5_wed", keys, d.AddDays(1), 1)
		p, err := planLent(t, c, d, "liturgy")
		if err != nil {
			t.Fatal(err)
		}
		if p.Rule != "liturgy.presanctified.w5_wed" {
			t.Fatalf("rule %s", p.Rule)
		}
		var want []string
		for i, st := range []string{"lic.idiomelon.1", "lic.idiomelon.1", "lic.martyricon", "lic.prosomoion.1",
			"lic.prosomoion.2", "lic.prosomoion.3"} {
			want = append(want, fmt.Sprintf("ch.vespers.lic.verse.%d", 12+i), tp+st)
		}
		for i := 1; i <= 23; i++ {
			want = append(want, fmt.Sprintf("%slic.andrew.%d.verse", tp, i), fmt.Sprintf("%slic.andrew.%d", tp, i))
		}
		check(t, p, map[string]string{
			"lord_i_call": strings.Join(want, ",") + ",common.glory," + tp + "lic.glory,common.and_now," + tp + "lic.now",
			"kathisma":    "ps.kathisma.7.1,ps.kathisma.7.2,ps.kathisma.7.3",
		})
		// Without St Andrew's stichera: an error, not a short service.
		c = lentVespersCorpus("w5_wed", keys[:7], d.AddDays(1), 1)
		if _, err := planLent(t, c, d, "liturgy"); err == nil || !strings.Contains(err.Error(), "St Andrew") {
			t.Errorf("%v", err)
		}
	})
}

func TestHolyWeekPresanctified(t *testing.T) {
	rules, feasts := mustRules(t), mustFeasts(t)
	for i, day := range []string{"great_mon", "great_tue", "great_wed"} {
		d := calendar.Pascha(2027).AddDays(i - 6)
		keys := []string{"lic.glory_now"}
		n := []int{6, 6, 10}[i]
		for j := 1; j <= n; j++ {
			keys = append(keys, fmt.Sprintf("lic.sticheron.%d", j))
		}
		c := lentVespersCorpus(day, keys, d, 1)
		g := Generator{DataDir: dataDir(), Planner: &Planner{Rules: rules, Feasts: feasts, Menaion: c}, Texts: fakeCorpus{}}
		for _, service := range []string{"vespers", "liturgy", "typika"} {
			var buf strings.Builder
			pl, err := g.Generate(t.Context(), Request{Date: d, Service: service, Params: Params{Priest: true}, Lang: "cu", Mode: "laity"}, &buf)
			if err != nil {
				t.Fatalf("%s %s: %v", day, service, err)
			}
			html := buf.String()
			if service == "typika" {
				if !strings.Contains(html, "tp."+day+".kontakion") || strings.Contains(html, "tp.great_wed.typika.forgive") != (i == 2) || strings.Contains(html, "sl.dismissal.daily") != (i != 2) {
					t.Errorf("%s: wrong typika ending", day)
				}
				continue
			}
			check(t, pl, map[string]string{"kathisma": "ps.kathisma.18.1,ps.kathisma.18.2,ps.kathisma.18.3"})
			prefix := "tp." + day + ".vespers."
			lic := refs(pl.Slots["lord_i_call"])
			if strings.Count(lic, prefix+"lic.sticheron.") != 10 || !strings.HasSuffix(lic, "common.glory_now,"+prefix+"lic.glory_now") || strings.Count(lic, prefix+"lic.sticheron.4") != []int{2, 2, 1}[i] {
				t.Error(day, lic)
			}
			for _, key := range []string{prefix + "reading.1.title", "sl.litp.light", prefix + "reading.2.title", "sl.litp.let_my_prayer.second", "lect." + day + ".vespers.gospel.announce", "BODY lect." + day + ".vespers.gospel<", "lit.augmented.let_us_say", "sl.dismissal.prefix.holy_week"} {
				_, after, ok := strings.Cut(html, key)
				if !ok {
					t.Errorf("%s %s: missing or out of order %s", day, service, key)
					break
				}
				html = after
			}
		}
	}
}

func TestSaturdayVespersUsesFridayReadings(t *testing.T) {
	for wk := 1; wk <= 6; wk++ {
		d := lentDay(wk, 5)
		id := fmt.Sprintf("w%d_fri", wk)
		keys := []string{"lic.idiomelon.1"}
		if wk == 1 || wk >= 5 {
			keys = append(keys, "lic.glory", "lic.now", "lic.glory_now")
			for i := 1; i <= map[int]int{1: 4, 5: 3, 6: 5}[wk]; i++ {
				keys = append(keys, "lic.own."+itoa(i))
			}
		}
		c := lentVespersCorpus(id, keys, d.AddDays(1), calendar.NewDayContext(d.AddDays(1)).Tone)
		friday, e := planLent(t, c, d, "liturgy")
		if e != nil {
			t.Fatal(e)
		}
		sat, e := planLent(t, c, d.AddDays(1), "vespers")
		if e != nil {
			t.Fatal(e)
		}
		if !reflect.DeepEqual(friday, sat) || !strings.Contains(refs(sat.Slots["reading_2"]), "tp."+id+".vespers.reading.2") {
			t.Errorf("week %d: %s", wk, refs(sat.Slots["reading_2"]))
		}
	}
}

// The polyeleos of a second (Russian) commemoration on a weekday of the
// Fast is not kept (St Alexis, 12 February; St Cyril, 14 February:
// Богослужебные указания, 25 и 27 февраля 2026): the Presanctified on the
// eve and the daily vespers are «рядовые»; a first service's polyeleos
// (24 February) still displaces them.
func TestLentSecondSign(t *testing.T) {
	d := lentDay(2, 3)
	next := calendar.NewDayContext(d.AddDays(1))
	md := fmt.Sprintf("%02d.%02d", int(next.Menaion.Month), next.Menaion.Day)
	for _, tc := range []struct {
		first, second, want string
	}{
		{"none", "polyeleos", "liturgy.presanctified"},
		{"none", "doxology", "liturgy.presanctified"},
		{"polyeleos", "", "liturgy.presanctified.unsupported"},
	} {
		c := lentVespersCorpus("w2_wed", []string{"lic.idiomelon.1", "lic.martyricon", "lic.prosomoion.1", "lic.prosomoion.2",
			"lic.prosomoion.3", "lic.glory_now"}, d.AddDays(1), 1)
		c.signs = map[string]string{"ty." + md + ".sign.1": tc.first}
		c.ids = append(c.ids, "ty."+md+".sign.1", "me."+md+".vespers.great", "me."+md+".gvespers.paremia.1")
		if tc.second != "" {
			c.signs["ty."+md+".sign.2"] = tc.second
			c.ids = append(c.ids, "ty."+md+".sign.2")
		}
		p, err := planLent(t, c, d, "liturgy")
		rule := ""
		if err != nil {
			rule = err.Error()
		} else {
			rule = p.Rule
		}
		if !strings.Contains(rule, tc.want) || tc.want == "liturgy.presanctified" && rule != tc.want {
			t.Errorf("%s/%s: %s, want %s", tc.first, tc.second, rule, tc.want)
		}
	}
}

// The afterfeast of the Meeting is not sung in the Fast: of the Menaion's
// «стихиры праздника г, и святаго г» (3–6 February) only the saint's; a
// «Слава» without a theotokion takes the minor theotokion of its tone, not
// the appendix's «Слава, и ныне» (5 February 2037).
func TestLentAfterfeastStichera(t *testing.T) {
	d := lentDay(2, 2)
	tp := "tp.w2_mon.vespers."
	c := lentVespersCorpus("w2_mon", []string{"lic.prosomoion.1", "lic.prosomoion.2", "lic.prosomoion.3",
		"aposticha.idiomelon", "aposticha.martyricon", "aposticha.glory_now"}, d, 1)
	day := calendar.NewDayContext(d)
	md := fmt.Sprintf("%02d.%02d", int(day.Menaion.Month), day.Menaion.Day)
	m := "me." + md + ".vespers."
	c.heads = map[string]string{}
	for n := 1; n <= 6; n++ {
		id := m + "lic.sticheron." + itoa(n)
		if n > 3 {
			c.ids = append(c.ids, id)
			c.heads[id] = "И҆́ны стїхи̑ры ст҃а́гѡ, гла́съ д҃."
		} else {
			c.heads[id] = "Стїхи̑ры пра́здника, гла́съ а҃. Подо́бенъ: Нбⷭ҇ныхъ чинѡ́въ:"
		}
	}
	c.ids = slices.DeleteFunc(c.ids, func(id string) bool { return id == m+"lic.theotokion" })
	app := "me." + md + "p.vespers.lic.glory_now"
	c.ids = append(c.ids, m+"lic.glory", app)
	c.tones[m+"lic.glory"], c.tones[app] = 8, 2
	p, err := planLent(t, c, d, "vespers")
	if err != nil {
		t.Fatal(err)
	}
	want := "ch.vespers.lic.verse.28," + m + "lic.sticheron.4,ch.vespers.lic.verse.29," + m + "lic.sticheron.5," +
		"ch.vespers.lic.verse.30," + m + "lic.sticheron.6,common.glory," + m + "lic.glory,common.and_now,oc.8.thu.vespers.aposticha.theotokion"
	if lic := refs(p.Slots["lord_i_call"]); !strings.HasSuffix(lic, want) || !strings.Contains(lic, tp+"lic.prosomoion.3") {
		t.Errorf("lord_i_call:\n got %s\nwant …%s", lic, want)
	}
}

// A parental Saturday displaces a saint without the polyeleos: the
// Presanctified on the Friday before is the ordinary one (1 April 2040: St
// Euthymius of Suzdal's doxology, his service with great vespers).
func TestPresanctifiedBeforeParentalSaturday(t *testing.T) {
	d := lentDay(4, 5)
	next := calendar.NewDayContext(d.AddDays(1))
	md := fmt.Sprintf("%02d.%02d", int(next.Menaion.Month), next.Menaion.Day)
	c := lentVespersCorpus("w4_fri", []string{"lic.idiomelon.1"}, d.AddDays(1), next.Tone)
	c.signs = map[string]string{"ty." + md + ".sign.1": "none", "ty." + md + ".sign.2": "doxology"}
	c.ids = append(c.ids, "ty."+md+".sign.1", "ty."+md+".sign.2", "me."+md+".vespers.great", "me."+md+".gvespers.paremia.1")
	p, err := planLent(t, c, d, "liturgy")
	if err != nil {
		t.Fatal(err)
	}
	if p.Rule != "liturgy.presanctified" {
		t.Errorf("rule %s", p.Rule)
	}
}

// Neither «Слава» nor a theotokion in the Menaion («аще есть пост, Слава, и
// ныне, бгородичен»: 4 February): the minor theotokion in the tone of the
// last sticheron; on Wednesday (Tuesday evening) the old choice stays.
func TestLentGloryNowLastTone(t *testing.T) {
	for _, tc := range []struct {
		weekday int
		eve     string
		want    bool
	}{{2, "w2_mon", true}, {3, "w2_tue", false}} {
		d := lentDay(2, tc.weekday)
		c := lentVespersCorpus(tc.eve, []string{"lic.prosomoion.1", "lic.prosomoion.2", "lic.prosomoion.3",
			"aposticha.idiomelon", "aposticha.martyricon", "aposticha.glory_now"}, d, 1)
		day := calendar.NewDayContext(d)
		m := fmt.Sprintf("me.%02d.%02d.vespers.", int(day.Menaion.Month), day.Menaion.Day)
		c.ids = slices.DeleteFunc(c.ids, func(id string) bool { return id == m+"lic.theotokion" })
		for n := 1; n <= 3; n++ {
			c.tones[m+"lic.sticheron."+itoa(n)] = 4
		}
		p, err := planLent(t, c, d, "vespers")
		if err != nil {
			if !tc.want && strings.Contains(err.Error(), "no theotokion for the lic") {
				continue // the old choice: the Octoechos's, not in this corpus
			}
			t.Fatal(err)
		}
		lic := refs(p.Slots["lord_i_call"])
		if got := strings.HasSuffix(lic, "common.glory_now,oc.4.thu.vespers.aposticha.theotokion"); got != tc.want {
			t.Errorf("%s: %s", tc.eve, lic)
		}
	}
}

// The vespers of Wednesday and Friday (Tuesday and Thursday evenings): «И
// ныне» the Menaion's cross-theotokion, its own or the theotokion headed
// «бгородичен, или крстобгородичен» (Богослужебные указания, 26 февраля
// 2026: «"Слава" – преподобного… "И ныне" – Крестобогородичен Минеи…
// "Агница Агнца"»). Not on Tuesday.
func TestLentCrossTheotokion(t *testing.T) {
	for _, tc := range []struct {
		weekday   int
		eve       string
		own, want bool
	}{{3, "w2_tue", true, true}, {5, "w2_thu", false, true}, {2, "w2_mon", true, false}} {
		d := lentDay(2, tc.weekday)
		c := lentVespersCorpus(tc.eve, []string{"lic.prosomoion.1", "lic.prosomoion.2", "lic.prosomoion.3",
			"aposticha.idiomelon", "aposticha.martyricon", "aposticha.glory_now"}, d, 1)
		day := calendar.NewDayContext(d)
		m := fmt.Sprintf("me.%02d.%02d.vespers.", int(day.Menaion.Month), day.Menaion.Day)
		c.ids = append(c.ids, m+"lic.glory")
		c.tones[m+"lic.glory"] = 8
		cross := m + "lic.theotokion"
		c.heads = map[string]string{cross: "И҆ ны́нѣ, бг҃оро́диченъ, и҆лѝ крⷭ҇тобг҃оро́диченъ. Подо́бенъ: Ѽ пресла́внагѡ чꙋдесѐ!"}
		if tc.own {
			cross = m + "lic.cross_theotokion"
			c.ids = append(c.ids, cross)
			c.heads = nil
		}
		p, err := planLent(t, c, d, "vespers")
		if err != nil {
			t.Fatal(err)
		}
		lic := refs(p.Slots["lord_i_call"])
		if got := strings.HasSuffix(lic, "common.glory,"+m+"lic.glory,common.and_now,"+cross); got != tc.want {
			t.Errorf("%s: %s", tc.eve, lic)
		}
	}
}
