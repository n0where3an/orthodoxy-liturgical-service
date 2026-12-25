package orthlib

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

// The pericopes as their rubrics bound them.
func TestZachala(t *testing.T) {
	units, warnings, err := ImportZachala(extractedRoot(t))
	if err != nil || len(warnings) > 0 || len(units) < 1400 {
		t.Errorf("%d units, %v, %v", len(units), warnings, err)
	}
	by := map[string]corpus.Unit{}
	for _, u := range units {
		if _, ok := by[u.ID]; ok {
			t.Errorf("%s twice", u.ID)
		}
		by[u.ID] = u
	}
	for _, c := range []struct{ id, ref, start, end string }{
		// «Конец пятку, и преподобным» before «по сим бо творяху…».
		{"lk.24", "Lk_6:17-6:23a", "Во время оно, ста Иисъ на месте равне", "мзда ваша многа на небеси."},
		{"mt.10.beatitudes", "Mt_4:25-5:12a", "Во время оно, по Иисе", "мзда ваша многа на нбсехъ"},
		// «Конец пятку и святому» in the middle of the verse.
		{"mt.55", "Mt_13:44-13:54a", "Рече гдсь притчу сию", ""},
		{"lk.54", "Lk_10:38-10:42, 11:27-11:28", "Во время оно, вниде Иисъ", "и храняще е."},
		{"lk.4", "Lk_1:39-1:49, 1:56-1:56", "Во дни оны воставши мариам", "в дом свой."},
		{"lk.3.forerunner", "Lk_1:24-1:25, 1:57-1:68, 1:76-1:76, 1:80-1:80", "Во днех онех, зачат", "ко иилю."},
		{"mt.38", "Mt_10:32-10:33, 10:37-10:38, 19:27-19:30", "Рече гдсь своимъ ученикомъ", ""},
		// The number «к҃ѕ» printed for the 25th verse.
		{"lk.28", "Lk_6:46-7:1", "Рече гдсь: что мя зовете", ""},
		{"mk.35", "Mk_8:27-8:31", "Во время оно, изыде Иисъ", ""},
		// Begun in the middle of a verse.
		{"mk.37", "Mk_8:34b-9:1", "Рече гдсь Иже хощетъ по мне ити", ""},
		{"jn.15", "Jn_5:17b-5:24", "Рече гдсь ко пришедшымъ къ нему иудеом: оц мой", ""},
		{"jn.49", "Jn_14:27b-15:7", "Рече гдсь своимъ ученикомъ Да не смущается", ""},
		{"ap.125", "I Cor_1:18-1:24", "Братие, слово крестное", ""},
		{"ap.328", "Heb_11:9-11:10, 11:17-11:23, 11:32-11:40", "Братие, верою", ""},
		{"ap.335", "Heb_13:17-13:21", "Братие, повинуйтеся", ""},
	} {
		u := by["lect.zach."+c.id]
		if u.Meta["ref"] != c.ref {
			t.Errorf("%s: %v, want %s", c.id, u.Meta["ref"], c.ref)
		}
		plain := func(s string) string { return hip.PlainString(hip.Fold(s)) }
		if !strings.HasPrefix(plain(u.Body), plain(c.start)) || !strings.HasSuffix(strings.TrimRight(plain(u.Body), "."), strings.TrimRight(plain(c.end), ".")) {
			t.Errorf("%s: %q", c.id, plain(u.Body))
		}
	}
}

// No verse is without text (the books with misprinted numbers), and the number
// after a misprint is right.
func TestBookVerses(t *testing.T) {
	root := extractedRoot(t)
	for code, file := range bookFiles {
		b, err := ParseBook(filepath.Join(root, file))
		if err != nil {
			t.Fatal(err)
		}
		for c, vs := range b.Chapters {
			for v, x := range vs {
				if strings.TrimSpace(x.Text) == "" {
					t.Errorf("%s %d:%d is empty", code, c, v)
				}
			}
		}
		starts := map[[2]int]string{}
		switch code {
		case "Mt":
			starts = map[[2]int]string{{6, 8}: "Не подобитеся", {6, 9}: "Сице убо молитеся"}
		case "Lk":
			starts = map[[2]int]string{{6, 25}: "Горе вам насыщеннии", {6, 26}: "Горе, егда добре", {6, 27}: "Но вам глаголю"}
		}
		for p, want := range starts {
			got := hip.PlainString(hip.Fold(b.Chapters[p[0]][p[1]].Text))
			if !strings.HasPrefix(got, hip.PlainString(hip.Fold(want))) {
				t.Errorf("%s %d:%d: %q, want %q", code, p[0], p[1], got, want)
			}
		}
	}
}

