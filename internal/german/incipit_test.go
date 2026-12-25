package german

import (
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/lection"
)

// testWordCase: a small word list instead of the whole Bible.
func testWordCase() wordCase {
	wc := wordCase{lower: map[string]bool{}, upper: map[string]bool{}}
	for _, w := range []string{"ging", "kam", "trat", "stand", "begab", "sich", "sprach", "war", "lehrte", "gingen", "ermahne",
		"bitte", "euch", "aber", "und", "er", "es", "da", "daß", "hinaus", "zu", "auf"} {
		wc.lower[w] = true
	}
	for _, w := range []string{"Jesus", "Johannes", "Pharisäer", "Jünger", "Tempel", "Volk", "Tages", "Zeit", "Gott"} {
		wc.upper[w] = true
	}
	return wc
}

func formulaOf(t *testing.T, german string) *formula {
	t.Helper()
	for i := range formulas {
		if formulas[i].german == german {
			return &formulas[i]
		}
	}
	t.Fatalf("no formula %q", german)
	return nil
}

func TestJoinIncipit(t *testing.T) {
	wc := testWordCase()
	for _, c := range []struct {
		formula, verse string
		jesus          bool
		want           string // "" = not sure (worklist)
	}{
		// inverted: the verb comes first, «aber» goes, «er» becomes «Jesus».
		{"In jener Zeit", "Und Jesus ging hinaus.", false, "In jener Zeit ging Jesus hinaus."},
		{"In jener Zeit", "Die Pharisäer aber gingen hinaus.", false, "In jener Zeit gingen die Pharisäer hinaus."},
		{"In jener Zeit", "Und er ging hinaus.", true, "In jener Zeit ging Jesus hinaus."},
		{"In jener Zeit", "Es begab sich aber zu der Zeit, daß Jesus kam.", false, "In jener Zeit begab es sich, daß Jesus kam."},
		{"In jener Zeit", "Da er aber zu dem Tempel kam, lehrte er.", true, "In jener Zeit, da Jesus zu dem Tempel kam, lehrte er."},
		{"In jener Zeit", "Des andern Tages stand Johannes auf.", false, "In jener Zeit stand Johannes auf."},
		{"In jener Zeit", "und ging hinaus.", false, ""},
		// speech: the Lord's words after the colon.
		{"Der Herr sprach zu seinen Jüngern:", "Und er sprach zu ihnen: Wachet!", false, "Der Herr sprach zu seinen Jüngern: Wachet!"},
		// vocative: the verse's own address goes.
		{"Brüder,", "Ich ermahne euch aber, liebe Brüder, daß ihr wachet.", false, "Brüder, ich ermahne euch, daß ihr wachet."},
		{"Brüder,", "Zuletzt, meine Brüder, seid stark.", false, "Brüder, zuletzt seid stark."},
		{"Brüder,", "Wir bitten euch, Brüder: Wachet!", false, "Brüder, wir bitten euch: Wachet!"},
	} {
		got, ok := joinIncipit(formulaOf(t, c.formula), c.jesus, c.verse, wc)
		if c.want == "" {
			if ok {
				t.Errorf("%q: %q, want not sure", c.verse, got)
			}
			continue
		}
		if !ok || got != c.want {
			t.Errorf("%q:\n got %q (%v)\nwant %q", c.verse, got, ok, c.want)
		}
	}
}

func TestSlavonicFormula(t *testing.T) {
	for _, c := range []struct {
		cu, german string
		jesus      bool
	}{
		{"Во вре́мѧ ѻ҆́но, сни́де і҆и҃съ въ каперна́ꙋмъ", "In jener Zeit", true},
		{"Во вре́мѧ ѻ҆́но, пе́тръ воста́въ течѐ ко гро́бꙋ", "In jener Zeit", false},
		{"Речѐ гдⷭ҇ь ко прише́дшымъ къ немꙋ̀ і҆ꙋде́ѡмъ: Ѻ҆ц҃ъ мо́й", "Der Herr sprach zu den Juden, die zu ihm gekommen waren:", false},
		{"Речѐ гдⷭ҇ь: та́кѡ возлюбѝ бг҃ъ мі́ръ", "Der Herr sprach:", false},
		{"Бра́тїе, а҆враа́мꙋ ѡ҆бѣтова́ѧ бг҃ъ", "Brüder,", false},
		{"Ѿ мѣ́ста ѻ҆́ного", "", false},
	} {
		o, jesus := lection.OpeningOf(c.cu)
		var f *formula
		if o != nil {
			f = formulaOfOpening(o)
		}
		if c.german == "" {
			if f != nil {
				t.Errorf("%q: %v", c.cu, f)
			}
			continue
		}
		if f == nil || f.german != c.german || jesus != c.jesus {
			t.Errorf("%q: %v %v", c.cu, f, jesus)
		}
	}
}
