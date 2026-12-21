package orthlib

import (
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

func TestAkathistLetter(t *testing.T) {
	for in, want := range map[string]string{
		"Х Хрⷭ҇то́вꙋ кни́гꙋ":   "Хрⷭ҇то́вꙋ кни́гꙋ",
		"АЧистоты́ сокро́вище": "Чистоты́ сокро́вище",
		"Ра́дꙋйсѧ, две́ре":     "Ра́дꙋйсѧ, две́ре",
	} {
		if got := akathistLetter(in); got != want {
			t.Errorf("akathistLetter(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestImportAkathistMatins(t *testing.T) {
	units, warnings, err := ImportAkathistMatins(extractedRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range warnings {
		t.Error(w)
	}
	got := map[string]string{}
	for _, u := range units {
		got[strings.TrimPrefix(u.ID, "tp.sat_akathist.")] = strings.ToLower(hip.PlainString(u.Body))
	}
	for k, start := range map[string]string{
		"akathist.ikos.1":                  "аггл предстатель",
		"akathist.kontakion.2":             "видящи стая",
		"akathist.ikos.12":                 "поюще твое ржство",
		"akathist.kontakion.13":            "о всепетая мти",
		"akathist_canon.ode.1.troparion.1": "хрстову книгу",
		"akathist_canon.ode.1.troparion.4": "чистоты сокровище",
		"akathist_canon.ode.1.katavasia":   "отверзу уста моя",
		"akathist_canon.ode.4.troparion.1": "",
		"akathist_canon.ode.4.katavasia":   "седяй в славе",
		"akathist_canon.ode.6.irmos":       "бжественное сие",
		"akathist_canon.ode.6.troparion.1": "чертоже слова",
		"akathist_canon.ode.9.troparion.5": "пощади бже",
		"canon.1.ode.6.irmos":              "житейское море",
		"canon.1.ode.6.1.troparion":        "пострадавше мчнцы",
		"canon.2.ode.6.irmos":              "от кита",
		"canon.2.ode.6.3.triadikon":        "троцу лицы",
		"canon.2.ode.6.5.refrain":          "дивен бг во стых",
		"canon.2.ode.6.katavasia":          "от кита пророка избавил",
		"canon.2.ode.9.katavasia":          "исаие ликуй, два име",
		"matins.akathist.sedalen":          "великий воин невещественных",
		"matins.praises.sticheron.1":       "сокровенное таинство",
		"matins.praises.sticheron.3":       "гавриил архаггл",
		"matins.praises.glory_now":         "языка, егоже не ведяше",
	} {
		g, ok := got[k]
		if !ok || !strings.HasPrefix(g, start) {
			t.Errorf("%s = %q, want %q…", k, g, start)
		}
	}
	for k := range got {
		if strings.Contains(got[k], "взбранной") && !strings.HasPrefix(k, "akathist.") {
			t.Errorf("%s: a rubric taken for a hymn: %q", k, got[k])
		}
	}
}
