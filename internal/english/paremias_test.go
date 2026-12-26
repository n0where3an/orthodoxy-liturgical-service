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

func testBrenton(t *testing.T) bible.Bible {
	dir := os.Getenv("PONOMAR_DIR")
	if dir == "" {
		t.Skip("no Ponomar checkout (PONOMAR_DIR)")
	}
	b, err := LoadBrenton(filepath.Join(dir, "languages/en/bible/brenton"))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func testParemias(t *testing.T) *ParemiaFile {
	f, err := LoadParemias("../../data/english/paremias.yaml")
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestLoadBrenton(t *testing.T) {
	b := testBrenton(t)
	for _, c := range []struct {
		book  string
		ch, v int
		begin string
	}{
		{"Gen", 1, 1, "In the beginning God made the heaven and the earth."},
		{"Isa", 1, 1, "The vision which Esaias"}, // the copy has no line for the chapter
		{"Dan", 103, 1, ""},                      // the Song of the Three Children
		{"Prov", 131, 10, ""},                    // the virtuous woman
		{"Prov", 13, 6, "There are some who, having nothing"},
		{"Prov", 116, 5, "Every one that is proud in heart"},
	} {
		if got := b[c.book][c.ch][c.v]; got == "" || !strings.HasPrefix(got, c.begin) {
			t.Errorf("%s %d:%d = %q", c.book, c.ch, c.v, got)
		}
	}
	if got, ok := b["Prov"][13][7]; !ok || got != "" {
		t.Errorf("Prov 13:7, joined with 6: %q, %v", got, ok)
	}
}

func TestCleanBrenton(t *testing.T) {
	for in, want := range map[string]string{
		" There are <i>some</i> who , having  nothing. ":       "There are some who, having nothing.",
		"[By alms] sins are purged. 6 ":                        "By alms sins are purged.",
		"Shall the ungodly appear?2":                           "Shall the ungodly appear?",
		"And it was so. Back top Text by Ernest C. Marsh 2002": "And it was so.",
	} {
		if got := cleanBrenton(in); got != want {
			t.Errorf("cleanBrenton(%q) = %q", in, got)
		}
	}
}

func TestBeginParemia(t *testing.T) {
	for _, c := range []struct{ cu, en, want string }{
		{"Та́кѡ гл҃го́летъ гдⷭ҇ь: на стѣ́нахъ твои́хъ", "And on thy walls, O Jerusalem;", "Thus saith the Lord: On thy walls, O Jerusalem."},
		{"[Глава̀ г҃] Та́кѡ глаго́летъ гдⷭ҇ь", "Thus saith the Lord: Behold.", "Thus saith the Lord: Behold."},
		{"Бы́сть сло́во", "Thus saith the Lord: The word came", "The word came."},
		{"Возлю́бленнїи, а҆́ще", "If our heart condemn us not", "Beloved: If our heart condemn us not."},
		{"Бра́тїе моѧ̑, не на ли́ца", "My brethren, have not the faith", "My brethren, have not the faith."},
		{"Воздви́гшесѧ сы́нове", "And they spoke, saying:", "They spoke, saying:"},
		{"Речѐ гдⷭ҇ь", "The Lord said: “Go, and", "The Lord said: “Go, and.”"},
		{"Го́ре и҆̀мъ", "Woe unto them, because of advantage.”", "Woe unto them, because of advantage."},
	} {
		if got := beginParemia(c.cu, c.en); got != c.want {
			t.Errorf("beginParemia(%q, %q) = %q, want %q", c.cu, c.en, got, c.want)
		}
	}
}

func TestParemiaTitle(t *testing.T) {
	for cu, want := range map[string]string{
		"Бытїѧ̀ чте́нїе.":                                        "The reading from Genesis.",
		"Чтє́нїѧ трѝ. Бытїѧ̀ чте́нїе.":                           "The reading from Genesis.",
		"Премꙋ́дрости соломѡ́ни чте́нїе:":                        "The reading from the Wisdom of Solomon.",
		"Премꙋ́дрости і҆исꙋ́са, сы́на сїра́хова, чте́нїе":        "The reading from the Wisdom of Jesus, the son of Sirach.",
		"Къ є҆ѵре́емъ посла́нїѧ ст҃а́гѡ а҆пⷭ҇ла па́ѵла чте́нїе.": "The reading from the Epistle of the holy Apostle Paul to the Hebrews.",
		"Ѿ собо́рнагѡ посла́нїѧ і҆ѡа́ннова чте́нїе.":             "The reading from the Catholic Epistle of the holy Apostle John.",
		"Ѿ і҆ѡа́нна ст҃а́гѡ є҆ѵⷢ҇л҃їа чте́нїе.":                  "The reading from the Holy Gospel according to John.",
		"Прокі́менъ, гла́съ д҃:":                                 "",
	} {
		if got, _ := paremiaTitle(cu); got != want {
			t.Errorf("%s: %q", cu, got)
		}
	}
}

// The words that data/english/paremias.yaml has of a verse of Brenton are the
// verse's, but for those of the composite
// readings of the Slavonic that are of no verse («Наро́дъ мо́й, глаго́летъ гдⷭ҇ь…»).
func TestParemiaWords(t *testing.T) {
	b, f := testBrenton(t), testParemias(t)
	for _, w := range f.Corrections.Apply(b, "Brenton") {
		t.Error(w)
	}
	word := regexp.MustCompile(`[A-Za-z’']+`)
	for _, r := range f.Readings {
		for _, p := range r.Verses {
			if p.Words == "" {
				continue
			}
			verse := " " + strings.ToLower(strings.Join(word.FindAllString(b[r.Brenton][p.Range.FromChapter][p.Range.FromVerse], -1), " ")) + " "
			words := word.FindAllString(strings.ToLower(p.Words), -1)
			missing := 0
			for _, w := range words {
				if !strings.Contains(verse, " "+w+" ") {
					missing++
				}
			}
			if missing > 9 || missing*2 > len(words) {
				t.Errorf("%s: %d of %d words are not in %s %d:%d: %q", r.Ref, missing, len(words), r.Brenton, p.Range.FromChapter, p.Range.FromVerse, p.Words)
			}
		}
	}
}

// Every entry gives a text without the marks of its source.
func TestParemiasResolve(t *testing.T) {
	b, f := testBrenton(t), testParemias(t)
	kjv, inc := testKJV(t)
	corr, err := LoadKJVCorrections("../../data/english/kjv.yaml")
	if err != nil {
		t.Fatal(err)
	}
	corr.Apply(kjv, "KJV")
	lambertsen := os.Getenv("ENGLISH_MD_DIR")
	var units []corpus.Unit
	seen := map[string]string{}
	for _, r := range f.Readings {
		if r.Lambertsen != "" && lambertsen == "" {
			continue
		}
		for _, id := range r.Units {
			if seen[id] != "" {
				t.Errorf("%s is %s and %s", id, seen[id], r.Ref)
			}
			seen[id] = r.Ref
			units = append(units, corpus.Unit{ID: id, Body: "Сло́во " + id})
		}
	}
	en, warnings := f.Units(units, ParemiaTexts{Lambertsen: lambertsen, Brenton: b, KJV: kjv, Incipits: inc})
	for _, w := range warnings {
		if !strings.Contains(w, "no unit") {
			t.Error(w)
		}
	}
	if len(en) != len(units) {
		t.Errorf("%d texts of %d units", len(en), len(units))
	}
	marks := regexp.MustCompile(`[<>\[\]{}*_\\|\d]|&\w|  | [,;:.!?]|\.\.`)
	for _, u := range en {
		if m := marks.FindString(u.Body); m != "" {
			t.Errorf("%s: %q in %.80q", u.ID, m, u.Body)
		}
	}
}

func TestParemiaUnits(t *testing.T) {
	f := &ParemiaFile{
		Corrections: lection.Corrections{{Ref: "Gen 1:3", From: "ligth", To: "light"}},
		Readings: []Paremia{{Ref: "Gen 1:2-3", Units: []string{"me.01.01.gvespers.paremia.1"}, Brenton: "Gen",
			Verses: []VersePiece{{Range: bible.Range{FromChapter: 1, FromVerse: 2, ToChapter: 1, ToVerse: 2}, Words: "Darkness was over the deep,"},
				{Range: bible.Range{FromChapter: 1, FromVerse: 3, ToChapter: 1, ToVerse: 3}}}}},
	}
	b := bible.Bible{"Gen": {1: {2: "and darkness was over the deep, and the Spirit", 3: "And God said, Let there be ligth;"}}}
	const cu = "Тма̀ верхꙋ̀ бе́здны: и҆ речѐ бг҃ъ, да бꙋ́детъ свѣ́тъ."
	en, warnings := f.Units([]corpus.Unit{
		{ID: "me.01.01.gvespers.paremia.1", Body: cu},
		{ID: "me.02.02.gvespers.paremia.3", Body: "[Глава̀ а҃] " + cu}, // the same words
		{ID: "me.02.02.gvespers.paremia.3.title", Body: "Бытїѧ̀ чте́нїе."},
		{ID: "me.02.02.gvespers.paremia.2", Body: "И҆́но чте́нїе."},
		{ID: "me.02.02.lit.kinonik", Body: cu},
	}, ParemiaTexts{Brenton: b})
	if len(warnings) != 0 {
		t.Errorf("warnings: %v", warnings)
	}
	const want = "Darkness was over the deep. And God said, Let there be light."
	if len(en) != 3 || en[0].Body != want || en[1].Body != want || en[1].SourceID != BrentonSource.ID || en[2].Body != "The reading from Genesis." {
		t.Errorf("units: %+v", en)
	}
}

func TestNearestParemia(t *testing.T) {
	long := strings.Repeat("слово ", 40) + "праведных душы милость язык"
	keys := []string{long, "праведных душы"}
	for in, want := range map[string]string{
		strings.Repeat("слово ", 40) + "праведных души милость язык":   long,
		strings.Repeat("слово ", 40) + "праведных душы млсть язык":     long,
		strings.Repeat("слово ", 40) + "праведных душы милость языков": long,
		strings.Repeat("слово ", 40) + "праведных души млсть язык":     "", // two of 44
		strings.Repeat("слово ", 40) + "праведных душы милость народ":  "", // another word
		strings.Repeat("слово ", 41) + "праведных душы милость язык":   "",
		"праведных души": "", // too short to tell
	} {
		if got := nearestParemia(in, keys); got != want {
			t.Errorf("%q: %q", in, got)
		}
	}
}
