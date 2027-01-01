package liturgy

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

// paschalSaintCorpus: a saint with great vespers (and, with litiya, a vigil)
// on the day d of the Pentecostarion.
func paschalSaintCorpus(d calendar.JDate, litiya bool) mapCorpus {
	day := calendar.NewDayContext(d)
	me := "me." + pad(int(day.Menaion.Month)) + "." + pad(day.Menaion.Day) + "."
	ids := []string{"troparion.1", "kontakion.1", "gvespers.lic.sticheron.1", "gvespers.lic.sticheron.2",
		"gvespers.lic.sticheron.3", "gvespers.lic.glory", "gvespers.aposticha.sticheron.1", "gvespers.aposticha.verse.2",
		"gvespers.aposticha.sticheron.2", "gvespers.aposticha.verse.3", "gvespers.aposticha.sticheron.3",
		"gvespers.aposticha.glory", "matins.k_sedalen.2.1", "matins.k_sedalen.p.1", "matins.magnification",
		"matins.prokeimenon", "matins.prokeimenon.verse", "matins.gospel", "matins.ps50.sticheron", "matins.sedalen.1",
		"matins.ikos.1", "matins.exapostilarion.1", "matins.praises.sticheron.1", "matins.praises.sticheron.2",
		"matins.praises.sticheron.3", "matins.praises.glory", "lit.prokeimenon", "lit.apostle", "lit.gospel",
		"lit.kinonik", "lit.alleluia.verse.1", "lit.beatitudes.1", "lit.beatitudes.2"}
	for n := 1; n <= 3; n++ {
		ids = append(ids, fmt.Sprintf("gvespers.paremia.%d", n), fmt.Sprintf("gvespers.paremia.%d.title", n))
	}
	for _, o := range odeOrder {
		ids = append(ids, fmt.Sprintf("matins.canon.1.ode.%d.troparion.1", o), fmt.Sprintf("matins.canon.1.ode.%d.troparion.2", o))
	}
	if litiya {
		ids = append(ids, "gvespers.litiya.sticheron.1", "gvespers.litiya.glory")
	}
	c := mapCorpus{tones: map[string]int{me + "troparion.1": 3, me + "matins.prokeimenon": 4, me + "lit.prokeimenon": 8}}
	for _, id := range ids {
		c.ids = append(c.ids, me+id)
	}
	return c
}

// withTriodion adds the Triodion's day (week) and the Sunday or feast of its
// week (feast) to c.
func withTriodion(c mapCorpus, week, feast string) mapCorpus {
	for _, k := range []string{"lic.1", "lic.2", "lic.3", "lic.end", "eve.1", "eve.2", "eve.3", "eve.4", "eve.5", "eve.end",
		"second", "aposticha.1", "aposticha.2", "aposticha.3", "aposticha.4", "aposticha.5", "aposticha.end",
		"praise.1", "praise.2", "praise.3", "praise.end", "session.1", "session.now"} {
		c.ids = append(c.ids, week+k)
	}
	for _, k := range []string{"kontakion", "ikos", "sedalen", "sedalen.1", "light", "light.1", "light.2", "exapostilarion",
		"prok", "verse", "alleluia.1", "alleluia.2", "joseph", "women", "17", "troparion"} {
		c.ids = append(c.ids, feast+k)
	}
	for _, o := range odeOrder {
		b := fmt.Sprintf("%sode.%d.", feast, o)
		c.ids = append(c.ids, b+"irmos", b+"katavasia")
		for i := 1; i <= 4; i++ {
			c.ids = append(c.ids, fmt.Sprintf("%stroparion.%d", b, i), fmt.Sprintf("%sfirst.%d", b, i), fmt.Sprintf("%ssecond.%d", b, i))
		}
	}
	return c
}

