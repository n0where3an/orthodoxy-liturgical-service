package liturgy

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

func TestPaschaAndBrightWeek(t *testing.T) {
	p := calendar.Pascha(2027)
	g := Generator{DataDir: dataDir(), Planner: &Planner{Rules: mustRules(t), Feasts: mustFeasts(t), Menaion: greatSaturdayCorpus(p.AddDays(-1))}, Texts: fakeCorpus{}}
	for day := 0; day <= 6; day++ {
		for _, service := range []string{"first_hour", "third_hour", "sixth_hour", "ninth_hour", "compline", "midnight_office", "matins", "vespers", "typika", "liturgy"} {
			t.Run(fmt.Sprintf("%d/%s", day, service), func(t *testing.T) {
				var buf bytes.Buffer
				plan, e := g.Generate(context.Background(), Request{Date: p.AddDays(day), Service: service, Params: Params{Priest: true}, Mode: "kliros", Lang: "cu"}, &buf)
				if e != nil {
					t.Fatal(e)
				}
				check := func(slot, ref string, want bool) {
					t.Helper()
					if got := refs(plan.Slots[slot]); strings.Contains(got, ref) != want {
						t.Errorf("%s: expected %s presence %v in %s", slot, ref, want, got)
					}
				}
				switch service {
				case "matins":
					check("homily", "tc.pascha.homily", day == 0)
					check("ode_1", "tc.pascha.ode.1.spring.1", day == 5)
					check("ode_9", "tc.pascha.magnify.12", true)
					check("praises", fmt.Sprintf("tc.pascha.praise.%d.4", day), true)
				case "vespers":
					check("gospel", "tc.pascha.eve.gospel", day == 0)
					check("lord_i_call", "tc.pascha.thomas.", day == 6)
					check("lord_i_call", "tc.pascha.eve.4.lic.7", day == 4)
				case "liturgy", "typika":
					week := -6
					if day == 0 {
						week = -7
					}
					for slot, key := range map[string]string{"apostles": "ap", "gospels": "gos"} {
						check(slot, fmt.Sprintf("lect.%s.%d.%d", key, week, day), true)
					}
					check("apostles", "lect.zach.ap.240", day == 5)
					check("gospels", "lect.zach.lk.54", day == 5)
					if service == "liturgy" {
						check("truly_meet", "tc.pascha.angel", true)
						// Чин артоса (Требник, гл. 7, 8).
						check("artos_blessing", "tr.artos.blessing", day == 0)
						check("artos_sprinkling", "tr.artos.sprinkling", day == 0)
						check("artos_breaking", "tr.artos.breaking", day == 6)
						// Пяток Светлой седмицы: малое освящение воды по Литургии.
						check("small_water", "sl.exclamation.blessed_is_our_god", day == 5)
						for _, ref := range []string{"sw.troparion.1<", "BODY sw.troparion.lady", "sw.litany.heirs", "INC lect.zach.jn.14…", "твори́мъ лїті́ю", "sw.dismissal"} {
							if strings.Contains(buf.String(), ref) != (day == 5) {
								t.Errorf("small water blessing: %q presence should be %v", ref, day == 5)
							}
						}
						if strings.Contains(buf.String(), "BODY ch.lit.we_have_seen") || !strings.Contains(buf.String(), "BODY tc.pascha.second_half") {
							t.Error("wrong liturgy opening or ending")
						}
					}
				default:
					if service == "midnight_office" && day == 0 {
						check("troparion", "tp.great_sat.troparion.glory", true)
						return
					}
					if plan.Template != "paschal_hours" || !strings.Contains(buf.String(), "BODY tc.pascha.in_tomb") {
						t.Error("missing Paschal hours")
					}
				}
			})
		}
	}
}

func TestPaschalMidnightTypikon(t *testing.T) {
	p := calendar.Pascha(2027)
	c := greatSaturdayCorpus(p.AddDays(-1))
	sections := map[string][]int{
		"canon_1_3": {1, 3},
		"canon_4_6": {4, 5, 6},
		"canon_7_9": {7, 8, 9},
	}
	for _, odes := range sections {
		for _, ode := range odes {
			for i := 1; i <= 10; i++ {
				c.ids = append(c.ids, fmt.Sprintf("ir.ode.%d.sunday.%d", ode, i))
			}
		}
	}
	planner := Planner{Rules: mustRules(t), Menaion: c}
	for _, typikon := range []bool{false, true} {
		plan, err := planner.Plan(context.Background(), p, "midnight_office", Params{Priest: true, Typikon: typikon})
		if err != nil {
			t.Fatal(err)
		}
		wantVerses := 0
		if typikon {
			wantVerses = 10
		}
		for slot, odes := range sections {
			s := refs(plan.Slots[slot])
			for _, ode := range odes {
				wantHymns := 2
				if typikon {
					wantHymns = 12
				} else if ode == 3 || ode == 6 {
					wantHymns = 3 // triodionCorpus supplies a third troparion for the Beatitudes.
				}
				hymns := strings.Count(s, fmt.Sprintf("tp.great_sat.canon.ode.%d.troparion.", ode))
				verses := strings.Count(s, fmt.Sprintf("ir.ode.%d.sunday.", ode))
				if hymns != wantHymns || verses != wantVerses {
					t.Errorf("typikon=%v ode %d: got %d hymns and %d verses, want %d and %d", typikon, ode, hymns, verses, wantHymns, wantVerses)
				}
			}
		}
	}
}

