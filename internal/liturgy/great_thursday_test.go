package liturgy

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

// greatThursdayCorpus: the Triodion's services of Great Thursday.
func greatThursdayCorpus(d calendar.JDate) mapCorpus {
	c := triodionCorpus(d, "great_thu", false)
	tp := "tp.great_thu."
	for _, k := range []string{"ikos", "matins.sedalen", "matins.sedalen.glory", "matins.sedalen.now", "matins.exapostilarion",
		"matins.praises.glory_now", "matins.aposticha.glory", "matins.aposticha.now",
		"hour1.troparion", "hour1.prokeimenon.1", "hour1.prokeimenon.1.verse", "hour1.reading.title", "hour1.reading",
		"hour1.prokeimenon.2", "hour1.prokeimenon.2.verse",
		"vespers.lic.glory_now", "vespers.prokeimenon.1", "vespers.prokeimenon.1.verse", "vespers.prokeimenon.2",
		"vespers.prokeimenon.2.verse", "lit.prokeimenon", "lit.prokeimenon.verse", "lit.cherubic"} {
		c.ids = append(c.ids, tp+k)
	}
	c.tones[tp+"hour1.prokeimenon.1"], c.tones[tp+"hour1.prokeimenon.2"] = 1, 8
	c.tones[tp+"vespers.prokeimenon.1"], c.tones[tp+"vespers.prokeimenon.2"], c.tones[tp+"lit.prokeimenon"] = 1, 7, 7
	c.tones[tp+"lit.alleluia.verse.1"] = 6
	for n := 1; n <= 4; n++ {
		c.ids = append(c.ids, fmt.Sprintf("%smatins.praises.sticheron.%d", tp, n), fmt.Sprintf("%smatins.aposticha.sticheron.%d", tp, n))
	}
	for n := 2; n <= 4; n++ {
		c.ids = append(c.ids, fmt.Sprintf("%smatins.aposticha.verse.%d", tp, n))
	}
	for n := 1; n <= 5; n++ {
		c.ids = append(c.ids, fmt.Sprintf("%svespers.lic.sticheron.%d", tp, n))
	}
	for n := 1; n <= 3; n++ {
		c.ids = append(c.ids, fmt.Sprintf("%svespers.paremia.%d", tp, n), fmt.Sprintf("%svespers.paremia.%d.title", tp, n),
			fmt.Sprintf("%slit.alleluia.verse.%d", tp, n))
	}
	for _, o := range []int{1, 3, 4, 5, 6, 7, 8, 9} {
		b := fmt.Sprintf("%scanon.ode.%d.", tp, o)
		c.ids = append(c.ids, b+"irmos", b+"troparion.1", b+"troparion.2")
	}
	return c
}

func planGreatThursday(t *testing.T, service string) (*Plan, error) {
	t.Helper()
	d := calendar.Pascha(2027).AddDays(-3)
	return (&Planner{Rules: mustRules(t), Feasts: mustFeasts(t), Menaion: greatThursdayCorpus(d)}).
		Plan(context.Background(), d, service, Params{Priest: true})
}

func TestGreatThursdayMatins(t *testing.T) {
	p, err := planGreatThursday(t, "matins")
	if err != nil {
		t.Fatal(err)
	}
	if p.Rule != "matins.triodion.great_thursday" || p.Template != "holy_thursday_matins" {
		t.Fatalf("rule %s, template %s", p.Rule, p.Template)
	}
	tp := "tp.great_thu."
	g := "lect.great_thu.matins.gospel"
	check(t, p, map[string]string{
		"alleluia": "lit.alleluia.tone.8,ch.matins.alleluia.verse.1,common.alleluia.thrice,ch.matins.alleluia.verse.2," +
			"common.alleluia.thrice,ch.matins.alleluia.verse.3,common.alleluia.thrice,ch.matins.alleluia.verse.4,common.alleluia.thrice",
		"troparia":      tp + "troparionx3",
		"gospel":        g + ".announce,sl.lit.glory_to_thee_o_lord,lit.let_us_attend," + g + ",sl.lit.glory_to_thee_o_lord",
		"sedalen":       tp + "matins.sedalen,common.glory," + tp + "matins.sedalen.glory,common.and_now," + tp + "matins.sedalen.now",
		"kontakion":     tp + "kontakion," + tp + "ikos",
		"exapostilaria": tp + "matins.exapostilarionx3",
		"aposticha": tp + "matins.aposticha.sticheron.1," + tp + "matins.aposticha.verse.2," + tp + "matins.aposticha.sticheron.2," +
			tp + "matins.aposticha.verse.3," + tp + "matins.aposticha.sticheron.3," + tp + "matins.aposticha.verse.4," +
			tp + "matins.aposticha.sticheron.4,common.glory," + tp + "matins.aposticha.glory,common.and_now," + tp + "matins.aposticha.now",
		"end_troparia": tp + "troparion",
	})
	c := refs(p.Slots["canon_1_3"])
	ir := tp + "canon.ode.1.irmos"
	if !strings.HasPrefix(c, "ch.canon.ode.1,"+ir+"x2,") || !strings.Contains(c, "ch.canon.katavasia,"+ir+",ch.canon.ode.3") {
		t.Errorf("the irmos twice, the katavasia the irmos: %s", c)
	}
	pr := refs(p.Slots["praises"])
	if strings.Count(pr, tp+"matins.praises.sticheron.") != 4 ||
		!strings.HasPrefix(pr, "ch.matins.praises.149.verse,ch.matins.praises.150.1,ch.matins.praises.150.2,"+tp+"matins.praises.sticheron.1") ||
		!strings.HasSuffix(pr, "common.glory_now,"+tp+"matins.praises.glory_now") {
		t.Errorf("the praises on 4: %s", pr)
	}
}

