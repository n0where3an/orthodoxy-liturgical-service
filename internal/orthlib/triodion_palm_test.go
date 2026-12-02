package orthlib

import (
	"os"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

func TestTriodionPalm(t *testing.T) {
	root := os.Getenv("ORTHLIB_EXTRACTED")
	if root == "" {
		t.Skip("ORTHLIB_EXTRACTED not set")
	}
	units, warnings := ImportTriodionPalm(root)
	if len(warnings) > 0 {
		t.Fatalf("warnings: %v", warnings)
	}
	got := map[string]string{}
	for _, u := range units {
		body := u.Body
		if c, _ := u.Meta["copy"].(string); c != "" {
			body = "=" + c
		}
		got[strings.TrimPrefix(u.ID, "tp.palm.")] = body
		t.Logf("%s [%s] %s", u.ID, u.Kind, hip.PlainString(body))
	}
	for k, want := range map[string]string{
		"troparion":               "общее воскр",
		"troparion.2":             "спогребш",
		"kontakion":               "на прстоле на нбси",
		"lit.entrance":            "блгословен грядый",
		"lit.zadostoinik":         "бг гдсь, и явися нам",
		"lit.antiphon.1.1":        "возлюбих",
		"lit.antiphon.1.2":        "=tp.palm.lit.antiphon.1.refrain",
		"lit.antiphon.1.9":        "=common.glory_now",
		"lit.antiphon.1.10":       "=tp.palm.lit.antiphon.1.refrain",
		"lit.antiphon.2.1":        "веровах",
		"lit.antiphon.2.9":        "=common.glory_now",
		"lit.antiphon.2.10":       "=ch.typika.only_begotten",
		"lit.antiphon.3.1":        "исповедайтеся",
		"lit.antiphon.3.2":        "=tp.palm.troparion",
		"lit.antiphon.3.8":        "=tp.palm.troparion",
		"canon.ode.6.troparion.1": "приими иилю",
		"canon.ode.6.troparion.2": "разрешены своя",
	} {
		b := got[k]
		if !strings.HasPrefix(b, "=") {
			b = strings.ToLower(hip.PlainString(b))
		}
		if !strings.Contains(b, want) {
			t.Errorf("%s = %q, want %q", k, b, want)
		}
	}
	for id, want := range map[string]string{"tp.lazarus.troparion": "общее воскрсние", "tp.lazarus.kontakion": "всех радость хрстос"} {
		found := false
		for _, u := range units {
			if u.ID == id {
				found = true
				b := strings.ToLower(hip.PlainString(u.Body))
				if !strings.HasPrefix(b, want) || strings.Contains(b, "трижды") {
					t.Errorf("%s = %q", id, b)
				}
			}
		}
		if !found {
			t.Errorf("no %s", id)
		}
	}
	if _, ok := got["canon.ode.6.troparion.3"]; ok {
		t.Errorf("ode 6: a third troparion %q", got["canon.ode.6.troparion.3"])
	}
	if _, ok := got["lit.antiphon.3.9"]; ok {
		t.Errorf("antiphon 3 has no «Слава»: %q", got["lit.antiphon.3.9"])
	}
}
