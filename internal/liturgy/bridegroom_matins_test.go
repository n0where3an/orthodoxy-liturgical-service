package liturgy

import (
	"fmt"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

func TestBridegroomMatins(t *testing.T) {
	rules, feasts := mustRules(t), mustFeasts(t)
	for i, day := range []string{"great_mon", "great_tue", "great_wed"} {
		d := calendar.Pascha(2027).AddDays(i - 6)
		c := matinsCorpus(d, 1)
		prefix := "tp." + day + "."
		add := func(key string) { c.ids = append(c.ids, prefix+key) }
		for _, key := range []string{"kontakion", "ikos", "matins.synaxarion", "matins.exapostilarion", "matins.aposticha.glory_now"} {
			add(key)
		}
		for j := 1; j <= 3; j++ {
			add(fmt.Sprintf("matins.sedalen.%d", j))
		}
		if i == 2 {
			add("matins.praises.glory")
			add("matins.praises.now")
		} else {
			add("matins.praises.glory_now")
		}
		for j := 1; j <= []int{2, 2, 4}[i]; j++ {
			add(fmt.Sprintf("matins.praises.sticheron.%d", j))
		}
		for j := 1; j <= []int{3, 3, 4}[i]; j++ {
			add(fmt.Sprintf("matins.aposticha.sticheron.%d", j))
		}
		odes := []string{"189", "89", "389"}[i]
		for _, o := range odes {
			b := "canon.ode." + string(o) + "."
			add(b + "irmos")
			add(b + "troparion.1")
			add(b + "troparion.2")
		}
		g := Generator{DataDir: dataDir(), Planner: &Planner{Rules: rules, Feasts: feasts, Menaion: c}, Texts: fakeCorpus{}}
		for _, full := range []bool{false, true} {
			var buf strings.Builder
			pl, err := g.Generate(t.Context(), Request{Date: d, Service: "matins", Params: Params{Priest: true, Typikon: full, Standalone: full}, Lang: "cu", Mode: "laity"}, &buf)
			if err != nil {
				t.Fatalf("%s: %v", day, err)
			}
			if pl.Template != "bridegroom_matins" || pl.Slots["troparia"][0].Repeat != 3 || pl.Slots["exapostilaria"][0].Repeat != 3 {
				t.Fatalf("%s: wrong template or repetitions", day)
			}
			html := buf.String()
			if strings.Contains(html, "matins.synaxarion") != full || strings.Contains(html, "sl.dismissal.prefix.holy_week") != full || strings.Contains(html, "ch.matins.magnificat.") {
				t.Errorf("%s: wrong canon or dismissal", day)
			}
			if strings.Count(html, "BODY ch.canon.ode.") != len(odes) || strings.Count(html, "BODY "+prefix+"matins.praises.sticheron.") != 4 {
				t.Error(day, "incorrect ode or sticheron count")
			}
			if got := strings.Count(refs(pl.Slots["canon_8"]), "common.glory_to_thee_our_god"); full && got != 12 || !full && got != 2 {
				t.Errorf("%s: %d refrains", day, got)
			}
			order := []string{"tp.great_mon.troparion"}
			for j := 0; j < 3; j++ {
				s := fmt.Sprintf("%smatins.sedalen.%d", prefix, j+1)
				order = append(order, fmt.Sprintf("ps.kathisma.%d.3", 4+5*i+j), s, s)
			}
			order = append(order, "lect."+day+".matins.gospel.announce", "ch.psalm.50", "lit.litiya.save_o_god")
			if i != 1 {
				order = append(order, "ch.canon.ode."+odes[:1])
			}
			order = append(order, "sl.matins.exclamation.ode6", prefix+"kontakion", prefix+"ikos", "ch.canon.ode.8", "ir.ode.8.weekday.refrain", "ch.canon.ode.9", prefix+"matins.exapostilarion", prefix+"matins.praises.sticheron.1", "ch.matins.doxology.1", prefix+"matins.aposticha.sticheron.1")
			if i == 2 {
				order = append(order, "ch.matins.aposticha.verse.4")
			}
			order = append(order, prefix+"matins.aposticha.glory_now", "ch.matins.in_the_temple", "ch.gcompline.ephrem.3")
			for _, id := range order {
				_, rest, ok := strings.Cut(html, "BODY "+id)
				if !ok {
					t.Errorf("%s: missing or out of order %s", day, id)
					break
				}
				html = rest
			}
		}
	}
}
