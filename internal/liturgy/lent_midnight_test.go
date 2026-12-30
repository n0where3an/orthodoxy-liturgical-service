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

// The midnight office of Great Lent (Типикон, гл. 48, 49): the weekdays with
// the bows; Monday of the first week only three great bows with the prayer of
// St Ephrem; the day of the Great Canon without the bows; the Saturdays and
// Sundays of the Octoechos; Lazarus Saturday with its troparion and kontakion;
// the Annunciation in Holy Week.
func TestLentMidnight(t *testing.T) {
	g := lentenCorpusGenerator(t)
	gen := func(d calendar.JDate) (*Plan, error) {
		var b bytes.Buffer
		return g.Generate(context.Background(), Request{Date: d, Service: "midnight_office", Params: Params{Priest: true}, Mode: "kliros", Lang: "cu"}, &b)
	}
	lent := []string{"#lent_bows_start_rubric", "#lent_metania_k1", "#lent_metania_creed", "lent_metania_come",
		"ch.lent.o_god_cleanse_me", "ch.gcompline.ephrem.3,ch.midnight.prayer.master", "ch.midnight.prayer.basil"}
	for _, c := range []struct {
		date      calendar.JDate
		rule      string
		in, notIn []string
	}{
		// 2027: Pascha on 19 April O.S.
		{calendar.MustJDate(2027, time.March, 2), "midnight.lent.first_monday",
			[]string{"ch.gcompline.ephrem.3,ch.midnight.prayer.master", "ch.midnight.prayer.basil"},
			[]string{"#lent_bows_start_rubric", "#lent_metania_k1", "ch.lent.o_god_cleanse_me"}},
		{calendar.MustJDate(2027, time.March, 3), "midnight.lent", lent, nil},
		{calendar.MustJDate(2027, time.April, 2), "midnight.lent.great_canon", []string{"ps.kathisma.17.1"},
			[]string{"#lent_metania_k1", "ch.gcompline.ephrem.1", "ch.lent.o_god_cleanse_me"}},
		{calendar.MustJDate(2027, time.March, 14), "midnight.saturday", []string{"ps.kathisma.9.1"}, []string{"ch.gcompline.ephrem.1"}},
		{calendar.MustJDate(2027, time.April, 11), "midnight.lazarus",
			[]string{"ps.kathisma.9.1", "tp.lazarus.troparion", "tp.lazarus.kontakion"},
			[]string{"ch.midnight.prayer.remember", "ch.gcompline.ephrem.1"}},
		// The Annunciation on Great Friday and Saturday.
		{calendar.MustJDate(2034, time.March, 25), "midnight.holy_week.thursday_friday", []string{"sl.dismissal.prefix.passion"},
			[]string{"#lent_metania_k1"}},
		{calendar.MustJDate(2029, time.March, 25), "midnight.great_saturday.annunciation",
			[]string{"tp.great_sat.troparion,common.glory_now,me.03.25.troparion.1", "tp.great_sat.kontakion,common.glory_now,me.03.25.kontakion.1"},
			[]string{"ch.midnight.prayer.remember"}},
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
	// The Annunciation on Great Monday: the vigil on Palm Sunday evening; in
	// Lent after its vigil.
	for d, rule := range map[calendar.JDate]string{
		calendar.MustJDate(2031, time.March, 25): "midnight.holy_week.annunciation",
		calendar.MustJDate(2033, time.March, 25): "midnight.vigil",
	} {
		_, err := gen(d)
		var ue *UnsupportedError
		if !errors.As(err, &ue) || ue.Rule != rule {
			t.Errorf("%v: %v, want unsupported %s", d, err, rule)
		}
	}
}
