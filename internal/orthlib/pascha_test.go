package orthlib

import (
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

func TestPaschaTexts(t *testing.T) {
	units, w, err := ImportPascha(extractedRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(w) > 0 {
		t.Fatal(w)
	}
	texts := map[string]string{}
	for _, u := range units {
		k := strings.TrimPrefix(u.ID, "tc.pascha.")
		if texts[k] != "" || strings.TrimSpace(u.Body) == "" {
			t.Errorf("duplicate or empty %s", u.ID)
		}
		texts[k] = hip.PlainString(u.Body)
	}
	for k, start := range map[string]string{
		"thomas.ode.1.irmos": "поим вси людие", "thomas.ode.9.troparion.3": "тя яко бга",
		"thomas.kontakion": "любопытною десницею", "thomas.matins.prok": "похвали иерусалиме",
		"thomas.prok": "велий гдсь наш", "thomas.alleluia.2": "яко бг велий",
		"thomas.compline.ode.1.troparion.1": "воспоим бгу", "thomas.compline.ode.9.theotokion": "дивится вся тварь",
		"hypakoe": "предварившыя утро", "ode.1.irmos": "воскресения день", "ode.9.irmos": "светися", "homily": "аще кто блгочестив", "eve.0.prok.1": "кто бг велий", "eve.1.prok.4": "что ти есть море", "eve.5.prok.1": "дал еси", "spring.light": "источник еси", "lit.5.alleluia.3": "слыши дщи", "lit.5.alleluia.2": "бг прославляемь", "antiphon.2.3": "да познаем", "eve.gospel": "сущу позде", "thomas.17": "запечатану гробу",
	} {
		if !strings.HasPrefix(texts[k], start) {
			t.Errorf("%s = %.60s", k, texts[k])
		}
	}
	if g := texts["eve.gospel"]; !strings.HasSuffix(strings.TrimRight(g, ". :;"), "не иму веры") {
		t.Errorf("wrong end of John 20:19–25: %s", g)
	}
}