// A saint with the polyeleos or a vigil on a weekday of the Pentecostarion
// (Типикон, гл. 50; Богослужебные указания 2024–2026).
func TestPaschalSaintWeekday(t *testing.T) {
	for _, tc := range []struct {
		date   calendar.JDate
		litiya bool
		week   string // the Triodion's day
		feast  string // the Sunday of the week
	}{
		{calendar.Pascha(2027).AddDays(11), false, "tc.pascha.w2.thu.", "tc.pascha.thomas."},
		{calendar.Pascha(2027).AddDays(19), true, "tc.pascha.w3.fri.", "tc.pascha.myrrh."},
		{calendar.Pascha(2026).AddDays(26), false, "tc.pascha.w4.fri.", "tc.pascha.midfeast."},
	} {
		day := calendar.NewDayContext(tc.date)
		me := "me." + pad(int(day.Menaion.Month)) + "." + pad(day.Menaion.Day) + "."
		g := Generator{DataDir: dataDir(), Planner: &Planner{Rules: mustRules(t), Feasts: mustFeasts(t), Menaion: withTriodion(paschalSaintCorpus(tc.date, tc.litiya), tc.week, tc.feast)}, Texts: fakeCorpus{}}
		for _, s := range []string{"vespers", "matins", "first_hour", "third_hour", "liturgy", "compline"} {
			t.Run(fmt.Sprint(tc.date, s), func(t *testing.T) {
				var b bytes.Buffer
				p, e := g.Generate(context.Background(), Request{Date: tc.date, Service: s, Params: Params{Priest: true}, Mode: "kliros", Lang: "cu"}, &b)
				if s == "compline" {
					var ue *UnsupportedError
					if tc.litiya != errors.As(e, &ue) {
						t.Errorf("compline before a vigil: %v", e)
					}
					return
				}
				if e != nil {
					t.Fatal(e)
				}
				check := func(slot string, keys ...string) {
					t.Helper()
					got := refs(p.Slots[slot])
					for _, key := range keys {
						if !strings.Contains(got, key) {
							t.Errorf("%s missing %s in %s", slot, key, got)
						}
					}
				}
				if !strings.HasPrefix(p.Rule, "paschal_saint.") {
					t.Fatalf("rule %s", p.Rule)
				}
				switch s {
				case "vespers":
					check("lord_i_call", tc.week+"lic.3", me+"gvespers.lic.sticheron.3")
					check("lord_i_call_glory_now", me+"gvespers.lic.glory", tc.week+"lic.end")
					check("paremias", me+"gvespers.paremia.3")
					check("aposticha", me+"gvespers.aposticha.verse.3", me+"gvespers.aposticha.glory", tc.week+"eve.end")
					if tc.litiya {
						check("litiya", me+"gvespers.litiya.sticheron.1", tc.week+"aposticha.end")
					}
				case "matins":
					check("troparia", me+"troparion.1")
					check("sedalny_1", tc.week+"second")
					check("sedalny_2", me+"matins.k_sedalen.2.1", tc.week+"second")
					check("gospel", me+"matins.gospel")
					check("canon_1_3", tc.feast+"ode.1.", me+"matins.canon.1.ode.3.troparion.2", "tc.pascha.ode.3.irmos")
					check("sedalen", tc.feast+"kontakion", me+"matins.sedalen.1")
					check("kontakion", me+"kontakion.1", me+"matins.ikos.1")
					check("praises", tc.week+"aposticha.5", me+"matins.praises.sticheron.3", tc.week+"praise.end")
					check("magnificat", "common.more_honorable")
				case "liturgy":
					check("antiphon_3", tc.feast+"ode.", me+"lit.beatitudes.2")
					check("prokeimena", me+"lit.prokeimenon")
					check("apostles", me+"lit.apostle")
					check("gospels", me+"lit.gospel")
					check("kinonik", me+"lit.kinonik")
				case "first_hour":
					check("troparion", me+"troparion.1")
					check("kontakion", tc.feast+"kontakion")
				case "third_hour":
					check("kontakion", me+"kontakion.1")
				}
			})
		}
	}
}

