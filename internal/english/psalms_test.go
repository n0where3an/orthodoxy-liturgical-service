package english

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
)

func TestDivide(t *testing.T) {
	psalm := []string{"Help me, Lord ,for there is none: they talk of vanity..", "They have said:  Who is lord?"}
	got, err := divide(psalm, []string{"Help", "", "they talk", "They have"})
	want := []string{"Help me, Lord, for there is none:", "", "they talk of vanity.", "They have said: Who is lord?"}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("%q, %v", got, err)
	}
	if _, err := divide(psalm, []string{"Help", "They walk"}); err == nil {
		t.Error("a beginning that is not there is accepted")
	}
	if _, err := divide(psalm, []string{"me, Lord"}); err == nil {
		t.Error("words before the first verse are dropped")
	}
}

func TestPsalmVerses(t *testing.T) {
	dir := os.Getenv("PONOMAR_DIR")
	if dir == "" {
		t.Skip("no Ponomar checkout (PONOMAR_DIR)")
	}
	ps, warnings, err := LoadPsalmVerses(coverdalePath(t), "../../data/english/coverdale-verses.yaml", filepath.Join(dir, "languages/cu/bible/elis/Psalm.text"))
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range warnings {
		t.Error(w)
	}
	if len(ps.English) != 150 {
		t.Errorf("%d psalms", len(ps.English))
	}
	var units []corpus.Unit
	want := map[string]string{}
	for _, c := range [][2]string{
		{"Го́рꙋ сїѡ́ню, ю҆́же возлюбѝ", ""},
		{"Въ па́мѧть вѣ́чнꙋю бꙋ́детъ пра́ведникъ, ѿ слꙋ́ха ѕла̀ не ѹ҆бои́тсѧ.", "And the righteous shall be had in everlasting remembrance. He will not be afraid of any evil tidings."},
		{"Во всю̀ зе́млю и҆зы́де вѣща́нїе и҆́хъ", "Their sound is gone out into all lands."},
		{"Гдⷭ҇и, кто̀ ѡ҆бита́етъ въ жили́щи твое́мъ;", "Lord, who shall dwell in thy tabernacle?"},
		{"Рече́ безꙋ́менъ въ се́рдцѣ свое́мъ: нѣ́сть бг҃ъ.", "The fool hath said in his heart: There is no God."},
		{"Же́злъ си́лы по́слетъ тѝ гдⷭ҇ь ѿ сїѡ́на. Сті́хъ: И҆з̾ чре́ва пре́жде денни́цы роди́хъ тѧ̀.", "The Lord shall send the rod of thy power out of Sion. Verse: The dew of thy birth is of the womb of the morning."},
		{"Ꙗ҆ви́сѧ бл҃года́ть бж҃їѧ, спаси́тельнаѧ всѣ̑мъ человѣ́кѡмъ", ""},
	} {
		if c[1] == "" {
			continue
		}
		id := "me.01.01.lit.antiphon.1." + string(rune('1'+len(units)))
		units = append(units, corpus.Unit{ID: id, Body: c[0]})
		want[id] = c[1]
	}
	en, warnings := ps.Units(units, nil, nil, nil)
	for _, w := range warnings {
		t.Error(w)
	}
	if len(en) != len(units) {
		t.Errorf("%d of %d units", len(en), len(units))
	}
	for _, u := range en {
		if u.Body != want[u.ID] || u.SourceID != coverdaleSource {
			t.Errorf("%s (%s) = %q, want %q", u.ID, u.SourceID, u.Body, want[u.ID])
		}
	}
	// What is quoted by hand is the edition's.
	brenton := testBrenton(t)
	for _, q := range ps.quotes {
		words := strings.Fields(strings.ToLower(strings.TrimSuffix(q.English, ".")))
		found := false
		texts := append(slices.Collect(maps.Values(ps.English)), brenton["Habak"][3], brenton["Isa"][26])
		for _, vs := range texts {
			all := ""
			for _, v := range vs {
				all += " " + strings.ToLower(v)
			}
			n := 0
			for _, w := range words {
				if strings.Contains(all, strings.Trim(w, ",;:.")) {
					n++
				}
			}
			found = found || n == len(words)
		}
		if !found {
			t.Errorf("%q is not in the Psalter", q.English)
		}
	}
}
