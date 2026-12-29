package liturgy

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

// The matins of Wednesday and Friday of the Cross week (Богослужебные
// указания 2026, 18 and 20 March): the Cross's canon with the triodes.
func TestCrossWeekMatins(t *testing.T) {
	g := lentenCorpusGenerator(t)
	for _, c := range []struct {
		day  int
		want map[string][]string // slot: substrings of its references, in order
	}{
		{5, map[string][]string{ // Wednesday
			// «канон Креста без ирмоса на 4», the irmos before the verses
			"canon_1_3": {"ch.canon.ode.1,tp.w4_wed.cross.ode.1.irmos,tp.w4_wed.cross.ode.1.troparion.1",
				// the 3rd: the Cross's with its irmos, the triodes, their irmos the katavasia
				"ch.canon.ode.3,tp.w4_wed.cross.ode.3.irmos,tp.w4_wed.cross.ode.3.troparion.1",
				"tp.w4_wed.canon.1.ode.3.1.troparion", "ch.canon.katavasia,tp.w4_wed.canon.2.ode.3.katavasia"},
			"sedalen": {"tp.w4_wed.matins.sedalen.ode3.1,common.glory,tp.w4_wed.matins.sedalen.ode3.glory,common.and_now,tp.w4_wed.matins.sedalen.ode3.now"},
			// the 6th: no irmos first, the Cross's irmos the katavasia
			"canon_4_6":     {"ch.canon.ode.6,tp.w4_wed.cross.ode.6.troparion.1", "ch.canon.katavasia,tp.w4_wed.cross.ode.6.katavasia"},
			"kontakion":     {"tp.w4_wed.cross.kontakion,tp.w4_wed.cross.ikos"},
			"exapostilaria": {"photagogikon.wed", "tp.w4_wed.matins.exapostilarion,common.glory_now,tp.w4_wed.matins.exapostilarion.theotokion"},
			"aposticha":     {"common.glory,tp.w4_wed.matins.aposticha.glory,common.and_now,tp.w4_wed.matins.aposticha.theotokion"},
		}},
		{7, map[string][]string{ // Friday
			"canon_1_3":     {"ch.canon.ode.3,tp.w4_fri.cross.ode.3.troparion.1", "ch.canon.katavasia,tp.w4_fri.cross.ode.3.irmos"},
			"sedalen":       {"tp.w4_fri.matins.sedalen.ode3.1,common.glory_now,tp.w4_fri.matins.sedalen.ode3.now"},
			"canon_4_6":     {"ch.canon.ode.5,tp.w4_fri.cross.ode.5.irmos", "tp.w4_fri.canon.2.ode.5.katavasia"},
			"canon_7_8":     {"tp.w4_fri.cross.ode.8.triadikon,tp.w4_fri.cross.ode.8.theotokion,tp.w4_fri.canon.1.ode.8.1.troparion"},
			"exapostilaria": {"photagogikon.fri"},
		}},
	} {
		d := calendar.MustJDate(2026, time.March, c.day)
		var b bytes.Buffer
		p, err := g.Generate(context.Background(), Request{Date: d, Service: "matins", Params: Params{Priest: true}, Mode: "kliros", Lang: "cu"}, &b)
		if err != nil {
			t.Errorf("%v: %v", d, err)
			continue
		}
		if p.Rule != "matins.triodion.cross_weekday" {
			t.Errorf("%v: rule %s", d, p.Rule)
		}
		for slot, ws := range c.want {
			got := refs(p.Slots[slot])
			at := 0
			for _, w := range ws {
				i := strings.Index(got[at:], w)
				if i < 0 {
					t.Errorf("%v %s:\n got %s\nwant …%s…", d, slot, got, w)
					break
				}
				at += i + len(w)
			}
		}
		if strings.Contains(refs(p.Slots["canon_1_3"]), "me.") {
			t.Errorf("%v: the Menaion's canon at matins", d)
		}
	}
}

