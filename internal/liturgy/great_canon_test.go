package liturgy

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

func TestGreatCanonServices(t *testing.T) {
	rules, feasts := mustRules(t), mustFeasts(t)
	for _, offset := range []int{-47, -46, -45, -44, -17} {
		d := calendar.Pascha(2027).AddDays(offset)
		t.Run(d.String(), func(t *testing.T) {
			c, service := complineCorpus(d), "compline"
			prefix := "tp." + lentWeekday(offset) + "."
			if offset == -17 {
				c, service = matinsCorpus(d, 1), "matins"
				for _, s := range []string{"idiomelon", "martyricon", "theotokion"} {
					c.ids = append(c.ids, prefix+"matins.aposticha."+s)
				}
				for i := 1; i <= 30; i++ {
					c.ids = append(c.ids, fmt.Sprintf("%sgreat.beatitudes.%d", prefix, i))
				}
				for i := 1; i <= 3; i++ {
					c.ids = append(c.ids, fmt.Sprintf("%sgreat.sedalen.%d", prefix, i))
				}
			}
			prefix += "great."
			c.ids = append(c.ids, prefix+"kontakion")
			for o := 1; o <= 9; o++ {
				k := fmt.Sprintf("%sode.%d.", prefix, o)
				c.ids = append(c.ids, k+"004.now", k+"003.glory", k+"002.penitential", k+"001.irmos")
			}
			g := Generator{DataDir: dataDir(), Planner: &Planner{Rules: rules, Feasts: feasts, Menaion: c}, Texts: c}
			var buf bytes.Buffer
			_, err := g.Generate(context.Background(), Request{Date: d, Service: service, Lang: "cu", Mode: "kliros", Params: Params{Priest: true, Typikon: true}}, &buf)
			if err != nil {
				t.Fatal(err)
			}
			html := buf.String()
			order := []string{"ch.compline.psalm.69", prefix + "ode.1.001.irmos", "tp.w5_thu.great.refrain.mercy", prefix + "ode.1.002.penitential", prefix + "ode.6.004.now", prefix + "kontakion", prefix + "ode.7.001.irmos", prefix + "ode.9.004.now", prefix + "ode.9.001.irmos", "ch.gcompline.psalm.4", "ch.compline.psalm.69", "ch.gcompline.lord_of_hosts"}
			if offset == -17 {
				order = []string{"ps.kathisma.8.3", prefix + "life.1", "ch.psalm.50", prefix + "ode.1.001.irmos", prefix + "ode.3.004.now", prefix + "sedalen.3", prefix + "life.2", prefix + "ode.4.001.irmos", prefix + "kontakion", prefix + "ikos", prefix + "synaxarion", prefix + "beatitudes.30", prefix + "ode.7.001.irmos", "ch.matins.magnificat.1", prefix + "ode.9.001.irmos", "tp.w5_thu.matins.aposticha.idiomelon"}
				if strings.Contains(html, "BODY ps.kathisma.6.") || strings.Contains(html, "BODY ch.lit.it_is_truly_meet") {
					t.Error("ordinary weekday order leaked into matins")
				}
			} else {
				want := "a"
				if offset == -46 || offset == -44 {
					want = "b"
				}
				if !strings.Contains(html, "ch.gcompline.troparion."+want+".1") || strings.Contains(html, ".compline.canon.") {
					t.Error("wrong compline order")
				}
			}
			for _, ref := range order {
				_, tail, ok := strings.Cut(html, "BODY "+ref)
				if !ok {
					t.Fatalf("missing or misplaced %s", ref)
				}
				html = tail
			}
		})
	}
}