func TestCitedPericope(t *testing.T) {
	for _, c := range [][3]string{
		{"me.11.04.lit.", "lect.zach.mt.10", "lect.zach.mt.10.beatitudes"},
		{"me.09.13.lit.", "lect.zach.mt.67", "lect.zach.mt.67.dedication"},
		{"me.06.29.lit.", "lect.zach.mt.67", "lect.zach.mt.67"},
		{"me.01.06.matins.", "lect.zach.mk.2", "lect.zach.mk.2.theophany"},
		{"me.06.24.matins.", "lect.zach.lk.3", "lect.zach.lk.3.forerunner"},
		{"me.03.25.lit.", "lect.zach.lk.3", "lect.zach.lk.3"},
		{"me.01.04.lit.", "lect.zach.ap.96", "lect.zach.ap.96.half.january"},
		{"me.07.25.lit.", "lect.zach.ap.210", "lect.zach.ap.210.half"},
		{"me.10.03.lit.", "lect.zach.mt.55.half", "lect.zach.mt.55"},
		{"me.11.19.lit.", "lect.zach.mt.55.half", "lect.zach.mt.55"},
		{"me.10.03.lit.", "lect.zach.ap.40.half", "lect.zach.ap.40"},
	} {
		if got := citedPericope(c[0], c[1]); got != c[2] {
			t.Errorf("%s %s: %s", c[0], c[1], got)
		}
	}
}

// The readings of St Dionysius and of SS Barlaam and Joasaph.
func TestMenaionWholePericope(t *testing.T) {
	root := extractedRoot(t)
	units, _, err := ImportZachala(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		file, day string
		month     int
	}{{"oct/oct/Октябрь/03.hip", "03", 10}, {"nov/nov/Ноябрь/19.hip", "19", 11}} {
		us, err := ParseMenaionDay(filepath.Join(root, "mineya", c.file), c.month, c.day)
		if err != nil {
			t.Fatal(err)
		}
		units = append(units, us...)
	}
	units, warnings, err := ResolveLiturgy(root, units)
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range warnings {
		if strings.Contains(w, warnNoGospel) || strings.Contains(w, warnNoApostle) {
			t.Error(w)
		}
	}
	by := unitsByID(units)
	for id, src := range map[string]string{
		"me.10.03.lit.apostle": "lect.zach.ap.40",
		"me.10.03.lit.gospel":  "lect.zach.mt.55",
		"me.11.19.lit.gospel":  "lect.zach.mt.55",
	} {
		if by[id].Body == "" || by[id].Body != by[src].Body {
			t.Errorf("%s is not %s", id, src)
		}
	}
}

func TestMenaionLiturgyRubric(t *testing.T) {
	d, err := LoadDoc(filepath.Join(extractedRoot(t), "mineya", "dec", "dec", "Декабрь", "06.hip"))
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	for _, u := range parseMenaionLiturgy(d, "me.12.06", "06.hip", "12.06") {
		if strings.HasSuffix(u.ID, ".lit.rubric") {
			m = u.Meta
		}
	}
	if m == nil {
		t.Fatal("no rubric")
	}
	if m["apostle"] != 335 || m["gospel"] != 24 || m["gospel_book"] != "lk" || m["prok_tone"] != 7 || m["alleluia_tone"] != 4 {
		t.Errorf("rubric: %v", m)
	}
	if odes, _ := m["beatitudes"].([][2]int); len(odes) != 2 || odes[0] != [2]int{1, 3} || odes[1] != [2]int{2, 6} {
		t.Errorf("beatitudes: %v", m["beatitudes"])
	}
}

