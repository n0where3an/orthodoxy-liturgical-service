package orthlib

import (
	"os"
	"strings"
	"testing"
)

// The panikhida of foma.ru (data/foma/units.yaml): every text is found in
// panikhida.hip and begins where it should.
func TestFomaPanikhida(t *testing.T) {
	dir := os.Getenv("FOMA_DIR")
	if dir == "" {
		t.Skip("FOMA_DIR not set")
	}
	m, err := LoadManifest(repoFile("data/foma/units.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	units, err := m.Extract(dir)
	if err != nil {
		t.Fatal(err)
	}
	body := map[string]string{}
	for _, u := range units {
		body[u.ID] = u.Body
	}
	for key, want := range map[string]string{
		"lit.panikhida.remission":     "Ѡ҆ ѡ҆ставле́нїи согрѣше́нїй",
		"ch.canon.refrain.departed":   "Поко́й, гдⷭ҇и, * дꙋ́шы ѹ҆со́пшихъ ра̑бъ твои́хъ.",
		"ch.panikhida.troparion.1":    "Со дꙋ́хи првⷣныхъ",
		"sl.panikhida.dismissal":      "Живы́ми и҆ ме́ртвыми ѡ҆блада́ѧй",
		"ch.panikhida.memory_eternal": "Вѣ́чнаѧ па́мѧть.",
	} {
		if !strings.HasPrefix(body[key], want) {
			t.Errorf("%s = %q, want %q…", key, body[key], want)
		}
	}
	// Speaker labels («Ли́къ:», «Дїа́конъ:») stay out of the texts.
	for key, b := range body {
		for _, label := range []string{"Ли́къ", "Дїа́конъ", "Сщ҃е́нникъ", "І҆ере́й", "Пѣвцы̀", "Та́же"} {
			if strings.HasPrefix(b, label) {
				t.Errorf("%s begins with a label: %q", key, b)
			}
		}
	}
}
