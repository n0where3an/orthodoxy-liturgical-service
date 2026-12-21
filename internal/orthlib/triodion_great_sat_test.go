package orthlib

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

func TestGreatSaturday(t *testing.T) {
	root := os.Getenv("ORTHLIB_EXTRACTED")
	if root == "" {
		t.Skip("ORTHLIB_EXTRACTED not set")
	}
	units, warnings, err := ImportGreatSaturday(root)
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
		for _, p := range []string{"tp.great_sat.", "tp.great_fri.", "lect.great_sat."} {
			k = strings.TrimPrefix(k, p)
		}
		got[k], tones[k] = strings.ToLower(hip.PlainString(body)), u.Tone
	}
	for k, want := range map[string]string{
		"compline.canon.ode.1.irmos":       "яко по суху",
		"compline.canon.ode.1.troparion.1": "обешена яко виде",
		"compline.canon.ode.9.irmos":       "бга человеком невозможно",
		"compline.canon.ode.9.now":         "воспою милосердие",
		"compline.kontakion":               "нас ради распятаго",
		"troparion":                        "блгообразный иосиф",
		"troparion.glory":                  "егда снизшел еси",
		"troparion.now":                    "мироносицам женам",
		"matins.stasis.1.opener":           "блгословен еси гдси",
		"matins.stasis.1.verse.1":          "блжени непорочнии",
		"matins.stasis.1.stanza.1":         "жизнь во гробе",
		"matins.stasis.2.opener":           "достойно есть величати тя жизнодавца",
		"matins.stasis.3.opener":           "роди вси",
		"matins.stasis.3.stanza.1":         "снем с древа",
		"matins.stasis.3.now":              "видети твоего сна",
		"matins.sedalen":                   "плащаницею чистою",
		"matins.sedalen.now":               "ужасошася лицы",
		"canon.ode.1.irmos":                "волною морскою",
		"canon.ode.1.troparion.1":          "гдси бже мой, исходное", // without the acrostic's «К»
		"canon.ode.4.irmos":                "на крсте твое",          // the 4th ode's heading is missing
		"canon.ode.6.irmos":                "ят бысть",
		"canon.ode.7.irmos":                "неизреченное чудо",
		"canon.ode.9.irmos":                "не рыдай мене мти",
		"canon.sedalen":                    "гроб твой спсе",
		"kontakion":                        "бездну заключивый",
		"matins.praises.sticheron.4":       "проси иосиф",
		"matins.praises.glory":             "днешний день тайно",
		"matins.prophecy.troparion":        "содержай концы",
		"matins.prokeimenon.1":             "воскрсни гдси, помози нам",
		"matins.prokeimenon.1.verse":       "бже, ушима нашима",
		"matins.paremia":                   "бысть на мне рука гдсня",
		"matins.alleluia.verse.3":          "тако да погибнут",
		"matins.veneration":                "приидите ублжим иосифа",
		"vespers.lic.sticheron.1":          "вечерния нашя млтвы",
		"vespers.lic.sticheron.5":          "днесь ад стеня вопиет: уне мне",
		"vespers.lic.sticheron.6":          "=tp.great_sat.vespers.lic.sticheron.5",
		"vespers.lic.now":                  "всемирную славу",
		"vespers.paremia.1":                "в начале сотвори бг",
		"vespers.paremia.4.cont":           "возопих в скорби моей",
		"vespers.paremia.15.title":         "пророчества даниилова чтение",
		"vespers.song.6.cue":               "поим гдсви",
		"vespers.song.6.refrain":           "славно бо прославися",
		"vespers.song.6.verse.1":           "коня и всадника",
		"vespers.song.15.refrain.0":        "гдса пойте и превозносите во вся веки",
		"vespers.song.15.end":              "хвалим, блгословим, покланяемся гдсви, поюще",
		"lit.prokeimenon":                  "вся земля да поклонится",
		"lit.prokeimenon.verse":            "воскликните гдсви",
		"lit.arise.refrain":                "воскрсни бже, суди земли",
		"lit.arise.verse.1":                "бг ста в сонме богов",
		"lit.arise.verse.6":                "да подвижатся",
		"lit.cherubic":                     "да молчит всякая плоть",
		"lit.cherubic.1":                   "да молчит всякая плоть",
		"lit.cherubic.2":                   "предходят же сему",
		"lit.kinonik":                      "воста яко спя гдсь",
		"matins.apostle":                   "братие, мал квас",
		"matins.gospel":                    "во утрий день",
		"lit.apostle":                      "братие, елицы во хрста",
		"lit.gospel":                       "в вечер субботный, свитающи", // «въ субботу великую на литургии»
	} {
		if !strings.HasPrefix(got[k], want) {
			t.Errorf("%s: %q, want %q…", k, got[k], want)
		}
	}
	for k, want := range map[string]int{"compline.canon.ode.1.irmos": 6, "compline.kontakion": 8, "troparion": 2,
		"matins.stasis.1.stanza.1": 5, "matins.stasis.3.stanza.1": 3, "matins.sedalen": 1, "canon.ode.1.irmos": 6,
		"canon.sedalen": 1, "kontakion": 6, "matins.praises.sticheron.1": 2, "matins.praises.glory": 6,
		"matins.prokeimenon.1": 4, "matins.prokeimenon.2": 7, "vespers.lic.sticheron.1": 1, "vespers.lic.sticheron.5": 8,
		"vespers.lic.glory": 6, "vespers.lic.now": 1, "vespers.song.6.refrain": 5, "lit.arise.refrain": 7, "lit.cherubic": 8,
		"lit.kinonik": 4, "matins.stasis.1.verse.1": 0, "vespers.paremia.1": 0} {
		if tones[k] != want {
			t.Errorf("%s: tone %d, want %d", k, tones[k], want)
		}
	}
	for prefix, n := range map[string]int{"matins.stasis.1.verse.": 73, "matins.stasis.2.verse.": 59, "matins.stasis.3.verse.": 45,
		"compline.canon.ode.5.troparion.": 2, "canon.ode.7.troparion.": 4, "canon.ode.9.troparion.": 3, "vespers.lic.sticheron.": 8,
		"lit.arise.verse.": 6, "vespers.song.6.verse.": 21, "vespers.song.15.verse.": 35} {
		if c := len(numberedKeys(got, prefix)); c != n {
			t.Errorf("%s*: %d, want %d", prefix, c, n)
		}
	}
	for n := 1; n <= 15; n++ {
		k := fmt.Sprintf("vespers.paremia.%d", n)
		if got[k] == "" || got[k+".title"] == "" {
			t.Errorf("no %s", k)
		}
	}
	for _, k := range []string{"canon.ode.1.troparion.1", "canon.ode.5.troparion.2", "matins.stasis.2.verse.1"} {
		if strings.HasPrefix(got[k], "[") {
			t.Errorf("%s keeps its bracket: %q", k, got[k])
		}
	}
}