func TestGreatThursdayHours(t *testing.T) {
	tp := "tp.great_thu."
	for _, service := range []string{"first_hour", "third_hour", "sixth_hour", "ninth_hour"} {
		p, err := planGreatThursday(t, service)
		if err != nil {
			t.Fatalf("%s: %v", service, err)
		}
		if p.Rule != "hours.great_thursday" {
			t.Fatalf("%s: rule %s", service, p.Rule)
		}
		check(t, p, map[string]string{"troparion": tp + "troparion", "kontakion": tp + "kontakion"})
		pr := refs(p.Slots["royal_hymns"])
		if service != "first_hour" {
			if pr != "" {
				t.Errorf("%s «просто»: %s", service, pr)
			}
			continue
		}
		if !strings.HasPrefix(pr, tp+"hour1.troparion,common.glory_now,"+tp+"hour1.troparion,lit.let_us_attend,lit.prokeimenon.tone.1,") ||
			!strings.Contains(pr, "lit.wisdom,"+tp+"hour1.reading.title,lit.let_us_attend,"+tp+"hour1.reading,lit.let_us_attend,lit.prokeimenon.tone.8,") {
			t.Errorf("the prophecy of the 1st hour: %s", pr)
		}
	}
	p, err := planGreatThursday(t, "typika")
	if err != nil {
		t.Fatal(err)
	}
	if p.Rule != "typika.great_thursday" || p.Template != "holy_thursday_typika" {
		t.Fatalf("typika: rule %s, template %s", p.Rule, p.Template)
	}
	check(t, p, map[string]string{"kontakion": tp + "kontakion"})
}

func TestGreatThursdayLiturgy(t *testing.T) {
	p, err := planGreatThursday(t, "liturgy")
	if err != nil {
		t.Fatal(err)
	}
	if p.Rule != "liturgy.great_thursday" {
		t.Fatalf("rule %s", p.Rule)
	}
	if len(p.Slots["basil"]) == 0 {
		t.Error("the liturgy of St Basil the Great")
	}
	tp := "tp.great_thu."
	ch := tp + "lit.cherubic"
	check(t, p, map[string]string{
		"cherubic":         ch + "x2",
		"cherubic_after":   ch + ",common.alleluia.thrice",
		"kinonik":          ch + ",common.alleluia.thrice",
		"let_our_mouths":   ch + ",common.alleluia.thrice",
		"truly_meet":       tp + "canon.ode.9.irmos",
		"dismissal_prefix": "sl.dismissal.prefix.great_thursday",
		"apostles":         "lit.wisdom,lect.great_thu.lit.apostle.announce,lit.let_us_attend,lect.great_thu.lit.apostle",
		"gospels":          "lect.great_thu.lit.gospel.announce,sl.lit.glory_to_thee_o_lord,lit.let_us_attend,lect.great_thu.lit.gospel",
	})
	lic := refs(p.Slots["eve_lord_i_call"])
	if strings.Count(lic, tp+"vespers.lic.sticheron.") != 10 || !strings.HasPrefix(lic, "ch.vespers.lic.verse.21,") ||
		!strings.HasSuffix(lic, "ch.vespers.lic.verse.30,"+tp+"vespers.lic.sticheron.5,common.glory_now,"+tp+"vespers.lic.glory_now") {
		t.Errorf("«Господи, воззвах» on 10: %s", lic)
	}
	r := refs(p.Slots["eve_readings"])
	if strings.Count(r, "lit.wisdom,") != 3 ||
		!strings.Contains(r, tp+"vespers.paremia.1,lit.let_us_attend,lit.prokeimenon.tone.7,"+tp+"vespers.prokeimenon.2,") {
		t.Errorf("the readings with the second prokeimenon: %s", r)
	}
	if a := refs(p.Slots["alleluia"]); strings.Count(a, "common.alleluia.thrice") != 4 || !strings.HasPrefix(a, "lit.alleluia.tone.6,") {
		t.Errorf("the alleluia with three verses: %s", a)
	}
	// The vespers alone: joined to the liturgy.
	_, err = planGreatThursday(t, "vespers")
	var ue *UnsupportedError
	if !errors.As(err, &ue) || ue.Rule != "vespers.great_thursday" {
		t.Errorf("vespers: %v", err)
	}
}
