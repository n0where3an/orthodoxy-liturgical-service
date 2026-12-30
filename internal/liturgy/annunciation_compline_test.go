package liturgy

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

// The compline in the days of the Annunciation (Типикон, гл. 48): the 23rd's
// saint moved to compline, the Saturday's four-ode canon on Thursday evening.
func TestAnnunciationCompline(t *testing.T) {
	g := lentenCorpusGenerator(t)
	for _, c := range []struct {
		year, day int
		rule      string
		slot      string
		want      string
	}{
		// The feast on Wednesday (Thursday) of the 5th week: «минеи же святаго поем на повечерии».
		{2038, 24, "compline.great.lent.mon_wed", "saint_canon", "ch.canon.ode.1,sl.vespers.most_holy_theotokos_save_us,oc."},
		{2079, 24, "compline.great.lent.mon_wed", "saint_canon", "ch.canon.ode.1,sl.vespers.most_holy_theotokos_save_us,oc."},
		// The feast on Saturday: «четверопеснца же зде не поем, но поем напреди, в четверток на повечерии».
		{2040, 24, "compline.great.lent.tue_thu", "four_ode", "ch.canon.ode.6,tp.sat_lent3.canon.ode.6.irmos"},
		{2063, 24, "compline.great.lent.tue_thu", "four_ode", "ch.canon.ode.6,tp.sat_akathist.canon.1.ode.6.irmos"},
		// The feast on Friday, its leave-taking on Saturday: at the eve's great compline.
		{2062, 25, "compline.annunciation.saturday", "four_ode", "ch.canon.ode.6,tp.sat_lent4.canon.ode.6.irmos"},
	} {
		d := calendar.MustJDate(c.year, time.March, c.day)
		var b bytes.Buffer
		p, err := g.Generate(context.Background(), Request{Date: d, Service: "compline", Params: Params{Priest: true}, Mode: "kliros", Lang: "cu"}, &b)
		if err != nil {
			t.Errorf("%v: %v", d, err)
			continue
		}
		if p.Rule != c.rule {
			t.Errorf("%v: rule %s, want %s", d, p.Rule, c.rule)
		}
		if got := refs(p.Slots[c.slot]); !strings.HasPrefix(got, c.want) {
			t.Errorf("%v %s: %s, want %s…", d, c.slot, got[:min(len(got), 200)], c.want)
		}
	}
	// Not on an ordinary Friday of the Fast.
	d := calendar.MustJDate(2026, time.March, 7)
	var b bytes.Buffer
	if p, err := g.Generate(context.Background(), Request{Date: d, Service: "compline", Params: Params{Priest: true}, Mode: "kliros", Lang: "cu"}, &b); err == nil && (len(p.Slots["four_ode"]) > 0 || len(p.Slots["moved_saint"]) > 0 || len(p.Slots["saint_canon"]) > 0) {
		t.Errorf("%v: an Annunciation canon at compline", d)
	}
}
