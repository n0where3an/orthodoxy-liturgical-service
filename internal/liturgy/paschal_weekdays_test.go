package liturgy

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/orthlib"
)

func TestPaschalWeekdayBooks(t *testing.T) {
	for _, tc := range []struct {
		offset     int
		day, feast string
	}{
		{7, "", ""}, {8, "w2.mon", "thomas"}, {13, "w2.sat", "thomas"}, {14, "", ""},
		{15, "w3.mon", "myrrh"}, {22, "w4.mon", "paralytic"}, {23, "w4.tue", "paralytic"},
		{24, "midfeast", "midfeast"}, {25, "w4.thu", "midfeast"}, {28, "", ""},
		{30, "w5.tue", "midfeast"}, {31, "midfeast", "midfeast"}, {32, "w5.thu", "samaritan"},
		{35, "", ""}, {37, "w6.tue", "blind"}, {38, "leave", "blind"}, {39, "ascension", "ascension"}, {40, "w6.fri", "ascension"}, {42, "", "ascension"}, {43, "w7.mon", "ascension"}, {47, "ascension", "ascension"}, {48, "", ""},
		{49, "pentecost", "pentecost"}, {50, "spirit", "pentecost"}, {51, "w8.tue", "pentecost"},
		{54, "w8.fri", "pentecost"}, {55, "pentecost", "pentecost"}, {56, "", ""},
	} {
		d := calendar.Pascha(2026).AddDays(tc.offset)
		day, feast := paschalWeekdayBooks(tc.offset, WeekdayKey(d.Weekday()))
		if day != tc.day || feast != tc.feast {
			t.Errorf("+%d: %s/%s, want %s/%s", tc.offset, day, feast, tc.day, tc.feast)
		}
	}
}

