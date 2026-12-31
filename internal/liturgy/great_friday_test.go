package liturgy

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

// greatFridayCorpus: the Triodion's services of Great Friday and its Royal
// Hours.
func greatFridayCorpus(d calendar.JDate) mapCorpus {
	c := triodionCorpus(d, "great_fri", false)
	tp := "tp.great_fri."
	add := func(ks ...string) { c.ids = append(c.ids, ks...) }
	for n := 1; n <= 15; n++ {
		add(fmt.Sprintf("%santiphon.%d.troparion.1", tp, n), fmt.Sprintf("%santiphon.%d.troparion.2", tp, n),
			fmt.Sprintf("%santiphon.%d.theotokion", tp, n))
	}
	for n := 1; n <= 7; n++ {
		add(fmt.Sprintf("%sbeatitudes.troparion.%d", tp, n))
	}
	for n := 1; n <= 6; n++ {
		add(fmt.Sprintf("%svespers.lic.sticheron.%d", tp, n))
	}
	for n := 1; n <= 5; n++ {
		add(fmt.Sprintf("%smatins.sedalen.%d", tp, n))
	}
	for n := 1; n <= 4; n++ {
		add(fmt.Sprintf("%smatins.aposticha.sticheron.%d", tp, n), fmt.Sprintf("%svespers.aposticha.sticheron.%d", tp, n))
		if n > 1 {
			add(fmt.Sprintf("%smatins.aposticha.verse.%d", tp, n), fmt.Sprintf("%svespers.aposticha.verse.%d", tp, n))
		}
	}
	for n := 1; n <= 3; n++ {
		add(fmt.Sprintf("%smatins.praises.sticheron.%d", tp, n), fmt.Sprintf("%svespers.paremia.%d", tp, n),
			fmt.Sprintf("%svespers.paremia.%d.title", tp, n), fmt.Sprintf("%svespers.alleluia.verse.%d", tp, n))
	}
	for _, o := range []int{5, 8, 9} {
		b := fmt.Sprintf("%scanon.ode.%d.", tp, o)
		add(b+"irmos", b+"troparion.1", b+"troparion.2")
	}
	for _, k := range []string{"ikos", "beatitudes.glory", "beatitudes.now", "matins.prokeimenon", "matins.prokeimenon.verse",
		"matins.exapostilarion", "matins.praises.glory", "matins.praises.now", "matins.aposticha.glory", "matins.aposticha.now",
		"matins.troparion", "vespers.lic.glory", "vespers.lic.now", "vespers.prokeimenon.1", "vespers.prokeimenon.1.verse",
		"vespers.prokeimenon.2", "vespers.prokeimenon.2.verse", "vespers.apostle.prokeimenon", "vespers.apostle.prokeimenon.verse",
		"vespers.aposticha.glory_now", "vespers.troparion.1", "vespers.troparion.2"} {
		add(tp + k)
	}
	c.tones[tp+"matins.prokeimenon"], c.tones[tp+"vespers.prokeimenon.1"], c.tones[tp+"vespers.prokeimenon.2"] = 4, 4, 4
	c.tones[tp+"vespers.apostle.prokeimenon"], c.tones[tp+"vespers.alleluia.verse.1"] = 6, 1
	rh := "rh.great_fri."
	add(rh + "kontakion")
	for _, h := range []string{"1", "3", "6", "9"} {
		for _, k := range []string{"psalm.1", "psalm.2", "psalm.3", "troparion", "hymn.1", "hymn.2", "verse.3", "hymn.4",
			"prokeimenon", "prokeimenon.verse", "reading.1", "reading.1.title", "reading.2", "reading.2.title", "reading.3",
			"reading.3.title"} {
			add(rh + h + "." + k)
		}
		c.tones[rh+h+".prokeimenon"] = 4
	}
	return c
}

func planGreatFriday(t *testing.T, service string, priest bool) (*Plan, error) {
	t.Helper()
	d := calendar.Pascha(2027).AddDays(-2)
	return (&Planner{Rules: mustRules(t), Feasts: mustFeasts(t), Menaion: greatFridayCorpus(d)}).
		Plan(context.Background(), d, service, Params{Priest: priest})
}

