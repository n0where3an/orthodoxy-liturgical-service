package liturgy

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

// The eve of the Annunciation on a weekday of the Fast (Типикон, гл. 48):
// without the Presanctified, with it on Wednesday.
func TestAnnunciationLentEve(t *testing.T) {
	const lic = "me.03.25.vespers.lic."
	f := Facts{LentVespersDay: "w4_mon", LentVespers: map[string]string{
		"lic.idiomelon.1": "idiom", "lic.prosomoion.1": "pr1", "lic.prosomoion.2": "pr2", "lic.prosomoion.3": "pr3",
		"aposticha.idiomelon": "apidiom", "aposticha.martyricon": "mart", "aposticha.glory_now": "theot",
	}}
	t.Run("«подобны 3, Триоди: и праздника 5»", func(t *testing.T) {
		items, err := annunciationVigil("lord_i_call", SlotSelector{Part: "lent_eve"}, f)
		if err != nil {
			t.Fatal(err)
		}
		s := refs(items)
		if !strings.HasPrefix(s, "ch.vespers.lic.verse.23,pr1,") || strings.Count(s, lic+"sticheron.1") != 2 ||
			strings.Count(s, lic+"sticheron.3") != 1 || strings.Contains(s, "idiom") ||
			!strings.HasSuffix(s, "ch.vespers.lic.verse.30,"+lic+"sticheron.3,common.glory_now,"+lic+"glory_now") {
			t.Error(s)
		}
	})
	t.Run("Wednesday: the idiomelon twice before them", func(t *testing.T) {
		items, err := annunciationVigil("lord_i_call", SlotSelector{Part: "wednesday"}, f)
		if err != nil {
			t.Fatal(err)
		}
		if s := refs(items); !strings.HasPrefix(s, "ch.vespers.lic.verse.21,idiom,ch.vespers.lic.verse.22,idiom,ch.vespers.lic.verse.23,pr1,") ||
			!strings.HasSuffix(s, lic+"sticheron.3,common.glory_now,"+lic+"glory_now") {
			t.Error(s)
		}
	})
	t.Run("the feast's three readings", func(t *testing.T) {
		items, err := annunciationVigil("paremias", SlotSelector{Part: "lent_eve"}, f)
		if err != nil || len(items) != 12 || items[11].Ref != "me.03.25.vigil.paremia.3" {
			t.Fatalf("%v %v", refs(items), err)
		}
	})
	t.Run("the aposticha: «Слава, и ныне: Днесь радость»", func(t *testing.T) {
		items, err := annunciationVigil("aposticha", SlotSelector{Part: "lent_eve"}, f)
		if err != nil {
			t.Fatal(err)
		}
		if s := refs(items); s != "apidiom,ch.vespers.aposticha.verse.2,apidiom,ch.vespers.aposticha.verse.3,mart,common.glory_now,me.03.25.vespers.aposticha.glory_now" {
			t.Error(s)
		}
	})
}

// «Аще же день постен, Слава, и ныне: Благовествует Гавриил».
func TestAnnunciationLitiyaFastDay(t *testing.T) {
	for _, c := range []struct {
		weekday time.Weekday
		offset  int
		want    string
	}{
		{time.Tuesday, -26, "common.glory_now,me.03.25.vigil.litiya.now"},
		{time.Saturday, -22, "common.glory,me.03.25.vigil.litiya.glory,common.and_now,me.03.25.vigil.litiya.now"},
	} {
		f := Facts{Day: calendar.DayContext{Weekday: c.weekday, PaschaOffset: c.offset}}
		items, err := annunciationVigil("litiya", SlotSelector{}, f)
		if err != nil {
			t.Fatal(err)
		}
		if s := refs(items); !strings.HasSuffix(s, c.want) {
			t.Errorf("%v: %s", c.weekday, s)
		}
	}
}

// Great Tuesday: «Слава, дне: Душевною леностию… Слава, праздника. Да
// веселятся небеса: И ныне, дне, глас 6: Егда приидеши во славе».
func TestAnnunciationHolyWeekMatins(t *testing.T) {
	f := Facts{TriodionDay: "great_tue", Triodion: map[string]string{
		"matins.sedalen.1": "sed1", "kontakion": "kont", "ikos": "ikos", "matins.exapostilarion": "chertog",
		"matins.praises.sticheron.1": "pr1", "matins.praises.sticheron.2": "pr2", "matins.praises.glory_now": "prgn",
		"matins.aposticha.sticheron.1": "ap1", "matins.aposticha.sticheron.2": "ap2", "matins.aposticha.sticheron.3": "ap3",
		"matins.aposticha.glory_now": "apgn",
	}}
	get := func(name string) string {
		items, err := annunciationHolyWeek(name, SlotSelector{}, f)
		if err != nil {
			t.Fatal(err)
		}
		return refs(items)
	}
	if s := get("sedalny_1"); s != "sed1,common.glory_now,sed1" {
		t.Error(s)
	}
	if s := get("exapostilaria"); s != "me.03.25.matins.exapostilarion.1,common.glory,chertog,common.and_now,me.03.25.matins.exapostilarion.2" {
		t.Error(s)
	}
	if s := get("praises"); strings.Count(s, "me.03.25.vigil.praises.") != 5 || !strings.HasSuffix(s, "common.glory,pr2,common.and_now,me.03.25.vigil.praises.now") {
		t.Error(s)
	}
	if s := get("aposticha"); s != "ap1,ch.matins.aposticha.verse.2,ap2,ch.matins.aposticha.verse.3,ap3,common.glory,me.03.25.vigil.praises.glory,common.and_now,ap2" {
		t.Error(s)
	}
	if _, err := annunciationHolyWeek("sedalen", SlotSelector{}, Facts{TriodionDay: "great_tue", Triodion: map[string]string{}}); err == nil {
		t.Error("no error without the day's kontakion")
	}
}

