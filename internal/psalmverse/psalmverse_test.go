package psalmverse

import (
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
)

func TestSameWord(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"честна", "чтна", true},
		{"праведным", "првдным", true},
		{"гдсь", "гдсь", true},
		{"твои", "твоя", true}, // another ending
		{"милость", "мысль", false},
		{"гора", "гору", true},
		{"сия", "сию", false}, // too short for another ending
		{"на", "нас", false},  // too short to be an abbreviation
	} {
		if got := SameWord(c.a, c.b); got != c.want {
			t.Errorf("SameWord(%q, %q) = %v", c.a, c.b, got)
		}
	}
}

func TestAlignLatestStart(t *testing.T) {
	// «Господь» twice: the match is where the rest of the words are.
	w := Words("Гдⷭ҇ь просвѣще́нїе моѐ и҆ сп҃си́тель мо́й, когѡ̀ ѹ҆бою́сѧ; гдⷭ҇ь защи́титель живота̀ моегѡ̀, ѿ когѡ̀ ѹ҆страшꙋ́сѧ;")
	u := Words("Гдⷭ҇ь защи́титель живота̀ моегѡ̀, ѿ когѡ̀ ѹ҆страшꙋ́сѧ;")
	m, i0, i1 := align(u, w)
	if m != len(u) || i0 != len(w)-len(u) || i1 != len(w)-1 {
		t.Errorf("align = %d %d %d, want %d %d %d", m, i0, i1, len(u), len(w)-len(u), len(w)-1)
	}
}

func TestSameSlavonic(t *testing.T) {
	units := []corpus.Unit{
		{ID: "a.lit.antiphon.1.2", Body: "Моли́твами бцⷣы, сп҃се, спасѝ на́съ."},
		{ID: "b.lit.antiphon.1.4", Body: "Моли́твами бцⷣы, сп҃се, спасѝ на́съ:"},
		{ID: "b.troparion", Body: "Моли́твами бцⷣы, сп҃се, спасѝ на́съ."},
	}
	out := SameSlavonic(units, "de", map[string]string{"a.lit.antiphon.1.2": "Auf die Fürbitten…"}, map[string]string{"a.lit.antiphon.1.2": "de.m"})
	if len(out) != 1 || out[0].ID != "b.lit.antiphon.1.4" || out[0].Body != "Auf die Fürbitten…" || out[0].SourceID != "de.m" {
		t.Errorf("SameSlavonic = %+v", out)
	}
}
