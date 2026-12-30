package liturgy

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

// The midnight office of Holy Week (Типикон, гл. 49): Monday to Wednesday the
// Lenten office with the bows; Thursday and Friday without them, each with
// its dismissal; none after the vigil of Palm Sunday or of the Annunciation.
func TestHolyWeekMidnight(t *testing.T) {
	g := lentenCorpusGenerator(t)
	gen := func(d calendar.JDate) (*Plan, error) {
		var b bytes.Buffer
		return g.Generate(context.Background(), Request{Date: d, Service: "midnight_office", Params: Params{Priest: true}, Mode: "kliros", Lang: "cu"}, &b)
	}
	lent := []string{"#lent_bows_start_rubric", "#lent_metania_k1", "#lent_metania_k3", "#lent_metania_creed", "lent_metania_come",
		"lent_metania_trisagion_2", "ch.lent.o_god_cleanse_me", "ch.gcompline.ephrem.3,ch.midnight.prayer.master"}
	for _, c := range []struct {
		date      calendar.JDate
		rule      string
		in, notIn []string
	}{
		{calendar.MustJDate(2027, time.April, 13), "midnight.holy_week", append(lent, "sl.dismissal.prefix.holy_week"),
			[]string{"ch.midnight.prayer.basil"}},
		{calendar.MustJDate(2027, time.April, 16), "midnight.holy_week.thursday_friday", []string{"sl.dismissal.prefix.great_thursday"},
			[]string{"#lent_metania_k1", "ch.lent.o_god_cleanse_me", "ch.midnight.prayer.basil", "sl.dismissal.prefix.holy_week"}},
		{calendar.MustJDate(2027, time.April, 17), "midnight.holy_week.thursday_friday", []string{"sl.dismissal.prefix.passion"},
			[]string{"#lent_metania_k1", "ch.gcompline.ephrem.1"}},
	} {
		p, err := gen(c.date)
		if err != nil {
			t.Errorf("%v: %v", c.date, err)
			continue
		}
		if p.Rule != c.rule {
			t.Errorf("%v: rule %s, want %s", c.date, p.Rule, c.rule)
		}
		all := planRefs(t, p)
		for _, r := range c.in {
			if !strings.Contains(all, r) {
				t.Errorf("%v: no %s", c.date, r)
			}
		}
		for _, r := range c.notIn {
			if strings.Contains(all, r) {
				t.Errorf("%v: %s", c.date, r)
			}
		}
	}
	for d, rule := range map[calendar.JDate]string{
		calendar.MustJDate(2027, time.April, 12): "midnight.palm",
		calendar.MustJDate(2026, time.March, 25): "midnight.holy_week.annunciation",
	} {
		_, err := gen(d)
		var ue *UnsupportedError
		if !errors.As(err, &ue) || ue.Rule != rule {
			t.Errorf("%v: %v, want unsupported %s", d, err, rule)
		}
	}
}