func TestFestalAntiphons(t *testing.T) {
	d, err := LoadDoc(filepath.Join(extractedRoot(t), "mineya", "sep", "sep", "Сентябрь", "14.hip"))
	if err != nil {
		t.Fatal(err)
	}
	keys := map[string]string{}
	for _, u := range parseMenaionLiturgy(d, "me.09.14", "14.hip", "09.14") {
		keys[strings.TrimPrefix(u.ID, "me.09.14.lit.")] = u.Body
		if c, _ := u.Meta["copy"].(string); c != "" {
			keys[strings.TrimPrefix(u.ID, "me.09.14.lit.")] = "copy:" + c
		}
	}
	// «Сти́хъ в҃: Д|але́че…» — a verse with its label in red.
	if !strings.HasPrefix(keys["antiphon.1.3"], "Дале́че") {
		t.Errorf("antiphon 1, verse 2: %q", keys["antiphon.1.3"])
	}
	if keys["antiphon.2.10"] != "copy:ch.typika.only_begotten" || keys["antiphon.3.2"] != "copy:me.09.14.troparion.1" {
		t.Errorf("antiphons 2, 3: %q %q", keys["antiphon.2.10"], keys["antiphon.3.2"])
	}
	if !strings.HasPrefix(keys["trisagion"], "Крⷭ҇тꙋ̀ твоемꙋ̀") || !strings.HasPrefix(keys["entrance"], "Возноси́те") {
		t.Errorf("trisagion %q, entrance %q", keys["trisagion"], keys["entrance"])
	}
}

func TestVersePool(t *testing.T) {
	pool, err := loadVersePool(extractedRoot(t))
	if err != nil || len(pool.prok) < 20 || len(pool.kinonik) < 20 {
		t.Fatalf("%v", err)
	}
	if got := complete("Въ па́мѧть вѣ́чнꙋю:", pool.kinonik); !strings.Contains(got, "бꙋ́детъ") {
		t.Errorf("kinonik cue: %q", got)
	}
	var at []string
	for _, a := range pool.alleluia {
		at = append(at, a.Text)
	}
	// Written in full in the Menaion, under a titlo in the Служебник.
	if got := complete("Свѧще́нницы твоѝ ѡ҆блекꙋ́тсѧ въ пра́вдꙋ:", at); !strings.Contains(got, "возра́дꙋютсѧ") {
		t.Errorf("alleluia cue: %q", got)
	}
}

// The Meeting gives its entrance verse in the rubric («Вход: Сказа гдсь…»)
// and its beatitudes from two odes.
func TestMeetingRubric(t *testing.T) {
	d, err := LoadDoc(filepath.Join(extractedRoot(t), "mineya", "feb", "feb", "Февраль", "02.hip"))
	if err != nil {
		t.Fatal(err)
	}
	var entrance []string
	for _, u := range parseMenaionLiturgy(d, "me.02.02", "02.hip", "02.02") {
		if u.ID == "me.02.02.lit.entrance" {
			entrance = append(entrance, u.Body)
		}
		// «блаженна, от канона праздника песнь г-я, и ѕ-я»: both odes.
		if u.ID == "me.02.02.lit.rubric" {
			if odes := fmt.Sprint(u.Meta["beatitudes"]); odes != "[[1 3] [1 6]]" || u.Meta["beatitudes_feast"] != true {
				t.Errorf("beatitudes %s, feast %v", odes, u.Meta["beatitudes_feast"])
			}
		}
	}
	if len(entrance) != 1 || !strings.HasPrefix(entrance[0], "Сказа") || !strings.HasSuffix(entrance[0], "свою̀.") {
		t.Errorf("entrance %q", entrance)
	}
}

func TestTrinitySaturdayReadings(t *testing.T) {
	units, _, err := ImportZachala(extractedRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"lect.zach.ap.51": true, "lect.zach.ap.51.announce": true, "lect.zach.ap.163": true, "lect.zach.jn.67": true, "lect.zach.jn.67.announce": true, "lect.zach.jn.21": true}
	for _, u := range units {
		if u.Body != "" {
			delete(want, u.ID)
		}
	}
	if len(want) > 0 {
		t.Errorf("missing readings: %v", want)
	}
}
