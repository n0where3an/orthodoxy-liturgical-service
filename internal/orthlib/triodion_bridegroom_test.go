package orthlib

import (
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

func TestBridegroomTexts(t *testing.T) {
	us, w, err := ImportBridegroomMatins(extractedRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(w) > 0 || len(us) != 77 {
		t.Fatalf("%d units: %v", len(us), w)
	}
	got := map[string]string{}
	for _, u := range us {
		s := hip.PlainString(u.Body)
		if s == "" || strings.HasSuffix(s, "дважды.") || strings.HasSuffix(s, "трижды.") || got[u.ID] != "" {
			t.Error(u.ID)
		}
		got[u.ID] = s
	}
	for id, start := range map[string]string{
		"tp.great_mon.troparion":                  "се жених грядет",
		"tp.great_mon.canon.ode.1.troparion.1":    "неизреченное слова",
		"tp.great_mon.canon.ode.9.troparion.2":    "взирающе на мя",
		"tp.great_tue.matins.sedalen.1":           "жениха братие",
		"tp.great_tue.ikos":                       "что унываеши",
		"tp.great_wed.canon.ode.9.irmos":          "душами чистыми",
		"tp.great_wed.matins.aposticha.glory_now": "гдси, яже во многия грехи",
	} {
		if !strings.HasPrefix(got[id], start) {
			t.Error(id, start)
		}
	}
	for _, day := range []string{"great_mon", "great_tue", "great_wed"} {
		if !strings.HasPrefix(got["tp."+day+".matins.exapostilarion"], "чертог твой") || len(got["tp."+day+".matins.synaxarion"]) < 1000 {
			t.Error(day)
		}
	}
}
