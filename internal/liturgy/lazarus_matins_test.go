package liturgy

import (
	"fmt"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

// The matins of Lazarus Saturday: «Бог Господь», the Triodion's two canons,
// the praises on 8, the great doxology.
func TestLazarusMatins(t *testing.T) {
	d := calendar.Pascha(2027).AddDays(-8)
	c := matinsCorpus(d, 1)
	tp := "tp.lazarus."
	for _, k := range []string{"troparion", "kontakion", "ikos", "matins.sedalen.k1", "matins.sedalen.k2", "matins.sedalen.1",
		"matins.sedalen.theotokion", "matins.exapostilarion.1", "matins.exapostilarion.theotokion", "matins.praises.verse.7",
		"matins.praises.verse.8", "matins.praises.glory", "matins.praises.theotokion"} {
		c.ids = append(c.ids, tp+k)
	}
	for n := 1; n <= 8; n++ {
		c.ids = append(c.ids, fmt.Sprintf("%smatins.praises.sticheron.%d", tp, n))
	}
	for o := 1; o <= 9; o++ {
		if o == 2 {
			continue
		}
		b, b2 := fmt.Sprintf("%scanon.ode.%d.", tp, o), fmt.Sprintf("%scanon2.ode.%d.", tp, o)
		c.ids = append(c.ids, b+"irmos", b+"katavasia", b+"troparion.1", b+"troparion.2", b2+"troparion.1", b2+"theotokion")
	}
	plan, err := planMatins(t, c, d)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Rule != "matins.triodion.lazarus" || plan.Template != "lazarus_matins" {
		t.Fatalf("rule %s, template %s", plan.Rule, plan.Template)
	}
	check(t, plan, map[string]string{
		"troparia":      tp + "troparionx3",
		"end_troparia":  tp + "troparion",
		"sedalen_k1":    tp + "matins.sedalen.k1,common.glory_now," + tp + "matins.sedalen.k1",
		"sedalen_k2":    tp + "matins.sedalen.k2,common.glory_now," + tp + "matins.sedalen.k2",
		"sedalen":       tp + "matins.sedalen.1,common.glory_now," + tp + "matins.sedalen.theotokion",
		"kontakion":     tp + "kontakion," + tp + "ikos",
		"exapostilaria": tp + "matins.exapostilarion.1x2,common.glory_now," + tp + "matins.exapostilarion.theotokion",
	})
	o1 := tp + "canon.ode.1."
	if c13 := refs(plan.Slots["canon_1_3"]); !strings.HasPrefix(c13, "ch.canon.ode.1,"+o1+"irmos,"+o1+"troparion.1,"+o1+"troparion.2,"+
		tp+"canon2.ode.1.troparion.1,common.and_now,"+tp+"canon2.ode.1.theotokion,ch.canon.katavasia,"+o1+"katavasia,ch.canon.ode.3,") ||
		strings.Contains(c13, "ode.2") {
		t.Errorf("canon 1-3 = %s", c13)
	}
	if c6 := refs(plan.Slots["canon_4_6"]); !strings.Contains(c6, tp+"canon.ode.6.irmosx2") {
		t.Errorf("canon 4-6 = %s", c6)
	}
	if c9 := refs(plan.Slots["canon_9"]); strings.Contains(c9, "more_honorable") || !strings.HasSuffix(c9, tp+"canon.ode.9.katavasia") {
		t.Errorf("canon 9 = %s", c9)
	}
	pr := refs(plan.Slots["praises"])
	if !strings.Contains(pr, tp+"matins.praises.verse.8,"+tp+"matins.praises.sticheron.8,common.glory,"+tp+"matins.praises.glory,common.and_now,"+
		tp+"matins.praises.theotokion") || strings.Count(pr, "sticheron") != 8 {
		t.Errorf("praises = %s", pr)
	}
}
