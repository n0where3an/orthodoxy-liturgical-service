package liturgy

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

// The vespers of the Sunday evenings of Lent 2026 (Богослужебные указания
// 2026, 22 February: «Образец совершения вечерни накануне понедельника
// Четыредесятницы»), dated by the Monday.
func TestLentSundayEveningVespers(t *testing.T) {
	g := lentenCorpusGenerator(t)
	for _, c := range []struct {
		m, d int
		td   string
		prok string
	}{
		{2, 10, "w1_mon", "tp.w3_mon.eve.prok"}, // Forgiveness Sunday: «Не отврати»
		{2, 17, "w2_mon", "tp.w4_mon.eve.prok"}, // «Дал еси достояние»
		{3, 3, "w4_mon", "tp.w4_mon.eve.prok"},
		{3, 10, "w5_mon", "tp.w3_mon.eve.prok"},
		{3, 17, "w6_mon", "tp.w4_mon.eve.prok"},
	} {
		d := calendar.MustJDate(2026, time.Month(c.m), c.d)
		var b bytes.Buffer
		p, err := g.Generate(context.Background(), Request{Date: d, Service: "vespers", Params: Params{Priest: true}, Mode: "kliros", Lang: "cu"}, &b)
		if err != nil {
			t.Errorf("%v: %v", d, err)
			continue
		}
		if p.Rule != "vespers.triodion.sunday_evening" {
			t.Errorf("%v: rule %s", d, p.Rule)
		}
		lic := refs(p.Slots["lord_i_call"])
		// «Октоиха покаянны – 4 (2 из стиховных стихир на вечерне в Неделю
		// вечера и 2 из стиховных стихир на утрене понедельника)», Триоди 3, Минеи 3.
		for _, w := range []string{".mon.vespers.aposticha.sticheron.1", ".mon.vespers.aposticha.sticheron.2",
			".mon.matins.aposticha.sticheron.1", ".mon.matins.aposticha.sticheron.2",
			"tp." + c.td + ".eve.lic.1", "tp." + c.td + ".eve.lic.3", "vespers.lic.sticheron"} {
			if !strings.Contains(lic, w) {
				t.Errorf("%v «Господи, воззвах»: %s\nwant …%s…", d, lic, w)
			}
		}
		if strings.Contains(lic, "aposticha.sticheron.3") {
			t.Errorf("%v: the Octoechos martyricon at «Господи, воззвах»: %s", d, lic)
		}
		if got := refs(p.Slots["prokeimenon"]); got != c.prok {
			t.Errorf("%v prokeimenon: %s, want %s", d, got, c.prok)
		}
		ap := refs(p.Slots["aposticha"])
		// «Слава, самогласен в минеи, аще имать: и ныне, бгородичен по
		// гласу минеи» (17 February, St Theodore); else the Triodion's.
		theot := "common.glory_now,tp." + c.td + ".eve.theotokion"
		if c.m == 2 && c.d == 17 {
			theot = "common.glory,me.02.17.vespers.aposticha.glory,common.and_now,me.02.17.vespers.aposticha.theotokion"
		}
		for _, w := range []string{"tp." + c.td + ".eve.idiomelon", "tp." + c.td + ".eve.second", "tp." + c.td + ".eve.martyr", theot} {
			if !strings.Contains(ap, w) {
				t.Errorf("%v aposticha: %s\nwant …%s…", d, ap, w)
			}
		}
		out := b.String()
		if strings.Contains(out, "ps.kathisma") {
			t.Errorf("%v: a kathisma", d)
		}
	}
}

// The Sunday evening with the Annunciation's forefeast or leave-taking on
// Monday (Типикон, гл. 48, 24 and 26 марта).
func TestLentSundayEveningAnnunciation(t *testing.T) {
	g := lentenCorpusGenerator(t)
	for _, c := range []struct {
		year, day int
		td        string
		lic, ap   []string
	}{
		// Forefeast: «октоиха покаянныя 4, и Триоди 3, и предпразднства 3.
		// Слава, и ныне, предпразднства»; aposticha «Языка егоже не ведяше».
		{2043, 24, "w4_mon", []string{".mon.vespers.aposticha.sticheron.1", "tp.w4_mon.eve.lic.3", "me.03.24.vespers.lic.sticheron.3", "common.glory_now,me.03.24.vespers.lic.glory_now"},
			[]string{"tp.w4_mon.eve.martyr,common.glory_now,me.03.24.matins.aposticha.glory_now"}},
		// Leave-taking: «Триоди 3: и праздника 4: и архангела 3. Слава, и ныне, праздника».
		{2019, 26, "w5_mon", []string{"tp.w5_mon.eve.lic.3", "me.03.25.lent.lic.1,ch.vespers.lic.verse.25,me.03.25.lent.lic.1", "me.03.25.lent.lic.archangel.3,common.glory_now,me.03.25.vespers.lic.glory_now"},
			[]string{"tp.w5_mon.eve.martyr,common.glory_now,me.03.25.vespers.aposticha.glory_now"}},
	} {
		d := calendar.MustJDate(c.year, time.March, c.day)
		var b bytes.Buffer
		p, err := g.Generate(context.Background(), Request{Date: d, Service: "vespers", Params: Params{Priest: true}, Mode: "kliros", Lang: "cu"}, &b)
		if err != nil {
			t.Errorf("%v: %v", d, err)
			continue
		}
		if want := map[int]string{24: "vespers.annunciation.sunday_evening_forefeast", 26: "vespers.annunciation.sunday_evening_leave"}[c.day]; p.Rule != want {
			t.Errorf("%v: rule %s, want %s", d, p.Rule, want)
		}
		for slot, ws := range map[string][]string{"lord_i_call": c.lic, "aposticha": c.ap} {
			got := refs(p.Slots[slot])
			for _, w := range ws {
				if !strings.Contains(got, w) {
					t.Errorf("%v %s: %s\nwant …%s…", d, slot, got, w)
				}
			}
		}
		if lic := refs(p.Slots["lord_i_call"]); c.day == 26 && strings.Contains(lic, "oc.") {
			t.Errorf("%v: the Octoechos at the leave-taking: %s", d, lic)
		}
	}
}