func paschalTestCorpus(t *testing.T) ([]string, map[string]int) {
	t.Helper()
	root := os.Getenv("ORTHLIB_EXTRACTED")
	if root == "" {
		root = filepath.Join(dataDir(), "..", "var", "orthlib")
		if _, err := os.Stat(filepath.Join(root, "triodion", "tst")); os.IsNotExist(err) {
			t.Skip("no local Pentecostarion")
		}
	}
	units, w, err := orthlib.ImportPascha(root)
	if err != nil || len(w) > 0 {
		t.Fatal(err, w)
	}
	var ids []string
	tones := map[string]int{}
	for _, u := range units {
		ids = append(ids, u.ID)
		tones[u.ID] = u.Tone
	}
	// The common Paschal troparion and kontakion are in the manifest.
	manifest, err := orthlib.LoadManifest(filepath.Join(dataDir(), "orthlib", "units.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range manifest.Units {
		if strings.HasPrefix(u.Key, "tp.sat_trinity.") {
			if _, exists := tones[u.Key]; exists {
				t.Fatalf("duplicate %s", u.Key)
			}
			ids = append(ids, u.Key)
			tones[u.Key] = u.Tone
		}
		if strings.HasPrefix(u.Key, "tc.") {
			tones[u.Key] = u.Tone
		}
	}
	return ids, tones
}

func TestPaschalWeekdays(t *testing.T) {
	ids, tones := paschalTestCorpus(t)
	rules := mustRules(t)
	feasts := mustFeasts(t)
	for off := 8; off <= 38; off++ {
		if off%7 == 0 {
			continue
		}
		t.Run(fmt.Sprintf("+%d", off), func(t *testing.T) {
			d := calendar.Pascha(2027).AddDays(off)
			c := complineCorpus(d, "vespers.lic.sticheron.1", "matins.sedalen.1")
			c.ids = append(c.ids, ids...)
			c.tones = tones
			const templeHymn = "me.12.06.matins.canon.1.ode.1.troparion.1"
			c.ids = append(c.ids, templeHymn)
			if off%7 == 6 {
				c.ids = append(c.ids, fmt.Sprintf("oc.%d.sat.matins.canon.2.ode.1.troparion.1", off/7))
			}
			g := Generator{DataDir: dataDir(), Planner: &Planner{Rules: rules, Feasts: feasts, Menaion: c}, Texts: fakeCorpus{}}
			for _, svc := range strings.Fields("vespers compline midnight_office matins first_hour third_hour sixth_hour ninth_hour typika liturgy") {
				var buf bytes.Buffer
				p, e := g.Generate(t.Context(), Request{Date: d, Service: svc, Lang: "cu", Mode: "kliros", Params: Params{Priest: true, Typikon: true, Temple: "me.12.06"}}, &buf)
				if e != nil {
					t.Fatalf("%s: %v", svc, e)
				}
				has := func(slot, key string, want bool) {
					t.Helper()
					if got := refs(p.Slots[slot]); strings.Contains(got, key) != want {
						t.Errorf("%s %s: expected %s presence %v in %s", svc, slot, key, want, got)
					}
				}
				for slot, items := range p.Slots {
					for _, item := range items {
						if strings.HasPrefix(item.Ref, paschal) {
							if _, ok := tones[item.Ref]; !ok {
								t.Errorf("%s %s: missing %s", svc, slot, item.Ref)
							}
						}
					}
				}
				switch svc {
				case "vespers":
					has("paremias", paschal+"midfeast.reading.3", off == 24)
					has("lord_i_call", "me.", off != 24 && off != 31 && off != 38)
					if off == 8 {
						has("aposticha", "ch.vespers.aposticha.verse.3", true)
					}
				case "matins":
					has("canon_1_3", templeHymn, off%7 == 6)
					has("canon_9", paschal+"midfeast.ode.9.second.", off == 24 || off == 31)
					has("canon_9", paschal+"leave.forefeast.ode.9.", off == 38)
					has("praises", paschal+"sticheron.4", off == 38)
				case "compline":
					has("transferred_saint", "sat.matins.canon.2.", off%7 == 6)
				case "midnight_office":
					has("festal_kontakion", paschal+"kontakion", off == 38)
				case "liturgy", "typika":
					has("apostles", fmt.Sprintf("lect.ap.%d.%d", off/7-6, off%7), true)
					has("gospels", fmt.Sprintf("lect.gos.%d.%d", off/7-6, off%7), true)
					if svc == "liturgy" {
						has("truly_meet", paschal+"midfeast.ode.9.katavasia", off == 24 || off == 31)
						has("paschal", paschal+"troparion", off == 38)
					}
				default:
					has("kontakion", paschal+"midfeast.kontakion", off >= 24 && off <= 31)
				}
				if svc == "vespers" || svc == "matins" || svc == "liturgy" {
					if strings.Contains(buf.String(), "BODY tc.pascha.second_half") != (off == 38) {
						t.Errorf("%s: wrong Paschal opening", svc)
					}
				}
			}
		})
	}
}

func TestAscensionServices(t *testing.T) {
	ids, tones := paschalTestCorpus(t)
	rules, feasts := mustRules(t), mustFeasts(t)
	for off := 38; off <= 47; off++ {
		t.Run(fmt.Sprintf("+%d", off), func(t *testing.T) {
			d := calendar.Pascha(2027).AddDays(off)
			c := complineCorpus(d, "vespers.lic.sticheron.1", "matins.sedalen.1")
			if off == 42 {
				c.ids = append(c.ids, sundayMatinsCorpus(d, nil, nil).ids...)
				c.ids = append(c.ids, midnightCorpus(d).ids...)
			}
			c.ids = append(c.ids, ids...)
			c.tones = tones
			g := Generator{DataDir: dataDir(), Planner: &Planner{Rules: rules, Feasts: feasts, Menaion: c}, Texts: fakeCorpus{}}
			for _, svc := range strings.Fields("vespers compline midnight_office matins first_hour third_hour sixth_hour ninth_hour typika liturgy") {
				var buf bytes.Buffer
				p, e := g.Generate(t.Context(), Request{Date: d, Service: svc, Lang: "cu", Mode: "kliros", Params: Params{Priest: true, Typikon: true}}, &buf)
				if e != nil {
					t.Fatalf("%s: %v", svc, e)
				}
				has := func(slot, key string, want bool) {
					t.Helper()
					if got := refs(p.Slots[slot]); strings.Contains(got, key) != want {
						t.Errorf("%s %s: %s presence %v in %s", svc, slot, key, want, got)
					}
				}
				for slot, items := range p.Slots {
					for _, item := range items {
						if strings.HasPrefix(item.Ref, "tc.") {
							if _, ok := tones[item.Ref]; !ok {
								t.Errorf("%s %s: missing %s", svc, slot, item.Ref)
							}
						}
					}
				}
				if off == 38 {
					if svc == "ninth_hour" || svc == "third_hour" {
						has("opening_prayers", risenTroparion, svc == "third_hour")
					}
					continue
				}
				if strings.Contains(buf.String(), "BODY "+risenTroparion) {
					t.Errorf("%s: unexpected Paschal opening", svc)
				}
				switch svc {
				case "vespers":
					has("paremias", "reading.3", off == 39 || off == 42)
					has("prokeimenon_verse", "w6.fri.prok.4", off == 40)
					has("aposticha", "fathers.praise.1", off == 43)
					has("lord_i_call", "me.", off != 39 && off != 42 && off != 47)
				case "matins":
					has("gospel", "lect.zach.mk.71", off == 39)
					has("gospel", "lect.zach.jn.66", off == 42)
					has("canon_9", "fathers.ode.9.fathers.", off == 42)
					has("canon_9", "ascension.refrain.2", off == 39 || off == 47)
					has("canon_4_6", "ir.irmos.4.6.3", off == 39 || off == 41 || off == 43 || off == 45 || off == 47)
					if strings.Contains(buf.String(), "BODY ir.magnification.ascension") != (off == 39) {
						t.Error("wrong polyeleos")
					}
				case "compline":
					has("transferred_saint", "me.", off == 39 || off == 47)
				case "midnight_office":
					has("festal_kontakion", "tc.ascension.kontakion", off == 39)
				case "liturgy", "typika":
					week := (off-1)/7 - 6
					has("apostles", fmt.Sprintf("lect.ap.%d.%d", week, off%7), true)
					has("gospels", fmt.Sprintf("lect.gos.%d.%d", week, off%7), true)
					if svc == "liturgy" {
						has("antiphon_3", "ascension.antiphon.3.4", off == 39)
						has("antiphon_3", "fathers.ode.6.fathers.", off == 42)
						has("antiphon_3", "ascension.ode.9.second.", off == 47)
						has("truly_meet", "ascension.ode.9.irmos", true)
					}
				default:
					has("kontakion", "fathers.kontakion", off == 42 && (svc == "third_hour" || svc == "ninth_hour"))
				}
			}
		})
	}
}