// The hours and typika of Wednesday and Friday of the Cross week: «на часах
// и на изобразительных – кондак Триоди (Креста), глас 7-й».
func TestCrossWeekHoursKontakion(t *testing.T) {
	g := lentenCorpusGenerator(t)
	for _, day := range []int{5, 7} {
		d := calendar.MustJDate(2026, time.March, day)
		td := map[int]string{5: "w4_wed", 7: "w4_fri"}[day]
		for _, svc := range []string{"first_hour", "third_hour", "sixth_hour", "ninth_hour", "typika"} {
			var b bytes.Buffer
			p, err := g.Generate(context.Background(), Request{Date: d, Service: svc, Params: Params{Priest: true}, Mode: "kliros", Lang: "cu"}, &b)
			if err != nil {
				t.Errorf("%v %s: %v", d, svc, err)
				continue
			}
			got := refs(p.Slots["kontakion"])
			if !strings.Contains(got, "tp."+td+".cross.kontakion") || strings.Contains(got, "kontakion.lenten") || strings.Contains(got, "day.wed") {
				t.Errorf("%v %s: kontakion %s", d, svc, got)
			}
		}
	}
}

// The Annunciation's leave-taking on the Cross week's Wednesday (2043) and
// Friday (2016): Типикон, гл. 48, 25 марта, «Во вторник вечера…».
func TestAnnunciationLeaveCrossMatins(t *testing.T) {
	g := lentenCorpusGenerator(t)
	for _, c := range []struct {
		year int
		td   string
		want map[string][]string
	}{
		{2043, "w4_wed", map[string][]string{
			// «канон праздника, со ирмосом на 6: и Креста на 4»; with the
			// triode, its irmos last.
			"canon_1_3": {"ch.canon.ode.1,me.03.26.matins.canon.1.ode.1.irmos,me.03.26.matins.canon.1.ode.1.troparion.1",
				"me.03.26.matins.canon.1.ode.1.troparion.3,tp.w4_wed.cross.ode.1.troparion.1",
				"tp.w4_wed.canon.1.ode.3.1.troparion", "ch.canon.katavasia,tp.w4_wed.canon.2.ode.3.katavasia"},
			// «кондак и икос праздника, и седален Триоди. Слава, и ныне, праздника»
			"sedalen":   {"me.03.25.kontakion.1,me.03.25.matins.ikos.1,tp.w4_wed.matins.sedalen.ode3.1,common.glory_now,me.03.25.matins.sedalen.1"},
			"canon_4_6": {"ch.canon.ode.6,me.03.26.matins.canon.1.ode.6.troparion.1", "ch.canon.katavasia,me.03.26.matins.canon.1.ode.6.irmos"},
			"kontakion": {"tp.w4_wed.cross.kontakion,tp.w4_wed.cross.ikos"},
			// «На хвалитех стихиры Креста, на 4: писаны во вторник вечера»
			"praises":   {"tp.w4_tue.vespers.lic.prosomoion.4", "tp.w4_tue.vespers.lic.prosomoion.6,common.glory_now,me.03.26.matins.praises.now"},
			"aposticha": {"common.glory,tp.w4_wed.matins.aposticha.glory,common.and_now,tp.w4_wed.matins.aposticha.theotokion"},
		}},
		{2016, "w4_fri", map[string][]string{
			"canon_1_3": {"ch.canon.ode.3,me.03.26.matins.canon.1.ode.3.troparion.1", "ch.canon.katavasia,me.03.26.matins.canon.1.ode.3.irmos"},
			"sedalen":   {"tp.w4_fri.matins.sedalen.ode3.1,common.glory_now,me.03.25.matins.sedalen.1"},
			"canon_4_6": {"ch.canon.ode.5,me.03.26.matins.canon.1.ode.5.irmos", "tp.w4_fri.canon.2.ode.5.katavasia"},
			"praises":   {"tp.w4_thu.vespers.lic.prosomoion.1", "tp.w4_thu.vespers.lic.prosomoion.3,common.glory_now,me.03.26.matins.praises.now"},
		}},
	} {
		d := calendar.MustJDate(c.year, time.March, 26)
		var b bytes.Buffer
		p, err := g.Generate(context.Background(), Request{Date: d, Service: "matins", Params: Params{Priest: true}, Mode: "kliros", Lang: "cu"}, &b)
		if err != nil {
			t.Errorf("%v: %v", d, err)
			continue
		}
		if p.Rule != "matins.annunciation.leave_cross" {
			t.Errorf("%v: rule %s", d, p.Rule)
		}
		for slot, ws := range c.want {
			got := refs(p.Slots[slot])
			at := 0
			for _, w := range ws {
				i := strings.Index(got[at:], w)
				if i < 0 {
					t.Errorf("%v %s:\n got %s\nwant …%s…", d, slot, got, w)
					break
				}
				at += i + len(w)
			}
		}
		all := refs(p.Slots["canon_1_3"]) + refs(p.Slots["canon_4_6"]) + refs(p.Slots["canon_7_8"]) + refs(p.Slots["canon_9"])
		if strings.Contains(all, ".cross.ode.1.irmos") {
			t.Errorf("%v: the Cross's irmos with the feast's", d)
		}
		if strings.Contains(all, "me.03.26.matins.canon.2") {
			t.Errorf("%v: the Archangel's canon («во ин день, или на повечерии»)", d)
		}
		if ex := refs(p.Slots["exapostilaria"]); strings.Contains(ex, "exapostilarion") {
			t.Errorf("%v: «светилен троичен» alone: %s", d, ex)
		}
	}
}

