package civil

import (
	"strings"
	"testing"
)

func TestText(t *testing.T) {
	for in, want := range map[string]string{
		"Бл҃гословѝ дꙋшѐ моѧ̀ гдⷭ҇а, бл҃гослове́нъ є҆сѝ гдⷭ҇и.": "Благослови́ душе́ моя́ Го́спода, благослове́н еси́ Го́споди.",
		"Ѿ гдⷭ҇а прїи́мше ѡ҆бѣща́нїѧ пло́дъ, * і҆ѡакі́мъ":       "От Го́спода прии́мше обеща́ния плод, * Иоаки́м",
		"гла́съ и҃:":         "Глас 8:",
		"ві҃ мѣ́сѧцъ":        "12 ме́сяц",
		"что̀ ѹ҆́бѡ є҆́сть;": "Что у́бо есть?",
		"па́ѵелъ":            "Па́вел",
		"є҆ѵⷢ҇лїе":           "Ева́нгелие",
		"мч҃нцы":             "Му́ченицы",
		"прест҃ыѧ":           "Пресвятыя",
		"нбⷭ҇нѣмъ":           "Небе́снем",
	} {
		if got := Text(in); got != want {
			t.Errorf("Text(%q) = %q, want %q", in, got, want)
		}
	}
}

// The stems reproduce the learned whole words (case aside) for most of
// them; the learned dictionary takes precedence where they do not.
func TestStemsAgainstLearned(t *testing.T) {
	bad, n := 0, 0
	for k, v := range words {
		if _, isNum := number(k); isNum && !stemmed(k) {
			continue
		}
		n++
		if got := fold(expand(k)); !strings.EqualFold(got, v) {
			bad++
			if testing.Verbose() {
				t.Logf("%s: stems %q, learned %q", k, got, v)
			}
		}
	}
	if n == 0 || bad*10 > n {
		t.Errorf("stems disagree with the learned words in %d of %d", bad, n)
	}
}
