package civil

import (
	"os"
	"testing"
)

// With the editions extracted (CIVIL_EDITIONS=var/st-sergius), a sticheron
// of the Octoechos is found and gets its stress.
func TestEditionsMatch(t *testing.T) {
	dir := os.Getenv("CIVIL_EDITIONS")
	if dir == "" {
		t.Skip("CIVIL_EDITIONS not set")
	}
	ed, err := LoadEditions(dir)
	if err != nil {
		t.Fatal(err)
	}
	// Октоих, глас 1, суббота вечер, на Господи воззвах: воскресная стихира.
	cs := "Вече́рнѧѧ на́ша моли̑твы прїимѝ ст҃ы́й гдⷭ҇и, и҆ пода́ждь на́мъ ѡ҆ставле́нїе грѣхѡ́въ, ꙗ҆́кѡ є҆ди́нъ є҆сѝ ꙗ҆вле́й въ мі́рѣ воскресе́нїе."
	got, ok := ed.Edition(Text(cs))
	t.Logf("converted: %s", Text(cs))
	if !ok {
		t.Fatalf("not found in the editions")
	}
	t.Logf("edition:   %s", got)
}