func TestThomasSunday(t *testing.T) {
	d := calendar.Pascha(2027).AddDays(7)
	c := midnightCorpus(d)
	c.ids = append(c.ids, complineCorpus(d).ids...)
	c.ids = append(c.ids, weekdayCorpus(d.AddDays(1), "vespers.lic.sticheron.1", "vespers.lic.sticheron.2", "vespers.lic.sticheron.3", "vespers.lic.glory").ids...)
	g := Generator{DataDir: dataDir(), Planner: &Planner{Rules: mustRules(t), Feasts: mustFeasts(t), Menaion: c}, Texts: fakeCorpus{}}
	for _, s := range []string{"matins", "first_hour", "third_hour", "sixth_hour", "ninth_hour", "liturgy", "typika", "midnight_office", "vespers", "compline"} {
		t.Run(s, func(t *testing.T) {
			var b bytes.Buffer
			p, e := g.Generate(context.Background(), Request{Date: d, Service: s, Params: Params{Priest: true}, Mode: "kliros", Lang: "cu"}, &b)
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
			switch s {
			case "matins":
				check("gospel", "lect.zach.mt.116")
				check("canon_1_3", thomas+"ode.1.troparion.3", paschal+"ode.3.irmos")
				check("canon_9", thomas+"ode.9.irmos", paschal+"ode.9.irmos")
				check("praises", thomas+"praise.glory", "oc.sun.praises.now")
				if len(p.Slots["magnificat"]) != 0 || p.Slots["after_gospel"][0].Repeat != 3 {
					t.Error("wrong matins order")
				}
			case "typika", "liturgy":
				check("apostles", "lect.ap.-6.0")
				check("gospels", "lect.gos.-6.0")
				slot := "beatitudes"
				if s == "liturgy" {
					slot = "antiphon_3"
					check("truly_meet", paschal+"angel")
					check("trisagion", "common.trisagion")
					check("kinonik", thomas+"kinonik")
					for _, id := range []string{"ch.lit.blessed_is_he", "ch.typika.blessed_be_the_name", risenTroparion} {
						if !strings.Contains(b.String(), "BODY "+id) {
							t.Errorf("missing %s", id)
						}
					}
					for _, id := range []string{"ch.lit.we_have_seen", paschal + "verse.1", paschal + "second_half"} {
						if strings.Contains(b.String(), "BODY "+id) {
							t.Errorf("unexpected %s", id)
						}
					}
				}
				check(slot, thomas+"ode.3.irmos", thomas+"ode.6.troparion.3")
			case "midnight_office":
				check("canon", "oc.1.sun.midnight")
				check("hypakoe", thomas+"17")
			case "vespers":
				check("lord_i_call", thomas+"praise.1", "me.04.27.vespers.lic.sticheron.3")
				check("troparia", "me.04.27.troparion.1", thomas+"17")
				check("prokeimenon_verse", paschal+"eve.0.prok.4")
			case "compline":
				check("canon", thomas+"compline.ode.1.irmos", "oc.1.sun.compline.canon.ode.3.irmos", thomas+"compline.ode.9.theotokion")
				check("troparia", thomas+"kontakion")
			default:
				check("troparion", thomas+"17")
				check("kontakion", thomas+"kontakion")
			}
			if !strings.Contains(b.String(), thomas) {
				t.Error("missing feast hymns")
			}
		})
	}
}

func TestThomasMatinsTypikon(t *testing.T) {
	d := calendar.Pascha(2026).AddDays(7)
	c := midnightCorpus(d)
	for _, o := range odeOrder {
		for i := 1; i <= 10; i++ {
			c.ids = append(c.ids, fmt.Sprintf("ir.ode.%d.sunday.%d", o, i))
		}
	}
	planner := Planner{Rules: mustRules(t), Feasts: mustFeasts(t), Menaion: c}
	p, err := planner.Plan(context.Background(), d, "matins", Params{Priest: true, Typikon: true})
	if err != nil {
		t.Fatal(err)
	}
	for slot, odes := range map[string][]int{"canon_1_3": {1, 3}, "canon_4_6": {4, 5, 6}, "canon_7_8": {7, 8}, "canon_9": {9}} {
		got := refs(p.Slots[slot])
		for _, o := range odes {
			h := fmt.Sprintf("ode.%d.", o)
			if strings.Count(got, thomas+h+"troparion.") != 12 || strings.Count(got, "ir."+h+"sunday.") != 10 || !strings.Contains(got, paschal+h+"irmos") {
				t.Errorf("ode %d: %s", o, got)
			}
		}
	}
}
