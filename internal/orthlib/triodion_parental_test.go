package orthlib

import (
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

func TestImportParentalMatins(t *testing.T) {
	root := extractedRoot(t)
	units, warnings, err := ImportParentalMatins(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range warnings {
		t.Error(w)
	}
	got := map[string]string{}
	for _, u := range units {
		got[u.ID] = strings.ToLower(hip.PlainString(u.Body))
	}
	for id, start := range map[string]string{
		"tp.sat_meatfare.matins.evlogitaria.refrain":         "блгословен еси гдси, научи мя",
		"tp.sat_meatfare.matins.evlogitaria.1":               "стых лик обрете",
		"tp.sat_meatfare.matins.evlogitaria.6":               "упокой бже рабы твоя",
		"tp.sat_meatfare.matins.evlogitaria.glory":           "трисиятельное",
		"tp.sat_meatfare.matins.evlogitaria.theotokion":      "радуйся чстая",
		"tp.sat_meatfare.matins.departed.sedalen":            "покой спсе наш",
		"tp.sat_meatfare.matins.departed.sedalen.theotokion": "от двы возсиявый",
		"tp.sat_meatfare.matins.praises.sticheron.1":         "приидите прежде конца",
		"tp.sat_meatfare.matins.praises.sticheron.4":         "хрстос воскрсе",
		"tp.sat_meatfare.matins.praises.glory":               "яко цвет увядает",
		"tp.sat_meatfare.matins.praises.theotokion":          "радуйся мрие",
		"tp.sat_meatfare.matins.aposticha.glory":             "болезнь адаму",
		"tp.sat_meatfare.matins.aposticha.theotokion":        "ты еси бг наш",
		"tp.sat_lent2.matins.troparion":                      "апсли, мчнцы и пророцы",
		"tp.sat_lent2.matins.troparion.glory":                "помяни гдси",
		"tp.sat_lent2.matins.troparion.theotokion":           "мти стая",
		"tp.sat_lent2.matins.departed.sedalen":               "покой спсе наш",
		"tp.sat_lent2.matins.departed.sedalen.theotokion":    "от двы возсиявый",
	} {
		if !strings.HasPrefix(got[id], start) {
			t.Errorf("%s = %q, want %q…", id, got[id], start)
		}
	}
	if strings.Contains(got["tp.sat_lent2.matins.troparion"], "дважды") {
		t.Errorf("the troparion keeps «дважды»: %q", got["tp.sat_lent2.matins.troparion"])
	}
}
