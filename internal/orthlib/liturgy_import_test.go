package orthlib

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func TestZachalaIndex(t *testing.T) {
	root := extractedRoot(t)
	lk, err := ParseBook(filepath.Join(root, bookFiles["Lk"]))
	if err != nil {
		t.Fatal(err)
	}
	r, err := lk.ZachaloRanges(24, false)
	if err != nil || r[0].FromChapter != 6 || r[0].FromVerse != 17 || r[0].ToVerse != 23 {
		t.Errorf("Lk zach. 24: %+v %v", r, err)
	}
	heb, _ := ParseBook(filepath.Join(root, bookFiles["Heb"]))
	if r, err := heb.ZachaloRanges(335, false); err != nil || r[0].FromChapter != 13 || r[0].FromVerse != 17 {
		t.Errorf("Heb zach. 335: %+v %v", r, err)
	}
	units, warnings, err := ImportZachala(root)
	if err != nil || len(warnings) > 0 || len(units) < 1400 {
		t.Errorf("%d units, %v, %v", len(units), warnings, err)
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
