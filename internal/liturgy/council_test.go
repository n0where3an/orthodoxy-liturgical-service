package liturgy

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

// The Sunday nearest to 16 July and to 11 October: after a Monday, Tuesday or
// Wednesday the one before, after a Thursday, Friday or Saturday the next.
func TestCouncilSundayOf(t *testing.T) {
	for y := 2000; y < 2040; y++ {
		for id, near := range map[string]calendar.JDate{"six": calendar.MustJDate(y, time.July, 16), "seventh": calendar.MustJDate(y, time.October, 11)} {
			shift := -int(near.Weekday())
			if near.Weekday() >= time.Thursday {
				shift += 7
			}
			want := near.AddDays(shift)
			for off := -10; off <= 10; off++ {
				d := near.AddDays(off)
				c := councilSundayOf(calendar.NewDayContext(d))
				if (c != nil) != (d == want) || c != nil && c.id != id {
					t.Errorf("%v: %v, want the Sunday %v", d, c, want)
				}
			}
		}
	}
}

func addCouncil(c mapCorpus, prefix string, canons int) mapCorpus {
	add := func(ids ...string) {
		for _, k := range ids {
			c.ids = append(c.ids, prefix+k)
		}
	}
	add("troparion.1", "kontakion.1", "matins.ikos.1", "gvespers.lic.glory", "gvespers.litiya.glory", "gvespers.aposticha.glory",
		"gvespers.loaves", "matins.sedalen.1", "matins.sedalen.theotokion", "matins.exapostilarion.1", "matins.exapostilarion.theotokion",
		"matins.great_doxology", "matins.praises.verse.3", "matins.praises.verse.4", "matins.praises.glory",
		"lit.prokeimenon", "lit.apostle", "lit.gospel", "lit.alleluia.verse.1", "lit.kinonik")
	for i := 1; i <= 6; i++ {
		add("gvespers.lic.sticheron." + itoa(i))
	}
	for i := 1; i <= 3; i++ {
		add("gvespers.paremia."+itoa(i), "gvespers.paremia."+itoa(i)+".title")
	}
	for i := 1; i <= 4; i++ {
		add("matins.praises.sticheron." + itoa(i))
	}
	for cn := 1; cn <= canons; cn++ {
		for _, o := range []int{1, 3, 4, 5, 6, 7, 8, 9} {
			b := fmt.Sprintf("matins.canon.%d.ode.%d.", cn, o)
			add(b+"irmos", b+"troparion.1", b+"troparion.2", b+"troparion.3", b+"theotokion")
		}
	}
	if c.tones == nil {
		c.tones = map[string]int{}
	}
	for k, tone := range map[string]int{"troparion.1": 8, "gvespers.lic.glory": 6, "gvespers.litiya.glory": 3, "gvespers.aposticha.glory": 4,
		"matins.praises.glory": 8, "lit.prokeimenon": 4} {
		c.tones[prefix+k] = tone
	}
	return c
}

