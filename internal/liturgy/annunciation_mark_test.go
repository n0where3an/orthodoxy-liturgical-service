package liturgy

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
)

func TestAnnunciationMarkCorpus(t *testing.T) {
	g := lentenCorpusGenerator(t)
	g.Texts = annTestTexts{t, g.Planner.Menaion.(mapCorpus).tones}
	seen := map[int]bool{}
	for y := 1900; y < 2432; y++ {
		d := calendar.MustJDate(y, time.March, 25)
		o := calendar.NewDayContext(d).PaschaOffset
		if seen[o] {
			continue
		}
		seen[o] = true
		services := []string{"mark_chapters", "matins", "first_hour", "third_hour", "sixth_hour", "ninth_hour", "liturgy"}
		if (o >= -6 && o < 0) || (o <= -9 && calendar.NewDayContext(d).Weekday != time.Saturday && calendar.NewDayContext(d).Weekday != time.Sunday) {
			services = append(services, "typika")
		}
		if (o <= -8 && calendar.NewDayContext(d).Weekday >= 2) || o >= -5 && o <= -1 {
			services = append(services, "compline")
		}
		if o == 0 {
			services = append(services, "midnight_office", "mark_chapters_all")
		}
		for _, s := range services {
			var b bytes.Buffer
			p, e := g.Generate(context.Background(), Request{Date: d, Service: s, Params: Params{Priest: true, Typikon: true}, Mode: "kliros", Lang: "cu"}, &b)
			if e != nil {
				t.Error(y, o, s, e)
				continue
			}
			if s == "liturgy" {
				if lic := refs(p.Slots["eve_lord_i_call"]); o == -1 && (strings.Contains(lic, "tp.great_sat.vespers.lic.sticheron.6") ||
					!strings.Contains(lic, "tp.great_sat.vespers.lic.sticheron.8,") || strings.Count(lic, "me.03.25.lent.lic.") != 4) {
					t.Error(y, o, "«Господи, воззвах»: three Saturday stichera, four of the feast", lic)
				}
				readings := refs(p.Slots["gospels"])
				if !strings.Contains(readings, "me.03.25.lit.gospel") {
					t.Error(y, o, "no Gospel", p.Rule)
				}
				if o >= -6 {
					if (len(p.Slots["basil"]) > 0) != (o == -3 || o == -1) {
						t.Error(y, o, "wrong anaphora")
					}
					if len(p.Slots["gospels"]) != 5 {
						t.Error(y, o, "expected both Gospels", readings)
					} else {
						first := o <= -4 || o == -2 || o > 0
						if (p.Slots["gospels"][3].Ref == "me.03.25.lit.gospel") != first {
							t.Error(y, o, "Gospel order", readings)
						}
					}
				}
			}
			if s == "matins" && o >= 0 {
				gospel := strings.Index(b.String(), "me.03.25.matins.gospel")
				sixth := strings.Index(b.String(), "tc.pascha.ode.6.irmos")
				if gospel < 0 || sixth < 0 || (gospel > sixth) != (o == 0) {
					t.Error(y, o, "wrong matins Gospel position")
				}
			}
			if s != "mark_chapters_all" && (o < 0 || s == "matins" || s == "midnight_office") && s != "mark_chapters" && !(o == -28 && (s == "first_hour" || s == "sixth_hour")) && !strings.Contains(b.String(), "me.03.25.") {
				t.Error(y, o, s, "no feast", p.Rule)
			}
		}
	}
	if len(seen) != 35 {
		t.Error(len(seen))
	}
}

type annTestTexts struct {
	t   *testing.T
	ids map[string]int
}

func (a annTestTexts) Load(ctx context.Context, lang string, ids []string) (map[string]corpus.Text, error) {
	for _, id := range ids {
		if strings.HasPrefix(id, "me.03.25.") || strings.HasPrefix(id, "ty.03.") || strings.HasPrefix(id, "rh.great_fri.") || strings.HasPrefix(id, "tp.great_") {
			if _, ok := a.ids[id]; !ok {
				a.t.Errorf("unknown unit %s", id)
			}
		}
	}
	return fakeCorpus{}.Load(ctx, lang, ids)
}

func TestAnnunciationChapterPlan(t *testing.T) {
	p := Planner{Rules: mustRules(t), Feasts: mustFeasts(t), Menaion: mapCorpus{tones: map[string]int{}}}
	for _, tc := range []struct {
		year, day int
		id        string
	}{
		{2026, 25, "ty.03.25.mark.219"}, {2027, 25, "ty.03.25.mark.198"}, {1991, 25, "ty.03.25.mark.235"}, {1991, 26, "ty.03.26.mark.266"},
	} {
		d := calendar.MustJDate(tc.year, time.March, tc.day)
		plan, err := p.Plan(context.Background(), d, "mark_chapters", Params{})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(refs(plan.Slots["chapters"]), tc.id) {
			t.Errorf("%v missing %s", d, tc.id)
		}
	}
	if _, err := p.Plan(context.Background(), calendar.MustJDate(2026, time.March, 27), "mark_chapters", Params{}); err == nil {
		t.Fatal("unrelated day accepted")
	}
}
