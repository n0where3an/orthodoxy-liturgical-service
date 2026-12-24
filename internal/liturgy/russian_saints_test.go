package liturgy

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/orthlib"
)

func TestRussianSaints(t *testing.T) {
	root := os.Getenv("ORTHLIB_EXTRACTED")
	if root == "" {
		root = filepath.Join(dataDir(), "..", "var", "orthlib")
		if _, err := os.Stat(root); os.IsNotExist(err) {
			t.Skip("no local Menaion")
		}
	}
	u, err := orthlib.ImportRussianSaints(root)
	if err != nil {
		t.Fatal(err)
	}

	d := calendar.Pascha(2027).AddDays(63)
	c := sundayMatinsCorpus(d, nil, nil)
	for _, a := range u {
		c.ids = append(c.ids, a.ID)
	}
	c.ids = append(c.ids, midnightCorpus(d).ids...)
	c.ids = append(c.ids, complineCorpus(d).ids...)
	for _, o := range odeOrder {
		for i := 1; i <= 11; i++ {
			c.ids = append(c.ids, fmt.Sprintf("ir.ode.%d.sunday.%d", o, i))
		}
	}
	g := Generator{DataDir: dataDir(), Planner: &Planner{Rules: mustRules(t), Feasts: mustFeasts(t), Menaion: c}, Texts: fakeCorpus{}}
	for _, svc := range strings.Fields("vespers compline midnight_office matins first_hour third_hour sixth_hour ninth_hour typika liturgy") {
		for _, full := range []bool{false, true} {
			p, err := g.Generate(t.Context(), Request{Date: d, Service: svc, Lang: "cu", Mode: "kliros", Params: Params{Priest: true, Typikon: full}}, io.Discard)
			if err != nil {
				t.Errorf("%s %v", svc, err)
				continue
			}
			if !strings.HasPrefix(p.Rule, "russian_saints.") {
				t.Fatal(p.Rule)
			}
			check := func(slot, key string, n int) {
				t.Helper()
				if got := "," + refs(p.Slots[slot]) + ","; strings.Count(got, key) != n {
					t.Errorf("%s %s want %d %s in %s", svc, slot, n, key, got)
				}
			}
			switch svc {
			case "vespers":
				check("lord_i_call", "russian_saints.lic.", 6)
				check("paremias", "russian_saints.reading.", 6)
				check("litiya", "russian_saints.litiya", map[bool]int{true: 2}[full])
			case "matins":
				check("gospel", ",lect.zach.mk.70,", 1)
				check("canon_9", "russian_saints.ode.9.", 8)
				check("praises", "russian_saints.praise.", 4)
				check("magnification", "russian_saints.psalm.", map[bool]int{true: 24, false: 1}[full])
			case "first_hour", "sixth_hour":
				check("troparion", "russian_saints.troparion", 1)
				check("kontakion", "oc.1.sun.kontakion", 1)
			case "third_hour", "ninth_hour":
				check("troparion", "russian_saints.second", 1)
				check("kontakion", "russian_saints.kontakion", 1)
			case "liturgy", "typika":
				check("apostles", ",lect.ap.2.0,lect.ap.1.0,", 1)
				check("gospels", ",lect.gos.2.0,lect.zach.mt.10.beatitudes,", 1)
				slot := map[string]string{"liturgy": "antiphon_3", "typika": "beatitudes"}[svc]
				check(slot, "russian_saints.beatitude.", 4)
				check(slot, "oc.1.sun.lit.beatitudes.", 6)
			}
		}
	}
}