// The 5th week: the forefeast moved before the Great Canon, the Great Canon
// to Tuesday.
func TestAnnunciationFifthWeekTransfers(t *testing.T) {
	md := func(d int) calendar.MonthDay { return calendar.MonthDay{Month: time.March, Day: d} }
	for _, c := range []struct {
		year, day, menaion int
		moved              bool
	}{
		{2038, 23, 24, false}, // the feast on Wednesday: the forefeast on Monday
		{2038, 24, 23, true},  // the Great Canon on Tuesday
		{2011, 23, 23, true},  // the feast on Thursday: the Great Canon on Tuesday
		{2011, 24, 24, false},
		{2079, 23, 24, false}, // the feast on Friday: the forefeast on Wednesday
		{2079, 24, 23, false}, // Thursday: the Great Canon in its place
		{2026, 23, 23, false},
	} {
		day := liturgicalDay(calendar.MustJDate(c.year, time.March, c.day))
		if day.Menaion != md(c.menaion) || greatCanonMoved(day) != c.moved {
			t.Errorf("%d-03-%d: Menaion %v, Great Canon moved %v", c.year, c.day, day.Menaion, greatCanonMoved(day))
		}
	}
}

// The Annunciation on Great Thursday, Friday and Saturday (Типикон, гл.
// 48): the feast's matins joined with the day's.
func TestAnnunciationGreatThuSatMatins(t *testing.T) {
	g := lentenCorpusGenerator(t)
	const me = "me.03.25."
	for _, c := range []struct {
		year int
		rule string
		want map[string]string // slot: a substring of its references
	}{
		{2061, "matins.annunciation.great_thursday", map[string]string{
			"troparia":     me + "troparion.1x2,common.glory_now,tp.great_thu.troparion",
			"canon_1_3":    "tp.great_thu.canon.ode.1.irmos,common.glory_to_thee_our_god,tp.great_thu.canon.ode.1.troparion.1",
			"canon_9":      "troparion.5,tp.great_thu.canon.ode.9.irmos,",
			"sedalen":      "tp.great_thu.kontakion,tp.great_thu.ikos,tp.great_thu.matins.sedalen,common.glory_now," + me + "matins.sedalen.1",
			"praises":      "common.glory," + me + "vigil.praises.glory,common.and_now,tp.great_thu.matins.praises.glory_now",
			"aposticha":    "common.glory,tp.great_thu.matins.aposticha.glory,common.and_now," + me + "vigil.praises.now",
			"end_troparia": "tp.great_thu.troparion,common.glory_now," + me + "troparion.1",
		}},
		{2034, "matins.annunciation.great_friday", map[string]string{
			"troparia":      me + "troparion.1x2,common.glory_now,tp.great_thu.troparion",
			"feast_gospel":  me + "matins.gospel,",
			"canon_4_6":     me + "matins.canon.1.ode.5.troparion.4,common.glory_to_thee_our_god,tp.great_fri.canon.ode.5.troparion.1",
			"canon_8":       "ch.canon.katavasia,tp.great_fri.canon.ode.8.irmos",
			"sedalen":       "tp.great_fri.kontakion,tp.great_fri.ikos,common.glory_now," + me + "matins.sedalen.1",
			"praises":       "common.and_now," + me + "vigil.praises.now",
			"aposticha":     me + "vespers.aposticha.sticheron.3,common.glory,tp.great_fri.matins.aposticha.glory",
			"end_troparion": "tp.great_fri.matins.troparion,common.glory_now," + me + "troparion.1",
		}},
		{2018, "matins.annunciation.great_saturday", map[string]string{
			"troparia":       "tp.great_sat.troparion.now,common.and_now," + me + "troparion.1",
			"feast_gospel":   me + "matins.gospel,",
			"canon_sedalen":  "tp.great_sat.canon.sedalen,common.glory_now," + me + "matins.sedalen.1",
			"canon_7_9":      "troparion.5,tp.great_sat.canon.ode.9.irmos,",
			"exapostilarion": "ch.matins.holy_is_the_lord," + me + "matins.exapostilarion.1x2",
			"praises":        me + "vigil.praises.3," + me + "vespers.aposticha.verse.2," + me + "vigil.praises.glory,common.glory,tp.great_sat.matins.praises.glory,common.and_now,oc.sun.praises.now",
		}},
	} {
		var b bytes.Buffer
		p, err := g.Generate(context.Background(), Request{Date: calendar.MustJDate(c.year, time.March, 25), Service: "matins", Params: Params{Priest: true}, Mode: "kliros", Lang: "cu"}, &b)
		if err != nil {
			t.Errorf("%d: %v", c.year, err)
			continue
		}
		if p.Rule != c.rule {
			t.Errorf("%d: rule %s", c.year, p.Rule)
		}
		for slot, w := range c.want {
			if got := refs(p.Slots[slot]); !strings.Contains(got, w) {
				t.Errorf("%d %s:\n got %s\nwant …%s…", c.year, slot, got, w)
			}
		}
	}
}
