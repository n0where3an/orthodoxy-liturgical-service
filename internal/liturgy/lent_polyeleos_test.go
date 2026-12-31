package liturgy

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/orthlib"
)

func lentenCorpusGenerator(t *testing.T) Generator {
	t.Helper()
	root := os.Getenv("ORTHLIB_EXTRACTED")
	if root == "" {
		t.Skip()
	}
	manifest, err := orthlib.LoadManifest(dataDir() + "/orthlib/units.yaml")
	if err != nil {
		t.Fatal(err)
	}
	us, err := manifest.Extract(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range []struct {
		m    int
		path string
		d    string
	}{{2, "feb/feb/Февраль", "24"}, {3, "mar/mar/Март", "09"}, {3, "mar/mar/Март", "25"},
		// The Mondays of Lent 2026 (the Sunday evenings' vespers).
		{2, "feb/feb/Февраль", "10"}, {2, "feb/feb/Февраль", "17"}, {3, "mar/mar/Март", "03"},
		{3, "mar/mar/Март", "10"}, {3, "mar/mar/Март", "17"}, {3, "mar/mar/Март", "23"}, {3, "mar/mar/Март", "24"}, {3, "mar/mar/Март", "26"},
		// The Sundays' saints moved to Friday evening's compline.
		{2, "feb/feb/Февраль", "16"}, {3, "mar/mar/Март", "16"}} {
		u, e := orthlib.ParseMenaionDay(root+"/mineya/"+x.path+"/"+x.d+".hip", x.m, x.d)
		if e != nil {
			t.Fatal(e)
		}
		us = append(us, u...)
	}
	z, _, e := orthlib.ImportZachala(root)
	if e != nil {
		t.Fatal(e)
	}

	for _, fn := range []func(string) ([]corpus.Unit, []string, error){orthlib.ImportOctoechosMatins, orthlib.ImportOctoechosSaturdayMatins, orthlib.ImportAkathistMatins, orthlib.ImportTriodionPalm, orthlib.ImportAnnunciation, orthlib.ImportBridegroomMatins, orthlib.ImportGreatThursday, orthlib.ImportGreatFriday, orthlib.ImportGreatSaturday, orthlib.ImportRoyalHours, orthlib.ImportHolyWeekHours, orthlib.ImportHolyWeekVespers, orthlib.ImportPascha, orthlib.ImportLentenSixthHour, orthlib.ImportOctoechosCompline, orthlib.ImportOctoechosMidnight, orthlib.ImportSaturdayBeatitudes, orthlib.ImportTriodionLent, orthlib.ImportCrossWeekMatins, orthlib.ImportTriodionCompline, orthlib.ImportTriodionLentVespers, orthlib.ImportTriodionPrep, orthlib.ImportOctoechosVespers, orthlib.ImportOctoechosSundayMatins, orthlib.ImportOctoechosSundayLiturgy, orthlib.ImportOctoechosSundayVespers, orthlib.ImportIrmologionOdes} {
		u, _, err := fn(root)
		if err != nil {
			t.Fatal(err)
		}
		us = append(us, u...)
	}
	great, _, err := orthlib.ImportGreatCanon(root)
	if err != nil {
		t.Fatal(err)
	}
	us = append(us, great...)
	us, _, err = orthlib.ResolveLiturgy(root, append(us, z...))
	if err != nil {
		t.Fatal(err)
	}
	c := mapCorpus{tones: map[string]int{}}
	for _, u := range us {
		if strings.HasPrefix(u.ID, "lect.") {
			continue
		}
		c.ids = append(c.ids, u.ID)
		c.tones[u.ID] = u.Tone
	}
	k, err := LoadKatavasia(dataDir())
	if err != nil {
		t.Fatal(err)
	}
	return Generator{DataDir: dataDir(), Planner: &Planner{Rules: mustRules(t), Feasts: mustFeasts(t), Menaion: c, Katavasia: k}, Texts: fakeCorpus{}}
}
func TestLentPolyeleosCorpus(t *testing.T) {
	g := lentenCorpusGenerator(t)
	seen := map[string]bool{}
	for y := 2025; y < 2100; y++ {
		for o := -49; o <= -9; o++ {
			d := calendar.Pascha(y).AddDays(o)
			day := calendar.NewDayContext(d)
			md, ok := lentSaintDay(day)
			if !ok {
				continue
			}
			key := fmt.Sprint(md, "_", o)
			if seen[key] {
				continue
			}
			seen[key] = true
			prefix := fmt.Sprintf("me.%02d.%02d.", md.Month, md.Day)
			for _, s := range []string{"vespers", "compline", "midnight_office", "matins", "first_hour", "third_hour", "sixth_hour", "ninth_hour", "typika", "liturgy"} {
				// Saturday evening before a Sunday of Lent: the vigil, no
				// compline (compline.lent.saturday_evening); the Sunday's
				// saint is sung on Friday evening.
				if s == "compline" && day.Weekday == time.Sunday && o > -49 {
					continue
				}
				var b bytes.Buffer
				p, e := g.Generate(context.Background(), Request{Date: d, Service: s, Params: Params{Priest: true, Typikon: true}, Mode: "kliros", Lang: "cu"}, &b)
				if e != nil {
					t.Error(d, s, e)
					continue
				}
				for slot, items := range p.Slots {
					for _, item := range items {
						if item.Ref == "" {
							t.Errorf("%v %s %s: empty reference", d, s, slot)
						}
					}
				}
				if !strings.Contains(b.String(), prefix) && s != "midnight_office" {
					t.Errorf("%v %s %s: missing %s", d, s, p.Rule, prefix)
				}
				if s == "liturgy" && day.Weekday != time.Saturday && day.Weekday != time.Sunday {
					for _, id := range []string{"lit.gospel", "lit.apostle", "lit.kinonik"} {
						if !strings.Contains(b.String(), prefix+id) {
							t.Errorf("%v missing %s", d, id)
						}
					}
				}
			}
		}
	}
	if len(seen) != 45 {
		t.Errorf("got %d combinations, want 45", len(seen))
	}
}

func TestLentSaintTransfers(t *testing.T) {
	for _, tc := range []struct {
		month          time.Month
		date, from, to int
	}{
		{time.February, 24, -48, -49}, {time.February, 24, -46, -43}, {time.March, 9, -25, -26}, {time.March, 9, -17, -19}, {time.March, 9, -15, -14},
	} {
		found := false
		for y := 2000; y < 2200; y++ {
			src := calendar.NewDayContext(calendar.Pascha(y).AddDays(tc.from))
			if src.Menaion.Month != tc.month || src.Menaion.Day != tc.date {
				continue
			}
			found = true
			if _, ok := lentSaintDay(src); ok {
				t.Errorf("%v: feast retained on original day", src.Date)
			}
			dst := calendar.NewDayContext(calendar.Pascha(y).AddDays(tc.to))
			if md, ok := lentSaintDay(dst); !ok || md != src.Menaion {
				t.Errorf("%v: expected %v, got %v (%v)", dst.Date, src.Menaion, md, ok)
			}
			break
		}
		if !found {
			t.Errorf("no example for %+v", tc)
		}
	}
}

// The day 24 February or 9 March leaves takes the service of the day that
// receives it (liturgicalDay): the Saturday's in the first week, the
// Tuesday's on Wednesday of the Cross and the Thursday of the Great Canon.
func TestLentSaintVacatedDay(t *testing.T) {
	for _, tc := range []struct {
		month    time.Month
		date     int
		from, to int
	}{
		{time.February, 24, -46, -43}, {time.March, 9, -45, -43}, {time.March, 9, -25, -26}, {time.March, 9, -17, -19},
		{time.February, 24, -48, -48}, // Clean Monday: the feast on the Sunday, the day keeps its Menaion
	} {
		found := false
		for y := 2000; y < 2200; y++ {
			src := calendar.NewDayContext(calendar.Pascha(y).AddDays(tc.from))
			if src.Menaion.Month != tc.month || src.Menaion.Day != tc.date {
				continue
			}
			found = true
			want := calendar.NewDayContext(calendar.Pascha(y).AddDays(tc.to)).Menaion
			if got := liturgicalDay(src.Date).Menaion; got != want {
				t.Errorf("%v: Menaion %v, want %v", src.Date, got, want)
			}
			break
		}
		if !found {
			t.Errorf("no example for %+v", tc)
		}
	}
}
