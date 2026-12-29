package liturgy

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

// Sunday evenings of Great Lent (Триодь, неделя сыропустная; Типикон, гл.
// 49): small compline with the Lenten bows, no canon of the Theotokos after
// the vigil; on the Sunday of Orthodoxy the canon of the prophets.
func TestLentSundayCompline(t *testing.T) {
	g := lentenCorpusGenerator(t)
	for _, c := range []struct {
		date        calendar.JDate
		rule        string
		canon, stch string // prefixes of the slots' refs; "" — no slot
		troparia    string
	}{
		{calendar.MustJDate(2026, time.February, 10), "compline.lent.sunday_evening", "", "", ""},
		{calendar.MustJDate(2026, time.February, 17), "compline.lent.orthodoxy_evening",
			"ch.canon.ode.1,tp.w2_mon.compline.canon.ode.1.irmos,tp.w2_mon.compline.canon.ode.1.troparion.1,tp.w2_mon.compline.canon.ode.1.troparion.2,tp.w2_mon.compline.canon.ode.1.troparion.3,common.glory,tp.w2_mon.compline.canon.ode.1.glory,common.and_now,tp.w2_mon.compline.canon.ode.1.theotokion,ch.canon.ode.3",
			"tp.w2_mon.compline.sticheron.1,tp.w2_mon.compline.sticheron.2,tp.w2_mon.compline.sticheron.3,common.glory_now,tp.w2_mon.compline.sticheron.theotokion", ""},
		{calendar.MustJDate(2026, time.March, 3), "compline.lent.sunday_evening", "", "", ""},
		{calendar.MustJDate(2026, time.March, 17), "compline.lent.sunday_evening", "", "", ""},
		// The forefeast of the Annunciation on Monday: its kontakion.
		{calendar.MustJDate(2043, time.March, 24), "compline.lent.sunday_evening", "", "", "me.03.24.kontakion"},
	} {
		var b bytes.Buffer
		p, err := g.Generate(context.Background(), Request{Date: c.date, Service: "compline", Params: Params{Priest: true}, Mode: "kliros", Lang: "cu"}, &b)
		if err != nil {
			t.Errorf("%v: %v", c.date, err)
			continue
		}
		if p.Rule != c.rule {
			t.Errorf("%v: rule %s, want %s", c.date, p.Rule, c.rule)
		}
		for slot, want := range map[string]string{"canon": c.canon, "stichera": c.stch, "troparia": c.troparia} {
			got := refs(p.Slots[slot])
			if want == "" && slot != "troparia" && got != "" || !strings.HasPrefix(got, want) {
				t.Errorf("%v %s: %.300s, want %s…", c.date, slot, got, want)
			}
		}
		if len(p.Slots["lent"]) == 0 {
			t.Errorf("%v: no Lenten bows", c.date)
		}
		// The 6th ode: «Господи, помилуй» thrice, «Слава, и ныне», the sessional hymn.
		if c.canon != "" && !strings.Contains(refs(p.Slots["canon"]), "tp.w2_mon.compline.canon.ode.6.theotokion,common.lord_have_mercyx3,common.glory_now,tp.w2_mon.compline.sedalen,ch.canon.ode.7") {
			t.Errorf("%v: no sessional hymn after the 6th ode: %s", c.date, refs(p.Slots["canon"]))
		}
	}
}

// Saturday evenings before the Sundays of Lent and Palm Sunday: the vigil, no
// compline.
func TestLentSaturdayEveningCompline(t *testing.T) {
	g := lentenCorpusGenerator(t)
	for _, d := range []calendar.JDate{
		calendar.MustJDate(2026, time.February, 16), calendar.MustJDate(2026, time.March, 9), // the Forty Martyrs on the Sunday
		calendar.MustJDate(2026, time.March, 16), calendar.MustJDate(2026, time.March, 23), // the 5th Sunday, Palm Sunday
	} {
		var b bytes.Buffer
		_, err := g.Generate(context.Background(), Request{Date: d, Service: "compline", Params: Params{Priest: true}, Mode: "kliros", Lang: "cu"}, &b)
		if err == nil || !strings.Contains(err.Error(), "не совершается") {
			t.Errorf("%v: %v, want no compline", d, err)
		}
	}
}