func TestGreatFridayMatins(t *testing.T) {
	p, err := planGreatFriday(t, "matins", true)
	if err != nil {
		t.Fatal(err)
	}
	if p.Rule != "matins.triodion.great_friday" || p.Template != "holy_friday_matins" {
		t.Fatalf("rule %s, template %s", p.Rule, p.Template)
	}
	tp := "tp.great_fri."
	g := "lect.great_fri.matins.gospel."
	check(t, p, map[string]string{
		"gospel_1":      g + "1.announce,common.glory_to_thy_passion,lit.let_us_attend," + g + "1,common.glory_to_thy_longsuffering",
		"gospel_12":     g + "12.announce,common.glory_to_thy_passion,lit.let_us_attend," + g + "12,common.glory_to_thy_longsuffering",
		"sedalen_1":     tp + "matins.sedalen.1,common.glory," + tp + "matins.sedalen.1,common.and_now," + tp + "matins.sedalen.1",
		"sedalen_2":     tp + "matins.sedalen.2,common.glory," + tp + "matins.sedalen.2,common.and_now," + tp + "matins.sedalen.2",
		"kontakion":     tp + "kontakion," + tp + "ikos",
		"exapostilaria": tp + "matins.exapostilarion,common.glory," + tp + "matins.exapostilarion,common.and_now," + tp + "matins.exapostilarion",
		"aposticha": tp + "matins.aposticha.sticheron.1," + tp + "matins.aposticha.verse.2," + tp + "matins.aposticha.sticheron.2," +
			tp + "matins.aposticha.verse.3," + tp + "matins.aposticha.sticheron.3," + tp + "matins.aposticha.verse.4," +
			tp + "matins.aposticha.sticheron.4,common.glory," + tp + "matins.aposticha.glory,common.and_now," + tp + "matins.aposticha.now",
		"end_troparion": tp + "matins.troparion",
	})
	a := refs(p.Slots["antiphons_13_15"])
	if !strings.HasPrefix(a, tp+"antiphon.13.troparion.1x2,"+tp+"antiphon.13.troparion.2x2,common.glory,"+tp+"antiphon.13.theotokion,common.and_now,"+tp+"antiphon.13.theotokion,") ||
		strings.Count(a, ".theotokion") != 6 {
		t.Errorf("the antiphons 13–15: %s", a)
	}
	b := refs(p.Slots["beatitudes"])
	if !strings.HasPrefix(b, "ch.typika.beatitudes.0,ch.typika.beatitudes.1,ch.typika.beatitudes.2,ch.typika.beatitudes.3,ch.typika.beatitudes.4,"+tp+"beatitudes.troparion.1,") ||
		!strings.HasSuffix(b, "ch.typika.beatitudes.10,"+tp+"beatitudes.troparion.7,common.glory,"+tp+"beatitudes.glory,common.and_now,"+tp+"beatitudes.now") {
		t.Errorf("the beatitudes: %s", b)
	}
	if c := refs(p.Slots["canon_9"]); !strings.HasPrefix(c, "ch.canon.ode.9,"+tp+"canon.ode.9.irmosx2,common.glory_to_thee_our_god,"+tp+"canon.ode.9.troparion.1,") ||
		!strings.HasSuffix(c, "ch.canon.katavasia,"+tp+"canon.ode.9.irmos") {
		t.Errorf("the 9th ode: %s", c)
	}
	pr := refs(p.Slots["praises"])
	if strings.Count(pr, tp+"matins.praises.sticheron.1,") != 2 || strings.Count(pr, tp+"matins.praises.sticheron.") != 4 ||
		!strings.HasSuffix(pr, "common.glory,"+tp+"matins.praises.glory,common.and_now,"+tp+"matins.praises.now") {
		t.Errorf("the praises on 4, the first twice: %s", pr)
	}
	for n := 1; n <= 12; n++ {
		if len(p.Slots[fmt.Sprintf("gospel_%d", n)]) == 0 {
			t.Errorf("no Gospel %d", n)
		}
	}
}

func TestGreatFridayHours(t *testing.T) {
	rh := "rh.great_fri."
	for h, service := range map[string]string{"1": "first_hour", "3": "third_hour", "6": "sixth_hour", "9": "ninth_hour"} {
		p, err := planGreatFriday(t, service, true)
		if err != nil {
			t.Fatalf("%s: %v", service, err)
		}
		if p.Rule != "hours.royal" {
			t.Fatalf("%s: rule %s", service, p.Rule)
		}
		check(t, p, map[string]string{
			"troparion":    rh + h + ".troparion",
			"kontakion":    rh + "kontakion",
			"royal_psalms": rh + h + ".psalm.1," + rh + h + ".psalm.2," + rh + h + ".psalm.3",
			"royal_hymns":  rh + h + ".hymn.1," + rh + h + ".hymn.2," + rh + h + ".verse.3," + rh + h + ".hymn.4",
		})
		if r := refs(p.Slots["royal_readings"]); !strings.Contains(r, rh+h+".reading.3.title,sl.lit.glory_to_thee_o_lord") {
			t.Errorf("%s: the Gospel: %s", service, r)
		}
	}
	p, err := planGreatFriday(t, "typika", true)
	if err != nil {
		t.Fatal(err)
	}
	if p.Rule != "typika.great_friday" || p.Template != "holy_friday_typika" {
		t.Fatalf("typika: rule %s, template %s", p.Rule, p.Template)
	}
	check(t, p, map[string]string{"kontakion": rh + "kontakion"})
	_, err = planGreatFriday(t, "liturgy", true)
	var ue *UnsupportedError
	if !errors.As(err, &ue) || ue.Rule != "liturgy.great_friday" {
		t.Errorf("liturgy: %v", err)
	}
}

