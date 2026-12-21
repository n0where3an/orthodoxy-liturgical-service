package orthlib

import (
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

func TestImportLentenSixthHour(t *testing.T) {
	units, warnings, err := ImportLentenSixthHour(extractedRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range warnings {
		t.Error(w)
	}
	got := map[string]string{}
	tones := map[string]int{}
	days := map[string]bool{}
	for _, u := range units {
		got[u.ID] = strings.ToLower(hip.PlainString(u.Body))
		tones[u.ID] = u.Tone
		days[strings.Split(u.ID, ".")[1]] = true
	}
	for id, start := range map[string]string{
		"tp.w1_tue.hour6.troparion":             "яко пришельцы есмы",
		"tp.w1_tue.hour6.prokeimenon.1":         "вонми гласу моления",
		"tp.w1_tue.hour6.prokeimenon.1.verse":   "глаголы моя внуши",
		"tp.w1_tue.hour6.reading.title":         "пророчества исаиина чтение.",
		"tp.w1_tue.hour6.reading":               "тако глаголет гдсь: аще хощете",
		"tp.w1_tue.hour6.prokeimenon.2":         "гдси, да не яростию",
		"tp.w1_mon.hour6.prokeimenon.1":         "весть гдсь путь",
		"tp.w1_mon.hour6.prokeimenon.2.verse":   "вскую шаташася",
		"tp.cheesefare_wed.hour6.troparion":     "црю стый всесильне",
		"tp.cheesefare_wed.hour6.reading.title": "пророчества иоилева чтение.",
		"tp.cheesefare_wed.hour6.prokeimenon.2": "гдсь крепость людем",
	} {
		if !strings.HasPrefix(got[id], start) {
			t.Errorf("%s = %q, want %q…", id, got[id], start)
		}
	}
	if strings.Contains(got["tp.cheesefare_wed.hour6.troparion"], "слава") {
		t.Errorf("the troparion keeps «слава, и ныне»: %q", got["tp.cheesefare_wed.hour6.troparion"])
	}
	if tones["tp.w1_tue.hour6.troparion"] != 1 || tones["tp.w1_tue.hour6.prokeimenon.1"] != 4 {
		t.Errorf("tones: troparion %d, prokeimenon %d", tones["tp.w1_tue.hour6.troparion"], tones["tp.w1_tue.hour6.prokeimenon.1"])
	}
	// Every weekday of the six weeks but Friday of the 6th (Lazarus's eve).
	for _, w := range []string{"1", "2", "3", "4", "5", "6"} {
		for _, dn := range []string{"mon", "tue", "wed", "thu", "fri"} {
			if !days["w"+w+"_"+dn] {
				t.Errorf("no 6th hour for w%s_%s", w, dn)
			}
		}
	}
}

func TestHolyWeekHours(t *testing.T) {
	units, w, err := ImportHolyWeekHours(extractedRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(w) > 0 || len(units) != 42 {
		t.Fatalf("%d units: %v", len(units), w)
	}
	starts := map[string]string{"great_mon": "иаков рыдаше", "great_tue": "час душе", "great_wed": "паче блудницы"}
	for _, u := range units {
		day := strings.Split(u.ID, ".")[1]
		text := strings.ToLower(hip.PlainString(u.Body))
		if u.Kind == "kontakion" && (!strings.HasPrefix(text, starts[day]) || u.Tone == 0) {
			t.Errorf("%s tone %d: %s", u.ID, u.Tone, text)
		}
		if strings.HasSuffix(u.ID, "hour6.reading.title") && !strings.Contains(text, "иезекиилева") {
			t.Error(u.ID, text)
		}
		if strings.HasSuffix(u.ID, ".gospel") && len(text) < 20000 {
			t.Error(u.ID, len(text))
		}
	}
}
