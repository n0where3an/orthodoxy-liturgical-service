package liturgy

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/orthlib"
)

func TestRenewalSunday(t *testing.T) {
	d := calendar.MustJDate(2027, time.September, 13)
	c := sundayMatinsCorpus(d, nil, nil)
	path := "../../var/orthlib/mineya/sep/sep/Сентябрь/13.hip"
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Skip("local Menaion unavailable")
	}
	us, err := orthlib.ParseMenaionDay(path, 9, "13")
	if err != nil {
		t.Fatal(err)
	}
	available := map[string]bool{}
	for _, u := range us {
		c.ids = append(c.ids, u.ID)
		available[u.ID] = u.Body != ""
	}
	v, err := planVespers(t, c, d)
	if err != nil {
		t.Fatal(err)
	}
	m := planSundayMatins(t, c, d)
	if v.Rule != "vespers.sunday.renewal" || m.Rule != "matins.sunday.renewal" {
		t.Fatalf("rules %s, %s", v.Rule, m.Rule)
	}
	for _, p := range []*Plan{v, m} {
		for slot, items := range p.Slots {
			for _, item := range items {
				if strings.HasPrefix(item.Ref, "me.09.13.") && !available[item.Ref] {
					t.Errorf("%s missing %s", slot, item.Ref)
				}
			}
		}
	}
	lic := refs(v.Slots["lord_i_call"])
	if strings.Count(lic, "sun.gvespers.lic.sticheron") != 4 || strings.Count(lic, "renewal.lic.") != 3 || strings.Count(lic, "aposticha.sticheron") != 3 || strings.Count(refs(v.Slots["paremias"]), "lit.wisdom") != 3 {
		t.Error("wrong stichera or readings")
	}
	check(t, v, map[string]string{"troparia": "ch.theotokos_rejoice,ch.theotokos_rejoice,me.09.13.troparion.1"})
	check(t, m, map[string]string{"troparia": "oc.5.sun.troparionx2,common.glory,me.09.13.troparion.1,common.and_now,me.09.13.renewal.troparion"})
	canon := refs(m.Slots["canon_1_3"])
	if !strings.Contains(canon, "me.09.13.matins.canon.2.") || strings.Contains(canon, "me.09.13.matins.canon.3.") {
		t.Errorf("wrong canons %s", canon)
	}
	if !strings.Contains(refs(m.Slots["praises"]), "renewal.verse.2,me.09.13.matins.praises.now,common.glory,oc.eothinon.") {
		t.Error("missing Renewal praises")
	}
}