func TestGreatFridayVespers(t *testing.T) {
	p, err := planGreatFriday(t, "vespers", true)
	if err != nil {
		t.Fatal(err)
	}
	if p.Rule != "vespers.great_friday" || p.Template != "holy_friday_vespers" {
		t.Fatalf("rule %s, template %s", p.Rule, p.Template)
	}
	tp := "tp.great_fri."
	check(t, p, map[string]string{
		"apostle": "lit.wisdom,lect.great_fri.vespers.apostle.announce,lit.let_us_attend,lect.great_fri.vespers.apostle",
		"gospel": "lect.great_fri.vespers.gospel.announce,sl.lit.glory_to_thee_o_lord,lit.let_us_attend,lect.great_fri.vespers.gospel," +
			"sl.lit.glory_to_thee_o_lord",
		"troparia": tp + "vespers.troparion.1,common.glory_now," + tp + "vespers.troparion.2",
	})
	lic := refs(p.Slots["lord_i_call"])
	if strings.Count(lic, tp+"vespers.lic.sticheron.") != 6 || !strings.HasPrefix(lic, "ch.vespers.lic.verse.25,") ||
		!strings.HasSuffix(lic, "ch.vespers.lic.verse.30,"+tp+"vespers.lic.sticheron.6,common.glory,"+tp+"vespers.lic.glory,common.and_now,"+tp+"vespers.lic.now") {
		t.Errorf("«Господи, воззвах» on 6: %s", lic)
	}
	r := refs(p.Slots["paremias"])
	if strings.Count(r, "lit.wisdom,") != 3 ||
		!strings.Contains(r, tp+"vespers.paremia.1,lit.let_us_attend,lit.prokeimenon.tone.4,"+tp+"vespers.prokeimenon.2,") {
		t.Errorf("the readings with the second prokeimenon: %s", r)
	}
	if a := refs(p.Slots["alleluia"]); strings.Count(a, "common.alleluia.thrice") != 4 || !strings.HasPrefix(a, "lit.alleluia.tone.1,") {
		t.Errorf("the alleluia with three verses: %s", a)
	}
	if a := refs(p.Slots["aposticha"]); !strings.HasSuffix(a, "common.glory_now,"+tp+"vespers.aposticha.glory_now") {
		t.Errorf("the aposticha: %s", a)
	}
}

// The Annunciation on Great Saturday (2018): Great Friday's vespers with the
// feast's stichera, readings, aposticha «Слава» and troparion (Типикон, гл.
// 48; Богослужебные указания, 6 апреля 2018).
func TestGreatFridayVespersAnnunciation(t *testing.T) {
	d := calendar.Pascha(2018).AddDays(-2)
	p, err := (&Planner{Rules: mustRules(t), Feasts: mustFeasts(t), Menaion: greatFridayCorpus(d)}).
		Plan(context.Background(), d, "vespers", Params{Priest: true})
	if err != nil {
		t.Fatal(err)
	}
	tp, me := "tp.great_fri.", "me.03.25."
	lic := refs(p.Slots["lord_i_call"])
	if !strings.HasPrefix(lic, "ch.vespers.lic.verse.21,"+tp+"vespers.lic.sticheron.1,") ||
		!strings.HasSuffix(lic, "ch.vespers.lic.verse.27,"+me+"vespers.lic.sticheron.1,ch.vespers.lic.verse.28,"+me+"vespers.lic.sticheron.1,"+
			"ch.vespers.lic.verse.29,"+me+"vespers.lic.sticheron.2,ch.vespers.lic.verse.30,"+me+"vespers.lic.sticheron.3,"+
			"common.glory,"+tp+"vespers.lic.glory,common.and_now,"+me+"vespers.lic.glory_now") {
		t.Errorf("«Господи, воззвах» on 10: %s", lic)
	}
	r := refs(p.Slots["paremias"])
	if !strings.HasSuffix(r, me+"vigil.paremia.4,lit.wisdom,"+me+"vigil.paremia.5.title,lit.let_us_attend,"+me+"vigil.paremia.5,"+
		"lit.wisdom,"+me+"vigil.paremia.1.title,lit.let_us_attend,"+me+"vigil.paremia.1,lit.wisdom,"+me+"vigil.paremia.2.title,"+
		"lit.let_us_attend,"+me+"vigil.paremia.2,lit.wisdom,"+me+"vigil.paremia.3.title,lit.let_us_attend,"+me+"vigil.paremia.3") ||
		strings.Count(r, "lit.wisdom,") != 8 {
		t.Errorf("the readings, the feast's five after the day's: %s", r)
	}
	check(t, p, map[string]string{"troparia": me + "troparion.1,common.glory_now," + tp + "vespers.troparion.1"})
	if a := refs(p.Slots["aposticha"]); !strings.HasSuffix(a, "common.glory,"+me+"vespers.aposticha.glory_now,common.and_now,"+tp+"vespers.aposticha.glory_now") {
		t.Errorf("the aposticha: %s", a)
	}
}
