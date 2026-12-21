package orthlib

import (
	"os"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

func TestAnnunciation(t *testing.T) {
	root := os.Getenv("ORTHLIB_EXTRACTED")
	if root == "" {
		t.Skip("ORTHLIB_EXTRACTED not set")
	}
	units, warnings, err := ImportAnnunciation(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range warnings {
		t.Error(w)
	}
	got := map[string]string{}
	for _, u := range units {
		got[u.ID] = strings.ToLower(hip.PlainString(u.Body))
		t.Logf("%s [%d] %.80s %v", u.ID, u.Tone, got[u.ID], u.Meta)
	}
	for id, want := range map[string]string{
		"me.03.25.vigil.paremia.1.title": "бытия чтение",
		"me.03.25.vigil.paremia.5":       "гдсь созда мя",
		"me.03.25.vigil.litiya.now":      "благовествует гавриил",
		"me.03.25.vigil.sedalen.1":       "великий воевода",
		"me.03.25.vigil.praises.now":     "еже от века",
		"me.03.25.lent.lic.1":            "в шестый месяц",
		"me.03.25.lent.lic.3":            "се воззвание",
		"me.03.25.lent.lic.archangel.1":  "гавриил великий",
		"me.03.25.lent.lic.archangel.3":  "света сый",
		"me.03.25.lent.paremia.1.title":  "исхода чтение",
		"me.03.25.lent.paremia.1":        "вниде моисей",
		"me.03.25.lent.paremia.2":        "гдсь созда мя",
	} {
		if !strings.HasPrefix(got[id], want) {
			t.Errorf("%s = %.60q, want %q", id, got[id], want)
		}
	}
	var rubric map[string]any
	for _, u := range units {
		if u.ID == "me.03.25.lit.rubric" {
			rubric = u.Meta
		}
	}
	for _, k := range []string{"prok", "apostle", "alleluia", "gospel", "zadostoinik", "kinonik", "beatitudes"} {
		if rubric[k] == nil {
			t.Errorf("rubric: no %s (%v)", k, rubric)
		}
	}
}
