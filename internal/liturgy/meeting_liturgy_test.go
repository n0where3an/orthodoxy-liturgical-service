package liturgy

import (
	"strings"
	"testing"
	"time"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

// The Meeting on meatfare Sunday (2026): the Sunday, the Triodion and the
// feast (the Menaion, 2 February, the 2nd Mark chapter).
func TestMeetingOnMeatfareSunday(t *testing.T) {
	d := calendar.MustJDate(2026, time.February, 2)
	if triodionDay(calendar.NewDayContext(d)) != "meatfare" {
		t.Fatalf("2026-02-02: not meatfare Sunday")
	}
	c := triodionCorpus(d, "meatfare", true)
	const me = "me.02.02."
	c.ids = append(c.ids, me+"troparion.1", me+"kontakion.1", me+"lit.entrance", me+"lit.prokeimenon", me+"lit.prokeimenon.verse",
		me+"lit.apostle", me+"lit.gospel", me+"lit.alleluia.verse.1", me+"lit.alleluia.verse.2", me+"lit.kinonik",
		me+"matins.canon.1.ode.9.irmos")
	for k := 1; k <= 3; k++ {
		c.ids = append(c.ids, me+"matins.canon.1.ode.6.troparion."+itoa(k))
	}
	c.tones[me+"lit.prokeimenon"], c.tones[me+"lit.alleluia.verse.1"] = 3, 8
	p, err := planLiturgy(t, c, d)
	if err != nil {
		t.Fatal(err)
	}
	if p.Rule != "liturgy.meeting.triodion_sunday" {
		t.Fatalf("rule %s", p.Rule)
	}
	o, tp := "oc."+itoa(calendar.NewDayContext(d).Tone)+".sun.", "tp.meatfare."
	check(t, p, map[string]string{
		"entrance":         me + "lit.entrance",
		"troparia":         o + "troparion," + me + "troparion.1,common.glory," + tp + "kontakion,common.and_now," + me + "kontakion.1",
		"kinonik":          "sl.kinonik.sun," + me + "lit.kinonik,common.alleluia.thrice",
		"dismissal_prefix": "sl.dismissal.prefix.sunday",
	})
	if p.Slots["entrance"][0].Performer != Litanist {
		t.Errorf("entrance verse: %s", p.Slots["entrance"][0].Performer)
	}
	for slot, want := range map[string]string{
		"prokeimena": "lit.prokeimenon.tone.3," + tp + "lit.prokeimenon,",
		"apostles":   "lit.wisdom,lect.ap.35.0.announce,lit.let_us_attend,lect.ap.35.0," + me + "lit.apostle",
		"gospels":    "lect.gos.35.0.announce,sl.lit.glory_to_thee_o_lord,lit.let_us_attend,lect.gos.35.0," + me + "lit.gospel",
	} {
		if got := refs(p.Slots[slot]); !strings.HasPrefix(got, want) {
			t.Errorf("%s: %s", slot, got)
		}
	}
	if got := refs(p.Slots["prokeimena"]); !strings.HasSuffix(got, "lit.prokeimenon.tone.3,"+me+"lit.prokeimenon,"+me+"lit.prokeimenon") {
		t.Errorf("prokeimena: %s", got)
	}
	if got := refs(p.Slots["alleluia"]); !strings.HasSuffix(got, me+"lit.alleluia.verse.1,common.alleluia.thrice") {
		t.Errorf("alleluia: %s", got)
	}
	b := refs(p.Slots["antiphon_3"])
	if !strings.Contains(b, o+"lit.beatitudes.4,ch.typika.beatitudes.5,"+tp+"canon.ode.3.troparion.1") ||
		!strings.Contains(b, "ch.typika.beatitudes.9,"+me+"matins.canon.1.ode.6.troparion.1") ||
		!strings.HasSuffix(b, "common.and_now,"+me+"matins.canon.1.ode.6.troparion.1") {
		t.Errorf("beatitudes: %s", b)
	}
}
