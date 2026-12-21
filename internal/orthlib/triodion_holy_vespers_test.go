package orthlib

import (
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

func TestHolyWeekVespers(t *testing.T) {
	us, w, err := ImportHolyWeekVespers(extractedRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(w) != 0 {
		t.Error(w)
	}
	want := map[string]string{
		"tp.great_mon.vespers.lic.glory_now": "вторую",
		"tp.great_tue.vespers.lic.glory_now": "се тебе талант",
		"tp.great_wed.vespers.lic.glory_now": "гдси, яже во многия грехи",
	}
	for _, u := range us {
		s := hip.PlainString(u.Body)
		if s == "" || (u.Kind == "prokeimenon" || u.Kind == "sticheron") && u.Tone == 0 || strings.HasSuffix(s, "дважды.") {
			t.Error(u.ID, s)
		}
		if start, ok := want[u.ID]; ok && strings.HasPrefix(s, start) {
			delete(want, u.ID)
		}
		if strings.HasSuffix(u.ID, "reading.1.title") && s != "исхода чтение." || strings.HasSuffix(u.ID, "reading.2.title") && s != "иова чтение." {
			t.Error(u.ID, s)
		}
	}
	if len(want) != 0 || len(us) != 55 {
		t.Errorf("%d units, missing %v", len(us), want)
	}
}
