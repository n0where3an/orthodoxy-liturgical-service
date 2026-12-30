package liturgy

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

// greatSaturdayCorpus: the Triodion's services of Great Saturday, and
// Friday's compline (tp.great_sat.compline.*).
func greatSaturdayCorpus(d calendar.JDate) mapCorpus {
	c := triodionCorpus(d, "great_sat", false)
	tp := "tp.great_sat."
	add := func(ks ...string) { c.ids = append(c.ids, ks...) }
	for s, n := range map[int]int{1: 3, 2: 2, 3: 2} {
		b := fmt.Sprintf("%smatins.stasis.%d.", tp, s)
		add(b+"opener", b+"glory", b+"now")
		for v := 1; v <= n; v++ {
			add(fmt.Sprintf("%sverse.%d", b, v), fmt.Sprintf("%sstanza.%d", b, v))
		}
	}
	for _, o := range []int{1, 3, 4, 5, 6, 7, 8, 9} {
		b := fmt.Sprintf("%scanon.ode.%d.", tp, o)
		add(b+"irmos", b+"troparion.1", b+"troparion.2")
		f := fmt.Sprintf("tp.great_sat.compline.canon.ode.%d.", o)
		add(f+"irmos", f+"troparion.1", f+"troparion.2", f+"glory", f+"now")
	}
	for n := 1; n <= 8; n++ {
		add(fmt.Sprintf("%svespers.lic.sticheron.%d", tp, n))
	}
	for n := 1; n <= 4; n++ {
		add(fmt.Sprintf("%smatins.praises.sticheron.%d", tp, n))
	}
	for n := 1; n <= 15; n++ {
		add(fmt.Sprintf("%svespers.paremia.%d", tp, n), fmt.Sprintf("%svespers.paremia.%d.title", tp, n))
	}
	for n := 1; n <= 3; n++ {
		add(fmt.Sprintf("%svespers.song.6.verse.%d", tp, n), fmt.Sprintf("%svespers.song.15.verse.%d", tp, n),
			fmt.Sprintf("%svespers.song.15.refrain.%d", tp, n), fmt.Sprintf("%smatins.alleluia.verse.%d", tp, n))
	}
	for n := 1; n <= 6; n++ {
		add(fmt.Sprintf("%slit.arise.verse.%d", tp, n))
	}
	for _, k := range []string{"troparion.glory", "troparion.now", "matins.sedalen", "matins.sedalen.now", "canon.sedalen", "ikos",
		"matins.praises.glory", "matins.prophecy.troparion", "matins.prokeimenon.1", "matins.prokeimenon.1.verse",
		"matins.paremia", "matins.paremia.title", "matins.prokeimenon.2", "matins.prokeimenon.2.verse", "matins.veneration",
		"vespers.lic.glory", "vespers.lic.now", "vespers.paremia.4.cont", "vespers.song.6.cue", "vespers.song.6.refrain", "vespers.song.15.refrain.0",
		"vespers.song.15.end", "lit.prokeimenon", "lit.prokeimenon.verse", "lit.arise.refrain", "lit.cherubic.1", "lit.cherubic.2", "lit.kinonik"} {
		add(tp + k)
	}
	add("tp.great_sat.compline.kontakion", "tp.great_sat.compline.ikos", "tp.great_fri.kontakion", "tp.great_fri.troparion")
	c.tones[tp+"matins.prokeimenon.1"], c.tones[tp+"matins.prokeimenon.2"], c.tones[tp+"lit.prokeimenon"] = 4, 7, 5
	c.tones[tp+"matins.alleluia.verse.1"] = 5
	return c
}

func planGreatSaturday(t *testing.T, service string, priest bool, offset int) (*Plan, error) {
	t.Helper()
	d := calendar.Pascha(2027).AddDays(offset)
	return (&Planner{Rules: mustRules(t), Feasts: mustFeasts(t), Menaion: greatSaturdayCorpus(d)}).
		Plan(context.Background(), d, service, Params{Priest: priest})
}

