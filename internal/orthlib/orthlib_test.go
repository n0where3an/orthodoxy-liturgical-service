package orthlib

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

// These tests need the extracted orthlib tree:
//
//	ORTHLIB_EXTRACTED=var/orthlib go test ./internal/orthlib
func extractedRoot(t *testing.T) string {
	t.Helper()
	root := os.Getenv("ORTHLIB_EXTRACTED")
	if root == "" {
		t.Skip("ORTHLIB_EXTRACTED not set")
	}
	return root
}

func repoFile(rel string) string {
	_, f, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(f), "..", "..", rel)
}

func TestManifestExtracts(t *testing.T) {
	root := extractedRoot(t)
	m, err := LoadManifest(repoFile("data/orthlib/units.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	units, err := m.Extract(root)
	if err != nil {
		t.Fatal(err)
	}
	srcs := map[string]bool{}
	for _, s := range m.Sources {
		srcs[s.ID] = true
	}
	for _, u := range units {
		if !srcs[u.SourceID] {
			t.Errorf("%s: unknown source %q", u.ID, u.SourceID)
		}
		if strings.TrimSpace(u.Body) == "" {
			t.Errorf("%s: empty body", u.ID)
		}
		if len([]rune(u.Body)) > 4000 {
			t.Errorf("%s: suspiciously long body (%d runes)", u.ID, len([]rune(u.Body)))
		}
	}
	// Spot checks of exact boundaries.
	want := map[string][2]string{
		"common.trisagion":  {"стый бже", "помилуй нас."},
		"ch.none.psalm.83":  {"коль возлюбленна", "уповаяй на тя."},
		"ch.none.psalm.85":  {"приклони гдси", "утешил мя еси."},
		"common.our_father": {"оче наш", "от лукаваго."},
		// The kontakion itself, not its incipit in the rubric of the Sunday.
		"ms.after_nativity.kontakion":                  {"веселия днесь двд исполняется", "спасай тебе чтущыя."},
		"ch.vespers.prokeimenon.great.our_god":         {"бг наш на нбси и на земли", "сотвори."},
		"ch.vespers.prokeimenon.great.our_god.verse.3": {"что ти есть море", "вспять;"},
		"tr.artos.blessing":                            {"бже всесильный", "во веки веков."},
		"tr.artos.sprinkling":                          {"блгословляется", "аминь."},
		"tr.artos.breaking":                            {"гдси иисе хрсте", "во веки веков."},
	}
	for _, u := range units {
		if w, ok := want[u.ID]; ok {
			p := hip.PlainString(u.Body)
			if !strings.HasPrefix(p, w[0]) || !strings.HasSuffix(p, w[1]) {
				t.Errorf("%s: %q", u.ID, p)
			}
		}
	}
}

func TestMenaionSeptember25(t *testing.T) {
	root := extractedRoot(t)
	units, err := ParseMenaionDay(filepath.Join(root, MonthDir(9), "25.hip"), 9, "25")
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]corpus.Unit{}
	var kont int
	for _, u := range units {
		byID[u.ID] = u
		if u.Kind == "kontakion" {
			kont++
		}
	}
	// 25 September: St Euphrosyne (tone 8) and St Sergius of Radonezh (tone 4).
	checks := []struct {
		id     string
		tone   int
		prefix string
	}{
		{"me.09.25.troparion.1", 8, "в тебе мати, известно спасеся"},
		{"me.09.25.troparion.2", 4, "иже добродетелей подвижник"},
	}
	for _, c := range checks {
		u, ok := byID[c.id]
		if !ok {
			t.Errorf("%s missing", c.id)
			continue
		}
		if u.Tone != c.tone {
			t.Errorf("%s tone %d, want %d", c.id, u.Tone, c.tone)
		}
		if p := hip.PlainString(u.Body); !strings.HasPrefix(p, c.prefix) {
			t.Errorf("%s: %q", c.id, p)
		}
	}
	if kont < 1 {
		t.Errorf("no kontakion")
	}
}

// The Lenten days of the Menaion: «Стихиры, глас 4» at the head of the
// service, without «на Господи, воззвах» — the vespers stichera.
// The kontakion after the 6th ode with a red initial only is not a
// troparion of the Archangel's canon.
func TestMenaionMarch26Kontakion(t *testing.T) {
	root := extractedRoot(t)
	units, err := ParseMenaionDay(filepath.Join(root, MonthDir(3), "26.hip"), 3, "26")
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]bool{}
	for _, u := range units {
		ids[u.ID] = true
	}
	for _, id := range []string{"me.03.26.matins.canon.2.ode.6.troparion.4", "me.03.26.matins.canon.2.ode.6.troparion.5"} {
		if ids[id] {
			t.Errorf("%s: the kontakion read as a troparion", id)
		}
	}
	for _, id := range []string{"me.03.26.matins.canon.2.ode.6.troparion.3", "me.03.26.matins.canon.2.ode.6.theotokion", "me.03.26.kontakion.1"} {
		if !ids[id] {
			t.Errorf("%s missing", id)
		}
	}
}

