package orthlib

import (
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
)

func TestTriodionPrep(t *testing.T) {
	units, warnings, err := ImportTriodionPrep(extractedRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(warnings) > 0 {
		t.Errorf("warnings: %v", warnings)
	}
	got := map[string]corpus.Unit{}
	for _, u := range units {
		got[u.ID] = u
	}
	// What the liturgy takes from each day (triodionProfiles in package liturgy).
	need := map[string][]string{
		"publican": {"kontakion", "canon.ode.6.troparion.1"}, "prodigal": {"kontakion", "canon.ode.6.troparion.1"},
		"sat_meatfare":   {"kontakion", "canon.ode.3.troparion.1", "canon.ode.6.troparion.1"},
		"meatfare":       {"kontakion", "canon.ode.6.troparion.1", "lit.rubric"},
		"sat_cheesefare": {"kontakion", "canon.ode.3.troparion.1", "canon.ode.6.troparion.1"},
		"cheesefare":     {"kontakion", "canon.ode.6.troparion.1", "lit.rubric"},
		"sat_lent1":      {"canon2.ode.1.troparion.1", "canon2.ode.9.troparion.2", "canon2.ode.9.glory", "canon2.ode.9.theotokion", "kontakion", "canon.ode.3.troparion.1", "canon.ode.6.troparion.1", "lit.gospel.2"},
		"lent1":          {"kontakion", "canon.ode.6.troparion.1", "lit.rubric"},
		"sat_lent2":      {"lit.apostle.2", "lit.gospel.2"},
		"lent2":          {"kontakion", "matins.praises.sticheron.3", "matins.praises.glory", "matins.praises.extra_verse"},
		"lent3":          {"troparion", "kontakion", "canon.ode.3.troparion.1"},
		"sat_lent4":      {"lit.apostle.2", "lit.gospel.2"},
		"lent4":          {"kontakion", "lit.apostle.2", "lit.gospel.2"},
		"sat_akathist":   {"canon.ode.3.troparion.1", "canon.ode.6.troparion.1", "lit.apostle.2", "lit.gospel.2"},
		"lent5":          {"kontakion", "lit.apostle.2", "lit.gospel.2"},
		// Lazarus Saturday: the beatitudes «песнь г-я и ѕ, на и» from both canons.
		"lazarus": {"kontakion", "canon.ode.3.troparion.4", "canon.ode.6.troparion.2", "canon2.ode.6.troparion.2",
			"canon2.ode.3.glory", "canon2.ode.3.theotokion", "lit.rubric",
			// The matins: two canons (odes 1, 3–9), the sessional hymns, the
			// exapostilaria, the praises on 8 with two own verses.
			"ikos", "matins.sedalen.k1", "matins.sedalen.k2", "matins.sedalen.1", "matins.sedalen.theotokion",
			"canon.ode.1.irmos", "canon.ode.1.katavasia", "canon2.ode.1.troparion.1", "canon.ode.9.irmos",
			"canon.ode.9.katavasia", "canon2.ode.9.troparion.1", "matins.exapostilarion.1", "matins.exapostilarion.theotokion",
			"matins.praises.sticheron.8", "matins.praises.verse.7", "matins.praises.verse.8", "matins.praises.glory",
			"matins.praises.theotokion"},
	}
	for _, day := range triodionPrepDays {
		for _, k := range need[day.id] {
			if _, ok := got["tp."+day.id+"."+k]; !ok {
				t.Errorf("tp.%s.%s missing", day.id, k)
			}
		}
	}
	// The second readings: copies of the lectionary's by the rubric's pericope.
	for id, src := range map[string]string{"tp.sat_cheesefare.lit.gospel.2": "lect.zach.mt.43", "tp.sat_lent4.lit.apostle.2": "lect.zach.ap.163",
		"tp.lent5.lit.gospel.2": "lect.zach.lk.33", "tp.sat_akathist.lit.apostle.2": "lect.zach.ap.320"} {
		if got[id].Meta["copy"] != src {
			t.Errorf("%s: copy %v, want %s", id, got[id].Meta["copy"], src)
		}
	}
	for _, id := range []string{"tp.sat_meatfare.troparion", "tp.sat_meatfare.theotokion", "tp.sat_cheesefare.troparion"} {
		if _, ok := got[id]; !ok {
			t.Errorf("%s missing", id)
		}
	}
	// Lazarus Saturday: «аллилуиа. глас е:» after a full stop, «зачало тлг,
	// от полу» (Heb 12:28).
	if m := got["tp.lazarus.lit.rubric"].Meta; m["alleluia_tone"] != 5 || m["apostle"] != 333 || m["apostle_half"] != true ||
		m["prok_tone"] != 3 || m["gospel"] != 39 {
		t.Errorf("tp.lazarus.lit.rubric: %v", m)
	}
	if _, ok := got["tp.lazarus.matins.praises.sticheron.9"]; ok {
		t.Errorf("tp.lazarus: more than 8 praises stichera")
	}
	if got["tp.lazarus.matins.praises.theotokion"].Meta["copy"] != "oc.sun.praises.now" {
		t.Errorf("tp.lazarus.matins.praises.theotokion: copy %v", got["tp.lazarus.matins.praises.theotokion"].Meta["copy"])
	}
	if _, ok := got["tp.lazarus.canon2.ode.3.troparion.3"]; ok {
		t.Errorf("tp.lazarus: «И ныне» of the 3rd ode taken for a troparion")
	}
	// The own prokeimena: meatfare «Велий Господь наш» (3), cheesefare
	// «Помолитеся» (8), the departed «Души их» (6, not 7: ѕ in the source).
	for id, tone := range map[string]int{"tp.meatfare.lit.rubric": 3, "tp.cheesefare.lit.rubric": 8, "tp.sat_meatfare.lit.rubric": 6, "tp.sat_cheesefare.lit.rubric": 4} {
		if got[id].Meta["prok_tone"] != tone {
			t.Errorf("%s: prokeimenon tone %v, want %d", id, got[id].Meta["prok_tone"], tone)
		}
	}
	// «Слава, троичен:» is the glory, not a troparion.
	if b := got["tp.sat_meatfare.canon.ode.3.glory"].Body; b == "" {
		t.Error("sat_meatfare: no glory of the 3rd ode")
	}
	// The canon of the fathers (Cheesefare Saturday) has the 2nd ode and the
	// katavasia after each ode; the cheesefare Sunday's 1st irmos is given at
	// its katavasia.
	for _, ode := range []string{"1", "3", "4", "5", "6", "7", "8", "9"} {
		for _, day := range []string{"sat_cheesefare", "cheesefare"} {
			if _, ok := got["tp."+day+".canon.ode."+ode+".katavasia"]; !ok {
				t.Errorf("tp.%s: no katavasia of ode %s", day, ode)
			}
		}
	}
	if _, ok := got["tp.sat_cheesefare.canon.ode.2.irmos"]; !ok {
		t.Error("tp.sat_cheesefare: no irmos of the 2nd ode")
	}
	// The 8th ode's troparion of the Trinity after «Благословим Отца».
	for _, day := range []string{"publican", "prodigal", "sat_meatfare", "meatfare", "sat_cheesefare", "cheesefare"} {
		if _, ok := got["tp."+day+".canon.ode.8.glory"]; !ok {
			t.Errorf("tp.%s: no «Благословим» troparion of the 8th ode", day)
		}
	}
	// The sessional hymns and the praises of these days are cut by anchors.
	for id := range got {
		if strings.HasPrefix(id, "tp.prodigal.matins.") || strings.HasPrefix(id, "tp.sat_cheesefare.matins.") {
			t.Errorf("%s: taken by the generic parse", id)
		}
	}
}
