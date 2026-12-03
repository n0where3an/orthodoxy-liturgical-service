package german

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/bible"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
)

// lutherZip: the Lutherbibel 1912 (var/bible/deu1912_usfm.zip, or
// $LUTHER_USFM); the test is skipped without it.
func lutherZip(t *testing.T) bible.Bible {
	t.Helper()
	p := os.Getenv("LUTHER_USFM")
	if p == "" {
		_, file, _, _ := runtime.Caller(0)
		p = filepath.Join(filepath.Dir(file), "..", "..", "var", "bible", "deu1912_usfm.zip")
	}
	if _, err := os.Stat(p); err != nil {
		t.Skip("no Luther USFM:", p)
	}
	b, err := bible.LoadZip(p)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestLutherReadings(t *testing.T) {
	b := lutherZip(t)
	units := []corpus.Unit{
		{ID: "lect.zach.lk.3", Meta: map[string]any{"ref": "Lk_1:24-38", "book": "Lk"}},
		{ID: "lect.zach.lk.3.announce"},
		{ID: "me.03.25.lit.gospel", Meta: map[string]any{"copied_from": "lect.zach.lk.3"}},
		{ID: "me.03.25.lit.gospel.announce", Meta: map[string]any{"copied_from": "lect.zach.lk.3.announce"}},
		{ID: "lect.ap.1.1", Meta: map[string]any{"ref": "Rom_14:19-23, 16:25-27", "book": "Rom"}},
		{ID: "lect.ap.1.2", Meta: map[string]any{"ref": "Rom_14:24-26", "book": "Rom"}},
		{ID: "lect.ap.1.3", Meta: map[string]any{"ref": "Philip_1:12-20a", "book": "Philip"}},
	}
	out, warnings, _ := LutherReadings(b, units, nil)
	if len(warnings) > 0 {
		t.Errorf("warnings: %v", warnings)
	}
	de := map[string]string{}
	for _, u := range out {
		if u.Lang != "de" || u.SourceID != LutherSource.ID {
			t.Errorf("%s: lang %s, source %s", u.ID, u.Lang, u.SourceID)
		}
		de[u.ID] = u.Body
	}
	g := de["lect.zach.lk.3"]
	if !strings.HasPrefix(g, "Und nach den Tagen ward sein Weib Elisabeth schwanger") ||
		!strings.HasSuffix(g, "Und der Engel schied von ihr.") {
		t.Errorf("Lk 1:24-38: %q", g)
	}
	if de["me.03.25.lit.gospel"] != g || de["me.03.25.lit.gospel.announce"] != "Lesung aus dem heiligen Evangelium nach Lukas." {
		t.Errorf("copies: %q, %q", de["me.03.25.lit.gospel"], de["me.03.25.lit.gospel.announce"])
	}
	// The Slavonic Romans 14:24–26 is Luther's 16:25–27.
	if r := de["lect.ap.1.2"]; !strings.HasPrefix(r, "Dem aber, der euch stärken kann") {
		t.Errorf("Rom 14:24-26: %q", r)
	}
	if r := de["lect.ap.1.3"]; !strings.HasPrefix(r, "Ich lasse euch aber wissen") || !strings.HasSuffix(r, ".") {
		t.Errorf("Phil 1:12-20: %q", r)
	}
}

func TestLutherCorrections(t *testing.T) {
	b := lutherZip(t)
	_, file, _, _ := runtime.Caller(0)
	c, err := LoadLutherCorrections(filepath.Join(filepath.Dir(file), "..", "..", "data", "german", "luther.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if w := c.Apply(b); len(w) > 0 {
		t.Fatalf("not applied: %v", w)
	}
	for _, x := range []struct {
		code      string
		ch, v     int
		has, hasn string
	}{
		{"LUK", 1, 28, "Gegrüßet seist du, Begnadete! Der Herr ist mit dir", "Holdselige"},
		{"ROM", 3, 28, "durch den Glauben", "allein"},
		{"MAT", 1, 25, "ihren erstgeborenen Sohn", "ersten Sohn"},
		{"MAT", 16, 18, "will ich bauen meine Kirche", "Gemeinde"},
		{"1JN", 5, 7, "der Vater, das Wort und der Heilige Geist", ""},
		{"2TH", 2, 15, "Überlieferungen", "Satzungen"},
		{"JAS", 5, 14, "die Presbyter der Kirche", "Ältesten"},
		{"ACT", 19, 41, "Und da er solches gesagt, ließ er die Gemeinde gehen.", "[19:40]"},
		{"ACT", 7, 38, "in der Gemeinde in der Wüste", ""},
	} {
		got := b[x.code][x.ch][x.v]
		if !strings.Contains(got, x.has) || x.hasn != "" && strings.Contains(got, x.hasn) {
			t.Errorf("%s %d:%d: %q", x.code, x.ch, x.v, got)
		}
	}
}
