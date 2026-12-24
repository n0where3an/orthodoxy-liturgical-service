package orthlib

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

func TestServiceWarnings(t *testing.T) {
	sign := func(id, s string) corpus.Unit { return corpus.Unit{ID: id, Meta: map[string]any{"sign": s}} }
	title := func(p, s string) corpus.Unit { return corpus.Unit{ID: p + ".title", Body: s} }
	taken := func(id, src string) corpus.Unit {
		return corpus.Unit{ID: id, Body: "x", Meta: map[string]any{"copied_from": src}}
	}
	units := []corpus.Unit{
		sign("ty.03.05.sign.1", "none"), title("me.03.05", "Конона"), taken("me.03.05.troparion.1", "om.martyr.troparion.1"),
		sign("ty.03.26.sign.1", "none"), sign("ty.03.26.sign.2", "doxology"), title("me.03.26", "Гавриила"),
		taken("me.03.26.troparion.1", "om.angels.troparion.1"),
		sign("ty.07.16.sign.1", "none"), title("me.07.16", "Афиногена"), {ID: "me.07.16.gvespers.lic.glory"},
		taken("me.07.16.troparion.1", "om.hieromartyr.troparion.1"),
		sign("ty.04.08.sign.1", "none"), title("me.04.08", "Апостол"),
		// The Typikon's sign of the date is not the additional service's.
		sign("ty.02.17.sign.1", "six_fold"), title("me.02.17p", "Ермогену"),
	}
	got := ServiceWarnings(units, []string{
		"me.03.05: no troparion found",
		"me.03.26: no troparion found",
		"me.07.16: no troparion found",
		"me.04.08: no troparion found",
		"me.03.26.lit.rubric: no Gospel pericope mt.55.half",
		"me.02.17p: no paremias",
		"lectionary: row 1",
	})
	want := []string{
		"me.03.26: no troparion found; taken from the General Menaion: om.angels.troparion.1 [sign: doxology; «Гавриила»]",
		"me.07.16: no troparion found; taken from the General Menaion: om.hieromartyr.troparion.1 [no sign in the Typikon, great vespers in the Menaion; «Афиногена»]",
		"me.04.08: no troparion found [no sign; «Апостол»]", // nothing filled it: not hidden
		"me.03.26.lit.rubric: no Gospel pericope mt.55.half [sign: doxology; «Гавриила»]",
		"me.02.17p: no paremias [no sign; «Ермогену»]",
		"lectionary: row 1",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// A service without a sign whose Gospel is not in the books takes the General
// Menaion's; one with a sign is only reported.
func TestSupplementMissingReading(t *testing.T) {
	for _, sign := range []string{"none", "six_fold"} {
		units, _ := SupplementFromGeneralMenaion([]corpus.Unit{
			{ID: "ty.03.05.sign.1", Meta: map[string]any{"sign": sign}},
			{ID: "me.03.05.title", Meta: map[string]any{"title": "Святаго мученика конона"}},
			{ID: "me.03.05.lit.rubric", Meta: map[string]any{"gospel": 55, "gospel_book": "mt"}},
			{ID: "om.martyr.lit.gospel", Body: "x"}, {ID: "om.martyr.lit.gospel.announce", Body: "y"},
		})
		if got := unitsByID(units)["me.03.05.lit.gospel"].Body != ""; got != (sign == "none") {
			t.Errorf("%s: filled %v", sign, got)
		}
	}
}

func TestServiceTitles(t *testing.T) {
	root := extractedRoot(t)
	for file, want := range map[string]string{
		"jan/jan/Январь/10p.hip":  "служба стителю феофану затворнику вышинскому.",
		"jan/jan/Январь/11.hip":   "прпдбнаго оца нашего феодосиа, общих житий начальника:",
		"feb/feb/Февраль/17p.hip": "служба стителю и чудотворцу ермогену, патриарху московскому и всея руси",
	} {
		d, err := LoadDoc(filepath.Join(root, "mineya", file))
		if err != nil {
			t.Fatal(err)
		}
		got := strings.ToLower(hip.PlainString(dayTitle(d.Paras)))
		if !strings.HasPrefix(got, want) || strings.HasPrefix(want, "служба") && got != want {
			t.Errorf("%s: %q", file, got)
		}
	}
	if r := rankOfSegment("стых апсл"); r != "apostles" {
		t.Errorf("a rank at the end of the segment: %q", r)
	}
}