func TestCouncilSundayServices(t *testing.T) {
	kat, err := LoadKatavasia(dataDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id, prefix string
		date       calendar.JDate
		canons     int
		octoechos  int    // troparia of the Sunday canons, theotokia included
		hour       string // the kontakion of the first and the third hour
	}{
		{"six", "me.07.16pn.", calendar.MustJDate(2000, time.July, 17), 2, 5, "oc oc"},
		{"seventh", "me.10.11pn.", calendar.MustJDate(2000, time.October, 9), 1, 7, "oc me"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			day := calendar.NewDayContext(tc.date)
			oc := "oc." + itoa(day.Tone) + ".sun."
			saint := fmt.Sprintf("me.%02d.%02d.", day.Menaion.Month, day.Menaion.Day)
			c := addCouncil(sundayMatinsCorpus(tc.date, nil, nil), tc.prefix, tc.canons)
			plan := func(service string) *Plan {
				t.Helper()
				p, err := (&Planner{Rules: mustRules(t), Feasts: mustFeasts(t), Katavasia: kat, Menaion: c}).
					Plan(context.Background(), tc.date, service, Params{Priest: true})
				if err != nil {
					t.Fatalf("%s: %v", service, err)
				}
				for slot, items := range p.Slots {
					if r := refs(items); strings.Contains(r, saint) {
						t.Errorf("%s %s: the saint of the date: %s", service, slot, r)
					}
				}
				return p
			}
			v := plan("vespers")
			if v.Rule != "vespers.sunday.council" {
				t.Errorf("vespers: rule %s", v.Rule)
			}
			lic := refs(v.Slots["lord_i_call"])
			if o, m := strings.Count(lic, oc), strings.Count(lic, tc.prefix); o != 4 || m != 6 {
				t.Errorf("«Господи, воззвах»: %d and %d", o, m)
			}
			check(t, v, map[string]string{
				"lord_i_call_glory_now": "common.glory," + tc.prefix + "gvespers.lic.glory,common.and_now," + oc + "gvespers.lic.dogmatikon",
				"litiya":                "common.glory," + tc.prefix + "gvespers.litiya.glory,common.and_now,me.bogor.3.aposticha",
				"troparia":              "ch.theotokos_rejoicex2," + tc.prefix + "troparion.1",
			})
			m := plan("matins")
			if m.Rule != "matins.sunday.council" {
				t.Errorf("matins: rule %s", m.Rule)
			}
			canon := refs(m.Slots["canon_1_3"])
			canon = canon[:strings.Index(canon, "ch.canon.ode.3")]
			th := strings.Count(canon, oc+"matins.canon.") - 1 // without the irmos
			if own := strings.Count(canon, tc.prefix); th != tc.octoechos || th+own+1 != 14 {
				t.Errorf("canon: %d and %d: %s", th, own, canon)
			}
			check(t, m, map[string]string{
				"sedalen":   oc + "kontakion," + oc + "matins.ikos," + tc.prefix + "matins.sedalen.1x2,common.glory_now," + tc.prefix + "matins.sedalen.theotokion",
				"kontakion": tc.prefix + "kontakion.1," + tc.prefix + "matins.ikos.1",
			})
			if pr := refs(m.Slots["praises"]); strings.Count(pr, oc) != 4 || strings.Count(pr, tc.prefix+"matins.praises.sticheron") != 4 ||
				!strings.HasSuffix(pr, "common.glory,"+tc.prefix+"matins.praises.glory,common.and_now,oc.sun.praises.now") {
				t.Errorf("praises: %s", pr)
			}
			for i, h := range []string{"first_hour", "third_hour"} {
				want := oc + "kontakion"
				if strings.Fields(tc.hour)[i] == "me" {
					want = tc.prefix + "kontakion.1"
				}
				check(t, plan(h), map[string]string{"kontakion": want, "troparion": tc.prefix + "troparion.1"})
			}
			l := plan("liturgy")
			check(t, l, map[string]string{
				"troparia": oc + "troparion," + tc.prefix + "troparion.1," + oc + "kontakion,common.glory," + tc.prefix + "kontakion.1,common.and_now,ch.kontakion.protection",
			})
			b := refs(l.Slots["antiphon_3"])
			if strings.Count(b, oc) != 6 || strings.Count(b, tc.prefix+"matins.canon.1.ode.3.") != 4 {
				t.Errorf("beatitudes: %s", b)
			}
		})
	}
	t.Run("not in the corpus: the saint of the date", func(t *testing.T) {
		d := calendar.MustJDate(2000, time.July, 17)
		p, err := planVespers(t, sundayCorpus(d, nil, "vespers.lic.sticheron.1"), d)
		if err != nil {
			t.Fatal(err)
		}
		if p.Rule != "vespers.sunday" || !strings.Contains(refs(p.Slots["lord_i_call"]), "me.07.17.") {
			t.Errorf("%s: %s", p.Rule, refs(p.Slots["lord_i_call"]))
		}
	})
}
