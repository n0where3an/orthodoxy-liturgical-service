package german

import (
	"fmt"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/orthlib"
)

func TestMaltzewUnits(t *testing.T) {
	texts := []MaltzewText{
		{Key: "me.03.25.matins.canon.1.ode.9.irmos", Text: "Die Hand der  Uneingeweihten\n darf"},
		{Key: "sl.kinonik.wed", Text: "Den Kelch des Heiles"},
		{Key: "no.such.unit", Text: "x"},
	}
	units := []corpus.Unit{
		{ID: "me.03.25.matins.canon.1.ode.9.irmos"},
		{ID: "me.03.25.lit.zadostoinik", Meta: map[string]any{"copied_from": "me.03.25.matins.canon.1.ode.9.irmos"}},
		{ID: "sl.kinonik.wed"},
	}
	out, w := MaltzewUnits(texts, units, map[string]bool{"sl.kinonik.wed": true})
	if len(w) != 1 {
		t.Errorf("warnings %v", w)
	}
	got := map[string]string{}
	for _, u := range out {
		got[u.ID] = u.Body
	}
	if len(got) != 2 || got["me.03.25.lit.zadostoinik"] != "Die Hand der Uneingeweihten darf" || got["sl.kinonik.wed"] != "" {
		t.Errorf("units %v", got)
	}
}

func TestLoadMaltzew(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	texts, err := LoadMaltzew(filepath.Join(filepath.Dir(file), "..", "..", "data", "german", "maltzew.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if len(texts) < 100 {
		t.Errorf("%d texts", len(texts))
	}
}

// ImportManual runs before the OBKD and 1911 imports. A later write to
// the same key would silently replace the translation and its attribution.
func TestMaltzewSupplement(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	data := filepath.Join(filepath.Dir(file), "..", "..", "data")
	anchors, err := LoadAnchors(filepath.Join(data, "german", "units.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	liturgy, err := LoadMaltzew(filepath.Join(data, "german", "maltzew.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	_, _, translations, err := orthlib.ImportManual(filepath.Join(data, "texts"))
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]string{}
	for _, a := range anchors.Units {
		seen[a.Key] = Source.ID
	}
	for _, a := range liturgy {
		seen[a.Key] = MaltzewSource.ID
	}
	for _, u := range translations {
		if u.Lang != "de" {
			continue
		}
		if prev := seen[u.ID]; prev != "" {
			t.Errorf("%s in both %s and %s", u.ID, prev, u.SourceID)
		}
		seen[u.ID] = u.SourceID
	}
	for tone := 1; tone <= 8; tone++ {
		base := fmt.Sprintf("oc.%d.sun.gvespers.", tone)
		for _, part := range []string{"lic.dogmatikon", "aposticha.theotokion"} {
			if !strings.HasPrefix(seen[base+part], "de.maltzew.") {
				t.Errorf("missing %s%s", base, part)
			}
		}
		for j := 1; j <= 4; j++ {
			id := fmt.Sprintf("%saposticha.sticheron.%d", base, j)
			if !strings.HasPrefix(seen[id], "de.maltzew.") {
				t.Errorf("missing %s", id)
			}
		}
		for j := 1; j <= 7; j++ {
			if tone == 6 && j == 6 {
				// Teil 2, PDF p. 399 repeats the preceding German incipit.
				continue
			}
			id := fmt.Sprintf("%slic.sticheron.%d", base, j)
			if !strings.HasPrefix(seen[id], "de.maltzew.") {
				t.Errorf("missing %s", id)
			}
		}
	}
	for j := 1; j <= 12; j++ {
		id := fmt.Sprintf("sl.matins.morning_prayer.%d", j)
		if seen[id] != "de.maltzew.nachtwache" {
			t.Errorf("missing %s", id)
		}
	}
	for _, part := range strings.Fields("troparion resurrection hypakoe kontakion in_tomb life_bearing theotokion dismissal") {
		if seen["tc.pascha."+part] != "de.maltzew.triodion" {
			t.Errorf("missing Paschal Hours text %s", part)
		}
	}
	for _, part := range strings.Fields("troparion.1 kontakion.1 matins.magnification matins.prokeimenon vespers.aposticha.sticheron.1") {
		if seen["me.03.25."+part] != "de.maltzew.nachtwache" {
			t.Errorf("missing Annunciation text %s", part)
		}
	}
}

// The files made from the scans hold no traces of the page: neither the
// Slavonic column nor numbers, brackets or signs the OCR read into the text.
func TestMaltzewScans(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	_, _, translations, err := orthlib.ImportManual(filepath.Join(filepath.Dir(file), "..", "..", "data", "texts"))
	if err != nil {
		t.Fatal(err)
	}
	stray := regexp.MustCompile(`[\p{Cyrillic}\d()\[\]{}|<>=+*_~^\\/#@%&$§°«»©®™£€…]|\p{Ll}\p{Lu}|\s[,.;:!?]|\s\s`)
	n := map[string]int{}
	for _, u := range translations {
		if u.Lang != "de" || !strings.HasPrefix(u.SourceID, "de.maltzew.") {
			continue
		}
		n[u.SourceID]++
		if s := stray.FindString(u.Body); s != "" {
			t.Errorf("%s: %q in %q", u.ID, s, u.Body)
		}
	}
	for id, min := range map[string]int{
		"de.maltzew.oktoichos1": 2000, "de.maltzew.oktoichos2": 2000, "de.maltzew.karwoche": 100,
		"de.maltzew.menologion1": 100, "de.maltzew.menologion2": 50, "de.maltzew.begraebnis": 20,
	} {
		if n[id] < min {
			t.Errorf("%s: %d texts, want at least %d", id, n[id], min)
		}
	}
}
