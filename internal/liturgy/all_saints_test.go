package liturgy

import (
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

func TestAllSaints(t *testing.T) {
	ids, tones := paschalTestCorpus(t)
	d := calendar.Pascha(2027).AddDays(56)
	c := sundayMatinsCorpus(d, nil, nil)
	c.tones = tones
	c.ids = append(c.ids, ids...)
	c.ids = append(c.ids, midnightCorpus(d).ids...)
	c.ids = append(c.ids, complineCorpus(d).ids...)
	for _, o := range odeOrder {
		for i := 1; i <= 11; i++ {
			c.ids = append(c.ids, fmt.Sprintf("ir.ode.%d.sunday.%d", o, i))
		}
	}
	g := Generator{DataDir: dataDir(), Planner: &Planner{Rules: mustRules(t), Feasts: mustFeasts(t), Menaion: c}, Texts: fakeCorpus{}}
	for _, svc := range strings.Fields("vespers compline midnight_office matins first_hour third_hour sixth_hour ninth_hour typika liturgy") {
		for _, full := range []bool{false, true} {
			p, err := g.Generate(t.Context(), Request{Date: d, Service: svc, Lang: "cu", Mode: "kliros", Params: Params{Priest: true, Typikon: full}}, io.Discard)
			if err != nil {
				t.Errorf("%s %v", svc, err)
				continue
			}
			if !strings.HasPrefix(p.Rule, "all_saints.") {
				t.Fatal(p.Rule)
			}
			check := func(slot, key string, n int) {
				t.Helper()
				if got := "," + refs(p.Slots[slot]) + ","; strings.Count(got, key) != n {
					t.Errorf("%s %s want %d %s in %s", svc, slot, n, key, got)
				}
			}
			switch svc {
			case "vespers":
				check("lord_i_call", "all_saints.lic.", 4)
				check("paremias", "all_saints.reading.", 6)
				check("litiya", "all_saints.litiya.", map[bool]int{true: 5}[full])
			case "matins":
				check("gospel", ",lect.zach.mt.116,", 1)
				check("canon_9", "all_saints.ode.9.", 6)
				check("praises", "all_saints.praise.", 3)
			case "liturgy", "typika":
				check("apostles", ",lect.ap.1.0,", 1)
				check("gospels", ",lect.gos.1.0,", 1)
			}
		}
	}
}
