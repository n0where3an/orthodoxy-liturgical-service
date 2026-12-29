package liturgy

import (
	"fmt"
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

// The afterfeast of the Meeting cut short by the Triodion (the Typikon, 2
// February): the apodosis by the weekday of the feast in the preparatory
// weeks.
func TestMeetingShortenedApodosis(t *testing.T) {
	feasts, err := LoadFeasts(dataDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		year, apodosis int // Julian day of February; 0: the feast alone
	}{
		{2027, 9}, // Sunday before the Publican: not shortened
		{2028, 5}, // Tuesday of the Prodigal's week → Friday
		{2025, 8}, // the Saturday before the Prodigal Sunday → Friday (assumed)
		{2031, 5}, // meatfare Saturday → Tuesday of cheesefare
		{2026, 6}, // meatfare Sunday → Thursday of cheesefare
		{2034, 5}, // Wednesday of cheesefare → cheesefare Saturday
		{2029, 5}, // Thursday of cheesefare → cheesefare Sunday
		{2037, 0}, // cheesefare Sunday: one day
	} {
		var got int
		for d := 2; d <= 10; d++ {
			day := calendar.NewDayContext(calendar.MustJDate(tc.year, time.February, d))
			f := feasts.At(day)
			if f == nil {
				continue
			}
			if f.ID != "meeting" {
				t.Fatalf("%d-02-%02d: feast %s", tc.year, d, f.ID)
			}
			if got != 0 {
				t.Errorf("%d-02-%02d: in the afterfeast after its apodosis", tc.year, d)
			}
			if f.IsApodosis(day) {
				got = d
			}
		}
		if got != tc.apodosis {
			t.Errorf("%d: apodosis on 02-%02d, want 02-%02d", tc.year, got, tc.apodosis)
		}
	}
}

// meetingAfterfeastCorpus: the Triodion day with the feast's units and the
// day's Menaion (the afterfeast's canon).
func meetingAfterfeastCorpus(d calendar.JDate, id string) mapCorpus {
	c := triodionCorpus(d, id, true)
	const me = "me.02.02."
	c.ids = append(c.ids, me+"troparion.1", me+"kontakion.1", me+"lit.prokeimenon", me+"lit.prokeimenon.verse",
		me+"lit.apostle", me+"lit.gospel", me+"lit.alleluia.verse.1", me+"lit.alleluia.verse.2", me+"lit.kinonik",
		me+"matins.canon.1.ode.9.irmos")
	day := "me.02." + fmt.Sprintf("%02d", calendar.NewDayContext(d).Menaion.Day) + "."
	for k := 1; k <= 3; k++ {
		c.ids = append(c.ids, me+"matins.canon.1.ode.9.troparion."+itoa(k), day+"matins.canon.1.ode.3.troparion."+itoa(k))
	}
	c.ids = append(c.ids, day+"troparion.1", day+"kontakion.1")
	c.tones[me+"lit.prokeimenon"], c.tones[me+"lit.alleluia.verse.1"] = 3, 8
	return c
}

func TestMeetingShortenedAfterfeastLiturgy(t *testing.T) {
	const me = "me.02.02."
	t.Run("apodosis moved to Thursday of cheesefare", func(t *testing.T) {
		d := calendar.MustJDate(2026, time.February, 6)
		p, err := planLiturgy(t, meetingAfterfeastCorpus(d, "cheesefare"), d)
		if err != nil {
			t.Fatal(err)
		}
		if p.Rule != "liturgy.meeting.moved_apodosis" {
			t.Fatalf("rule %s", p.Rule)
		}
		check(t, p, map[string]string{
			"troparia": me + "troparion.1,common.glory_now," + me + "kontakion.1",
			"kinonik":  me + "lit.kinonik,common.alleluia.thrice",
		})
		b := refs(p.Slots["antiphon_3"])
		if !strings.Contains(b, "ch.typika.beatitudes.6,ch.typika.beatitudes.7,"+me+"matins.canon.1.ode.9.troparion.1") ||
			strings.Contains(b, "me.02.06.") {
			t.Errorf("beatitudes: %s", b)
		}
		if got := refs(p.Slots["apostles"]); strings.Contains(got, me) || !strings.Contains(got, "lect.ap.") {
			t.Errorf("apostles: %s", got)
		}
	})
	t.Run("cheesefare Saturday in the afterfeast", func(t *testing.T) {
		d := calendar.MustJDate(2029, time.February, 4)
		p, err := planLiturgy(t, meetingAfterfeastCorpus(d, "sat_cheesefare"), d)
		if err != nil {
			t.Fatal(err)
		}
		if p.Rule != "liturgy.meeting.afterfeast_fathers" {
			t.Fatalf("rule %s", p.Rule)
		}
		tp := "tp.sat_cheesefare."
		check(t, p, map[string]string{
			"troparia": me + "troparion.1," + tp + "troparion,common.glory," + tp + "kontakion,common.and_now," + me + "kontakion.1",
			"kinonik":  me + "lit.kinonik,sl.kinonik.sat,common.alleluia.thrice",
		})
		b := refs(p.Slots["antiphon_3"])
		if !strings.Contains(b, "ch.typika.beatitudes.5,me.02.04.matins.canon.1.ode.3.troparion.1") ||
			!strings.HasSuffix(b, "common.and_now,"+tp+"canon.ode.6.troparion.1") {
			t.Errorf("beatitudes: %s", b)
		}
	})
	t.Run("apodosis on cheesefare Sunday", func(t *testing.T) {
		d := calendar.MustJDate(2029, time.February, 5)
		p, err := planLiturgy(t, meetingAfterfeastCorpus(d, "cheesefare"), d)
		if err != nil {
			t.Fatal(err)
		}
		if p.Rule != "liturgy.meeting.afterfeast_sunday" {
			t.Fatalf("rule %s", p.Rule)
		}
		o, tp := "oc."+itoa(calendar.NewDayContext(d).Tone)+".sun.", "tp.cheesefare."
		check(t, p, map[string]string{
			"troparia":         o + "troparion," + me + "troparion.1,common.glory," + tp + "kontakion,common.and_now," + me + "kontakion.1",
			"kinonik":          "sl.kinonik.sun," + me + "lit.kinonik,common.alleluia.thrice",
			"dismissal_prefix": "sl.dismissal.prefix.sunday",
		})
		b := refs(p.Slots["antiphon_3"])
		if !strings.Contains(b, tp+"canon.ode.3.troparion.1") || !strings.HasSuffix(b, me+"matins.canon.1.ode.9.troparion.1") {
			t.Errorf("beatitudes: %s", b)
		}
		if got := refs(p.Slots["gospels"]); !strings.HasSuffix(got, me+"lit.gospel") {
			t.Errorf("gospels: %s", got)
		}
	})
}

// The hours of the Meeting on a Sunday of the preparatory weeks (the
// Menaion, 2 February: «на а-м часе, и на прочих тропарь воскрсн: слава,
// праздника: и ныне, бгородичен часов. по оче наш, кондак праздника и
// триоди, пременяюще глаголем»); on Clean Monday (2010) the feast is sung
// on the cheesefare Sunday, and Monday has the Lenten hours.
func TestMeetingHoursOnTriodionSunday(t *testing.T) {
	const me = "me.02.02."
	for _, tc := range []struct {
		date   calendar.JDate
		triode string
	}{
		{calendar.MustJDate(2026, time.February, 2), "meatfare"},
		{calendar.MustJDate(2037, time.February, 2), "cheesefare"},
		{calendar.MustJDate(2010, time.February, 1), "cheesefare"},
	} {
		res := fmt.Sprintf("oc.%d.sun.troparion", calendar.NewDayContext(tc.date).Tone)
		c := meetingAfterfeastCorpus(tc.date, tc.triode)
		p := &Planner{Rules: mustRules(t), Feasts: mustFeasts(t), Menaion: c}
		for i, hour := range []string{"first_hour", "third_hour", "sixth_hour", "ninth_hour"} {
			plan, err := p.Plan(t.Context(), tc.date, hour, Params{Priest: true})
			if err != nil {
				t.Errorf("%v %s: %v", tc.date, hour, err)
				continue
			}
			k := me + "kontakion.1"
			if i%2 == 1 {
				k = "tp." + tc.triode + ".kontakion"
			}
			if plan.Rule != "hours.triodion" {
				t.Errorf("%v %s: rule %s", tc.date, hour, plan.Rule)
			}
			for slot, want := range map[string]string{"troparion_first": res, "troparion": me + "troparion.1", "kontakion": k} {
				if got := refs(plan.Slots[slot]); got != want {
					t.Errorf("%v %s %s: %s, want %s", tc.date, hour, slot, got, want)
				}
			}
		}
	}
	mon := calendar.MustJDate(2010, time.February, 2)
	p := &Planner{Rules: mustRules(t), Feasts: mustFeasts(t), Menaion: triodionCorpus(mon, "w1_mon", false)}
	plan, err := p.Plan(t.Context(), mon, "third_hour", Params{Priest: true})
	if err != nil {
		t.Fatal(err)
	}
	if plan.Rule != "hours.lenten.third" {
		t.Errorf("Clean Monday 2010: rule %s", plan.Rule)
	}
	feasts := mustFeasts(t)
	if f := feasts.At(liturgicalDay(mon)); f != nil {
		t.Errorf("Clean Monday 2010: feast %s", f.ID)
	}
	if f := feasts.At(liturgicalDay(mon.AddDays(-1))); f == nil || f.ID != "meeting" || !f.IsFeastDay(liturgicalDay(mon.AddDays(-1))) {
		t.Errorf("cheesefare Sunday 2010: not the Meeting")
	}
}
