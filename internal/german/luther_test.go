package german

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/bible"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/lection"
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
	out, warnings, _ := LutherReadings(b, units, &lection.Incipits{Cuts: map[string]string{"PHP 1:20": "warte und hoffe,"}})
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
	if r := de["lect.ap.1.3"]; !strings.HasPrefix(r, "Ich lasse euch aber wissen") || !strings.HasSuffix(r, "wie ich sehnlich warte und hoffe.") {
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

// The readings that begin or end in the middle of a verse.
func TestLutherCuts(t *testing.T) {
	b := lutherZip(t)
	corr, err := LoadLutherCorrections("../../data/german/luther.yaml")
	if err != nil {
		t.Fatal(err)
	}
	corr.Apply(b)
	inc, err := lection.LoadIncipits("../../data/german/incipits.yaml")
	if err != nil {
		t.Fatal(err)
	}
	// Every cut is found in its verse.
	for key := range inc.Cuts {
		verse, part := strings.TrimRight(key, "ab"), "b"
		if strings.HasSuffix(key, "a") {
			part = "a"
		}
		code, ch, n, err := lection.ParseVerseRef(verse)
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := inc.Cut(verse, part, b[code][ch][n]); !ok {
			t.Errorf("%s: %q not in %q", key, inc.Cuts[key], b[code][ch][n])
		}
	}
	for _, c := range []struct{ ref, cu, start, end string }{
		{"Lk_6:17-6:23a", "Во время оно, ста Иисус", "In jener Zeit", "siehe, euer Lohn ist groß im Himmel."},
		{"Mk_8:34b-9:1", "Речѐ гдⷭ҇ь: и҆́же хо́щетъ", "Der Herr sprach: Wer mir will nachfolgen", "mit seiner Kraft kommen."},
		{"Jn_4:46b-4:54", "Во время оно, бе некий царев муж", "In jener Zeit war ein Königischer, des Sohn lag krank", "nach Galiläa kam."},
		{"I Thess_2:20-2:20", "Братие, вы есте", "Brüder, ihr seid ja unsre Ehre", "Freude."},
		{"Lk_10:38-10:42, 11:27-11:28", "Во время оно, вниде Иисус", "In jener Zeit kam Jesus in ein Dorf.", "bewahren."},
		{"Rom_11:2b-11:12", "Братие, не весте ли", "Brüder, wisset ihr nicht, was die Schrift sagt von Elia", "wenn ihre Zahl voll würde?"},
	} {
		out, warnings, todo := LutherReadings(b, []corpus.Unit{{ID: "x", Body: c.cu, Meta: map[string]any{"ref": c.ref}}}, inc)
		if len(out) != 1 || len(warnings) > 0 || len(todo) > 0 {
			t.Errorf("%s: %d units, %v, %v", c.ref, len(out), warnings, todo)
			continue
		}
		if s := out[0].Body; !strings.HasPrefix(s, c.start) || !strings.HasSuffix(s, c.end) {
			t.Errorf("%s: %q", c.ref, s)
		}
	}
}
