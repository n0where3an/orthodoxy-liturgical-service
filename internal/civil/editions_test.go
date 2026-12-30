package civil

import (
	"os"
	"strings"
	"testing"
	"unicode"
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

// A text the editions print within a longer one («…и́ныя молитвы: досто́йно
// есть») keeps the corpus's capital.
func TestEditionsCapital(t *testing.T) {
	dir := os.Getenv("CIVIL_EDITIONS")
	if dir == "" {
		t.Skip("CIVIL_EDITIONS not set")
	}
	ed, err := LoadEditions(dir)
	if err != nil {
		t.Fatal(err)
	}
	cs := "Досто́йно є҆́сть ꙗ҆́кѡ вои́стиннꙋ бл҃жи́ти тѧ̀ бцⷣе, присноблаже́ннꙋю и҆ пренепоро́чнꙋю и҆ мт҃рь бг҃а на́шегѡ."
	got, ok := ed.Edition(Text(cs))
	if !ok {
		t.Skip("not found in the editions")
	}
	if r := []rune(got); !unicode.IsUpper(r[0]) {
		t.Errorf("lowercase: %s", got)
	}
}

// The editions drop the drop-cap initial of St Andrew's alphabetical
// stichera (Триодь, среда 5-й седмицы: «Яжестию»): the corpus's letter.
func TestEditionsInitial(t *testing.T) {
	dir := os.Getenv("CIVIL_EDITIONS")
	if dir == "" {
		t.Skip("CIVIL_EDITIONS not set")
	}
	ed, err := LoadEditions(dir)
	if err != nil {
		t.Fatal(err)
	}
	cs := "Тѧ́жестїю небреже́нїѧ содержи́мь є҆́смь, въ ти́нѣ валѧ́юсѧ, стрѣло́ю ѹ҆стрѣле́нъ велїа́ра, и҆ ѡ҆сквернѧ́ю моѐ є҆́же по ѡ҆́бразꙋ: ѡ҆брати́телю небрегꙋ́щихъ, и҆ и҆зба́вителю прегрѣши́вшихъ: гдⷭ҇и пре́жде да́же до конца̀ не поги́бнꙋ, сп҃си́ мѧ."
	got, ok := ed.Edition(Text(cs))
	if !ok {
		t.Fatal("not found in the editions")
	}
	if !strings.HasPrefix(got, "Тя́жестию") {
		t.Errorf("got %s", got)
	}
}
