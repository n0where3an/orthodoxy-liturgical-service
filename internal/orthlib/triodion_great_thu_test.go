package orthlib

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

func TestGreatThursday(t *testing.T) {
	root := os.Getenv("ORTHLIB_EXTRACTED")
	if root == "" {
		t.Skip("ORTHLIB_EXTRACTED not set")
	}
	units, warnings, err := ImportGreatThursday(root)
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
		k := strings.TrimPrefix(strings.TrimPrefix(u.ID, "tp.great_thu."), "lect.great_thu.")
		got[k], tones[k] = hip.PlainString(body), u.Tone
	}
	for k, want := range map[string]string{
		"troparion":                    "егда славнии",
		"kontakion":                    "хлеб прием",
		"ikos":                         "тайной трапезе",
		"matins.sedalen":               "езера и источники",
		"matins.sedalen.glory":         "смиряяся за",
		"matins.sedalen.now":           "ядый влдко",
		"matins.exapostilarion":        "чертог твой",
		"canon.ode.1.irmos":            "сеченое сечется",
		"canon.ode.9.irmos":            "странствия влдчня",
		"matins.praises.sticheron.1":   "стекается прочее",
		"matins.praises.glory_now":     "егоже проповеда",
		"matins.aposticha.sticheron.1": "днесь еже на хрста",
		"matins.aposticha.verse.2":     "ядый хлебы моя",
		"matins.aposticha.glory":       "=tp.great_thu.matins.aposticha.sticheron.3",
		"matins.aposticha.now":         "тайноводствуя",
		"hour1.troparion":              "заушенный",
		"hour1.reading.title":          "пророчества иеремиина",
		"hour1.reading":                "гдси, скажи ми",
		"vespers.lic.sticheron.5":      "егоже проповеда",
		"vespers.lic.glory_now":        "рождение ехиднов",
		"vespers.prokeimenon.1":        "изми мя гдси",
		"vespers.paremia.1.title":      "исхода чтение",
		"vespers.paremia.2":            "рече гдсь иову",
		"vespers.paremia.3.title":      "пророчества исаиина",
		"lit.prokeimenon":              "князи людстии",
		"lit.alleluia.verse.3":         "ядый хлебы моя",
		"lit.cherubic":                 "вечери твоея тайныя",
		"matins.gospel":                "во время оно, приближашеся праздник опреснок",
		"lit.apostle":                  "братие, аз приях от гдса",
		"lit.gospel":                   "рече гдсь своим учеником: весте",
		"lit.gospel.announce":          "от матфеа",
		"matins.gospel.announce":       "от луки",
		"lit.apostle.announce":         "к коринфяном",
	} {
		if !strings.HasPrefix(strings.ToLower(got[k]), want) {
			t.Errorf("%s: %q, want %q…", k, got[k], want)
		}
	}
	for k, want := range map[string]int{"troparion": 8, "kontakion": 2, "matins.sedalen": 1, "matins.sedalen.glory": 3,
		"matins.sedalen.now": 4, "canon.ode.1.irmos": 6, "matins.praises.sticheron.1": 2, "matins.aposticha.sticheron.1": 8,
		"matins.aposticha.now": 5, "hour1.troparion": 3, "hour1.prokeimenon.1": 1, "hour1.prokeimenon.2": 8,
		"vespers.lic.sticheron.1": 2, "vespers.lic.glory_now": 6, "vespers.prokeimenon.1": 1, "vespers.prokeimenon.2": 7,
		"lit.prokeimenon": 7, "lit.alleluia.verse.1": 6, "lit.cherubic": 6, "vespers.paremia.1": 0} {
		if tones[k] != want {
			t.Errorf("%s: tone %d, want %d", k, tones[k], want)
		}
	}
	if n := len(numberedKeys(got, "matins.praises.sticheron.")); n != 4 {
		t.Errorf("%d praises stichera, want 4", n)
	}
	// The composite Gospel: Mt 26:1–20, Jn 13:3–17, Mt 26:21–39, Lk 22:43–45,
	// Mt 26:40–27:2 — no cues to other readings, no variant readings, one
	// incipit only.
	g := got["lit.gospel"]
	for _, s := range []string{"возлежаше со обеманадесяте", "ведый иис, яко вся даде", "и ядущым им рече",
		"явися же ему аггл с небесе укрепляя его", "пилату игемону."} {
		if strings.Count(g, s) != 1 {
			t.Errorf("composite Gospel: %q %d times", s, strings.Count(g, s))
		}
	}
	for _, bad := range []string{"во время оно", "ведый же иис:", "и ядущым им: и", "небесе: явися", "пришел, друже", "удариша заушаху"} {
		if strings.Contains(g, bad) {
			t.Errorf("composite Gospel contains %q", bad)
		}
	}
	if m := got["matins.gospel"]; !strings.HasSuffix(m, "по немже идоша ученицы его.") {
		t.Errorf("matins Gospel ends: …%s", m[max(0, len(m)-60):])
	}
}

func numberedKeys(m map[string]string, prefix string) []string {
	var out []string
	for k := range m {
		if strings.HasPrefix(k, prefix) {
			out = append(out, k)
		}
	}
	return out
}

// The Gospel book marks, after a red rubric, the opening words of another
// reading in brackets, and gives variant readings in braces: neither is
// the text of the verse.
func TestParseBookCuesAndVariants(t *testing.T) {
	root := os.Getenv("ORTHLIB_EXTRACTED")
	if root == "" {
		t.Skip("ORTHLIB_EXTRACTED not set")
	}
	mt, err := ParseBook(filepath.Join(root, bookFiles["Mt"]))
	if err != nil {
		t.Fatal(err)
	}
	lk, err := ParseBook(filepath.Join(root, bookFiles["Lk"]))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		v    *Verse
		want string
	}{
		{mt.Chapters[26][20], "вечеру же бывшу возлежаше со обеманадесяте ученикома."},
		{mt.Chapters[26][39], "но якоже ты."},
		{mt.Chapters[26][50], "иис же рече ему: друже, твори на неже еси пришел. тогда"},
		{lk.Chapters[22][45], "и востав от молитвы, и пришед ко учеником"},
	} {
		got := strings.ToLower(hip.PlainString(c.v.Text))
		if !strings.HasPrefix(got, c.want) && !strings.HasSuffix(got, c.want) {
			t.Errorf("%q: want %q", got, c.want)
		}
	}
}
