package liturgy

import (
	"strings"
	"testing"
	"time"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

// The Sunday nearest to 25 January, whatever the weekday of the 25th.
func TestNewMartyrsSunday(t *testing.T) {
	seen := map[time.Weekday]bool{}
	for y := 2020; y < 2050; y++ {
		d25 := calendar.MustJDate(y, time.January, 25)
		wd := d25.Weekday()
		seen[wd] = true
		shift := -int(wd) // Monday–Wednesday: the Sunday before
		if wd >= time.Thursday {
			shift = 7 - int(wd)
		}
		want := d25.AddDays(shift)
		for off := -14; off <= 14; off++ {
			d := d25.AddDays(off)
			if got := newMartyrsSunday(calendar.NewDayContext(d)); got != (d == want) {
				t.Errorf("%v (25 January is a %v): %v", d, wd, got)
			}
		}
	}
	if len(seen) != 7 {
		t.Errorf("weekdays covered: %v", seen)
	}
}

func addNewMartyrs(c mapCorpus) mapCorpus {
	for _, k := range []string{"troparion.1", "kontakion.1", "kontakion.2", "gvespers.lic.sticheron.1",
		"lit.beatitudes.1", "lit.beatitudes.2", "lit.beatitudes.glory", "lit.beatitudes.theotokion",
		"lit.prokeimenon", "lit.apostle", "lit.gospel", "lit.alleluia.verse.1", "lit.kinonik"} {
		c.ids = append(c.ids, newMartyrsPrefix+k)
	}
	c.tones[newMartyrsPrefix+"lit.prokeimenon"] = 7
	return c
}

func TestNewMartyrsLiturgy(t *testing.T) {
	nm := newMartyrsPrefix
	t.Run("an ordinary Sunday", func(t *testing.T) {
		d := calendar.MustJDate(2024, time.January, 22)
		oc := "oc." + itoa(calendar.NewDayContext(d).Tone) + ".sun."
		p, err := planSundayLiturgy(t, addNewMartyrs(sundayCorpus(d, map[string]int{}, "kontakion.1")), d, "")
		if err != nil {
			t.Fatal(err)
		}
		if p.Rule != "liturgy.sunday" {
			t.Fatalf("rule %s", p.Rule)
		}
		all := ""
		for _, items := range p.Slots {
			all += refs(items) + ","
		}
		if strings.Contains(all, "me.01.22.") {
			t.Errorf("the saint of the date is sung: %s", all)
		}
		// The tone's on 6, the saints' on 4.
		b := refs(p.Slots["antiphon_3"])
		if !strings.Contains(b, oc+"lit.beatitudes.6,") ||
			!strings.HasSuffix(b, nm+"lit.beatitudes.2,common.glory,"+nm+"lit.beatitudes.glory,common.and_now,"+nm+"lit.beatitudes.theotokion") {
			t.Errorf("beatitudes: %s", b)
		}
		if got := refs(p.Slots["troparia"]); !strings.HasPrefix(got, oc+"troparion,"+nm+"troparion.1,"+oc+"kontakion") {
			t.Errorf("troparia: %s", got)
		}
	})
	t.Run("the Sunday of the Publican", func(t *testing.T) {
		d := calendar.MustJDate(2025, time.January, 27)
		if off := calendar.NewDayContext(d).PaschaOffset; off != -70 {
			t.Fatalf("offset %d", off)
		}
		oc, tp := "oc."+itoa(calendar.NewDayContext(d).Tone)+".sun.", "tp.publican."
		c := triodionCorpus(d, "publican", false)
		if c.tones == nil {
			c.tones = map[string]int{}
		}
		p, err := planLiturgy(t, addNewMartyrs(c), d)
		if err != nil {
			t.Fatal(err)
		}
		check(t, p, map[string]string{
			"troparia": oc + "troparion," + nm + "troparion.1," + oc + "kontakion,common.glory," + nm + "kontakion.1,common.and_now," + tp + "kontakion",
			"kinonik":  "sl.kinonik.sun," + nm + "lit.kinonik,common.alleluia.thrice",
		})
		b := refs(p.Slots["antiphon_3"])
		for _, want := range []string{oc + "lit.beatitudes.4", tp + "canon.ode.3.troparion.1", nm + "lit.beatitudes.1"} {
			if !strings.Contains(b, want) {
				t.Errorf("beatitudes without %s: %s", want, b)
			}
		}
	})
	t.Run("not in the corpus: the saint of the date", func(t *testing.T) {
		d := calendar.MustJDate(2024, time.January, 22)
		p, err := planSundayLiturgy(t, sundayCorpus(d, nil, "kontakion.1"), d, "")
		if err != nil {
			t.Fatal(err)
		}
		if got := refs(p.Slots["troparia"]); !strings.Contains(got, "me.01.22.troparion.1") {
			t.Errorf("troparia: %s", got)
		}
	})
}