func TestMenaionMarch18Vespers(t *testing.T) {
	root := extractedRoot(t)
	units, err := ParseMenaionDay(filepath.Join(root, MonthDir(3), "18.hip"), 3, "18")
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]corpus.Unit{}
	for _, u := range units {
		byID[u.ID] = u
	}
	for id, prefix := range map[string]string{
		"me.03.18.vespers.lic.sticheron.1": "яко звезда возсияв",
		"me.03.18.vespers.lic.sticheron.3": "ум пагубный посрамил еси",
		"me.03.18.vespers.lic.theotokion":  "покаяние изрядное",
	} {
		u, ok := byID[id]
		if !ok {
			t.Errorf("%s missing", id)
			continue
		}
		if p := hip.PlainString(u.Body); !strings.HasPrefix(p, prefix) {
			t.Errorf("%s: %q", id, p)
		}
	}
	if u := byID["me.03.18.vespers.lic.sticheron.1"]; u.Tone != 4 {
		t.Errorf("tone %d", u.Tone)
	}
}

// The Pentecostarion's services (10 and 25 May): «Стихиры на и҃: праздника
// г҃, и апостола е҃», the sessional hymns after «Слава, и ныне, праздника»,
// «Кондак и икос праздника и седален, апостола».
func TestMenaionPentecostarionHeadings(t *testing.T) {
	root := extractedRoot(t)
	for _, day := range []string{"10", "20", "25"} {
		units, err := ParseMenaionDay(filepath.Join(root, MonthDir(5), day+".hip"), 5, day)
		if err != nil {
			t.Fatal(err)
		}
		ids := map[string]corpus.Unit{}
		for _, u := range units {
			ids[u.ID] = u
		}
		p := "me.05." + day + "."
		for _, k := range []string{"gvespers.lic.sticheron.3", "gvespers.lic.glory", "gvespers.aposticha.glory", "matins.k_sedalen.1.1",
			"matins.k_sedalen.2.1", "matins.k_sedalen.p.1", "matins.sedalen.1"} {
			if _, ok := ids[p+k]; !ok {
				t.Errorf("%s%s missing", p, k)
			}
		}
		if day == "10" {
			if k := ids[p+"kontakion.1"]; k.Tone != 2 {
				t.Errorf("%skontakion.1: tone %d (the sessional hymn read as the kontakion?)", p, k.Tone)
			}
		}
		// 20 May: St Alexius' service (the polyeleos) is the day's, the
		// martyr Thalelaeus' the additional one.
		if day == "20" {
			for _, k := range []string{"me.05.20.kontakion.1", "me.05.20.matins.canon.1.ode.1.irmos", "me.05.20p.matins.canon.1.ode.1.irmos"} {
				if _, ok := ids[k]; !ok {
					t.Errorf("%s missing", k)
				}
			}
			if k := ids["me.05.20.kontakion.1"]; k.Tone != 8 {
				t.Errorf("me.05.20.kontakion.1: tone %d, want St Alexius' (8)", k.Tone)
			}
		}
	}
}
