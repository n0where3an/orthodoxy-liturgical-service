package liturgy

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

// The afterfeast of the Transfiguration, 8 August (a Friday in 2026), with
// the feast day's liturgy (6 August).
func afterfeastLiturgyCorpus() mapCorpus {
	me, fe := "me.08.08.", "me.08.06."
	ids := []string{me + "troparion.1", me + "kontakion.1",
		fe + "troparion.1", fe + "kontakion.1", fe + "lit.prokeimenon", fe + "lit.prokeimenon.verse",
		fe + "lit.alleluia.verse.1", fe + "lit.alleluia.verse.2", fe + "lit.kinonik", fe + "lit.zadostoinik"}
	for n := 1; n <= 3; n++ {
		ids = append(ids, fmt.Sprintf("%smatins.canon.1.ode.3.troparion.%d", me, n), fmt.Sprintf("%smatins.canon.2.ode.6.troparion.%d", me, n))
	}
	return mapCorpus{ids: ids, tones: map[string]int{fe + "lit.prokeimenon": 4, fe + "lit.alleluia.verse.1": 4}}
}

func planAfterfeastLiturgy(t *testing.T, temple string) *Plan {
	t.Helper()
	d := calendar.MustJDate(2026, time.August, 8)
	rules, _ := LoadRules(dataDir())
	feasts, _ := LoadFeasts(dataDir())
	temples, _ := LoadTemples(dataDir())
	plan, err := (&Planner{Rules: rules, Feasts: feasts, Temples: temples, Menaion: afterfeastLiturgyCorpus()}).
		Plan(context.Background(), d, "liturgy", Params{Priest: true, Temple: temple})
	if err != nil {
		t.Fatal(err)
	}
	return plan
}

func TestAfterfeastLiturgy(t *testing.T) {
	plan := planAfterfeastLiturgy(t, "")
	if plan.Rule != "liturgy.afterfeast.weekday" {
		t.Fatalf("rule %s", plan.Rule)
	}
	me, fe := "me.08.08.", "me.08.06."
	day := calendar.NewDayContext(calendar.MustJDate(2026, time.August, 8))
	ap := "lect.ap." + itoaN(day.Lections.Apostle.Week) + "." + itoaN(int(day.Lections.Apostle.Weekday))
	want := map[string]string{
		"entrance": "lit.entrance.afterfeast.transfiguration",
		"troparia": fe + "troparion.1," + me + "troparion.1,common.glory," + me + "kontakion.1,common.and_now," + fe + "kontakion.1",
		"prokeimena": "lit.prokeimenon.tone.4," + fe + "lit.prokeimenon," + fe + "lit.prokeimenon," + fe + "lit.prokeimenon.verse," +
			fe + "lit.prokeimenon," + fe + "lit.prokeimenon," + fe + "lit.prokeimenon",
		"alleluia": "lit.alleluia.tone.4,common.alleluia.thrice," + fe + "lit.alleluia.verse.1,common.alleluia.thrice," +
			fe + "lit.alleluia.verse.2,common.alleluia.thrice",
		"apostles":   "lit.wisdom," + ap + ".announce,lit.let_us_attend," + ap,
		"kinonik":    fe + "lit.kinonik,common.alleluia.thrice",
		"truly_meet": "lit.zadostoinik.refrain.transfiguration," + fe + "lit.zadostoinik",
	}
	for slot, w := range want {
		if got := refs(plan.Slots[slot]); got != w {
			t.Errorf("%s:\n got %s\nwant %s", slot, got, w)
		}
	}
	// The beatitudes: the feast's 3rd ode and the saint's 6th on 8.
	b := refs(plan.Slots["antiphon_3"])
	if want := "ch.typika.beatitudes.5," + me + "matins.canon.1.ode.3.troparion.1,"; !strings.Contains(b, want) {
		t.Errorf("beatitudes: %s", b)
	}
}

// A church of the Theotokos at a feast of the Lord: its troparion after the
// feast's, its kontakion before «Слава»; a church of the Lord: nothing.
func TestAfterfeastLiturgyTemple(t *testing.T) {
	me, fe := "me.08.08.", "me.08.06."
	if got, want := refs(planAfterfeastLiturgy(t, "dormition").Slots["troparia"]),
		fe+"troparion.1,me.08.15.troparion.1,"+me+"troparion.1,me.08.15.kontakion.1,common.glory,"+me+"kontakion.1,common.and_now,"+fe+"kontakion.1"; got != want {
		t.Errorf("church of the Theotokos:\n got %s\nwant %s", got, want)
	}
	if got, want := refs(planAfterfeastLiturgy(t, "exaltation").Slots["troparia"]),
		fe+"troparion.1,"+me+"troparion.1,common.glory,"+me+"kontakion.1,common.and_now,"+fe+"kontakion.1"; got != want {
		t.Errorf("church of the Lord:\n got %s\nwant %s", got, want)
	}
}

