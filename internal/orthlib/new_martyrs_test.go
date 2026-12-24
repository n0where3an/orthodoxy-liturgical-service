package orthlib

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

func unitsByID(units []corpus.Unit) map[string]corpus.Unit {
	out := map[string]corpus.Unit{}
	for _, u := range units {
		out[u.ID] = u
	}
	return out
}

func TestNewMartyrsUnits(t *testing.T) {
	units, err := ParseMenaionDay(filepath.Join(extractedRoot(t), "mineya/jan/jan/Январь/25pn.hip"), 1, "25pn")
	if err != nil {
		t.Fatal(err)
	}
	by := unitsByID(units)
	for _, k := range []string{"troparion.1", "gvespers.lic.glory", "matins.magnification", "kontakion.1", "kontakion.2",
		"matins.praises.sticheron.4", "matins.praises.verse.3", "matins.praises.verse.4", "lit.beatitudes.1", "lit.beatitudes.2",
		"lit.beatitudes.glory", "lit.beatitudes.theotokion", "lit.rubric"} {
		if by[newMartyrsService+"."+k].Body == "" {
			t.Errorf("no %s", k)
		}
	}
	if u := by[newMartyrsService+".kontakion.1"]; u.Tone != 3 || !strings.HasPrefix(strings.ToLower(hip.PlainString(u.Body)), "днесь новомчницы") {
		t.Errorf("kontakion: tone %d, %q", u.Tone, u.Body)
	}
}

// The General Menaion prints the irmos, the theotokion and the ikos in the
// paragraph of their headings; its canons have all the odes.
func TestGeneralMenaionCanons(t *testing.T) {
	units, _, err := ImportGeneralMenaion(extractedRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	by := unitsByID(units)
	for _, ch := range generalMenaionChapters {
		for _, ode := range []int{1, 3, 4, 5, 6, 7, 8, 9} {
			keys := []string{"troparion.1"}
			if ch.Category == "martyrs" { // the New Martyrs' canon
				keys = []string{"irmos", "troparion.1", "troparion.2", "troparion.3", "theotokion"}
			}
			for _, k := range keys {
				if id := fmt.Sprintf("om.%s.matins.canon.1.ode.%d.%s", ch.Category, ode, k); by[id].Body == "" {
					t.Errorf("no %s", id)
				}
			}
		}
	}
}

// «Ин.» alone opens the ode of the second canon (St Seraphim, 2 January).
func TestMenaionSecondCanonHeading(t *testing.T) {
	units, err := ParseMenaionDay(filepath.Join(extractedRoot(t), "mineya/jan/jan/Январь/02p.hip"), 1, "02p")
	if err != nil {
		t.Fatal(err)
	}
	by := unitsByID(units)
	for canon := 1; canon <= 2; canon++ {
		for _, ode := range []int{1, 3, 4, 5, 6, 7, 8, 9} {
			for _, k := range []string{"irmos", "troparion.1"} {
				if id := fmt.Sprintf("me.01.02p.matins.canon.%d.ode.%d.%s", canon, ode, k); by[id].Body == "" {
					t.Errorf("no %s", id)
				}
			}
		}
	}
}

// A cue after the heading is not the theotokion itself (17 March).
func TestMenaionInlineCue(t *testing.T) {
	units, err := ParseMenaionDay(filepath.Join(extractedRoot(t), "mineya/mar/mar/Март/17.hip"), 3, "17")
	if err != nil {
		t.Fatal(err)
	}
	if u, ok := unitsByID(units)["me.03.17.matins.aposticha.theotokion"]; ok {
		t.Errorf("a cue: %q", u.Body)
	}
}
