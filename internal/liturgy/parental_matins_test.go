package liturgy

import (
	"fmt"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

// parentalCorpus: the fake corpus of a parental Saturday's matins — the
// Menaion's canon, the Saturday Octoechos of the departed, the Sunday
// canon of the Theotokos, the Triodion's units of the day and of the
// meatfare and 2nd Lenten Saturdays.
func parentalCorpus(d calendar.JDate, triodion string) mapCorpus {
	day := calendar.NewDayContext(d)
	c := matinsCorpus(d, 1)
	oc := fmt.Sprintf("oc.%d.sat.matins.", day.Tone)
	sun := fmt.Sprintf("oc.%d.sun.matins.", day.Tone)
	c.ids = append(c.ids, oc+"sedalen.1.3", oc+"sedalen.1.verse.3",
		oc+"praises.sticheron.1", oc+"praises.sticheron.2", oc+"praises.sticheron.3", oc+"praises.departed", oc+"praises.theotokion",
		oc+"aposticha.sticheron.4", oc+"aposticha.verse.2", oc+"aposticha.verse.3", oc+"aposticha.verse.4")
	for o := 1; o <= 9; o++ {
		b := fmt.Sprintf("%scanon.3.ode.%d.", sun, o)
		c.ids = append(c.ids, b+"irmos", b+"troparion.1", b+"troparion.2", b+"troparion.3")
	}
	tp := "tp." + triodion + "."
	c.ids = append(c.ids, tp+"kontakion")
	switch triodion {
	case "sat_meatfare":
		c.ids = append(c.ids, tp+"troparion", tp+"theotokion", tp+"ikos",
			tp+"matins.sedalen.1", tp+"matins.sedalen.2",
			tp+"matins.departed.sedalen", tp+"matins.departed.sedalen.theotokion",
			tp+"matins.exapostilarion.1", tp+"matins.exapostilarion.3", tp+"matins.exapostilarion.theotokion",
			tp+"matins.praises.sticheron.1", tp+"matins.praises.sticheron.2", tp+"matins.praises.sticheron.3",
			tp+"matins.praises.sticheron.4", tp+"matins.praises.glory", tp+"matins.praises.theotokion",
			tp+"matins.aposticha.glory", tp+"matins.aposticha.theotokion")
		for o := 1; o <= 9; o++ {
			b := fmt.Sprintf("%scanon.ode.%d.", tp, o)
			c.ids = append(c.ids, b+"irmos", b+"troparion.1", b+"troparion.2", b+"glory", b+"theotokion", b+"katavasia")
		}
	default:
		for o := 6; o <= 9; o++ {
			b := fmt.Sprintf("%scanon.ode.%d.", tp, o)
			c.ids = append(c.ids, b+"irmos", b+"troparion.1", b+"troparion.2", b+"theotokion")
		}
	}
	return c
}

func TestParentalSaturdayMatins(t *testing.T) {
	pascha := calendar.Pascha(2027)
	for _, tc := range []struct {
		offset int
		day    string
		want   map[string]string
	}{
		{-57, "sat_meatfare", map[string]string{
			"alleluia": "lit.alleluia.tone.8,tp.sat_meatfare.lit.alleluia.verse.1,common.alleluia.thrice," +
				"tp.sat_meatfare.lit.alleluia.verse.2,common.alleluia.thrice,tp.sat_meatfare.lit.prokeimenon,common.alleluia.thrice",
			"troparia":     "tp.sat_meatfare.troparionx2,common.glory_now,tp.sat_meatfare.theotokion",
			"end_troparia": "tp.sat_meatfare.troparion,common.glory_now,tp.sat_meatfare.theotokion",
			"sedalen":      "tp.sat_meatfare.matins.sedalen.1,common.glory_now,tp.sat_meatfare.matins.sedalen.2",
			"departed_sedalen": "tp.sat_meatfare.matins.departed.sedalen,common.glory_now," +
				"tp.sat_meatfare.matins.departed.sedalen.theotokion",
			"kontakion": "tp.sat_meatfare.kontakion,tp.sat_meatfare.ikos",
			"exapostilaria": "tp.sat_meatfare.matins.exapostilarion.1,common.glory,tp.sat_meatfare.matins.exapostilarion.3," +
				"common.and_now,tp.sat_meatfare.matins.exapostilarion.theotokion",
		}},
		{-36, "sat_lent2", map[string]string{
			"alleluia": "lit.alleluia.tone.2,tp.sat_meatfare.lit.alleluia.verse.1,common.alleluia.thrice," +
				"tp.sat_meatfare.lit.alleluia.verse.2,common.alleluia.thrice,tp.sat_meatfare.lit.prokeimenon,common.alleluia.thrice",
			"troparia": "tp.sat_lent2.matins.troparionx2,common.glory,tp.sat_lent2.matins.troparion.glory," +
				"common.and_now,tp.sat_lent2.matins.troparion.theotokion",
			"kontakion": "tp.sat_meatfare.kontakion,tp.sat_meatfare.ikos",
			"exapostilaria": "tp.sat_lent2.matins.exapostilarion.1,common.glory,tp.sat_lent2.matins.exapostilarion.2," +
				"common.and_now,tp.sat_lent2.matins.exapostilarion.theotokion",
		}},
	} {
		d := pascha.AddDays(tc.offset)
		day := calendar.NewDayContext(d)
		plan, err := planMatins(t, parentalCorpus(d, tc.day), d)
		if err != nil {
			t.Fatalf("%s: %v", tc.day, err)
		}
		if plan.Rule != "matins.triodion.parental" || plan.Template != "parental_matins" {
			t.Fatalf("%s: rule %s, template %s", tc.day, plan.Rule, plan.Template)
		}
		check(t, plan, tc.want)
		oc := fmt.Sprintf("oc.%d.sat.matins.", day.Tone)
		// Kathisma 16: the martyrs' two, the departed one, the theotokion.
		if got, want := refs(plan.Slots["sedalny_1"]), oc+"sedalen.1.1,"+oc+"sedalen.1.verse.2,"+oc+"sedalen.1.2,"+
			oc+"sedalen.1.verse.3,"+oc+"sedalen.1.3,common.glory_now,"+oc+"sedalen.1.theotokion"; got != want {
			t.Errorf("%s: sedalny_1 = %s, want %s", tc.day, got, want)
		}
		// «Благословен еси, Господи» before each of the six, «Аллилуиа» thrice.
		ev := refs(plan.Slots["evlogitaria"])
		if strings.Count(ev, "tp.sat_meatfare.matins.evlogitaria.refrain") != 6 || !strings.HasSuffix(ev, "common.alleluia_glory_to_theex3") {
			t.Errorf("%s: evlogitaria = %s", tc.day, ev)
		}
		// The aposticha: the Octoechos's four with the verses of the departed.
		ap := refs(plan.Slots["aposticha"])
		if !strings.HasPrefix(ap, oc+"aposticha.sticheron.1,"+oc+"aposticha.verse.2,"+oc+"aposticha.sticheron.2,") {
			t.Errorf("%s: aposticha = %s", tc.day, ap)
		}
		c13 := refs(plan.Slots["canon_1_3"])
		c69 := refs(plan.Slots["canon_7_8"]) + refs(plan.Slots["canon_4_6"])
		pr := refs(plan.Slots["praises"])
		switch tc.day {
		case "sat_meatfare":
			// The 2nd ode is the Triodion's; the katavasia the Triodion's.
			if !strings.Contains(c13, "ch.canon.ode.2,tp.sat_meatfare.canon.ode.2.irmos") ||
				!strings.Contains(c13, "ch.canon.katavasia,tp.sat_meatfare.canon.ode.3.katavasia") {
				t.Errorf("meatfare canon 1-3 = %s", c13)
			}
			if !strings.HasSuffix(ap, "common.glory,tp.sat_meatfare.matins.aposticha.glory,common.and_now,tp.sat_meatfare.matins.aposticha.theotokion") {
				t.Errorf("meatfare aposticha = %s", ap)
			}
			if !strings.HasSuffix(pr, "common.glory,tp.sat_meatfare.matins.praises.glory,common.and_now,tp.sat_meatfare.matins.praises.theotokion") {
				t.Errorf("meatfare praises = %s", pr)
			}
		default:
			// The odes 1–5: the Menaion's, then the Theotokos's; no 2nd ode.
			me := fmt.Sprintf("me.%s.%s.matins.canon.1.ode.1.", pad(int(day.Menaion.Month)), pad(day.Menaion.Day))
			sun := fmt.Sprintf("oc.%d.sun.matins.canon.3.ode.1.", day.Tone)
			if !strings.HasPrefix(c13, "ch.canon.ode.1,"+me+"irmos,"+me+"troparion.1,") || !strings.Contains(c13, sun+"troparion.1") ||
				strings.Contains(c13, "ch.canon.ode.2") {
				t.Errorf("%s canon 1-3 = %s", tc.day, c13)
			}
			// From the 6th ode the four-ode canon of the Triodion.
			if !strings.Contains(c69, "tp.sat_lent2.canon.ode.7.troparion.1") {
				t.Errorf("%s canon 4-8 = %s", tc.day, c69)
			}
			// Three martyrs' stichera on 4 (the first twice), «Слава» the departed.
			if !strings.Contains(pr, oc+"praises.sticheron.1,ch.matins.praises.150.3,"+oc+"praises.sticheron.1,") ||
				!strings.HasSuffix(pr, "common.glory,"+oc+"praises.departed,common.and_now,"+oc+"praises.theotokion") {
				t.Errorf("%s praises = %s", tc.day, pr)
			}
		}
	}
}
