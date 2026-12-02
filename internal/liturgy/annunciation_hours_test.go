package liturgy

import (
	"testing"
	"time"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

func TestAnnunciationHours(t *testing.T) {
	const fT, fK = "me.03.25.troparion.1", "me.03.25.kontakion.1"
	ann := func(y int) calendar.JDate { return calendar.MustJDate(y, time.March, 25) }
	hours := []string{"first_hour", "third_hour", "sixth_hour", "ninth_hour"}
	t.Run("a Lenten weekday: the Lenten hours with the feast's hymns", func(t *testing.T) {
		d := ann(2027) // Wednesday of the Cross
		c := triodionCorpus(d, "w4_wed", false)
		c.ids = append(c.ids, fK)
		for _, k := range []string{"troparion", "prokeimenon.1", "reading.title", "reading", "prokeimenon.2"} {
			c.ids = append(c.ids, "tp.w4_wed.hour6."+k)
		}
		for _, h := range hours {
			p := planHour(t, c, d, h)
			if p.Rule != "hours.annunciation.lenten."+map[string]string{"first_hour": "first", "third_hour": "third",
				"sixth_hour": "sixth", "ninth_hour": "ninth"}[h] || !p.Day.FeastDay {
				t.Fatalf("%s: rule %s, feast_day %v", h, p.Rule, p.Day.FeastDay)
			}
			check(t, p, map[string]string{"troparion": fT, "kontakion": fK})
			if h == "third_hour" && refs(p.Slots["kathisma"]) != "ps.kathisma.3.1,ps.kathisma.3.2,ps.kathisma.3.3" {
				t.Errorf("kathisma: %s", refs(p.Slots["kathisma"]))
			}
			if h == "sixth_hour" && len(p.Slots["prophecy"]) == 0 {
				t.Errorf("no prophecy")
			}
		}
	})
	for _, c := range []struct {
		name, day string
		year      int
		first     string    // troparion before «Слава»
		glory     [4]string // «Слава» by the hour
		kontakion [4]string
	}{
		{"a Saturday of Lent", "sat_lent4", 2035, "", [4]string{fT, fT, fT, fT}, [4]string{fK, fK, fK, fK}},
		{"the Sunday of the Cross", "lent3", 2097, "res", [4]string{"tp.lent3.troparion", fT, "tp.lent3.troparion", fT},
			[4]string{"tp.lent3.kontakion", fK, "tp.lent3.kontakion", fK}},
		{"the 4th Sunday", "lent4", 2030, "res", [4]string{fT, fT, fT, fT}, [4]string{"tp.lent4.kontakion", fK, "tp.lent4.kontakion", fK}},
		{"Lazarus Saturday", "lazarus", 2085, fT, [4]string{"tp.lazarus.troparion", "tp.lazarus.troparion", "tp.lazarus.troparion", "tp.lazarus.troparion"},
			[4]string{fK, "tp.lazarus.kontakion", fK, "tp.lazarus.kontakion"}},
		{"Palm Sunday", "palm", 2058, fT, [4]string{"tp.palm.troparion", "tp.palm.troparion", "tp.palm.troparion", "tp.palm.troparion"},
			[4]string{fK, "tp.palm.kontakion", fK, "tp.palm.kontakion"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			d := ann(c.year)
			co := triodionCorpus(d, c.day, false)
			co.ids = append(co.ids, fK)
			if c.first == "res" {
				c.first = "oc." + itoa(calendar.NewDayContext(d).Tone) + ".sun.troparion"
			}
			for i, h := range hours {
				p := planHour(t, co, d, h)
				if p.Rule != "hours.annunciation" {
					t.Fatalf("%s: rule %s", h, p.Rule)
				}
				check(t, p, map[string]string{"troparion_first": c.first, "troparion": c.glory[i], "kontakion": c.kontakion[i]})
			}
		})
	}
	t.Run("Lazarus Saturday without the feast", func(t *testing.T) {
		d := calendar.Pascha(2027).AddDays(-8)
		p := planHour(t, triodionCorpus(d, "lazarus", false), d, "third_hour")
		check(t, p, map[string]string{"troparion": "tp.lazarus.troparion", "kontakion": "tp.lazarus.kontakion"})
	})
}
