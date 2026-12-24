package orthlib

import (
	"path/filepath"
	"testing"
)

func TestIrmoiServiceTones(t *testing.T) {
	r := extractedRoot(t)
	us, _, err := ImportIrmoi(r)
	if err != nil {
		t.Fatal(err)
	}
	a, _, err := ImportTriodionLent(r)
	if err != nil {
		t.Fatal(err)
	}
	b, _, err := ImportTriodionPrep(r)
	if err != nil {
		t.Fatal(err)
	}
	c, err := ParseMenaionDay(filepath.Join(monthDirIn(r, 8), "30.hip"), 8, "30")
	if err != nil {
		t.Fatal(err)
	}
	u := append(append(append(us, a...), b...), c...)
	sunday, _, err := ImportOctoechosSundayMatins(r)
	if err != nil {
		t.Fatal(err)
	}
	u, w := SupplementIrmoi(append(u, sunday...))
	want := map[string]string{
		"oc.1.sun.matins.canon.2.ode.8.irmos":  "ir.irmos.1.8.3",
		"oc.8.sun.matins.canon.2.ode.4.irmos":  "ir.irmos.8.4.2",
		"tp.lent4.canon.ode.3.irmos":           "ir.irmos.5.3.3",
		"tp.lent5.canon.ode.4.irmos":           "ir.irmos.8.4.2",
		"tp.meatfare.canon.ode.6.irmos":        "ir.irmos.6.6.7",
		"tp.w2_wed.canon.1.ode.3.irmos":        "ir.irmos.1.3.13",
		"tp.w5_fri.canon.1.ode.8.irmos":        "ir.irmos.1.8.3",
		"tp.w1_thu.canon.2.ode.8.irmos":        "ir.irmos.5.8.6",
		"tp.w3_thu.canon.2.ode.8.irmos":        "ir.irmos.6.8.5",
		"tp.w6_tue.canon.2.ode.8.irmos":        "ir.irmos.5.8.6",
		"tp.lent4.canon.ode.6.irmos":           "ir.irmos.5.6.2",
		"me.08.30a.matins.canon.2.ode.8.irmos": "ir.irmos.4.8.1",
		"me.08.30a.matins.canon.1.ode.8.irmos": "ir.irmos.2.8.7",
		"tp.w5_tue.canon.2.ode.2.irmos":        "ir.irmos.2.2.5",
		"tp.w6_tue.canon.2.ode.2.irmos":        "ir.irmos.5.2.2",
		"tp.w6_mon.canon.1.ode.1.irmos":        "ir.irmos.1.1.9",
		"me.08.30a.matins.canon.1.ode.4.irmos": "ir.irmos.2.4.12",
	}
	for _, v := range u {
		if id, ok := want[v.ID]; ok {
			if v.Meta["completed_from"] != id {
				t.Errorf("%s: got %v, want %s", v.ID, v.Meta["completed_from"], id)
			}
			delete(want, v.ID)
		}
	}
	if len(want) > 0 {
		t.Errorf("missing: %v", want)
	}
	if len(w) != 0 {
		t.Errorf("unresolved irmoi: %v", w)
	}
}
