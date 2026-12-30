package orthlib

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

func TestTriodionLentVespers(t *testing.T) {
	root := os.Getenv("ORTHLIB_EXTRACTED")
	if root == "" {
		t.Skip("ORTHLIB_EXTRACTED not set")
	}
	units, warnings, err := ImportTriodionLentVespers(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range warnings {
		t.Error(w)
	}
	have := map[string]bool{}
	for _, u := range units {
		have[u.ID] = true
		t.Logf("%s [%d] %.90s", u.ID, u.Tone, strings.ToLower(hip.PlainString(u.Body)))
	}
	count := func(day, kind string) int {
		n := 0
		for have[fmt.Sprintf("tp.%s.vespers.%s.%d", day, kind, n+1)] {
			n++
		}
		return n
	}
	for w := 1; w <= 6; w++ {
		for _, d := range []string{"mon", "tue", "wed", "thu", "fri"} {
			day := fmt.Sprintf("w%d_%s", w, d)
			for _, k := range []string{"prokeimenon.1", "prokeimenon.1.verse", "prokeimenon.2", "prokeimenon.2.verse",
				"reading.1", "reading.1.title", "reading.2", "reading.2.title"} {
				if !have["tp."+day+".vespers."+k] {
					t.Errorf("%s: no %s", day, k)
				}
			}
			kind := d
			if day == "w5_thu" { // the Presanctified after the Great Canon
				kind = "wed"
			}
			switch kind {
			case "mon", "tue", "thu": // the daily vespers: prosomoia, the aposticha
				if n := count(day, "lic.prosomoion"); n < 3 {
					t.Errorf("%s: %d prosomoia at «Господи, воззвах»", day, n)
				}
				for _, k := range []string{"aposticha.idiomelon", "aposticha.martyricon", "aposticha.glory_now"} {
					if !have["tp."+day+".vespers."+k] {
						t.Errorf("%s: no %s", day, k)
					}
				}
			case "wed": // the Presanctified: idiomelon, martyricon, prosomoia
				if count(day, "lic.idiomelon") < 1 || !have["tp."+day+".vespers.lic.martyricon"] || count(day, "lic.prosomoion") != 3 {
					t.Errorf("%s: %d idiomela, martyricon %v, %d prosomoia", day, count(day, "lic.idiomelon"),
						have["tp."+day+".vespers.lic.martyricon"], count(day, "lic.prosomoion"))
				}
			case "fri":
				if count(day, "lic.idiomelon") != 1 || count(day, "lic.prosomoion") != 0 {
					t.Errorf("%s: %d idiomela, %d prosomoia", day, count(day, "lic.idiomelon"), count(day, "lic.prosomoion"))
				}
			}
		}
	}
	// The Friday's own stichera: St Theodore 4 and «Слава», the Theotokos 3
	// and «Слава, и ныне», Lazarus 5, «Слава», «И ныне».
	for day, want := range map[string]int{"w1_fri": 4, "w5_fri": 3, "w6_fri": 5} {
		if n := count(day, "lic.own"); n != want {
			t.Errorf("%s: %d own stichera, want %d", day, n, want)
		}
	}
	for _, k := range []string{"w1_fri.vespers.lic.glory", "w5_fri.vespers.lic.glory_now", "w6_fri.vespers.lic.glory",
		"w6_fri.vespers.lic.now", "w4_tue.vespers.lic.glory_now", "w4_wed.vespers.lic.glory_now", "w4_wed.vespers.lic.idiomelon.2",
		"w5_mon.vespers.aposticha.idiomelon.2", "w5_tue.vespers.aposticha.idiomelon.2", "w5_thu.vespers.lic.martyricon"} {
		if !have["tp."+k] {
			t.Errorf("no tp.%s", k)
		}
	}
	// Wednesday of the 5th week: St Andrew's 23 stichera with their verses,
	// the 24th the «Слава»; «И ныне» the theotokion.
	if n := count("w5_wed", "lic.andrew"); n != 23 {
		t.Errorf("w5_wed: %d stichera of St Andrew, want 23", n)
	}
	for i := 1; i <= 23; i++ {
		if !have[fmt.Sprintf("tp.w5_wed.vespers.lic.andrew.%d.verse", i)] {
			t.Errorf("w5_wed: no verse of St Andrew's sticheron %d", i)
		}
	}
	if !have["tp.w5_wed.vespers.lic.glory"] || !have["tp.w5_wed.vespers.lic.now"] {
		t.Error("w5_wed: no «Слава» or «И ныне» at «Господи, воззвах»")
	}
	if n := count("w4_tue", "lic.prosomoion"); n != 6 { // «в минеи же оставляем»
		t.Errorf("w4_tue: %d prosomoia, want 6", n)
	}
}
