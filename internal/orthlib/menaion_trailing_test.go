package orthlib

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

func TestTrailingHymn(t *testing.T) {
	for _, c := range []struct {
		text, kind, of string
	}{
		{"и҆ ны́нѣ, бг҃оро́диченъ: на стїхо́внѣ ѻ҆ктѡ́иха. тропа́рь, гла́съ а҃:", "troparion", ""},
		{"и҆ ны́нѣ, пра́здника. тропа́рь, гла́съ г҃:", "troparion", ""},
		{"и҆ ны́нѣ, бг҃оро́диченъ. конда́къ, гла́съ и҃. подо́бенъ: ꙗ҆́кѡ нача̑тки:", "kontakion", ""},
		{"тропа́рь пра́здника: спаси̑, гдⷭ҇и, лю́ди твоѧ̑:", "", ""},                      // a cue, no tone
		{"тропа́рь, гла́съ г҃:", "troparion", ""},                                         // at the start: the ordinary heading
		{"а҆́ще ли нѣ́сть ѹ҆ста́ва, глаго́ли се́й конда́къ, гла́съ в҃.", "kontakion", ""}, // the General Menaion
		{"а҆́ще ли нѣ́сть ѹ҆ста́ва, глаго́ли се́й тропа́рь, гла́съ д҃:", "troparion", ""},
		{"по г҃-й пѣ́сни конда́къ и҆ і҆́косъ.", "", ""},
	} {
		got := trailingHymn(c.text)
		if c.kind == "" {
			if got != nil {
				t.Errorf("%q: %v", c.text, got)
			}
			continue
		}
		if got == nil || got[0] != c.kind || got[1] != c.of || !strings.Contains(got[2], "гла́съ") {
			t.Errorf("%q: %q", c.text, got)
		}
	}
}

// The troparion whose heading ends a paragraph of rubrics.
func TestMenaionTrailingTroparion(t *testing.T) {
	root := extractedRoot(t)
	for _, c := range []struct {
		file    string
		month   int
		service string
		incipit string
		tone    int
	}{
		{"mineya/dec/dec/Декабрь/11.hip", 12, "11", "терпения столп", 1},
		{"mineya/oct/oct/Октябрь/06.hip", 10, "06", "апсле стый фомо", 3},
		{"mineya/jan/jan/Январь/16.hip", 1, "16", "рима не оставль", 4},
		{"mineya/jan/jan/Январь/25pn.hip", 1, "25pn", "днесь радостно ликует", 4},
		{"mineya/may/may/Май/02.hip", 5, "02", "столп был еси православия", 3},
	} {
		units, err := ParseMenaionDay(filepath.Join(root, c.file), c.month, c.service)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, u := range units {
			if strings.HasSuffix(u.ID, "."+c.service+".troparion.1") {
				found = true
				if pl := strings.ToLower(hip.PlainString(u.Body)); !strings.HasPrefix(pl, c.incipit) || u.Tone != c.tone {
					t.Errorf("%s: tone %d, %q", u.ID, u.Tone, pl)
				}
			}
		}
		if !found {
			t.Errorf("%s: no troparion", c.file)
		}
	}
}

// «Глас д. Подобен: Яко добля:» on its own after the heading of «Господи,
// воззвах» (12 February, St Meletius) keeps the stichera.
func TestMenaionLICToneParagraph(t *testing.T) {
	root := extractedRoot(t)
	us, err := ParseMenaionDay(filepath.Join(root, "mineya/feb/feb/Февраль/12.hip"), 2, "12")
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, u := range us {
		if strings.HasPrefix(u.ID, "me.02.12.vespers.lic.sticheron.") {
			n++
			if u.Tone != 4 {
				t.Errorf("%s: tone %d", u.ID, u.Tone)
			}
		}
	}
	if n != 3 {
		t.Errorf("%d stichera of St Meletius, want 3", n)
	}
}

// «Аще несть поста, бывает служба праздника… На Гдси, воззвах, стихиры
// праздника г, и стаго г» (4 February): the heading of «Господи, воззвах»;
// «Ины стихиры стаго, глас тойже» take the tone before.
func TestMenaionFastLIC(t *testing.T) {
	root := extractedRoot(t)
	us, err := ParseMenaionDay(filepath.Join(root, "mineya/feb/feb/Февраль/04.hip"), 2, "04")
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, u := range us {
		if strings.HasPrefix(u.ID, "me.02.04.vespers.lic.sticheron.") {
			n++
			if u.Tone != 4 {
				t.Errorf("%s: tone %d", u.ID, u.Tone)
			}
		}
	}
	if n != 6 {
		t.Errorf("%d stichera, want 6", n)
	}
}

// «Стихиры. глас 8» (14 April) heads «Господи, воззвах» of a service
// without «на Господи, воззвах»; «Крстобогородичен» spelt out.
func TestMenaionBareSticheraDot(t *testing.T) {
	root := extractedRoot(t)
	us, err := ParseMenaionDay(filepath.Join(root, "mineya/apr/apr/Апрель/14.hip"), 4, "14")
	if err != nil {
		t.Fatal(err)
	}
	have := map[string]int{}
	for _, u := range us {
		have[u.ID] = u.Tone
	}
	for _, k := range []string{"sticheron.1", "sticheron.2", "sticheron.3", "theotokion", "cross_theotokion"} {
		tone, ok := have["me.04.14.vespers.lic."+k]
		if !ok {
			t.Errorf("no %s", k)
		}
		if strings.HasPrefix(k, "sticheron") && tone != 8 {
			t.Errorf("%s: tone %d", k, tone)
		}
	}
}