// Saturday in the afterfeast (9 August 2026): the feast's prokeimenon and
// communion verse with the saint's, the Saturday's Apostle and Gospel before
// the saint's (not after, as on an ordinary Saturday); no Saturday hymns.
func TestAfterfeastLiturgySaturday(t *testing.T) {
	d := calendar.MustJDate(2026, time.August, 9)
	if d.Weekday() != time.Saturday {
		t.Fatal("test date")
	}
	me, fe := "me.08.09.", "me.08.06."
	c := afterfeastLiturgyCorpus()
	for i, id := range c.ids {
		c.ids[i] = strings.Replace(id, "me.08.08.", me, 1)
	}
	c.ids = append(c.ids, me+"lit.prokeimenon", me+"lit.apostle", me+"lit.gospel", me+"lit.kinonik")
	c.tones[me+"lit.prokeimenon"] = 7
	rules, _ := LoadRules(dataDir())
	feasts, _ := LoadFeasts(dataDir())
	plan, err := (&Planner{Rules: rules, Feasts: feasts, Menaion: c}).Plan(context.Background(), d, "liturgy", Params{Priest: true})
	if err != nil {
		t.Fatal(err)
	}
	if plan.Rule != "liturgy.afterfeast.weekday" {
		t.Fatalf("rule %s", plan.Rule)
	}
	day := calendar.NewDayContext(d)
	ap := "lect.ap." + itoaN(day.Lections.Apostle.Week) + "." + itoaN(int(day.Lections.Apostle.Weekday))
	want := map[string]string{
		"troparia": fe + "troparion.1," + me + "troparion.1,common.glory," + me + "kontakion.1,common.and_now," + fe + "kontakion.1",
		"apostles": "lit.wisdom," + ap + ".announce,lit.let_us_attend," + ap + "," + me + "lit.apostle",
		"kinonik":  fe + "lit.kinonik," + me + "lit.kinonik,common.alleluia.thrice",
	}
	for slot, w := range want {
		if got := refs(plan.Slots[slot]); got != w {
			t.Errorf("%s:\n got %s\nwant %s", slot, got, w)
		}
	}
	if p := refs(plan.Slots["prokeimena"]); !strings.HasPrefix(p, "lit.prokeimenon.tone.4,"+fe) ||
		!strings.HasSuffix(p, "lit.prokeimenon.tone.7,"+me+"lit.prokeimenon,"+me+"lit.prokeimenon") || strings.Contains(p, "sl.prokeimenon.sat") {
		t.Errorf("prokeimena: %s", p)
	}
}

// afterfeastSaturdayCorpus: a day me.<day> in the afterfeast of the feast
// me.<feast>, with the Saturday's own units ms.<sat>.*.
func afterfeastSaturdayCorpus(day, feast, sat string, own ...string) mapCorpus {
	me, fe := "me."+day+".", "me."+feast+"."
	ids := []string{me + "troparion.1", me + "kontakion.1",
		fe + "troparion.1", fe + "kontakion.1", fe + "lit.prokeimenon", fe + "lit.prokeimenon.verse",
		fe + "lit.alleluia.verse.1", fe + "lit.alleluia.verse.2", fe + "lit.kinonik", fe + "lit.zadostoinik",
		fe + "matins.canon.1.ode.9.irmos", "ir.pripev.nativity.1.irmos", "ir.pripev.theophany.1.irmos"}
	for n := 1; n <= 3; n++ {
		ids = append(ids, fmt.Sprintf("%smatins.canon.1.ode.3.troparion.%d", me, n), fmt.Sprintf("%smatins.canon.2.ode.6.troparion.%d", me, n))
	}
	for _, k := range append([]string{"lit.apostle", "lit.gospel"}, own...) {
		ids = append(ids, "ms."+sat+"."+k)
	}
	return mapCorpus{ids: ids, tones: map[string]int{fe + "lit.prokeimenon": 4, fe + "lit.alleluia.verse.1": 4,
		"ms." + sat + ".lit.prokeimenon": 4, "ms." + sat + ".lit.alleluia.verse.1": 8}}
}

