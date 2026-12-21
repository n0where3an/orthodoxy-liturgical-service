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
