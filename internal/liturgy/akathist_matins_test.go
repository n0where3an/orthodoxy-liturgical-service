package liturgy

import (
	"fmt"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

// The matins of the Akathist Saturday: «Бог Господь», the Akathist in four
// stations, the canons, the great doxology.
func TestAkathistSaturdayMatins(t *testing.T) {
	d := calendar.Pascha(2027).AddDays(-15)
	day := calendar.NewDayContext(d)
	c := matinsCorpus(d, 1)
	tp := "tp.sat_akathist."
	sun := fmt.Sprintf("oc.%d.sun.matins.canon.3.ode.", day.Tone)
	c.ids = append(c.ids, "tp.akathist.kontakion.1", tp+"troparion", tp+"matins.akathist.sedalen", tp+"matins.exapostilarion.1",
		tp+"matins.praises.sticheron.1", tp+"matins.praises.sticheron.2", tp+"matins.praises.sticheron.3", tp+"matins.praises.glory_now")
	for n := 1; n <= 12; n++ {
		c.ids = append(c.ids, fmt.Sprintf("%sakathist.ikos.%d", tp, n), fmt.Sprintf("%sakathist.kontakion.%d", tp, n+1))
	}
	for o := 1; o <= 9; o++ {
		if o == 2 {
			continue
		}
		b := fmt.Sprintf("%sakathist_canon.ode.%d.", tp, o)
		c.ids = append(c.ids, b+"troparion.1", b+"troparion.2", b+"katavasia",
			fmt.Sprintf("%s%d.irmos", sun, o), fmt.Sprintf("%s%d.troparion.1", sun, o))
		if o >= 6 {
			c.ids = append(c.ids, fmt.Sprintf("%scanon.1.ode.%d.1.troparion", tp, o), fmt.Sprintf("%scanon.1.ode.%d.2.theotokion", tp, o),
				fmt.Sprintf("%scanon.2.ode.%d.1.troparion", tp, o), fmt.Sprintf("%scanon.2.ode.%d.2.triadikon", tp, o),
				fmt.Sprintf("%scanon.2.ode.%d.3.theotokion", tp, o), fmt.Sprintf("%scanon.2.ode.%d.4.refrain", tp, o),
				fmt.Sprintf("%scanon.2.ode.%d.5.troparion", tp, o))
		}
	}
	plan, err := planMatins(t, c, d)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Rule != "matins.triodion.akathist" || plan.Template != "akathist_matins" {
		t.Fatalf("rule %s, template %s", plan.Rule, plan.Template)
	}
	check(t, plan, map[string]string{
		"troparia":     tp + "troparionx3",
		"end_troparia": tp + "troparion",
		"station_1": "tp.akathist.kontakion.1," + tp + "akathist.ikos.1," + tp + "akathist.kontakion.2," + tp + "akathist.ikos.2," +
			tp + "akathist.kontakion.3," + tp + "akathist.ikos.3," + tp + "akathist.kontakion.4,tp.akathist.kontakion.1",
		"station_4": "tp.akathist.kontakion.1," + tp + "akathist.ikos.10," + tp + "akathist.kontakion.11," + tp + "akathist.ikos.11," +
			tp + "akathist.kontakion.12," + tp + "akathist.ikos.12," + tp + "akathist.kontakion.13x3," + tp + "akathist.ikos.1,tp.akathist.kontakion.1",
		"sedalen":       tp + "matins.akathist.sedalen,common.glory_now," + tp + "matins.akathist.sedalen",
		"exapostilaria": tp + "matins.exapostilarion.1x2,common.glory_now," + tp + "matins.exapostilarion.1",
	})
	// Odes 1–5: the Theotokos's canon with its irmos, then the Akathist's;
	// the katavasia the Akathist's irmos; no 2nd ode.
	c13 := refs(plan.Slots["canon_1_3"])
	if !strings.HasPrefix(c13, "ch.canon.ode.1,"+sun+"1.irmos,"+sun+"1.troparion.1,"+tp+"akathist_canon.ode.1.troparion.1,") ||
		!strings.Contains(c13, "ch.canon.katavasia,"+tp+"akathist_canon.ode.1.katavasia") || strings.Contains(c13, "ode.2") {
		t.Errorf("canon 1-3 = %s", c13)
	}
	// Odes 6–9: the Akathist's with its irmos, the triodes, «Слава» and «И
	// ныне» of the last, then its refrain and troparion.
	c9 := refs(plan.Slots["canon_9"])
	want := "ch.canon.ode.9," + tp + "akathist_canon.ode.9.katavasia," + tp + "akathist_canon.ode.9.troparion.1," +
		tp + "akathist_canon.ode.9.troparion.2," + tp + "canon.1.ode.9.1.troparion," + tp + "canon.1.ode.9.2.theotokion," +
		tp + "canon.2.ode.9.1.troparion,common.glory," + tp + "canon.2.ode.9.2.triadikon,common.and_now," + tp + "canon.2.ode.9.3.theotokion," +
		tp + "canon.2.ode.9.4.refrain," + tp + "canon.2.ode.9.5.troparion,ch.canon.katavasia," + tp + "akathist_canon.ode.9.katavasia"
	if c9 != want {
		t.Errorf("canon 9 =\n%s\nwant\n%s", c9, want)
	}
	pr := refs(plan.Slots["praises"])
	if !strings.HasSuffix(pr, "common.glory_now,"+tp+"matins.praises.glory_now") || strings.Count(pr, tp+"matins.praises.sticheron.1") != 2 {
		t.Errorf("praises = %s", pr)
	}
}
