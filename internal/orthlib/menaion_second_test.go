package orthlib

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
)

func menaionDay(t *testing.T, file string, month int, day string) map[string]corpus.Unit {
	t.Helper()
	units, err := ParseMenaionDay(filepath.Join(extractedRoot(t), "mineya", filepath.FromSlash(file)), month, day)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]corpus.Unit{}
	for _, u := range units {
		out[u.ID] = u
	}
	return out
}

// wholeCanon: every ode but the 2nd has its irmos and two troparia at least.
func wholeCanon(t *testing.T, units map[string]corpus.Unit, canon string) {
	t.Helper()
	for _, o := range []int{1, 3, 4, 5, 6, 7, 8, 9} {
		for _, k := range []string{"irmos", "troparion.1", "troparion.2"} {
			id := fmt.Sprintf("%s.ode.%d.%s", canon, o, k)
			if units[id].Body == "" {
				t.Errorf("no %s", id)
			}
		}
	}
}

// The days with a second service printed after the day's, and the canons with
// a heading of an ode missing or misprinted.
func TestMenaionSecondServices(t *testing.T) {
	for _, tc := range []struct {
		file   string
		month  int
		day    string
		second bool
	}{
		{"jun/jun/jun/27.hip", 6, "27", true}, {"jul/jul/Июль/28.hip", 7, "28", true},
		{"aug/aug/Август/24.hip", 8, "24", true}, {"oct/oct/Октябрь/10.hip", 10, "10", false},
		{"may/may/Май/30.hip", 5, "30", false}, {"feb/feb/Февраль/29.hip", 2, "29", false},
	} {
		units := menaionDay(t, tc.file, tc.month, tc.day)
		me := fmt.Sprintf("me.%02d.%s", tc.month, tc.day)
		wholeCanon(t, units, me+".matins.canon.1")
		if _, ok := units[me+"m.title"]; ok != tc.second {
			t.Errorf("%s: second service: %v", me, ok)
		}
		if !tc.second {
			continue
		}
		wholeCanon(t, units, me+"m.matins.canon.1")
		if units[me+"m.troparion.1"].Body == "" {
			t.Errorf("%sm: no troparion", me)
		}
		for id := range units {
			if strings.HasPrefix(id, me+".matins.canon.2.") || strings.HasPrefix(id, me+".gvespers.paremia") {
				t.Errorf("%s: %s of the second service among the day's", me, id)
			}
		}
		for id, u := range units {
			if v, ok := u.Meta["prok"].(string); ok && strings.Contains(v, "И҆лѝ:") {
				t.Errorf("%s: both prokeimena: %s", id, v)
			}
		}
	}
}

// 1 September: the canons of the indiction, of the women and of St Symeon; 20
// July: the litiya of a vigil «аще же храм… или изволит настоятель».
func TestMenaionDaysOutOfOrder(t *testing.T) {
	sep := menaionDay(t, "sep/sep/Сентябрь/01.hip", 9, "01")
	for n := 1; n <= 3; n++ {
		wholeCanon(t, sep, fmt.Sprintf("me.09.01.matins.canon.%d", n))
	}
	for id := range sep {
		// (The one line of a 4th is «Хвалим, благословим…» after the 8th ode.)
		if strings.HasPrefix(id, "me.09.01.matins.canon.4.") && !strings.Contains(id, ".ode.8.") {
			t.Errorf("%s: taken from the rubric of a Sunday", id)
		}
	}
	jul := menaionDay(t, "jul/jul/Июль/20.hip", 7, "20")
	for n := 1; n <= 3; n++ {
		if id := fmt.Sprintf("me.07.20.gvespers.litiya_optional.sticheron.%d", n); jul[id].Body == "" {
			t.Errorf("no %s", id)
		}
	}
	for id := range jul {
		if strings.HasPrefix(id, "me.07.20.gvespers.litiya.") {
			t.Errorf("%s: the vigil is not the day's own", id)
		}
	}
}

// The Sunday after the Nativity and the canons of the churches.
func TestImportFestalMenaion(t *testing.T) {
	list, warnings, err := ImportFestalMenaion(extractedRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range warnings {
		t.Error(w)
	}
	units := map[string]corpus.Unit{}
	for _, u := range list {
		if _, ok := units[u.ID]; ok {
			t.Errorf("%s twice", u.ID)
		}
		units[u.ID] = u
	}
	for _, c := range []string{"ms.after_nativity", "me.temple.kazan_icon", "me.temple.sergius", "me.temple.seraphim"} {
		wholeCanon(t, units, c+".matins.canon.1")
	}
	for _, k := range []string{"ikos.1", "sedalen.1", "sedalen.glory", "sedalen.theotokion", "exapostilarion.1", "praises.glory"} {
		if units["ms.after_nativity.matins."+k].Body == "" {
			t.Errorf("no %s of the kinsmen of the Lord", k)
		}
	}
}
