package german

import (
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/bible"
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
		if got := sameWord(c.a, c.b); got != c.want {
			t.Errorf("sameWord(%q, %q) = %v", c.a, c.b, got)
		}
	}
}

func TestAlignLatestStart(t *testing.T) {
	// «Господь» twice: the match is where the rest of the words are.
	w := slavonicWords("Гдⷭ҇ь просвѣще́нїе моѐ и҆ сп҃си́тель мо́й, когѡ̀ ѹ҆бою́сѧ; гдⷭ҇ь защи́титель живота̀ моегѡ̀, ѿ когѡ̀ ѹ҆страшꙋ́сѧ;")
	u := slavonicWords("Гдⷭ҇ь защи́титель живота̀ моегѡ̀, ѿ когѡ̀ ѹ҆страшꙋ́сѧ;")
	m, i0, i1 := align(u, w)
	if m != len(u) || i0 != len(w)-len(u) || i1 != len(w)-1 {
		t.Errorf("align = %d %d %d, want %d %d %d", m, i0, i1, len(u), len(w)-len(u), len(w)-1)
	}
}

func TestStripTitle(t *testing.T) {
	for in, want := range map[string]string{
		"Ein Psalm Davids, da er floh vor seinem Sohn Absalom. Ach HERR, wie sind meiner Feinde so viel!": "Ach HERR, wie sind meiner Feinde so viel!",
		"Halleluja! Lobet im Himmel den HERRN; lobet ihn in der Höhe!":                                    "Lobet im Himmel den HERRN; lobet ihn in der Höhe!",
		"Wohl dem, der nicht wandelt im Rat der Gottlosen.":                                               "Wohl dem, der nicht wandelt im Rat der Gottlosen.",
	} {
		if got := stripTitle(in); got != want {
			t.Errorf("stripTitle(%q) = %q", in, got)
		}
	}
}

func TestLutherPsalm(t *testing.T) {
	for _, c := range [][4]int{
		{1, 1, 1, 1}, {9, 20, 9, 20}, {9, 21, 10, 1}, {50, 1, 51, 1}, {113, 9, 115, 1},
		{114, 1, 116, 1}, {115, 1, 116, 10}, {146, 1, 147, 1}, {147, 1, 147, 12}, {150, 6, 150, 6},
	} {
		if h, v := lutherPsalm(c[0], c[1]); h != c[2] || v != c[3] {
			t.Errorf("lutherPsalm(%d, %d) = %d:%d, want %d:%d", c[0], c[1], h, v, c[2], c[3])
		}
	}
}