// The Saturdays after the Exaltation, the Nativity and the Theophany read
// their own Apostle and Gospel (the Menaion, 15 September, 26 December,
// 7 January); after the Nativity also its own prokeimenon, alleluia and
// communion verse; with the Nativity on Saturday its readings go to the
// apodosis, Friday 31 December, with the feast's hymns.
func TestAfterfeastSaturdayOwnReadings(t *testing.T) {
	rules, _ := LoadRules(dataDir())
	feasts, _ := LoadFeasts(dataDir())
	for _, tc := range []struct {
		date             calendar.JDate
		feast, sat       string
		own              []string
		prok, kin, extra string
	}{
		{calendar.MustJDate(2026, time.September, 20), "09.14", "sat_after_exaltation", nil, "me.09.14.lit.prokeimenon", "me.09.14.lit.kinonik", ""},
		{calendar.MustJDate(2026, time.January, 11), "01.06", "sat_after_theophany", nil, "me.01.06.lit.prokeimenon", "me.01.06.lit.kinonik", ""},
		{calendar.MustJDate(2026, time.December, 27), "12.25", "sat_after_nativity",
			[]string{"lit.prokeimenon", "lit.prokeimenon.verse", "lit.alleluia.verse.1", "lit.kinonik"},
			"ms.sat_after_nativity.lit.prokeimenon", "ms.sat_after_nativity.lit.kinonik", ""},
		// The Nativity on Monday: the Saturday on the 30th reads the
		// Saturday's before the Theophany too.
		{calendar.MustJDate(2029, time.December, 30), "12.25", "sat_after_nativity",
			[]string{"lit.prokeimenon", "lit.prokeimenon.verse", "lit.alleluia.verse.1", "lit.kinonik"},
			"ms.sat_after_nativity.lit.prokeimenon", "ms.sat_after_nativity.lit.kinonik", "ms.sat_before_theophany.lit.apostle"},
		// The Nativity on Sunday: the Saturday is the apodosis, the feast's
		// hymns, the Saturday's before the Theophany read too.
		{calendar.MustJDate(2028, time.December, 31), "12.25", "sat_after_nativity",
			[]string{"lit.prokeimenon", "lit.prokeimenon.verse", "lit.alleluia.verse.1", "lit.kinonik"},
			"me.12.25.lit.prokeimenon", "me.12.25.lit.kinonik", "ms.sat_before_theophany.lit.apostle"},
		// The Nativity on Saturday: the apodosis on Friday.
		{calendar.MustJDate(2033, time.December, 31), "12.25", "sat_after_nativity",
			[]string{"lit.prokeimenon", "lit.prokeimenon.verse", "lit.alleluia.verse.1", "lit.kinonik"},
			"me.12.25.lit.prokeimenon", "me.12.25.lit.kinonik", ""},
	} {
		day := fmt.Sprintf("%02d.%02d", int(tc.date.Month()), tc.date.Day())
		c := afterfeastSaturdayCorpus(day, tc.feast, tc.sat, tc.own...)
		c.ids = append(c.ids, "ms.sat_before_theophany.lit.apostle", "ms.sat_before_theophany.lit.gospel")
		plan, err := (&Planner{Rules: rules, Feasts: feasts, Menaion: c}).Plan(context.Background(), tc.date, "liturgy", Params{Priest: true})
		if err != nil {
			t.Errorf("%s: %v", day, err)
			continue
		}
		if plan.Rule != "liturgy.afterfeast.weekday" {
			t.Errorf("%s: rule %s", day, plan.Rule)
			continue
		}
		ap := refs(plan.Slots["apostles"])
		if !strings.HasPrefix(ap, "lit.wisdom,ms."+tc.sat+".lit.apostle.announce,lit.let_us_attend,ms."+tc.sat+".lit.apostle") {
			t.Errorf("%s: apostles %s", day, ap)
		}
		if tc.extra != "" && !strings.Contains(ap, "ms."+tc.sat+".lit.apostle,"+tc.extra) {
			t.Errorf("%s: no %s after the Saturday's: %s", day, tc.extra, ap)
		}
		if g := refs(plan.Slots["gospels"]); !strings.HasPrefix(g, "ms."+tc.sat+".lit.gospel.announce,") {
			t.Errorf("%s: gospels %s", day, g)
		}
		if p := refs(plan.Slots["prokeimena"]); !strings.HasPrefix(p, "lit.prokeimenon.tone.4,"+tc.prok+",") {
			t.Errorf("%s: prokeimena %s", day, p)
		}
		if k := refs(plan.Slots["kinonik"]); !strings.HasPrefix(k, tc.kin+",") {
			t.Errorf("%s: kinonik %s", day, k)
		}
	}
}
