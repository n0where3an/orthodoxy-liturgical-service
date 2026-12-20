package liturgy

import (
	"fmt"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

func TestLentenHours(t *testing.T) {
	p := calendar.Pascha(2027)
	plan := func(off int, service string, ids ...string) *Plan {
		t.Helper()
		d := p.AddDays(off)
		c := matinsCorpus(d, 1)
		c.ids = append(c.ids, ids...)
		c.tones = map[string]int{"tp.w1_tue.hour6.prokeimenon.1": 4, "tp.w1_tue.hour6.prokeimenon.2": 4}
		pl, err := (&Planner{Rules: mustRules(t), Feasts: mustFeasts(t), Menaion: c}).Plan(t.Context(), d, service, Params{Priest: true})
		if err != nil {
			t.Fatalf("%d %s: %v", off, service, err)
		}
		return pl
	}
	// Tuesday of the 1st week (−47): kathismata 13 / 14, 15, 16.
	w1tue := []string{}
	for _, k := range []string{"troparion", "prokeimenon.1", "prokeimenon.1.verse", "reading.title", "reading", "prokeimenon.2", "prokeimenon.2.verse"} {
		w1tue = append(w1tue, "tp.w1_tue.hour6."+k)
	}
	check(t, plan(-47, "first_hour"), map[string]string{
		"kathisma":  "ps.kathisma.13.1,ps.kathisma.13.2,ps.kathisma.13.3",
		"troparion": "ch.prime.troparion.lenten,ch.prime.troparion.lenten.verse.1,ch.prime.troparion.lenten,ch.prime.troparion.lenten.verse.2,ch.prime.troparion.lenten",
		"kontakion": "ch.prime.kontakion.lenten.1",
	})
	pl := plan(-47, "sixth_hour", w1tue...)
	check(t, pl, map[string]string{
		"kathisma":  "ps.kathisma.15.1,ps.kathisma.15.2,ps.kathisma.15.3",
		"kontakion": "ch.sext.kontakion.lenten.1,common.glory,ch.sext.kontakion.lenten.2,common.and_now,ch.sext.kontakion.lenten.3",
		"prophecy": "tp.w1_tue.hour6.troparion,common.glory_now,tp.w1_tue.hour6.troparion," +
			"lit.let_us_attend,lit.prokeimenon.tone.4,tp.w1_tue.hour6.prokeimenon.1,tp.w1_tue.hour6.prokeimenon.1.verse,tp.w1_tue.hour6.prokeimenon.1," +
			"lit.wisdom,tp.w1_tue.hour6.reading.title,lit.let_us_attend,tp.w1_tue.hour6.reading," +
			"lit.let_us_attend,lit.prokeimenon.tone.4,tp.w1_tue.hour6.prokeimenon.2,tp.w1_tue.hour6.prokeimenon.2.verse,tp.w1_tue.hour6.prokeimenon.2",
	})
	// Wednesday (−46): the cross-theotokion at the 6th hour; Friday (−44):
	// no kathisma at the 1st and 9th hours.
	check(t, plan(-46, "first_hour"), map[string]string{"kathisma": "ps.kathisma.2.1,ps.kathisma.2.2,ps.kathisma.2.3",
		"kontakion": "ch.prime.kontakion.lenten.2"})
	if pl := plan(-44, "ninth_hour"); len(pl.Slots["kathisma"]) != 0 {
		t.Errorf("Friday 9th hour kathisma: %s", refs(pl.Slots["kathisma"]))
	}
	// The 5th week's Thursday (−17): the hours 9, 10, 11.
	check(t, plan(-17, "third_hour"), map[string]string{"kathisma": "ps.kathisma.9.1,ps.kathisma.9.2,ps.kathisma.9.3"})
	// Wednesday of the cheesefare week: the Lenten hours without a kathisma.
	if pl := plan(-53, "third_hour"); pl.Rule != "hours.lenten.third" || len(pl.Slots["kathisma"]) != 0 {
		t.Errorf("cheesefare Wednesday: rule %s, kathisma %s", pl.Rule, refs(pl.Slots["kathisma"]))
	}
}

func TestHolyWeekHours(t *testing.T) {
	rules, feasts := mustRules(t), mustFeasts(t)
	for i, day := range []string{"great_mon", "great_tue", "great_wed"} {
		d := calendar.Pascha(2027).AddDays(i - 6)
		c := matinsCorpus(d, 1)
		for _, key := range []string{"troparion", "prokeimenon.1", "reading.title", "reading", "prokeimenon.2"} {
			c.ids = append(c.ids, "tp."+day+".hour6."+key)
		}
		planner := Planner{Rules: rules, Feasts: feasts, Menaion: c}
		for j, service := range []string{"first_hour", "third_hour", "sixth_hour", "ninth_hour"} {
			pl, err := planner.Plan(t.Context(), d, service, Params{Priest: true})
			if err != nil {
				t.Fatal(err)
			}
			check(t, pl, map[string]string{"kontakion": "tp." + day + ".kontakion"})
			k := [3][4]int{{0, 7, 8, 0}, {0, 12, 13, 0}, {0, 19, 20, 0}}[i][j]
			want := ""
			if k > 0 {
				want = fmt.Sprintf("ps.kathisma.%[1]d.1,ps.kathisma.%[1]d.2,ps.kathisma.%[1]d.3", k)
			}
			if got := refs(pl.Slots["kathisma"]); got != want {
				t.Errorf("%s %s: %s, want %s", day, service, got, want)
			}
			gospel := pl.Slots["gospel"]
			if j == 0 && len(gospel) != 0 || j > 0 && (len(gospel) != 8 || gospel[6].Ref != fmt.Sprintf("lect.%s.hour%d.gospel", day, 3*j)) {
				t.Errorf("%s %s: %v", day, service, gospel)
			}
			if (len(pl.Slots["prophecy"]) > 0) != (j == 2) {
				t.Errorf("%s %s: prophecy", day, service)
			}
		}
	}
}
