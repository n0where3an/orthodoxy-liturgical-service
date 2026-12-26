package orthlib

import (
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
)

func TestIrmoi(t *testing.T) {
	irm, warnings, err := ImportIrmoi(extractedRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(warnings) > 0 {
		t.Fatal(warnings)
	}
	perTone := map[int]int{}
	for _, u := range irm {
		perTone[u.Tone]++
		if strings.HasPrefix(u.Body, "[") {
			t.Errorf("%s: the note left in the text: %.40s", u.ID, u.Body)
		}
	}
	for tone := 1; tone <= 8; tone++ {
		if perTone[tone] < 50 {
			t.Errorf("tone %d: %d irmoi", tone, perTone[tone])
		}
	}
	units := append([]corpus.Unit{
		{ID: "oc.6.sat.matins.canon.2.ode.1.irmos", Body: "Ꙗ҆́кѡ по сꙋ́хꙋ:"},
		// Abbreviated in the cue («прпⷣбнымъ»): its first words still pick one.
		{ID: "oc.6.sun.matins.canon.3.ode.8.irmos", Body: "И҆з̾ пла́мене прпⷣбнымъ:"},
		// A full irmos is left as it is.
		{ID: "me.01.01.matins.canon.1.ode.1.irmos", Body: "Гдⷭ҇ь бг҃ъ мо́й, ꙗ҆́кѡ свѧ́тъ є҆сѝ, и҆ просвѣще́нїе мое́, и҆ сп҃се́нїе."},
	}, irm...)
	got, _ := SupplementIrmoi(units)
	for _, u := range got[:2] {
		if u.Meta["completed_from"] == nil || len(strings.Fields(u.Body)) < 8 {
			t.Errorf("%s not completed: %q", u.ID, u.Body)
		}
	}
	if got[2].Meta != nil {
		t.Errorf("a full irmos completed: %v", got[2].Meta)
	}
	if !strings.HasPrefix(got[1].Body, "И҆з̾ пла́мене преподѡ́бнымъ") {
		t.Errorf("abbreviated cue: %q", got[1].Body)
	}
}

func TestIrmoiUnknownTone(t *testing.T) {
	units := []corpus.Unit{
		{ID: "tp.w3_thu.canon.1.ode.8.irmos", Body: "И҆з̾ пла́мене прпⷣбнымъ:"},
		{ID: "tp.w3_thu.canon.2.ode.8.irmos", Body: "Преподо́бнїи твоѝ ѻ҆́троцы:"},
		{ID: "ir.irmos.6.8.1", Tone: 6, Body: "И҆з̾ пла́мене преподѡ́бнымъ росꙋ источилъ еси"},
		{ID: "ir.irmos.5.8.6", Tone: 5, Body: "Прпⷣбнїи твоѝ ѻ҆́троцы въ пещи Христе"},
		{ID: "ir.irmos.6.8.5", Tone: 6, Body: "Прпⷣбнїи твоѝ ѻ҆́троцы въ пещи херувими"},
	}
	got, w := SupplementIrmoi(units)
	if got[0].Body != units[2].Body || got[0].Meta["completed_from"] != units[2].ID {
		t.Errorf("unexpected completion: %+v", got[0])
	}
	if len(w) != 1 || !strings.Contains(w[0], "ambiguous") || got[1].Meta != nil {
		t.Errorf("ambiguous cue: %+v, %v", got[1], w)
	}
}

// An irmos that the Irmologion has not is taken from the katavasia of its ode.
func TestIrmoiFromKatavasia(t *testing.T) {
	const ode = "tp.cheesefare_mon.canon.2.ode.9."
	units := []corpus.Unit{
		{ID: ode + "irmos", Tone: 1, Body: "Тебѐ ви́дѣнꙋю две́рь:"},
		{ID: ode + "katavasia", Tone: 1, Body: "Тебѐ ви́дѣнꙋю две́рь і҆езекі́илемъ прⷪ҇ро́комъ, є҆́юже никто́же про́йде, то́кмѡ бг҃ъ є҆ди́нъ"},
		{ID: "ir.irmos.1.9.1", Tone: 1, Body: "Ѡ҆́бразъ чи́стагѡ рождества̀ твоегѡ̀"},
	}
	got, w := SupplementIrmoi(units)
	if len(w) != 0 || got[0].Body != units[1].Body || got[0].Meta["completed_from"] != ode+"katavasia" {
		t.Errorf("%+v, %v", got[0], w)
	}
}

func TestIrmoiVariants(t *testing.T) {
	irm, _, err := ImportIrmoi(extractedRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ cue, ode, want string }{
		{"Ѿ земноро́дныхъ кто̀ слы́ша таково́е:", "9", "ir.irmos.2.9.5"},
		{"И҆з̾ пла́мене прпⷣбнымъ:", "8", "ir.irmos.6.8.1"},
		{"Небе́снагѡ крꙋ́га:", "3", "ir.irmos.8.3.3"},
		{"Ѡ҆́бразъ чи́стагѡ:", "9", "ir.irmos.1.9.1"},
		{"Ѹ҆слы́ша прⷪ҇ро́къ:", "4", "ir.irmos.6.4.9"},
		{"Бг҃а человѣ́кѡмъ невозмо́жнѡ:", "9", "ir.irmos.6.9.1"},
		{"Тѧ̀ пресла́внꙋю невѣ́стꙋ и҆ всепѣ́тꙋю бцⷣꙋ:", "9", "ir.irmos.4.9.10"}, // St Xenia, 24 January
		{"Сѣдѧ́й въ сла́вѣ, на прⷭ҇то́лѣ бж҃ества̀:", "4", "ir.irmos.4.4.2"},    // the Cross, General Menaion
	} {
		got, w := SupplementIrmoi(append([]corpus.Unit{{ID: "tp.test.ode." + tc.ode + ".irmos", Body: tc.cue}}, irm...))
		if len(w) > 0 || got[0].Meta["completed_from"] != tc.want {
			t.Errorf("%s: %v %v", tc.cue, got[0].Meta, w)
		}
	}
}
