package english

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/bible"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/lection"
)

// testKJV: the corrected Bible and the beginnings (PONOMAR_DIR).
func testKJV(t *testing.T) (bible.Bible, *lection.Incipits) {
	t.Helper()
	dir := filepath.Join(os.Getenv("PONOMAR_DIR"), "languages/en/bible/kjv")
	if _, err := os.Stat(dir); err != nil {
		t.Skip("no Ponomar checkout (PONOMAR_DIR)")
	}
	b, err := LoadKJV(dir)
	if err != nil {
		t.Fatal(err)
	}
	corr, err := LoadKJVCorrections("../../data/english/kjv.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range corr.Apply(b, "KJV") {
		t.Error(w)
	}
	inc, err := lection.LoadIncipits("../../data/english/incipits.yaml")
	if err != nil {
		t.Fatal(err)
	}
	return b, inc
}

func TestCleanKJV(t *testing.T) {
	for in, want := range map[string]string{
		`(330) **(330) Sunday of All Saints: "Brethren, all the saints..."** Who through faith subdued`: "Who through faith subdued",
		"and wept. *(End for Tuesday (12))* And he said unto them , Ye know":                            "and wept. And he said unto them, Ye know",
		"(as it is written, I have made thee a father)":                                                 "(as it is written, I have made thee a father)",
		"THERE was in the days of Herod":                                                                "There was in the days of Herod",
		"the angel of the LORD appeared":                                                                "the angel of the Lord appeared",
	} {
		if got := cleanKJV(in); got != want {
			t.Errorf("%q: %q", in, got)
		}
	}
}

// No mark of Ponomar is left in the verses, and every verse of the 26 books (no Revelation: it is not read)
// is a sentence's text.
func TestKJVVerses(t *testing.T) {
	b, _ := testKJV(t)
	if len(b) != 26 {
		t.Errorf("%d books", len(b))
	}
	mark := regexp.MustCompile(`[*"\d|#]|\bof the \w+ Week\b| [,;:.]`)
	n := 0
	for code, book := range b {
		for ch, vs := range book {
			for v, text := range vs {
				n++
				if text == "" || mark.MatchString(text) {
					t.Errorf("%s %d:%d: %q", code, ch, v, text)
				}
			}
		}
	}
	if n < 7550 {
		t.Errorf("%d verses", n)
	}
}

// The presbyters of the Church; the elders of the Jews and the old stay.
func TestKJVPresbyters(t *testing.T) {
	b, _ := testKJV(t)
	for _, v := range []struct {
		code   string
		ch, n  int
		has    string
		hasNot string
	}{
		{"JAS", 5, 14, "call for the presbyters of the church", "elder"},
		{"1PE", 5, 1, "The presbyters which are among you I exhort, who am also a presbyter", "elder"},
		{"ACT", 20, 17, "called the presbyters of the church", "elder"},
		{"TIT", 1, 5, "ordain presbyters in every city", "elder"},
		{"MAT", 21, 23, "the elders of the people", "presbyter"},
		{"ACT", 4, 23, "chief priests and elders", "presbyter"},
		{"HEB", 11, 2, "the elders obtained", "presbyter"},
		{"1TI", 5, 1, "Rebuke not an elder", "presbyter"},
	} {
		if s := b[v.code][v.ch][v.n]; !strings.Contains(s, v.has) || strings.Contains(s, v.hasNot) {
			t.Errorf("%s %d:%d: %q", v.code, v.ch, v.n, s)
		}
	}
}

// Every cut and every part written by hand belongs to a verse of the KJV.
func TestKJVIncipits(t *testing.T) {
	b, inc := testKJV(t)
	verse := func(key string) string {
		code, ch, n, err := lection.ParseVerseRef(strings.TrimRight(key, "ab"))
		if err != nil {
			t.Fatal(err)
		}
		return b[code][ch][n]
	}
	for key, words := range inc.Cuts {
		if text := verse(key); text == "" || strings.Count(text, words) != 1 {
			t.Errorf("cut %s: %q in %q", key, words, text)
		}
	}
	for key := range inc.Verses {
		if verse(key) == "" {
			t.Errorf("%s: no such verse", key)
		}
	}
}

