package orthlib

import (
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
	"strings"
	"testing"
)

func TestImportGreatCanon(t *testing.T) {
	us, _, e := ImportGreatCanon(extractedRoot(t))
	if e != nil {
		t.Fatal(e)
	}
	seen := map[string]string{}
	irmoi := map[string]int{}
	for _, u := range us {
		s := hip.PlainString(u.Body)
		if seen[u.ID] != "" || s == "" {
			t.Errorf("duplicate or empty %s", u.ID)
		}
		seen[u.ID] = s
		if u.Kind == "irmos" {
			irmoi[strings.Split(u.ID, ".")[1]]++
			if len(strings.Fields(s)) < 9 {
				t.Errorf("abbreviated irmos %s: %s", u.ID, s)
			}
		}
	}
	for day, n := range map[string]int{"w1_tue": 9, "w1_wed": 9, "w1_thu": 10, "w1_fri": 9, "w5_thu": 11} {
		if irmoi[day] != n || !strings.HasPrefix(seen["tp."+day+".great.kontakion"], "душе моя") {
			t.Errorf("incomplete canon %s: %d irmoi", day, irmoi[day])
		}
	}
	for k, start := range map[string]string{"life.1": "житие прпдбныя", "life.2": "плачущися же", "ode.2.394.irmos": "видите видите", "ode.3.422.irmos": "утверди", "beatitudes.30": "преестественному", "refrain.apostles": "стии апсли", "synaxarion": "умиления"} {
		if !strings.HasPrefix(seen["tp.w5_thu.great."+k], start) {
			t.Error(k)
		}
	}
}
