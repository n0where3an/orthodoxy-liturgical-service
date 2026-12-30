package orthlib

import (
	"os"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

func TestImportTriodionCompline(t *testing.T) {
	root := os.Getenv("ORTHLIB_EXTRACTED")
	if root == "" {
		t.Skip("ORTHLIB_EXTRACTED not set")
	}
	units, warnings, err := ImportTriodionCompline(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range warnings {
		t.Error(w)
	}
	got := map[string]string{}
	for _, u := range units {
		got[u.ID] = u.Body
		t.Logf("%s [%d] %.70s", u.ID, u.Tone, u.Body)
	}
	if len(units) != 294 { // the prophets 46, Lazarus 86, Holy Week 131 + 31
		t.Errorf("%d units, want 294", len(units))
	}
	for id, want := range map[string]string{
		"tp.w2_mon.compline.canon.ode.1.irmos":         "коня и всадника",
		"tp.w2_mon.compline.canon.ode.7.irmos":         "превозносимый",
		"tp.w2_mon.compline.canon.ode.1.troparion.1":   "бл",
		"tp.w2_mon.compline.canon.ode.9.theotokion":    "сп",
		"tp.w2_mon.compline.sedalen":                   "лик пророческий",
		"tp.w2_mon.compline.sticheron.3":               "пророцы прехвальнии",
		"tp.lazarus.compline.canon.ode.1.irmos":        "песнь победную",
		"tp.lazarus.compline.canon.ode.2.troparion.1":  "слава тебе возгласившему",
		"tp.lazarus.compline.canon.ode.6.glory":        "троце",
		"tp.lazarus.compline.canon.ode.9.irmos":        "сотвори державу",
		"tp.lazarus.compline.canon.ode.9.theotokion":   "вся сотворивый",
		"tp.w2_mon.compline.sticheron.theotokion":      "воистинну паче",
		"tp.great_mon.compline.canon.ode.1.irmos":      "сокрушившему брани",
		"tp.great_mon.compline.canon.ode.8.glory":      "яко единицу",
		"tp.great_mon.compline.canon.ode.9.theotokion": "приводим в млтву",
		"tp.great_mon.compline.sedalen":                "смоковницы осуждение",
		"tp.great_tue.compline.canon.ode.2.theotokion": "пречстая бцде",
		"tp.great_tue.compline.canon.ode.2.2.irmos":    "видите, видите",
		"tp.great_tue.compline.canon.ode.2.2.glory":    "безначальная",
		"tp.great_tue.compline.canon.ode.8.glory":      "един бг убо",
		"tp.great_tue.compline.canon.ode.9.irmos":      "проявленное на горе",
		"tp.great_tue.compline.sedalen":                "млсрдием движимь",
		"tp.great_wed.compline.canon.ode.3.irmos":      "неплодствовавший",
		"tp.great_wed.compline.canon.ode.8.glory":      "со оцем сна",
		"tp.great_wed.compline.canon.ode.9.theotokion": "бцде, упование",
		"tp.great_thu.compline.canon.ode.4.irmos":      "услыша пророк",
		"tp.great_thu.compline.canon.ode.8.glory":      "единаго бга",
		"tp.great_thu.compline.canon.ode.9.irmos":      "безсеменнаго",
		"tp.great_thu.compline.sedalen":                "ядый влдко",
	} {
		if !strings.HasPrefix(strings.ToLower(hip.PlainString(got[id])), want) {
			t.Errorf("%s = %.60q, want %q…", id, got[id], want)
		}
	}
}
