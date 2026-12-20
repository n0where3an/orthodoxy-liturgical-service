package liturgy

import (
	"strings"
	"testing"
)

func TestAnnunciationLazarusVespers(t *testing.T) {
	f := Facts{LentVespersDay: "w6_fri", LentVespers: map[string]string{"lic.idiomelon.1": "short", "lic.now": "long"}}
	for i := 1; i <= 5; i++ {
		f.LentVespers["lic.own."+itoa(i)] = "lazarus" + itoa(i)
	}
	lic, err := annunciationVigil("lord_i_call", SlotSelector{Part: "friday"}, f)
	if err != nil {
		t.Fatal(err)
	}
	s := refs(lic)
	if strings.Count(s, "short") != 2 || strings.Count(s, "lazarus") != 5 || strings.Count(s, "me.03.25.vespers.lic.sticheron.") != 3 || !strings.HasSuffix(s, "common.glory,long,common.and_now,me.03.25.vespers.lic.glory_now") {
		t.Error(s)
	}
	readings, err := annunciationVigil("feast_readings", SlotSelector{}, f)
	if err != nil || len(readings) != 20 || readings[19].Ref != "me.03.25.vigil.paremia.5" {
		t.Fatalf("%v %v", readings, err)
	}
}

func TestPalamasPraises(t *testing.T) {
	f := Facts{TriodionDay: "lent2", Octoechos: map[string][]string{"matins.praises.sticheron": {"res1", "res2", "res3", "res4", "res5", "res6"}}, Triodion: map[string]string{
		"matins.praises.sticheron.1": "saint1", "matins.praises.sticheron.2": "saint2", "matins.praises.sticheron.3": "saint3",
		"matins.praises.extra_verse": "verse", "matins.praises.glory": "idiomelon",
	}}
	p, e := triodionMatinsSlot(SlotSelector{From: "sm_praises"}, f)
	if e != nil {
		t.Fatal(e)
	}
	if len(p) != 22 || p[9].Ref != "res5" || p[11].Ref != "saint1" || !strings.HasSuffix(refs(p), "saint3,verse,idiomelon,common.glory,idiomelon,common.and_now,oc.sun.praises.now") {
		t.Error(refs(p))
	}
}
