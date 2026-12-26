package orthlib

import (
	"os"
	"strings"
	"testing"
)

// The weekdays of the cheesefare week: every day's hymns (the importer's own
// check), the places of the triodes, the tones of the canons.
func TestTriodionCheesefare(t *testing.T) {
	root := os.Getenv("ORTHLIB_EXTRACTED")
	if root == "" {
		t.Skip("ORTHLIB_EXTRACTED not set")
	}
	units, warnings, err := ImportTriodionCheesefare(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range warnings {
		t.Error(w)
	}
	tone, body := map[string]int{}, map[string]string{}
	for _, u := range units {
		id := strings.TrimPrefix(u.ID, "tp.cheesefare_")
		tone[id], body[id] = u.Tone, u.Body
		if n := len(strings.Fields(u.Body)); n > 260 {
			t.Errorf("%s: %d words", u.ID, n)
		}
	}
	for id, want := range map[string]int{
		"mon.canon.2.ode.1.katavasia": 1, "tue.canon.1.ode.2.irmos": 3, "tue.canon.2.ode.2.irmos": 2,
		"wed.canon.1.ode.1.irmos": 4, "wed.canon.3.ode.9.katavasia": 2, "thu.canon.1.ode.4.irmos": 4,
		"thu.canon.2.ode.4.irmos": 2, "fri.canon.1.ode.9.irmos": 8, "fri.canon.2.ode.5.irmos": 6,
		"fri.canon.3.ode.9.katavasia": 8, "mon.vespers.aposticha.idiomelon": 8, "wed.vespers.aposticha.idiomelon": 1,
		"fri.vespers.aposticha.idiomelon": 2, "fri.matins.aposticha.idiomelon": 6,
	} {
		if got, ok := tone[id]; !ok || got != want {
			t.Errorf("%s: tone %d (present: %v), want %d", id, got, ok, want)
		}
	}
	for id, head := range map[string]string{
		"mon.vespers.aposticha.martyricon": "Мч", "mon.canon.2.ode.1.1.troparion": "С", "mon.matins.aposticha.martyricon": "Ст",
		"wed.canon.3.ode.3.6.troparion": "По",
	} {
		if !strings.HasPrefix(body[id], head) {
			t.Errorf("%s: %.60q, want it to begin with %q", id, body[id], head)
		}
	}
	if _, ok := tone["mon.canon.2.ode.1.5.troparion"]; ok {
		t.Error("the rubric after Monday's first ode is taken for a troparion")
	}
}
