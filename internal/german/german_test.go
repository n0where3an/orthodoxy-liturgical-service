package german

import (
	"strings"
	"testing"
)

// A page in poppler's XML: a speaker label (red), a petition with a
// footnote reference and the placeholder N. (red), drop caps (one set in
// lower case), a "(3x)", words broken at line ends, and a footnote below
// the rule.
const page = `<?xml version="1.0" encoding="UTF-8"?>
<pdf2xml>
<page number="1" position="absolute" top="0" left="0" height="616" width="446">
<fontspec id="0" size="15" family="Times" color="#000000"/>
<fontspec id="5" size="21" family="Times" color="#e22717"/>
<fontspec id="6" size="21" family="Times" color="#000000"/>
<fontspec id="7" size="14" family="Times" color="#000000"/>
<fontspec id="10" size="18" family="Times" color="#000000"/>
<text top="20" left="51" width="7" height="13" font="0">1</text>
<text top="76" left="76" width="74" height="19" font="5"><i>Diakon: </i></text>
<text top="76" left="157" width="29" height="19" font="6">Für</text>
<text top="74" left="191" width="7" height="12" font="7"><a href="x.html#2">2</a></text>
<text top="76" left="202" width="191" height="19" font="6"> unseren Bischof </text>
<text top="100" left="51" width="20" height="19" font="5">N.</text>
<text top="100" left="72" width="200" height="19" font="6">, lasst uns beten zum Herrn. </text>
<text top="124" left="76" width="56" height="19" font="5"><i>Chor: </i></text>
<text top="124" left="132" width="174" height="19" font="6">Herr, erbarme Dich. (3x)</text>
<text top="150" left="51" width="15" height="22" font="5">E</text>
<text top="150" left="66" width="300" height="22" font="6">hre dem Vater und dem Sohn und dem </text>
<text top="174" left="51" width="200" height="19" font="6">Heiligen Geist. Psalmen-</text>
<text top="198" left="51" width="200" height="19" font="6">verse und Psalmen-</text>
<text top="222" left="51" width="200" height="19" font="6">Kathisma.</text>
<text top="250" left="51" width="8" height="19" font="5">j</text>
<text top="250" left="59" width="200" height="19" font="6">etzt und immerdar.</text>
<text top="462" left="51" width="221" height="16" font="10">                                                 </text>
<text top="481" left="51" width="7" height="12" font="7">2</text>
<text top="489" left="58" width="284" height="12" font="7"> in der russischen Tradition</text>
</page>
</pdf2xml>`

func TestParseBook(t *testing.T) {
	b, err := ParseBook("test", strings.NewReader(page))
	if err != nil {
		t.Fatal(err)
	}
	want := "Für unseren Bischof N., lasst uns beten zum Herrn.\n" +
		"Herr, erbarme Dich.\n" +
		"Ehre dem Vater und dem Sohn und dem Heiligen Geist. Psalmenverse und Psalmen-Kathisma.\n" +
		"Jetzt und immerdar."
	if b.Text != want {
		t.Errorf("text:\n%s\nwant:\n%s", b.Text, want)
	}
}

func TestExtract(t *testing.T) {
	b := &Book{Name: "b", Text: "Amen.\nHerr, erbarme Dich.\nAmen.\nFür den Frieden [slawisch: X] lasst uns beten.\nAmen.\nFür diese Stadt\ndieses Dorf\n, für jede Stadt, lasst uns beten zum Herrn."}
	for _, c := range []struct {
		a    Anchor
		want string
		err  bool
	}{
		{a: Anchor{Key: "k", From: "Herr", To: "Dich."}, want: "Herr, erbarme Dich."},
		{a: Anchor{Key: "k", After: "Herr, erbarme", From: "Amen.", To: "Amen."}, want: "Amen."},
		{a: Anchor{Key: "k", From: "Herr", To: "beten."}, want: "Herr, erbarme Dich.\nAmen.\nFür den Frieden [slawisch: X] lasst uns beten."},
		{a: Anchor{Key: "k", From: "Für", To: "beten.", Drop: []string{" [slawisch: X]"}}, want: "Für den Frieden lasst uns beten."},
		{a: Anchor{Key: "k", From: "Stadt", To: "Herrn."}, want: "Stadt dieses Dorf, für jede Stadt, lasst uns beten zum Herrn."},
		{a: Anchor{Key: "k", From: "Gott", To: "beten."}, err: true},
		{a: Anchor{Key: "k", From: "Für", To: "beten.", Drop: []string{"nicht da"}}, err: true},
	} {
		got, err := Extract(b, c.a)
		if (err != nil) != c.err {
			t.Errorf("%+v: err %v", c.a, err)
			continue
		}
		if got != c.want {
			t.Errorf("%+v: got %q, want %q", c.a, got, c.want)
		}
	}
}

func TestIsRed(t *testing.T) {
	for c, want := range map[string]bool{"#ff0000": true, "#e22717": true, "#d80e13": true, "#ff2600": true,
		"#000000": false, "#0432ff": false, "#932092": false} {
		if isRed(c) != want {
			t.Errorf("isRed(%s) = %v", c, !want)
		}
	}
}