// A saint with the polyeleos or a vigil on a Saturday of the Pentecostarion
// (Типикон, гл. 50, «О субботах Пятдесятницы»; Богослужебные указания
// 2020–2023).
func TestPaschalSaintSaturday(t *testing.T) {
	for _, tc := range []struct {
		date   calendar.JDate
		litiya bool
		week   string
		feast  string
	}{
		{calendar.Pascha(2027).AddDays(20), true, "tc.pascha.w3.sat.", "tc.pascha.myrrh."},
		{calendar.Pascha(2027).AddDays(27), false, "tc.pascha.w4.sat.", "tc.pascha.midfeast."},
	} {
		day := calendar.NewDayContext(tc.date)
		me := "me." + pad(int(day.Menaion.Month)) + "." + pad(day.Menaion.Day) + "."
		g := Generator{DataDir: dataDir(), Planner: &Planner{Rules: mustRules(t), Feasts: mustFeasts(t), Menaion: withTriodion(paschalSaintCorpus(tc.date, tc.litiya), tc.week, tc.feast)}, Texts: fakeCorpus{}}
		for _, s := range []string{"vespers", "matins", "first_hour", "liturgy", "compline"} {
			t.Run(fmt.Sprint(tc.date, s), func(t *testing.T) {
				var b bytes.Buffer
				p, e := g.Generate(context.Background(), Request{Date: tc.date, Service: s, Params: Params{Priest: true}, Mode: "kliros", Lang: "cu"}, &b)
				if s == "compline" {
					var ue *UnsupportedError
					if tc.litiya != errors.As(e, &ue) {
						t.Errorf("compline before a vigil: %v", e)
					}
					return
				}
				if e != nil {
					t.Fatal(e)
				}
				has := func(slot, key string, want bool) {
					t.Helper()
					if got := refs(p.Slots[slot]); strings.Contains(got, key) != want {
						t.Errorf("%s: %s presence %v in %s", slot, key, want, got)
					}
				}
				want := "paschal_saint_saturday."
				if s == "first_hour" {
					want = "paschal_saint."
				}
				if !strings.HasPrefix(p.Rule, want) {
					t.Fatalf("rule %s", p.Rule)
				}
				switch s {
				case "vespers":
					has("lord_i_call", tc.week+"lic.3", true)
					has("lord_i_call", me+"gvespers.lic.sticheron.3", true)
					has("lord_i_call_glory_now", me+"gvespers.lic.glory", true)
					has("lord_i_call_glory_now", "dogmatikon", true)
					has("paremias", me+"gvespers.paremia.3", true)
					has("aposticha", tc.week+"eve.5", true)
					has("aposticha", ".sun.gvespers.aposticha.verse.", true)
					has("aposticha", me+"gvespers.aposticha.glory", true)
					has("aposticha", tc.week+"eve.end", true)
					has("aposticha", me+"gvespers.aposticha.sticheron", false)
					has("troparia", "ch.theotokos_rejoice", tc.litiya)
				case "matins":
					has("sedalny_1", tc.week+"session.1", true)
					has("sedalny_2", me, false)
					has("sedalny_p", me+"matins.k_sedalen.2.1", true)
					has("sedalny_p", me+"matins.k_sedalen.p.1", true)
					has("sedalny_p", tc.week+"second", true)
					has("magnification", me+"matins.magnification", true)
					has("canon_1_3", me+"matins.canon.1.ode.3.troparion.2", true)
					has("praises", tc.week+"praise.3", true)
					has("praises", me+"matins.praises.sticheron.3", true)
					has("praises", tc.week+"aposticha.", false)
					has("praises", tc.week+"praise.end", true)
					has("magnificat", "common.more_honorable", true)
				case "liturgy":
					has("antiphon_3", me+"matins.canon.1.ode.6.troparion.2", true)
					has("antiphon_3", me+"lit.beatitudes", false)
					has("prokeimena", me+"lit.prokeimenon", true)
					has("kinonik", me+"lit.kinonik", true)
				case "first_hour":
					has("troparion", me+"troparion.1", true)
				}
			})
		}
	}
}