// The Annunciation's leave-taking on the 5th week's Thursday (2038, the feast
// on Wednesday, the Great Canon on Tuesday): «отдание поем благовещения в
// четверток, на утрени с трипеснцем апостольским, якоже явленно есть в
// понедельник».
func TestAnnunciationLeaveW5ThuMatins(t *testing.T) {
	g := lentenCorpusGenerator(t)
	d := calendar.MustJDate(2038, time.March, 26)
	var b bytes.Buffer
	p, err := g.Generate(context.Background(), Request{Date: d, Service: "matins", Params: Params{Priest: true}, Mode: "kliros", Lang: "cu"}, &b)
	if err != nil {
		t.Fatal(err)
	}
	if p.Rule != "matins.annunciation.synaxis" {
		t.Errorf("rule %s", p.Rule)
	}
	for slot, w := range map[string]string{
		"sedalny_2": "tp.w5_thu.great.sedalen.1,common.glory_now,tp.w5_thu.great.sedalen.3",
		"sedalny_3": "tp.w5_thu.great.sedalen.2,common.glory_now,tp.w5_thu.great.sedalen.3",
		// the feast's canon and the Archangel's, the apostles' triodes at 4, 8, 9
		"canon_4_6": "me.03.26.matins.canon.2.ode.4.theotokion,tp.w5_thu.canon.1.ode.4.1.troparion",
		"canon_9":   "ch.canon.katavasia,tp.w5_thu.canon.2.ode.9.katavasia",
		"kontakion": "me.03.26.kontakion.1",
		"praises":   "me.03.26.matins.praises.sticheron.4,common.glory_now,me.03.26.matins.praises.now",
		"aposticha": "tp.w5_thu.matins.aposticha.martyricon,common.glory_now,tp.w5_thu.matins.aposticha.theotokion",
	} {
		if got := refs(p.Slots[slot]); !strings.Contains(got, w) {
			t.Errorf("%s:\n got %s\nwant …%s…", slot, got, w)
		}
	}
	if all := refs(p.Slots["canon_1_3"]) + refs(p.Slots["canon_4_6"]); strings.Contains(all, "great.") {
		t.Errorf("the Great Canon at the leave-taking: %s", all)
	}
}
