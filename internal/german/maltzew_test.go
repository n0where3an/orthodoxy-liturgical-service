package german

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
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
