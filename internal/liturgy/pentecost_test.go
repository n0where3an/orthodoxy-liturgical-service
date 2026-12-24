package liturgy

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

func TestPentecostServices(t *testing.T) {
	ids, tones := paschalTestCorpus(t)
	rules, feasts := mustRules(t), mustFeasts(t)
	for off := 48; off <= 55; off++ {
		t.Run(fmt.Sprintf("+%d", off), func(t *testing.T) {
			d := calendar.Pascha(2027).AddDays(off)
			c := complineCorpus(d, "vespers.lic.sticheron.1", "matins.sedalen.1")
			if off == 49 {
				c.ids = append(c.ids, midnightCorpus(d).ids...)
			}
			next := complineCorpus(d.AddDays(1), "vespers.lic.sticheron.1", "matins.canon.1.ode.1.troparion.1")
			c.ids = append(c.ids, next.ids...)
			c.ids = append(c.ids, ids...)
			c.tones = tones
			g := Generator{DataDir: dataDir(), Planner: &Planner{Rules: rules, Feasts: feasts, Menaion: c}, Texts: fakeCorpus{}}
			for _, svc := range strings.Fields("vespers compline midnight_office matins first_hour third_hour sixth_hour ninth_hour typika liturgy") {
				var buf bytes.Buffer
				p, e := g.Generate(t.Context(), Request{Date: d, Service: svc, Lang: "cu", Mode: "kliros", Params: Params{Priest: true, Typikon: true}}, &buf)
				if e != nil {
					t.Fatalf("%s: %v", svc, e)
				}
				has := func(slot, key string, want bool) {
					t.Helper()
					if got := refs(p.Slots[slot]); strings.Contains(got, key) != want {
						t.Errorf("%s %s: %s presence %v in %s", svc, slot, key, want, got)
					}
				}
				for slot, items := range p.Slots {
					for _, item := range items {
						if strings.HasPrefix(item.Ref, "tc.") || strings.HasPrefix(item.Ref, "tp.sat_trinity.") {
							if _, ok := tones[item.Ref]; !ok {
								t.Errorf("%s %s: missing %s", svc, slot, item.Ref)
							}
						}
					}
				}
				switch svc {
				case "vespers":
					has("memorial_3", "memorial.ode.9.troparion.4", off == 48)
					has("paremias", "pentecost.reading.3", off == 49)
					has("lord_i_call", "me.", off >= 51 && off <= 54)
					if off == 50 {
						text := buf.String()
						for _, id := range []string{"common.heavenly_king", "spirit.petition.6", "spirit.prayer.1", "spirit.prayer.2", "lit.augmented.let_us_say", "spirit.prayer.3", "spirit.prayer.4", "ch.vespers.vouchsafe", "spirit.prayer.5", "spirit.prayer.6", "spirit.prayer.7", "lit.evening.complete", "spirit.dismissal"} {
							_, after, found := strings.Cut(text, id)
							if !found {
								t.Fatalf("missing or misplaced %s", id)
							}
							text = after
						}
					}
					if off == 55 && strings.Contains(buf.String(), "sl.vespers.entrance_prayer") {
						t.Error("entrance at leave-taking")
					}
				case "matins":
					has("canon_1_3", "sat_trinity.canon.ode.2.irmos", off == 48)
					has("gospel", "pentecost.gospel", off == 49)
					has("canon_9", "pentecost.ode.9.second_irmos", off != 48 && off != 51 && off != 53)
					has("after_gospel", "resurrection_beheld", false)
				case "compline":
					has("canon", "spirit.compline.ode.9.", off == 50)
					has("transferred_saint", next.ids[len(next.ids)-1], off == 54 || off == 55)
				case "midnight_office":
					has("festal_kontakion", "tc.pentecost.kontakion", off == 50)
				case "liturgy", "typika":
					if off == 48 {
						has("apostles", "lect.zach.ap.163", true)
						has("gospels", "lect.zach.jn.21", true)
					} else {
						week := (off-1)/7 - 6
						has("apostles", fmt.Sprintf("lect.ap.%d.%d", week, off%7), true)
						has("gospels", fmt.Sprintf("lect.gos.%d.%d", week, off%7), true)
						if svc == "liturgy" {
							has("antiphon_3", "pentecost.antiphon.3.4", off == 49)
							has("trisagion", "lit.trisagion.baptized", off == 49)
							has("prokeimena", "spirit.prok", off == 50)
							has("truly_meet", "pentecost.ode.9.second_irmos", true)
							has("antiphon_3", "pentecost.ode.9.second.", off == 55)
						}
					}
				default:
					has("opening_prayers", "common.heavenly_king", off > 49)
					has("kontakion", "tc.pentecost.kontakion", off >= 49)
				}
			}
		})
	}
}
