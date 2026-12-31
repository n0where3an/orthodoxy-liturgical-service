package orthlib

import (
	"os"
	"strings"
	"testing"
)

// The lesser blessing of water on Bright Friday (data/bu/units.yaml): every
// text is found in the HIP of the Богослужебные указания and begins and
// ends where it should.
func TestBUSmallWater(t *testing.T) {
	dir := os.Getenv("BU_DIR")
	if dir == "" {
		t.Skip("BU_DIR not set")
	}
	m, err := LoadManifest(repoFile("data/bu/units.yaml"))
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
	for key, want := range map[string][2]string{
		"sw.troparion.theotokos":  {"Къ бцⷣѣ прилѣ́жнѡ", "наде́ждꙋ и҆́мамы."},
		"sw.troparion.1":          {"Є҆́же ра́дꙋйсѧ", "велича́ющыѧ."},
		"sw.troparion.29":         {"Мл҃твами сла́вныхъ безсре́брєникъ", "ѹ҆твержде́нїе."},
		"sw.litany.hierarchy":     {"Ѡ҆ вели́комъ господи́нѣ", "гдⷭ҇ꙋ помо́лимсѧ."},
		"sw.prayer":               {"Гдⷭ҇и бж҃е на́шъ, вели́кїй", "во вѣ́ки вѣкѡ́въ."},
		"sw.troparion.lady":       {"Влⷣчце, прї", "и҆ печа́ли."},
		"sw.litany.city_preserve": {"Є҆щ", "поми́ловати ны̀."},
		"sw.dismissal":            {"Хрⷭ҇то́съ воскр҃сы́й", "чл҃вѣколю́бецъ."},
	} {
		if b := body[key]; !strings.HasPrefix(b, want[0]) || !strings.HasSuffix(b, want[1]) {
			t.Errorf("%s = %q, want %q…%q", key, b, want[0], want[1])
		}
	}
	// The prayer holds both paragraphs: the saints and the hierarchy.
	if !strings.Contains(body["sw.prayer"], "патрїа́рха") {
		t.Errorf("sw.prayer lacks the commemoration of the Patriarch")
	}
	for key, b := range body {
		for _, label := range []string{"Ли́къ", "Дїа́конъ", "Сщ҃е́нникъ", "Та́же"} {
			if strings.HasPrefix(b, label) {
				t.Errorf("%s begins with a label: %q", key, b)
			}
		}
	}
}
