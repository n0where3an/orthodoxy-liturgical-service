package liturgy

import (
	"fmt"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

// palmVigilCorpus: the Triodion's vespers and matins of Palm Sunday.
func palmVigilCorpus(d calendar.JDate) mapCorpus {
	c := triodionCorpus(d, "palm", false)
	tp := "tp.palm."
	for _, k := range []string{"troparion.2", "ikos", "vespers.litiya.glory_now", "matins.sedalen.k1", "matins.sedalen.k1.glory_now",
		"matins.sedalen.k2", "matins.sedalen.k2.glory_now", "matins.sedalen.p", "matins.prokeimenon", "matins.prokeimenon.verse",
		"matins.gospel", "matins.palms_prayer", "matins.ps50.glory", "matins.hypakoe", "matins.praises.glory_now"} {
		c.ids = append(c.ids, tp+k)
	}
	c.tones[tp+"matins.prokeimenon"] = 4
	for n := 1; n <= 5; n++ {
		c.ids = append(c.ids, fmt.Sprintf("%svespers.lic.sticheron.%d", tp, n), fmt.Sprintf("%svespers.litiya.sticheron.%d", tp, n))
	}
	for n := 1; n <= 3; n++ {
		c.ids = append(c.ids, fmt.Sprintf("%svespers.paremia.%d", tp, n), fmt.Sprintf("%svespers.paremia.%d.title", tp, n),
			fmt.Sprintf("%svespers.aposticha.sticheron.%d", tp, n))
	}
	c.ids = append(c.ids, tp+"vespers.aposticha.verse.2", tp+"vespers.aposticha.verse.3")
	for n := 1; n <= 4; n++ {
		c.ids = append(c.ids, fmt.Sprintf("%smatins.praises.sticheron.%d", tp, n))
	}
	for _, o := range []int{1, 3, 4, 5, 6, 7, 8, 9} {
		b := fmt.Sprintf("%scanon.ode.%d.", tp, o)
		c.ids = append(c.ids, b+"irmos", b+"troparion.1", b+"troparion.2")
	}
	return c
}

// The vigil of Palm Sunday: the feast's service from the Triodion, without
// the Sunday hymns.
func TestPalmSundayVespers(t *testing.T) {
	d := calendar.Pascha(2027).AddDays(-7)
	p, err := planVespers(t, palmVigilCorpus(d), d)
	if err != nil {
		t.Fatal(err)
	}
	if p.Rule != "vespers.triodion.palm" || p.Template != "great_vespers" {
		t.Fatalf("rule %s, template %s", p.Rule, p.Template)
	}
	tp := "tp.palm."
	lic := refs(p.Slots["lord_i_call"])
	if strings.Count(lic, tp+"vespers.lic.sticheron.") != 10 || strings.Count(lic, tp+"vespers.lic.sticheron.5") != 2 ||
		strings.Contains(lic, "oc.") {
		t.Errorf("«Господи, воззвах» on 10, the five idiomela twice: %s", lic)
	}
	first := tp + "vespers.lic.sticheron.1"
	check(t, p, map[string]string{
		"kathisma":              "ps.kathisma.1.1,ps.kathisma.1.2,ps.kathisma.1.3",
		"lord_i_call_glory_now": "common.glory," + first + ",common.and_now," + first,
		"aposticha": tp + "vespers.aposticha.sticheron.1," + tp + "vespers.aposticha.verse.2," + tp + "vespers.aposticha.sticheron.2," +
			tp + "vespers.aposticha.verse.3," + tp + "vespers.aposticha.sticheron.3,common.glory," + first + ",common.and_now," + first,
		"troparia": tp + "troparionx2," + tp + "troparion.2",
	})
	if par := refs(p.Slots["paremias"]); strings.Count(par, "lit.wisdom") != 3 || !strings.HasSuffix(par, tp+"vespers.paremia.3") {
		t.Errorf("paremias: %s", par)
	}
	if l := refs(p.Slots["litiya"]); !strings.HasSuffix(l, tp+"vespers.litiya.sticheron.5,common.glory_now,"+tp+"vespers.litiya.glory_now") {
		t.Errorf("litiya: %s", l)
	}
}

func TestPalmSundayMatins(t *testing.T) {
	d := calendar.Pascha(2027).AddDays(-7)
	p, err := planMatins(t, palmVigilCorpus(d), d)
	if err != nil {
		t.Fatal(err)
	}
	if p.Rule != "matins.triodion.palm" || p.Template != "great_matins" {
		t.Fatalf("rule %s, template %s", p.Rule, p.Template)
	}
	tp := "tp.palm."
	check(t, p, map[string]string{
		"troparia":     tp + "troparionx2,common.glory_now," + tp + "troparion.2",
		"sedalny_1":    tp + "matins.sedalen.k1,common.glory_now," + tp + "matins.sedalen.k1.glory_now",
		"sedalny_p":    tp + "matins.sedalen.p,common.glory_now," + tp + "matins.sedalen.p",
		"sedalen":      tp + "matins.hypakoe",
		"kontakion":    tp + "kontakion," + tp + "ikos",
		"end_troparia": tp + "troparion",
	})
	for _, s := range []string{"kathisma_17", "magnification", "evlogitaria", "hypakoe", "after_gospel", "magnificat", "exapostilaria"} {
		if len(p.Slots[s]) > 0 {
			t.Errorf("%s: %s", s, refs(p.Slots[s]))
		}
	}
	if g := refs(p.Slots["gospel"]); !strings.Contains(g, tp+"matins.gospel.announce,") {
		t.Errorf("gospel: %s", g)
	}
	ps := refs(p.Slots["ps50"])
	if !strings.HasPrefix(ps, "ch.psalm.50,lit.let_us_pray_to_the_lord,common.lord_have_mercy,"+tp+"matins.palms_prayer,common.glory,"+
		tp+"matins.ps50.glory,") || !strings.HasSuffix(ps, "ch.matins.ps50.verse,"+tp+"vespers.lic.sticheron.1") {
		t.Errorf("ps50: %s", ps)
	}
	o1 := tp + "canon.ode.1."
	if c := refs(p.Slots["canon_1_3"]); !strings.HasPrefix(c, "ch.canon.ode.1,"+o1+"irmosx2,"+o1+"troparion.1,"+o1+"troparion.2,ch.canon.katavasia,"+o1+"irmos,ch.canon.ode.3,") {
		t.Errorf("canon 1-3: %s", c)
	}
	pr := refs(p.Slots["praises"])
	if strings.Count(pr, tp+"matins.praises.sticheron.1") != 2 || strings.Count(pr, tp+"matins.praises.sticheron.2") != 2 ||
		!strings.HasPrefix(pr, "ch.matins.praises.149.verse,") || !strings.HasSuffix(pr, "common.glory_now,"+tp+"matins.praises.glory_now") {
		t.Errorf("praises: %s", pr)
	}
}