func TestGreatFridayCompline(t *testing.T) {
	p, err := planGreatSaturday(t, "compline", true, -1) // Friday evening
	if err != nil {
		t.Fatal(err)
	}
	if p.Rule != "compline.great_friday" || p.Template != "" { // the service's own template
		t.Fatalf("rule %s, template %s", p.Rule, p.Template)
	}
	f := "tp.great_sat.compline."
	check(t, p, map[string]string{
		"truly_meet": f + "canon.ode.9.irmos",
		"troparia":   f + "kontakion",
	})
	if !strings.Contains(planRefs(t, p), "sl.dismissal.prefix.passion,sl.dismissal.daily") {
		t.Error("no «Иже оплевания» at the dismissal")
	}
	c := refs(p.Slots["canon"])
	if !strings.HasPrefix(c, "ch.canon.ode.1,"+f+"canon.ode.1.irmosx2,common.glory_to_thee_our_god,"+f+"canon.ode.1.troparion.1,") ||
		!strings.Contains(c, f+"canon.ode.6.now,ch.canon.katavasia,"+f+"canon.ode.6.irmos,"+f+"kontakion,"+f+"ikos,ch.canon.ode.7,") ||
		!strings.HasSuffix(c, "common.and_now,"+f+"canon.ode.9.now,ch.canon.katavasia,"+f+"canon.ode.9.irmos") {
		t.Errorf("the canon of the Lament: %s", c)
	}
}

func TestGreatSaturdayMatins(t *testing.T) {
	p, err := planGreatSaturday(t, "matins", true, -1)
	if err != nil {
		t.Fatal(err)
	}
	if p.Rule != "matins.triodion.great_saturday" || p.Template != "holy_saturday_matins" {
		t.Fatalf("rule %s, template %s", p.Rule, p.Template)
	}
	tp := "tp.great_sat."
	s := tp + "matins.stasis.2."
	check(t, p, map[string]string{
		"troparia": tp + "troparion,common.glory," + tp + "troparion.glory,common.and_now," + tp + "troparion.now",
		"stasis_2": s + "opener," + s + "verse.1," + s + "stanza.1," + s + "verse.2," + s + "stanza.2,common.glory," + s + "glory," +
			"common.and_now," + s + "now," + s + "opener",
		"sedalen":       tp + "matins.sedalen,common.glory," + tp + "matins.sedalen,common.and_now," + tp + "matins.sedalen.now",
		"canon_sedalen": tp + "canon.sedalen,common.glory_now," + tp + "canon.sedalen",
		"kontakion":     tp + "kontakion," + tp + "ikos",
		"exapostilarion": "ch.matins.holy_is_the_lord,ch.matins.holy_is_the_lord.verse.1,ch.matins.holy_is_the_lord," +
			"ch.matins.holy_is_the_lord.verse.2,ch.matins.holy_is_the_lord",
		"end_troparion": tp + "troparion",
		"prophecy":      tp + "matins.prophecy.troparion,common.glory_now," + tp + "matins.prophecy.troparion",
		"prokeimenon_1": "lit.prokeimenon.tone.4," + tp + "matins.prokeimenon.1," + tp + "matins.prokeimenon.1," +
			tp + "matins.prokeimenon.1.verse," + tp + "matins.prokeimenon.1," + tp + "matins.prokeimenon.1," + tp + "matins.prokeimenon.1",
		"apostle": "lit.wisdom,lect.great_sat.matins.apostle.announce,lit.let_us_attend,lect.great_sat.matins.apostle",
		"gospel": "lect.great_sat.matins.gospel.announce,sl.lit.glory_to_thee_o_lord,lit.let_us_attend,lect.great_sat.matins.gospel," +
			"sl.lit.glory_to_thee_o_lord",
		"veneration": tp + "matins.veneration",
	})
	if e := refs(p.Slots["evlogitaria"]); strings.Count(e, "oc.sun.evlogitaria.verse") != 4 ||
		!strings.HasSuffix(e, "oc.sun.evlogitaria.now,common.alleluia_glory_to_theex3") {
		t.Errorf("the evlogitaria: %s", e)
	}
	c := refs(p.Slots["canon_7_9"])
	if !strings.HasPrefix(c, "ch.canon.ode.7,"+tp+"canon.ode.7.irmosx2,common.glory_to_thee_our_god,"+tp+"canon.ode.7.troparion.1,") ||
		!strings.HasSuffix(c, "ch.canon.katavasia,"+tp+"canon.ode.9.irmos") || strings.Contains(c, "more_honorable") {
		t.Errorf("odes 7–9: %s", c)
	}
	if pr := refs(p.Slots["praises"]); strings.Count(pr, tp+"matins.praises.sticheron.") != 4 ||
		!strings.HasSuffix(pr, "common.glory,"+tp+"matins.praises.glory,common.and_now,oc.sun.praises.now") {
		t.Errorf("the praises on 4: %s", pr)
	}
	if a := refs(p.Slots["alleluia"]); !strings.HasPrefix(a, "lit.alleluia.tone.5,") || strings.Count(a, "common.alleluia.thrice") != 4 {
		t.Errorf("the alleluia: %s", a)
	}
}

