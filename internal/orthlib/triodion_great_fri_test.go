package orthlib

import (
	"os"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

func TestGreatFriday(t *testing.T) {
	root := os.Getenv("ORTHLIB_EXTRACTED")
	if root == "" {
		t.Skip("ORTHLIB_EXTRACTED not set")
	}
	units, warnings, err := ImportGreatFriday(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(warnings) > 0 {
		t.Fatalf("warnings: %v", warnings)
	}
	got, tones := map[string]string{}, map[string]int{}
	for _, u := range units {
		body := u.Body
		if c, _ := u.Meta["copy"].(string); c != "" {
			body = "=" + c
		}
		k := u.ID
		for _, p := range []string{"tp.great_fri.", "lect.great_fri.", "rh.great_fri."} {
			k = strings.TrimPrefix(k, p)
		}
		got[k], tones[k] = strings.ToLower(hip.PlainString(body)), u.Tone
	}
	for k, want := range map[string]string{
		"antiphon.1.troparion.1":        "князи людстии",
		"antiphon.1.troparion.2":        "слово законопреступное",
		"antiphon.14.troparion.2":       "мал глас испусти разбойник на крсте, велию веру", // two paragraphs
		"antiphon.15.theotokion":        "видящи тя висима",
		"matins.sedalen.1":              "на вечери учнки питая",
		"matins.sedalen.5":              "искупил ны еси",
		"beatitudes.troparion.1":        "древом адам",
		"beatitudes.glory":              "оца, и сна",
		"matins.prokeimenon":            "разделиша ризы моя",
		"canon.ode.5.irmos":             "к тебе утренюю",
		"canon.ode.5.troparion.1":       "умывше ноги", // without the acrostic's «Р»
		"canon.ode.9.irmos":             "чстнейшую херувим",
		"canon.ode.9.troparion.1":       "пагубное соборище",
		"kontakion":                     "нас ради распятаго",
		"matins.exapostilarion":         "разбойника блгоразумнаго",
		"matins.praises.sticheron.1":    "два и лукавная",
		"matins.praises.glory":          "совлекоша с мене",
		"matins.aposticha.verse.2":      "разделиша ризы моя",
		"matins.aposticha.sticheron.2":  "людие злочестивии",
		"matins.aposticha.now":          "уже омакается",
		"matins.troparion":              "искупил ны еси",
		"1.psalm.1":                     "глаголы моя внуши",
		"1.troparion":                   "распеншуся тебе",
		"1.hymn.1":                      "днесь црковная завеса",
		"1.hymn.2":                      "=rh.great_fri.1.hymn.1",
		"1.verse.3":                     "вскую шаташася",
		"1.verse.6":                     "=rh.great_fri.1.verse.5",
		"1.hymn.8":                      "=common.glory",
		"1.prokeimenon":                 "сердце его собра",
		"1.reading.1.title":             "пророчества захариина",
		"1.reading.2":                   "братие, мне да не будет",
		"1.reading.3":                   "во время оно, утру бывшу",
		"1.reading.3.title":             "от матфеа",
		"3.troparion":                   "гдси, осудиша тя",
		"3.verse.3":                     "глаголы моя внуши гдси.",
		"6.hymn.2":                      "=rh.great_fri.6.hymn.1", // the first twice («повторяюще я»)
		"9.hymn.1":                      "ужас бе видети",
		"9.hymn.2":                      "=rh.great_fri.9.hymn.1", // «дважды»
		"9.hymn.4":                      "егда на крсте",
		"9.prokeimenon.verse":           "несть творяй блгостыню.",
		"9.reading.1":                   "=tp.great_thu.hour1.reading",
		"9.reading.3":                   "во время оно ведоша ииса от каиафы",
		"vespers.lic.sticheron.1":       "вся тварь изменяшеся",
		"vespers.lic.sticheron.2":       "=tp.great_fri.vespers.lic.sticheron.1",
		"vespers.lic.glory":             "о како беззаконное",
		"vespers.paremia.1.title":       "исхода чтение",
		"vespers.paremia.2":             "гдсь блгослови последняя иовля",
		"vespers.apostle.prokeimenon":   "положиша мя в рове",
		"vespers.alleluia.verse.3":      "да помрачатся очи их",
		"vespers.aposticha.sticheron.1": "егда от древа",
		"vespers.aposticha.glory_now":   "тебе одеющагося",
		"vespers.troparion.2":           "мироносицам женам",
		"matins.gospel.1":               "рече гдсь своим учеником",
		"matins.gospel.12":              "во утрий день",
		"matins.gospel.8.announce":      "от луки",
		"vespers.apostle":               "братие, слово крестное",
		"vespers.gospel":                "во время оно, утру бывшу",
		"vespers.gospel.announce":       "от матфеа",
	} {
		if !strings.HasPrefix(got[k], want) {
			t.Errorf("%s: %q, want %q…", k, got[k], want)
		}
	}
	for k, want := range map[string]int{"antiphon.1.troparion.1": 8, "antiphon.4.troparion.1": 5, "antiphon.4.troparion.3": 1,
		"antiphon.13.troparion.1": 6, "matins.sedalen.5": 4, "beatitudes.troparion.1": 4, "matins.prokeimenon": 4,
		"canon.ode.5.irmos": 6, "kontakion": 8, "matins.praises.sticheron.1": 3, "matins.praises.glory": 6,
		"matins.aposticha.sticheron.1": 1, "matins.aposticha.sticheron.2": 2, "matins.aposticha.glory": 8, "matins.troparion": 4,
		"1.troparion": 1, "1.hymn.1": 8, "3.troparion": 6, "3.hymn.8": 5, "6.troparion": 2, "9.troparion": 8, "9.hymn.4": 2,
		"1.prokeimenon": 4, "9.prokeimenon": 6, "1.psalm.1": 0, "1.reading.1": 0,
		"vespers.lic.sticheron.1": 1, "vespers.lic.sticheron.3": 2, "vespers.prokeimenon.1": 4, "vespers.apostle.prokeimenon": 6,
		"vespers.alleluia.verse.1": 1, "vespers.aposticha.sticheron.1": 2, "vespers.aposticha.glory_now": 5, "vespers.troparion.1": 2} {
		if tones[k] != want {
			t.Errorf("%s: tone %d, want %d", k, tones[k], want)
		}
	}
	for prefix, n := range map[string]int{"antiphon.3.troparion.": 6, "beatitudes.troparion.": 7, "matins.sedalen.": 5,
		"canon.ode.8.troparion.": 4, "matins.aposticha.sticheron.": 4, "vespers.lic.sticheron.": 6, "matins.gospel.": 12} {
		c := 0
		for _, k := range numberedKeys(got, prefix) {
			if !strings.HasSuffix(k, ".announce") {
				c++
			}
		}
		if c != n {
			t.Errorf("%s*: %d, want %d", prefix, c, n)
		}
	}
	for _, k := range []string{"canon.ode.8.troparion.2", "canon.ode.9.troparion.4"} {
		if r := []rune(got[k]); len(r) > 1 && r[1] == ' ' {
			t.Errorf("%s keeps the acrostic's letter: %q", k, got[k])
		}
	}
	// The composite Gospel of vespers: Mt 27:1–38, Lk 23:39–43, Mt 27:39–54,
	// Jn 19:31–37, Mt 27:55–61.
	g := got["vespers.gospel"]
	for _, s := range []string{"разбойник", "днесь со мною будеши в раи", "воистинну бжий сн бе сей", "кость не сокрушится",
		"прямо гроба."} {
		if !strings.Contains(g, s) {
			t.Errorf("composite Gospel lacks %q", s)
		}
	}
}
