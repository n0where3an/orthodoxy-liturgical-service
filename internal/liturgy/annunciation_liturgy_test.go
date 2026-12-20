package liturgy

import (
	"strings"
	"testing"
	"time"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

// annunciationCorpus: a Triodion day (triodionCorpus) with the Menaion's
// 25 March as orthlib.ImportAnnunciation gives it.
func annunciationCorpus(d calendar.JDate, id string) mapCorpus {
	c := triodionCorpus(d, id, true)
	const me = "me.03.25."
	c.ids = append(c.ids, me+"kontakion.1", me+"vespers.lic.glory_now", me+"lit.prokeimenon", me+"lit.prokeimenon.verse",
		me+"lit.apostle", me+"lit.gospel", me+"lit.alleluia.verse.1", me+"lit.alleluia.verse.2", me+"lit.zadostoinik",
		me+"lit.kinonik", me+"lent.paremia.1", me+"lent.paremia.1.title", me+"lent.paremia.2", me+"lent.paremia.2.title")
	for k := 1; k <= 8; k++ {
		c.ids = append(c.ids, me+"lit.beatitudes."+itoa(k))
	}
	for k := 1; k <= 3; k++ {
		c.ids = append(c.ids, me+"lent.lic."+itoa(k), me+"lent.lic.archangel."+itoa(k))
	}
	c.tones[me+"lit.prokeimenon"], c.tones[me+"lit.alleluia.verse.1"] = 4, 1
	return c
}

func TestAnnunciationLiturgy(t *testing.T) {
	ann := func(y int) calendar.JDate { return calendar.MustJDate(y, time.March, 25) }
	const me = "me.03.25."
	feastTail := map[string]string{
		"prokeimena": "lit.prokeimenon.tone.4," + me + "lit.prokeimenon," + me + "lit.prokeimenon," + me + "lit.prokeimenon.verse," +
			me + "lit.prokeimenon," + me + "lit.prokeimenon," + me + "lit.prokeimenon",
		"apostles":   "lit.wisdom," + me + "lit.apostle.announce,lit.let_us_attend," + me + "lit.apostle",
		"truly_meet": "lit.zadostoinik.refrain.annunciation," + me + "lit.zadostoinik",
		"kinonik":    me + "lit.kinonik,common.alleluia.thrice",
	}
	t.Run("a Lenten weekday: the vespers with the liturgy", func(t *testing.T) {
		d := ann(2027) // Wednesday of the Cross
		c := annunciationCorpus(d, "w4_wed")
		tv := "tp.w4_wed.vespers."
		c.ids = append(c.ids, tv+"lic.idiomelon.1", tv+"lic.prosomoion.1", tv+"lic.prosomoion.2", tv+"lic.prosomoion.3",
			tv+"prokeimenon.1", tv+"prokeimenon.1.verse", tv+"prokeimenon.2", tv+"prokeimenon.2.verse",
			tv+"reading.1", tv+"reading.1.title", tv+"reading.2", tv+"reading.2.title")
		c.tones[tv+"prokeimenon.1"], c.tones[tv+"prokeimenon.2"] = 4, 4
		p, err := planLiturgy(t, c, d)
		if err != nil {
			t.Fatal(err)
		}
		if p.Rule != "liturgy.annunciation.lent_weekday" {
			t.Fatalf("rule %s", p.Rule)
		}
		check(t, p, feastTail)
		lic := refs(p.Slots["eve_lord_i_call"])
		if !strings.HasPrefix(lic, "ch.vespers.lic.verse.20,"+tv+"lic.idiomelon.1,ch.vespers.lic.verse.21,"+tv+"lic.idiomelon.1,") ||
			!strings.HasSuffix(lic, "ch.vespers.lic.verse.30,"+me+"lent.lic.archangel.3,common.glory_now,"+me+"vespers.lic.glory_now") {
			t.Errorf("lord_i_call: %s", lic)
		}
		r := refs(p.Slots["eve_readings"])
		for _, want := range []string{tv + "reading.1.title", "lit.prokeimenon.tone.4," + tv + "prokeimenon.2", tv + "reading.2",
			me + "lent.paremia.1.title,lit.let_us_attend," + me + "lent.paremia.1", me + "lent.paremia.2"} {
			if !strings.Contains(r, want) {
				t.Errorf("readings: no %s in %s", want, r)
			}
		}
		if refs(p.Slots["trisagion"]) != "common.trisagionx3,common.glory_now,common.trisagion.immortal,common.trisagion" {
			t.Errorf("trisagion: %s", refs(p.Slots["trisagion"]))
		}
		if len(p.Slots["basil"]) > 0 {
			t.Errorf("St Basil's liturgy on a weekday")
		}
	})
	t.Run("the Akathist Saturday: all the feast's", func(t *testing.T) {
		d := ann(2063)
		p, err := planLiturgy(t, annunciationCorpus(d, "sat_akathist"), d)
		if err != nil {
			t.Fatal(err)
		}
		if p.Rule != "liturgy.annunciation.lent_saturday" {
			t.Fatalf("rule %s", p.Rule)
		}
		check(t, p, feastTail)
		if b := refs(p.Slots["antiphon_3"]); !strings.Contains(b, "ch.typika.beatitudes.5,"+me+"lit.beatitudes.1,") {
			t.Errorf("beatitudes: %s", b)
		}
	})
	for _, c := range []struct {
		name, day string
		year      int
		troparia  string // with oc = the Octoechos's Sunday prefix
		first     string // the first troparion of the beatitudes and its verse
		basil     bool
	}{
		{"the Sunday of the Cross", "lent3", 2097, "{oc}troparion,tp.lent3.troparion,me.03.25.troparion.1,common.glory,tp.lent3.kontakion,common.and_now,me.03.25.kontakion.1",
			"ch.typika.beatitudes.1,{oc}lit.beatitudes.1", true},
		{"the 4th Sunday", "lent4", 2030, "{oc}troparion,me.03.25.troparion.1,common.glory_now,me.03.25.kontakion.1",
			"ch.typika.beatitudes.3,{oc}lit.beatitudes.1", true},
		{"Palm Sunday", "palm", 2058, "me.03.25.troparion.1,tp.palm.troparion,common.glory,tp.palm.kontakion,common.and_now,me.03.25.kontakion.1",
			"ch.typika.beatitudes.5,me.03.25.lit.beatitudes.1", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			d := ann(c.year)
			co := annunciationCorpus(d, c.day)
			co.ids = append(co.ids, "tp."+c.day+".lit.zadostoinik", "tp."+c.day+".lit.kinonik", "tp."+c.day+".lit.apostle.2")
			p, err := planLiturgy(t, co, d)
			if err != nil {
				t.Fatal(err)
			}
			if p.Rule != "liturgy.annunciation.lent_sunday" {
				t.Fatalf("rule %s", p.Rule)
			}
			oc := "oc." + itoa(calendar.NewDayContext(d).Tone) + ".sun."
			if got, want := refs(p.Slots["troparia"]), strings.ReplaceAll(c.troparia, "{oc}", oc); got != want {
				t.Errorf("troparia:\n got %s\nwant %s", got, want)
			}
			if b := refs(p.Slots["antiphon_3"]); !strings.Contains(b, strings.ReplaceAll(c.first, "{oc}", oc)) ||
				!strings.Contains(b, "common.glory,") || !strings.Contains(b, "common.and_now,") {
				t.Errorf("beatitudes: %s", b)
			}
			if (len(p.Slots["basil"]) > 0) != c.basil {
				t.Errorf("St Basil's liturgy: %v", p.Slots["basil"])
			}
			ap := refs(p.Slots["apostles"])
			switch c.day {
			case "lent4": // the Sunday's first, then the feast's
				if !strings.HasPrefix(ap, "lit.wisdom,lect.ap.") || !strings.HasSuffix(ap, ","+me+"lit.apostle") {
					t.Errorf("apostles: %s", ap)
				}
			default: // the feast's first
				if !strings.HasPrefix(ap, "lit.wisdom,"+me+"lit.apostle.announce,") || !strings.Contains(ap, "lect.ap.") {
					t.Errorf("apostles: %s", ap)
				}
			}
			tm := refs(p.Slots["truly_meet"])
			if c.day == "palm" && tm != "tp.palm.lit.zadostoinik" || c.day != "palm" && tm != feastTail["truly_meet"] {
				t.Errorf("truly_meet: %s", tm)
			}
			if c.day == "lent3" && !strings.HasPrefix(refs(p.Slots["trisagion"]), "me.09.14.lit.trisagion") {
				t.Errorf("trisagion: %s", refs(p.Slots["trisagion"]))
			}
		})
	}
	t.Run("Lazarus Saturday", func(t *testing.T) {
		d := ann(2085)
		c := annunciationCorpus(d, "lazarus")
		c.ids = append(c.ids, "tp.lazarus.canon2.ode.6.troparion.1", "tp.lazarus.canon2.ode.6.troparion.2", "tp.lazarus.lit.kinonik")
		p, err := planLiturgy(t, c, d)
		if err != nil {
			t.Fatal(err)
		}
		if got := refs(p.Slots["troparia"]); got != "me.03.25.troparion.1,tp.lazarus.troparion,common.glory,tp.lazarus.kontakion,common.and_now,me.03.25.kontakion.1" {
			t.Error(got)
		}
		if got := refs(p.Slots["antiphon_3"]); !strings.Contains(got, "tp.lazarus.canon2.ode.6.troparion.2") {
			t.Error(got)
		}
	})
}
