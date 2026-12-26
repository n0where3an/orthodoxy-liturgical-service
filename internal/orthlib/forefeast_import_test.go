package orthlib

import (
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

// The days whose services the Menaion prints out of the usual order: 1 August
// with the vigil of a church of the Saviour, the forefeasts, the hymns taken
// from another day.
func TestIrregularMenaionDays(t *testing.T) {
	root := extractedRoot(t)
	units, _, err := ImportMenaion(root)
	if err != nil {
		t.Fatal(err)
	}
	zachala, _, err := ImportZachala(root)
	if err != nil {
		t.Fatal(err)
	}
	units, _, err = ResolveLiturgy(root, append(units, zachala...))
	if err != nil {
		t.Fatal(err)
	}
	got := unitsByID(units)
	for id, want := range map[string]string{
		// 1 August and the vigil printed after it.
		"me.08.01.troparion.1":              "болезньми стых",
		"me.08.01.troparion.2":              "спаси гдси люди",
		"me.08.01.lit.gospel":               "",
		"me.08.01m.troparion.1":             "с вышних призирая",
		"me.08.01m.matins.gospel":           "",
		"me.08.01m.matins.exapostilarion.1": "свет невечерний",
		// The Forerunner's sessional hymn, printed on the 29th.
		"me.08.30.matins.sedalen.1": "от неплодове просияв",
		// The forefeast's troparion apart from the saint's.
		"me.09.07.forefeast.troparion":  "от корене иессеева",
		"me.09.07.matins.k_sedalen.1.1": "рождшися преславно",
		"me.09.07.kontakion.1":          "истиннаго и бгомудраго",
		"me.09.07.kontakion.2":          "два днесь",
		"me.11.20.forefeast.troparion":  "радость",
		"me.12.20.forefeast.troparion":  "готовися вифлееме",
		"me.01.02.forefeast.troparion":  "готовися завулоне",
		// The kontakia of the prophet, the martyr and the forefeast; the
		// saint's under «По г-й песни кондак».
		"me.01.03.kontakion.1": "пророчества дарованием",
		"me.01.03.kontakion.2": "твоя поты",
		"me.01.03.kontakion.3": "во струях днесь",
		"me.08.08.kontakion.1": "добляго тя поборника",
		"me.08.08.kontakion.2": "на горе преобразился",
		// «Подобен» in a paragraph of its own under the sessional hymn.
		"me.08.05.matins.sedalen.glory": "готовися ныне фаворе",
		"me.12.20.matins.praises.glory": "приближается хрстос",
		// The aposticha, not the hymns of the Royal Hours after them.
		"me.12.24.matins.aposticha.sticheron.1": "дом вседетеля",
		"me.12.24.matins.aposticha.now":         "радуйся",
		"me.01.05.matins.aposticha.sticheron.1": "се црь",
		"me.01.05.matins.aposticha.glory_now":   "иоанне крстителю",
		// St Peter's two canons; the forefeast's is the day's.
		"me.12.21a.matins.canon.1.ode.1.troparion.1": "оче бгомудре",
		"me.12.21a.matins.canon.2.ode.1.troparion.1": "блгодать дха",
		// The prophet and the martyr apart from St John of Rila.
		"me.10.19.matins.sedalen.1": "бгоглаголиве пророче",
		"me.10.19m.troparion.1":     "покаяния основание",
		// The 9th ode headed «песнь 8» a second time.
		"me.02.13.matins.canon.1.ode.9.irmos":       "что о тебе",
		"me.02.13.matins.canon.1.ode.9.troparion.1": "законы превозшед",
		// The Gospels of matins given by a wording of their own.
		"me.08.29.matins.gospel": "",
		"me.11.14.matins.gospel": "",
	} {
		u, ok := got[id]
		body := strings.NewReplacer(",", "", ":", "", "*", "", "  ", " ").Replace(strings.ToLower(hip.PlainString(u.Body)))
		if !ok || !strings.HasPrefix(body, want) {
			t.Errorf("%s: %.60q, want %q…", id, body, want)
		}
	}
	for _, id := range []string{"me.01.05.matins.aposticha.sticheron.4", "me.12.24.matins.aposticha.theotokion",
		"me.12.21a.matins.canon.3.ode.1.troparion.1", "me.08.01.matins.gospel", "me.10.19.troparion.2",
		"me.10.19.matins.aposticha.sticheron.1", "me.10.19.matins.canon.2.ode.9.troparion.5", "me.08.01.gvespers.lic.sticheron.1",
		"me.02.13.matins.canon.1.ode.8.troparion.4"} {
		if u, ok := got[id]; ok {
			t.Errorf("%s: %.60s", id, hip.PlainString(u.Body))
		}
	}
	if b := got["me.08.01.lit.rubric"].Meta["beatitudes"]; b == nil {
		t.Error("me.08.01: no odes for the Beatitudes")
	}
}