func TestKJVReadings(t *testing.T) {
	b, inc := testKJV(t)
	const (
		time_  = "Во вре́мѧ ѻ҆́но, "
		days   = "Во дни̑ ѻ҆́ны, "
		breth  = "Бра́тїе, "
		lord   = "Речѐ гдⷭ҇ь: "
		dscpls = "Речѐ гдⷭ҇ь свои̑мъ ѹ҆ченикѡ́мъ: "
	)
	for _, c := range []struct{ ref, cu, begin, end string }{
		// the rules
		{"Mt_8:14-8:23", time_ + "прише́дъ і҆и҃съ въ до́мъ петро́въ", "At that time, when Jesus was come into Peter's house, he saw", ""},
		{"Mk_2:14-2:17", time_ + "мимоидꙋ́щꙋ і҆и҃сꙋ", "At that time, as Jesus passed by, he saw Levi", ""},
		{"Acts_10:34-10:43", days + "ѿве́рзъ пе́тръ ѹ҆ста̀", "In those days, Peter opened his mouth, and said,", ""},
		{"I Cor_12:27-13:8a", breth + "вы̀ є҆стѐ тѣ́ло хрⷭ҇то́во", "Brethren, ye are the body of Christ,", "Charity never faileth."},
		{"Rom_8:28-8:39", breth + "вѣ́мы, ꙗ҆́кѡ", "Brethren, we know that all things work together", ""},
		{"I Thess_4:13-4:17", breth + "не хощꙋ̀ ва́съ не вѣ́дѣти", "Brethren, I would not have you to be ignorant concerning them", ""},
		{"Tit_1:5-1:14", "Ча́до ті́те, сегѡ̀ ра́ди", "My son Titus, for this cause left I thee in Crete", ""},
		{"Mk_8:34b-9:1", lord + "и҆́же хо́щетъ", "The Lord said: Whosoever will come after me,", ""},
		{"Mt_6:14-6:21", lord + "а҆́ще ѿпꙋща́ете", "The Lord said: If ye forgive men their trespasses,", ""},
		{"Mt_24:13-24:28", dscpls + "претерпѣ́вый", "The Lord said unto his disciples: He that shall endure unto the end,", ""},
		// by hand; the words begin with the next verse
		{"Mt_26:1-26:5", dscpls + "Вѣ́сте", "The Lord said unto his disciples: Ye know that after two days", ""},
		{"Lk_24:12-24:35", time_ + "пе́тръ воста́въ", "At that time, Peter arose, and ran", ""},
		// one verse, two formulas
		{"Lk_1:39-1:49, 1:56", time_ + "воста́вши марїа́мъ", "At that time, Mary arose,", ""},
		{"Lk_1:39-1:49, 1:56", days + "воста́вши марїа́мъ", "In those days, Mary arose,", ""},
		// cut within verses
		{"Lk_6:17-6:23a", time_ + "ста̀ і҆и҃съ на мѣ́стѣ ра́внѣ", "At that time, Jesus stood in the plain,", "your reward is great in heaven."},
		{"Acts_20:16-20:18a, 20:28-20:36", days + "сꙋдѝ па́ѵелъ", "In those days, Paul had determined", "prayed with them all."},
		// several books
		{"I Cor_5:6b-5:8; Gal_3:13-3:14", breth + "ма́лъ ква́съ", "Brethren, a little leaven leaveneth the whole lump. Purge out", "the promise of the Spirit through faith."},
	} {
		out, warnings, todo := KJVReadings(b, []corpus.Unit{
			{ID: "x", Lang: "cu", Body: c.cu, Meta: map[string]any{"ref": c.ref}},
			{ID: "x.announce", Lang: "cu", Body: "чте́нїе"},
			{ID: "y", Lang: "cu", Body: c.cu, Meta: map[string]any{"copied_from": "x"}},
		}, inc)
		if len(warnings)+len(todo) > 0 || len(out) != 3 {
			t.Errorf("%s: %d texts, %v %v", c.ref, len(out), warnings, todo)
			continue
		}
		if s := out[0].Body; !strings.HasPrefix(s, c.begin) || !strings.HasSuffix(s, c.end) {
			t.Errorf("%s: %q", c.ref, s)
		}
		if !strings.HasPrefix(out[1].Body, "The reading from the ") || out[2].Body != out[0].Body {
			t.Errorf("%s: %q; the copy %q", c.ref, out[1].Body, out[2].Body)
		}
	}
}