// A saint with the polyeleos or a vigil on Mid-Pentecost or its
// leave-taking (Типикон, 23 апреля, 5-я Маркова глава; 8 мая, 3-я;
// Богослужебные указания, 21 мая 2025).
func TestPaschalSaintMidfeast(t *testing.T) {
	const mf = "tc.pascha.midfeast."
	for _, tc := range []struct {
		date   calendar.JDate
		litiya bool
	}{
		{calendar.Pascha(2026).AddDays(24), true},
		{calendar.Pascha(2025).AddDays(31), false},
	} {
		day := calendar.NewDayContext(tc.date)
		me := "me." + pad(int(day.Menaion.Month)) + "." + pad(day.Menaion.Day) + "."
		c := withTriodion(paschalSaintCorpus(tc.date, tc.litiya), mf, mf)
		for _, k := range strings.Fields("first sedalen.now kinonik reading.1 reading.1.title reading.2 reading.2.title reading.3 reading.3.title") {
			c.ids = append(c.ids, mf+k)
		}
		g := Generator{DataDir: dataDir(), Planner: &Planner{Rules: mustRules(t), Feasts: mustFeasts(t), Menaion: c}, Texts: fakeCorpus{}}
		for _, s := range []string{"vespers", "matins", "first_hour", "third_hour", "liturgy", "compline"} {
			for _, full := range []bool{false, true} {
				t.Run(fmt.Sprint(tc.date, s, full), func(t *testing.T) {
					p, e := g.Generate(context.Background(), Request{Date: tc.date, Service: s, Params: Params{Priest: true, Typikon: full}, Mode: "kliros", Lang: "cu"}, &bytes.Buffer{})
					if s == "compline" {
						var ue *UnsupportedError
						if tc.litiya != errors.As(e, &ue) {
							t.Errorf("compline before a vigil: %v", e)
						}
						return
					}
					if e != nil {
						t.Fatal(e)
					}
					if !strings.HasPrefix(p.Rule, "midfeast_saint.") {
						t.Fatalf("rule %s", p.Rule)
					}
					has := func(slot, key string, want bool) {
						t.Helper()
						if got := refs(p.Slots[slot]); strings.Contains(got, key) != want {
							t.Errorf("%s: %s presence %v in %s", slot, key, want, got)
						}
					}
					switch s {
					case "vespers":
						has("lord_i_call", mf+"lic.3", true)
						has("lord_i_call", me+"gvespers.lic.sticheron.3", true)
						has("lord_i_call_glory_now", me+"gvespers.lic.glory", true)
						has("paremias", mf+"reading.3", tc.date == calendar.Pascha(2026).AddDays(24))
						has("paremias", me+"gvespers.paremia.3", true)
						has("aposticha", mf+"eve.4", true)
						has("aposticha", me+"gvespers.aposticha.glory", true)
						has("aposticha", mf+"eve.end", true)
						has("litiya", mf+"praise.end", tc.litiya)
						has("troparia", me+"troparion.1", true)
					case "matins":
						has("troparia", me+"troparion.1", true)
						has("sedalny_1", mf+"first", true)
						has("magnification", me+"matins.magnification", true)
						has("sedalny_p", me+"matins.k_sedalen.p.1", true)
						has("gospel", me+"matins.gospel", true)
						has("canon_1_3", mf+"ode.3.first.", true)
						has("canon_1_3", me+"matins.canon.1.ode.3.troparion.2", true)
						has("canon_1_3", mf+"ode.3.second.", true)
						has("canon_1_3", mf+"ode.3.katavasia", true)
						has("sedalen", me+"kontakion.1", true)
						has("sedalen", mf+"sedalen", true)
						has("kontakion", mf+"kontakion", true)
						has("magnificat", "common.more_honorable", false)
						has("exapostilaria", me+"matins.exapostilarion.1", true)
						has("praises", mf+"praise.3", true)
						has("praises", me+"matins.praises.sticheron.3", true)
					case "first_hour":
						has("troparion_first", mf+"troparion", true)
						has("troparion", me+"troparion.1", true)
						has("kontakion", mf+"kontakion", true)
					case "third_hour":
						has("kontakion", me+"kontakion.1", true)
					case "liturgy":
						has("antiphon_3", mf+"ode.", true)
						has("antiphon_3", me+"matins.canon.1.ode.6.troparion.2", true)
						has("troparia", me+"kontakion.1", true)
						has("prokeimena", me+"lit.prokeimenon", true)
						has("apostles", me+"lit.apostle", true)
						has("kinonik", me+"lit.kinonik", true)
					}
				})
			}
		}
	}
}
