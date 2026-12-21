package orthlib

import (
	"os"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

func TestTriodionPalm(t *testing.T) {
	root := os.Getenv("ORTHLIB_EXTRACTED")
	if root == "" {
		t.Skip("ORTHLIB_EXTRACTED not set")
	}
	units, warnings, err := ImportTriodionPalm(root)
	if err != nil {
		t.Fatal(err)
	}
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
		// The vigil.
		"vespers.lic.sticheron.1":       "днесь блгодать",
		"vespers.lic.sticheron.5":       "прежде шести дней пасхи прииде",
		"vespers.paremia.1.title":       "бытия чтение",
		"vespers.paremia.3":             "тако глаголет гдсь: радуйся зело",
		"vespers.litiya.sticheron.4":    "входящу ти",
		"vespers.litiya.glory_now":      "прежде шести дней бытия",
		"vespers.aposticha.verse.2":     "из уст",
		"vespers.aposticha.sticheron.3": "на херувимех носимый",
		"matins.sedalen.k1":             "с ветвьми умно",
		"matins.sedalen.k2.glory_now":   "восхвалите согласно",
		"matins.sedalen.p":              "на прстоле херувимсте",
		"matins.palms_prayer":           "гдси бже наш, седяй",
		"matins.ps50.glory":             "днесь хрстос входит",
		"canon.ode.1.irmos":             "явишася источницы",
		"canon.ode.1.troparion.1":       "из уст млад",
		"canon.ode.9.irmos":             "=tp.palm.lit.zadostoinik",
		"canon.ode.9.troparion.3":       "соблазны стези",
		"matins.hypakoe":                "с ветвьми воспевше",
		"ikos":                          "понеже ада",
		"matins.praises.sticheron.4":    "общее воскрсние, прежде вольныя",
		"matins.praises.glory_now":      "прежде шести дней пасхи",
	} {
		b := got[k]
		if !strings.HasPrefix(b, "=") {
			b = strings.ToLower(hip.PlainString(b))
		}
		if !strings.Contains(b, want) {
			t.Errorf("%s = %q, want %q", k, b, want)
		}
	}
	for id, want := range map[string]string{"tp.lazarus.troparion": "общее воскрсние"} { // the kontakion: ImportTriodionPrep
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
	for _, k := range []string{"canon.ode.3.troparion.3", "canon.ode.2.irmos", "vespers.lic.sticheron.6", "matins.praises.sticheron.5",
		"vespers.aposticha.sticheron.4", "canon.ode.6.troparion.4"} {
		if _, ok := got[k]; ok {
			t.Errorf("%s: %q", k, got[k])
		}
	}
	if m := unitMeta(units, "tp.palm.matins.rubric"); m["prok_tone"] != 4 || m["gospel"] != 83 || m["gospel_book"] != "mt" {
		t.Errorf("tp.palm.matins.rubric: %v", m)
	}
	if _, ok := got["lit.antiphon.3.9"]; ok {
		t.Errorf("antiphon 3 has no «Слава»: %q", got["lit.antiphon.3.9"])
	}
}

func unitMeta(units []corpus.Unit, id string) map[string]any {
	for _, u := range units {
		if u.ID == id {
			return u.Meta
		}
	}
	return nil
}
