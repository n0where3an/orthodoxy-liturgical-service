package orthlib

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

func TestLentPolyeleosMenaion(t *testing.T) {
	root := extractedRoot(t)
	for _, tc := range []struct {
		m                  int
		day, glory         string
		matins, ap, gospel int
	}{{2, "24", "сокровище", 31, 176, 40}, {3, "09", "терпяще", 106, 331, 50}} {
		us, err := ParseMenaionDay(filepath.Join(monthDirIn(root, tc.m), tc.day+".hip"), tc.m, tc.day)
		if err != nil {
			t.Fatal(err)
		}
		prefix := fmt.Sprintf("me.%02d.%s.", tc.m, tc.day)
		text := map[string]string{}
		for _, u := range us {
			k := strings.TrimPrefix(u.ID, prefix)
			if _, ok := text[k]; ok {
				t.Errorf("duplicate %s", u.ID)
			}
			text[k] = hip.PlainString(u.Body)
			if k == "matins.rubric" && u.Meta["gospel"] != tc.matins {
				t.Error(u.Meta)
			}
			if k == "lit.rubric" && (u.Meta["gospel"] != tc.gospel || u.Meta["apostle"] != tc.ap) {
				t.Error(u.Meta)
			}
		}
		if !strings.HasPrefix(text["vespers.lic.glory"], tc.glory) {
			t.Error(text["vespers.lic.glory"])
		}
		for _, k := range []string{"matins.rubric", "lit.rubric", "matins.ps50.sticheron", "vespers.lic.sticheron.3", "gvespers.paremia.1", "gvespers.paremia.2", "gvespers.paremia.3"} {
			if text[k] == "" {
				t.Error(prefix + k)
			}
		}
	}
}

func TestLentPolyeleosEvenings(t *testing.T) {
	us, w, err := lentPolyeleosEvenings(extractedRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(w) > 0 {
		t.Fatal(w)
	}
	if len(us) != 61 {
		t.Errorf("got %d hymns and verses", len(us))
	}
	text := map[string]string{}
	for _, u := range us {
		if u.Body == "" || strings.Contains(hip.PlainString(u.Body), " стих:") {
			t.Error(u.ID, u.Body)
		}
		text[u.ID] = hip.PlainString(u.Body)
	}
	// The evening of the 5th Sunday (ned_5sedm): the idiomelon twice.
	for id, start := range map[string]string{
		"tp.w6_mon.eve.lic.1": "обнищав богатый", "tp.w6_mon.eve.lic.2": "злобою обогатихся",
		"tp.w6_mon.eve.lic.3": "шестую от честных", "tp.w6_mon.eve.idiomelon": "чуден спсов",
		"tp.w6_mon.eve.second": "чуден спсов", "tp.w6_mon.eve.martyr": "млтвами гдси, всех стых",
		"tp.w6_mon.eve.theotokion": "нбсных чинов радование", "tp.w5_mon.eve.theotokion": "архаггльски воспоим",
		"tp.w2_mon.eve.theotokion": "нбсная поют тя",
		// Forgiveness Sunday evening (ned_syrn).
		"tp.w1_mon.eve.lic.1": "воздержанием тело", "tp.w1_mon.eve.lic.2": "себе отчаяваю",
		"tp.w1_mon.eve.lic.3": "постное время светло", "tp.w1_mon.eve.idiomelon": "возсия блгодать",
		"tp.w1_mon.eve.martyr": "прославляемый в памятех", "tp.w1_mon.eve.theotokion": "аггльстии чини",
		"tp.w1_mon.eve.prok": "не отврати лица",
	} {
		if !strings.HasPrefix(strings.TrimSpace(text[id]), start) {
			t.Errorf("%s: %q, want %q…", id, text[id], start)
		}
	}
}
