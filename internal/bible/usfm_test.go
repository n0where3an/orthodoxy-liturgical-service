package bible

import (
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	src := `\id LUK
\h Lukas
\mt1 Das Evangelium nach Lukas
\c 1
\p
\v 1  \w Sintemal|strong="G1895"\w* sich'\w s|strong="G2021"\w* \w viele|strong="G4183"\w* unterwunden,
\v 2 wie uns\f + \fr 1:2 \ft eine Anmerkung\f* das gegeben haben:
\q1 eine Fortsetzung.
\c 2
\p \v 1 Es begab sich aber. \v 2 Und diese Schätzung.
`
	code, ch, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	if code != "LUK" {
		t.Fatalf("code %q", code)
	}
	for _, c := range []struct {
		ch, v int
		want  string
	}{
		{1, 1, "Sintemal sich's viele unterwunden,"},
		{1, 2, "wie uns das gegeben haben: eine Fortsetzung."},
		{2, 1, "Es begab sich aber."},
		{2, 2, "Und diese Schätzung."},
	} {
		if got := ch[c.ch][c.v]; got != c.want {
			t.Errorf("%d:%d = %q, want %q", c.ch, c.v, got, c.want)
		}
	}
	b := Bible{"LUK": ch}
	text, missing := b.Passage("LUK", []Range{{1, 2, 2, 1}})
	if text != "wie uns das gegeben haben: eine Fortsetzung. Es begab sich aber." || len(missing) != 0 {
		t.Errorf("passage %q, missing %v", text, missing)
	}
	// A number past the chapter's end: merged into its last verse.
	if _, missing := b.Passage("LUK", []Range{{2, 2, 2, 3}}); len(missing) != 0 {
		t.Errorf("missing %v", missing)
	}
	gap := Bible{"X": {1: {1: "a", 3: "c"}}}
	if text, missing := gap.Passage("X", []Range{{1, 1, 1, 3}}); text != "a c" || len(missing) != 1 {
		t.Errorf("gap: %q, missing %v", text, missing)
	}
}