func TestGreatSaturdayHours(t *testing.T) {
	tp := "tp.great_sat."
	for _, service := range []string{"first_hour", "third_hour", "sixth_hour", "ninth_hour"} {
		p, err := planGreatSaturday(t, service, true, -1)
		if err != nil {
			t.Fatalf("%s: %v", service, err)
		}
		if p.Rule != "hours.great_saturday" {
			t.Fatalf("%s: rule %s", service, p.Rule)
		}
		check(t, p, map[string]string{"troparion": tp + "troparion", "kontakion": tp + "kontakion"})
	}
	p, err := planGreatSaturday(t, "typika", true, -1)
	if err != nil {
		t.Fatal(err)
	}
	if p.Rule != "typika.great_saturday" || p.Template != "holy_saturday_typika" {
		t.Fatalf("typika: rule %s, template %s", p.Rule, p.Template)
	}
	check(t, p, map[string]string{"kontakion": tp + "kontakion"})
	p, err = planGreatSaturday(t, "midnight_office", false, -1)
	if err != nil {
		t.Fatalf("midnight office: %v", err)
	}
	if p.Rule != "midnight.great_saturday" || p.Template != "holy_saturday_midnight" {
		t.Fatalf("midnight office: rule %s, template %s", p.Rule, p.Template)
	}
	check(t, p, map[string]string{"kathisma": "ps.kathisma.9.1,ps.kathisma.9.2,ps.kathisma.9.3",
		"troparion": tp + "troparion", "kontakion": tp + "kontakion"})
	_, err = planGreatSaturday(t, "vespers", true, -1)
	var ue *UnsupportedError
	if !errors.As(err, &ue) || ue.Rule != "vespers.great_saturday" {
		t.Errorf("vespers: %v", err)
	}
}

func TestGreatSaturdayLiturgy(t *testing.T) {
	p, err := planGreatSaturday(t, "liturgy", true, -1)
	if err != nil {
		t.Fatal(err)
	}
	if p.Rule != "liturgy.great_saturday" {
		t.Fatalf("rule %s", p.Rule)
	}
	tp := "tp.great_sat."
	check(t, p, map[string]string{
		"basil":          "sl.litb.title",
		"trisagion":      "lit.trisagion.baptizedx3,common.glory_now,lit.trisagion.baptized",
		"apostles":       "lit.wisdom,lect.great_sat.lit.apostle.announce,lit.let_us_attend,lect.great_sat.lit.apostle",
		"gospels":        "lect.great_sat.lit.gospel.announce,sl.lit.glory_to_thee_o_lord,lit.let_us_attend,lect.great_sat.lit.gospel",
		"cherubic":       tp + "lit.cherubic.1",
		"cherubic_after": tp + "lit.cherubic.2",
		"truly_meet":     tp + "canon.ode.9.irmos",
		"kinonik":        tp + "lit.kinonik,common.alleluia.thrice",
	})
	if len(p.Slots["eve_prokeimenon"]) != 0 {
		t.Errorf("a prokeimenon at vespers: %s", refs(p.Slots["eve_prokeimenon"]))
	}
	lic := refs(p.Slots["eve_lord_i_call"])
	if strings.Count(lic, tp+"vespers.lic.sticheron.") != 8 || !strings.HasPrefix(lic, "ch.vespers.lic.verse.23,") ||
		!strings.HasSuffix(lic, "common.glory,"+tp+"vespers.lic.glory,common.and_now,"+tp+"vespers.lic.now") {
		t.Errorf("«Господи, воззвах» on 8: %s", lic)
	}
	r := refs(p.Slots["eve_readings"])
	cue, song := tp+"vespers.song.6.cue", tp+"vespers.song.6.refrain"
	if strings.Count(r, "lit.wisdom,") != 15 || !strings.Contains(r, tp+"vespers.paremia.4,"+tp+"vespers.paremia.4.cont,") ||
		!strings.Contains(r, tp+"vespers.paremia.6,"+cue+","+song+","+tp+"vespers.song.6.verse.1,"+song+",") ||
		!strings.Contains(r, "common.and_now,"+song+","+song+",lit.wisdom,") ||
		!strings.HasSuffix(r, tp+"vespers.song.15.verse.3,"+tp+"vespers.song.15.refrain.3,"+tp+"vespers.song.15.end") {
		t.Errorf("the fifteen readings with the songs: %s", r)
	}
	a := refs(p.Slots["alleluia"])
	if !strings.HasPrefix(a, tp+"lit.arise.refrain,"+tp+"lit.arise.refrain,"+tp+"lit.arise.verse.1,") ||
		strings.Count(a, tp+"lit.arise.refrain") != 8 || strings.Contains(a, "alleluia") {
		t.Errorf("«Воскресни, Боже» instead of the alleluia: %s", a)
	}
}
