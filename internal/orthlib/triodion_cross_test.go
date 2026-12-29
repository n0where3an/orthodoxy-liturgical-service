package orthlib

import (
	"fmt"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

func TestImportCrossWeekMatins(t *testing.T) {
	us, w, err := ImportCrossWeekMatins(extractedRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(w) > 0 {
		t.Errorf("warnings: %v", w)
	}
	byID := map[string]string{}
	tones := map[string]int{}
	for _, u := range us {
		byID[u.ID] = u.Body
		tones[u.ID] = u.Tone
	}
	for day, tone := range map[string]int{"w4_wed": 4, "w4_fri": 8} {
		for _, o := range crossOdes {
			k := fmt.Sprintf("tp.%s.cross.ode.%d.", day, o)
			if byID[k+"irmos"] == "" || byID[k+"troparion.3"] == "" || byID[k+"theotokion"] == "" {
				t.Errorf("%s: incomplete ode %d", day, o)
			}
			if tones[k+"irmos"] != tone {
				t.Errorf("%s: tone %d", k, tones[k+"irmos"])
			}
		}
		if tones["tp."+day+".cross.kontakion"] != 7 || tones["tp."+day+".matins.sedalen.ode3.1"] != 7 {
			t.Errorf("%s: the kontakion and sessional hymn are in the 7th tone", day)
		}
	}
	for id, start := range map[string]string{
		"tp.w4_wed.cross.ode.1.irmos":       "отверзу уста",
		"tp.w4_wed.cross.ode.6.katavasia":   "возопи, прообразуя",
		"tp.w4_wed.matins.exapostilarion":   "преполовением постов",
		"tp.w4_wed.matins.aposticha.glory":  "преполовивше пучину",
		"tp.w4_fri.cross.ode.1.irmos":       "колесницегонителя",
		"tp.w4_fri.matins.sedalen.ode3.now": "днесь пророческое",
		"tp.w4_fri.cross.ode.8.triadikon":   "единоестественна",
	} {
		if !strings.HasPrefix(strings.ToLower(hip.PlainString(byID[id])), start) {
			t.Errorf("%s: %q", id, byID[id])
		}
	}
	if byID["tp.w4_fri.matins.exapostilarion"] != "" {
		t.Error("Friday: the photagogikon of the tone only")
	}
}
