package liturgy

import (
	"strings"
	"testing"
	"time"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

func TestCommemoration(t *testing.T) {
	const title = "Свѧти́телѧ нїкола́а."
	if got := commemorationTitle(title + " А҆́ще хо́щетъ настоѧ́тель, твори́тъ бдѣ́нїе. На ма́лѣй вече́рни,"); got != title {
		t.Fatalf("heading includes rubrics: %q", got)
	}
	d := calendar.MustJDate(2026, time.July, 26)
	c := weekdayCorpus(d, "title")
	g := Generator{DataDir: dataDir(), Planner: &Planner{Rules: mustRules(t), Feasts: mustFeasts(t), Menaion: c}, Texts: c}
	for _, second := range []string{"", "en"} {
		var out strings.Builder
		_, err := g.Generate(t.Context(), Request{Date: d, Service: "vespers", Lang: "cu", Lang2: second, Mode: "laity", Params: Params{Priest: true}}, &out)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Count(out.String(), `<meta name="commemoration" content="BODY me.07.26.title">`) != 1 {
			t.Errorf("missing commemoration, second language %q: %.420s", second, out.String())
		}
	}
}

// Every feast is named in every language, in that language: the page does
// not fall back to Russian or Slavonic for it.
func TestFeastNames(t *testing.T) {
	ids := []string{"pascha", "palm_sunday"}
	for _, f := range mustFeasts(t).list {
		ids = append(ids, f.ID)
	}
	g := Generator{DataDir: dataDir()}
	for _, code := range []string{"cu", "cu-civil", "en", "de"} {
		lang, err := LoadLang(dataDir(), code)
		if err != nil {
			t.Fatal(err)
		}
		for _, id := range ids {
			name := lang.Feasts[id]
			if name == "" {
				t.Errorf("%s: no name of the feast %s", code, id)
				continue
			}
			if code != "cu" && strings.ContainsAny(name, "ѣѧѡїі҃ⷭ") {
				t.Errorf("%s: %s is not in the civil script or Latin: %q", code, id, name)
			}
			if code == "en" || code == "de" {
				if strings.ContainsAny(strings.ToLower(name), "абвгдежзийклмнопрстуфхцчшщыэюя") {
					t.Errorf("%s: %s in Cyrillic: %q", code, id, name)
				}
			}
			if got, err := g.feastName(lang, id); err != nil || got != name {
				t.Errorf("%s: feastName(%s) = %q, %v", code, id, got, err)
			}
		}
	}
	// A language without the name takes it from its fallback.
	got, err := g.feastName(&Lang{Fallback: []string{"cu"}}, "nativity")
	if err != nil || got != "Ржⷭ҇тво̀ хрⷭ҇то́во" {
		t.Errorf("fallback: %q, %v", got, err)
	}
}

func TestCommemorationChoice(t *testing.T) {
	feasts := mustFeasts(t)
	pascha := calendar.Pascha(2026)
	for _, tt := range []struct {
		d           calendar.JDate
		feast, unit string
	}{
		{pascha, "pascha", ""},
		{pascha.AddDays(-7), "palm_sunday", ""},
		{pascha.AddDays(39), "ascension", ""},
		{calendar.MustJDate(2026, time.September, 14), "exaltation", ""},
		{calendar.MustJDate(2026, time.September, 15), "", "me.09.15.title"}, // the afterfeast: the day's saint
	} {
		day := calendar.NewDayContext(tt.d)
		feast, unit := commemoration(day, feasts.At(day), []string{"me." + pad(int(day.Menaion.Month)) + "." + pad(day.Menaion.Day) + ".title"})
		if feast != tt.feast || unit != tt.unit {
			t.Errorf("%v: %q, %q; want %q, %q", tt.d, feast, unit, tt.feast, tt.unit)
		}
	}
}