func TestPsalmUnits(t *testing.T) {
	slav := map[int]map[int]string{
		50: {
			1: "Въ коне́цъ, ѱало́мъ дв҃дꙋ, внегда̀ вни́ти къ немꙋ̀ наѳа́нꙋ прⷪ҇ро́кꙋ,",
			2: "Є҆гда̀ вни́де къ вирсаві́и женѣ̀ ѹ҆рі́евѣ.",
			3: "Поми́лꙋй мѧ̀, бж҃е, по вели́цѣй млⷭ҇ти твое́й, и҆ по мно́жествꙋ щедро́тъ твои́хъ ѡ҆чи́сти беззако́нїе моѐ.",
			4: "Наипа́че ѡ҆мы́й мѧ̀ ѿ беззако́нїѧ моегѡ̀ и҆ ѿ грѣха̀ моегѡ̀ ѡ҆чи́сти мѧ̀:",
		},
		88: {
			6: "И҆сповѣ́дѧтъ небеса̀ чꙋдеса̀ твоѧ̑, гдⷭ҇и, и҆́бо и҆́стинꙋ твою̀ въ цр҃кви ст҃ы́хъ.",
		},
		79: {
			1: "Въ коне́цъ, ѡ҆ и҆змѣ́ншихсѧ, свидѣ́нїе а҆са́фꙋ, ѱало́мъ.",
			2: "Пасы́й і҆и҃лѧ, вонмѝ: наставлѧ́ѧй ꙗ҆́кѡ ѻ҆вча̀ і҆ѡ́сифа, сѣдѧ́й на херꙋві́мѣхъ, ꙗ҆ви́сѧ.",
		},
	}
	b := bible.Bible{"PSA": {
		51: {
			1: "Ein Psalm Davids, vorzusingen; da der Prophet Nathan zu ihm kam. Gott, sei mir gnädig nach deiner Güte und tilge meine Sünden nach deiner großen Barmherzigkeit.",
			2: "Wasche mich wohl von meiner Missetat und reinige mich von meiner Sünde.",
		},
		89: {
			6: "Und die Himmel werden, HERR, deine Wunder preisen und deine Wahrheit in der Gemeinde der Heiligen.",
		},
		80: {
			1: "Ein Psalm Asaphs, vom Zeugnis der Rosen, vorzusingen. Du Hirte Israels, höre, der du Joseph hütest wie Schafe; erscheine, der du sitzest über dem Cherubim!",
		},
	}}
	units := []corpus.Unit{
		{ID: "x.lit.prokeimenon", Body: "Поми́лꙋй мѧ̀, бж҃е, по вели́цѣй млⷭ҇ти твое́й, и҆ по мно́жествꙋ щедро́тъ твои́хъ ѡ҆чи́сти беззако́нїе моѐ."},
		{ID: "x.lit.alleluia.verse.1", Body: "Пасы́й і҆и҃лѧ"},
		{ID: "x.lit.alleluia.verse.2", Body: "Сѣдѧ́й на херꙋві́мѣхъ ꙗ҆ви́сѧ."},
		{ID: "x.lit.alleluia.verse.3", Body: "И҆сповѣ́дѧтъ небеса̀ чꙋдеса̀ твоѧ̑, гдⷭ҇и."},
		{ID: "x.lit.kinonik", Body: "Наипа́че ѡ҆мы́й мѧ̀ ѿ беззако́нїѧ моегѡ̀."},
		{ID: "x.lit.prokeimenon.verse", Body: "Поми́лꙋй мѧ̀, бж҃е."}, // has a German text
		{ID: "x.troparion", Body: "Поми́лꙋй мѧ̀, бж҃е."},             // not a verse unit
		{ID: "x.lit.antiphon.1.2", Body: "Моли́твами бцⷣы, сп҃се, спасѝ на́съ."},
	}
	got := map[string]string{}
	for _, u := range PsalmUnits(slav, b, units, map[string]bool{"x.lit.prokeimenon.verse": true}) {
		got[u.ID] = u.Body
	}
	want := map[string]string{
		"x.lit.prokeimenon":      "Gott, sei mir gnädig nach deiner Güte und tilge meine Sünden nach deiner großen Barmherzigkeit.",
		"x.lit.alleluia.verse.1": "Du Hirte Israels, höre, der du Joseph hütest wie Schafe.", // not at «höre,»
		"x.lit.alleluia.verse.2": "Erscheine, der du sitzest über dem Cherubim!",
		// Not cut at «Herr,»: the whole verse.
		"x.lit.alleluia.verse.3": "Und die Himmel werden, Herr, deine Wunder preisen und deine Wahrheit in der Gemeinde der Heiligen.",
		// No clause in Luther's verse to cut at: the whole of it.
		"x.lit.kinonik": "Wasche mich wohl von meiner Missetat und reinige mich von meiner Sünde.",
	}
	for id, w := range want {
		if got[id] != w {
			t.Errorf("%s = %q, want %q", id, got[id], w)
		}
	}
	if len(got) != len(want) {
		t.Errorf("got %d units, want %d: %v", len(got), len(want), got)
	}
}

func TestSameSlavonicUnits(t *testing.T) {
	units := []corpus.Unit{
		{ID: "a.lit.antiphon.1.2", Body: "Моли́твами бцⷣы, сп҃се, спасѝ на́съ."},
		{ID: "b.lit.antiphon.1.4", Body: "Моли́твами бцⷣы, сп҃се, спасѝ на́съ:"},
		{ID: "b.troparion", Body: "Моли́твами бцⷣы, сп҃се, спасѝ на́съ."},
	}
	out := SameSlavonicUnits(units, map[string]string{"a.lit.antiphon.1.2": "Auf die Fürbitten…"}, map[string]string{"a.lit.antiphon.1.2": "de.m"})
	if len(out) != 1 || out[0].ID != "b.lit.antiphon.1.4" || out[0].Body != "Auf die Fürbitten…" || out[0].SourceID != "de.m" {
		t.Errorf("SameSlavonicUnits = %+v", out)
	}
}

func TestRedivided(t *testing.T) {
	vs := map[int]string{
		1: "a b",
		2: "c d: e f",
		3: "g h: i j",
		4: "k",
	}
	got := redivided(vs, []string{"e f", "i j"}, []int{3})
	want := map[int]string{1: "a b", 2: "c d:", 3: "e f g h:", 4: "i j", 5: "k"}
	for v, w := range want {
		if got[v] != w {
			t.Errorf("verse %d = %q, want %q", v, got[v], w)
		}
	}
	if len(got) != len(want) {
		t.Errorf("%d verses, want %d: %v", len(got), len(want), got)
	}
}
