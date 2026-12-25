package german

import (
	"strings"
	"testing"
)

func TestParseHTML(t *testing.T) {
	page := `<html><head><title>x</title></head><body>
<h2>DRITTE STUNDE</h2>
<div class="lit">Der Priester:</div>
<p><span class="toene">4. Ton.</span> <span class="lit">G</span>elobt bist du, / Christus, unser Gott, //
der du ‹die Fischer› erleuchtet hast. //Was sehe ich? Ehre dir./div></p>
<p><span class="lit">&#8222;M</span>utter Sion&#8221; wird der Mensch sagen.</p>
<div class="actor">Leser: <span>leise</span></div><div>Amen.</div>
</body></html>`
	b, err := ParseHTML("orthodoxer-gottesdienst Stunden", strings.NewReader(page))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"Gelobt bist du, Christus, unser Gott, der du die Fischer erleuchtet hast. Was sehe ich? Ehre dir.",
		"„Mutter Sion” wird der Mensch sagen.",
		"Amen.",
	} {
		if !strings.Contains(b.Text, want) {
			t.Errorf("%q is missing in %q", want, b.Text)
		}
	}
	for _, not := range []string{"Priester", "Ton", "Leser", "leise", "div", "//"} {
		if strings.Contains(b.Text, not) {
			t.Errorf("%q is left in %q", not, b.Text)
		}
	}
}

func TestBookSource(t *testing.T) {
	for book, want := range map[string]string{
		"orthodoxer-gottesdienst Stunden": GottesdienstSource.ID,
		"3u6-Stunde":                      StundenSource.ID,
		"06-Die_Goettliche_Liturgie":      Source.ID,
	} {
		if got := bookSource(book); got != want {
			t.Errorf("%s: %s, want %s", book, got, want)
		}
	}
}
