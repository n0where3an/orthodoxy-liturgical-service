package liturgy

import (
	"fmt"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/orthlib"
)

func TestPaschalSundays(t *testing.T) {
	rules := mustRules(t)
	feasts := mustFeasts(t)
	var ids []string
	if root := os.Getenv("ORTHLIB_EXTRACTED"); root != "" {
		units, w, err := orthlib.ImportPascha(root)
		if err != nil || len(w) > 0 {
			t.Fatal(err, w)
		}
		for _, u := range units {
			ids = append(ids, u.ID)
		}
	}
	for _, tc := range []struct {
		offset       int
		name, gospel string
	}{
		{14, "myrrh", "mk.71"}, {21, "paralytic", "lk.112"}, {28, "samaritan", "jn.63"}, {35, "blind", "jn.64"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := calendar.Pascha(2027).AddDays(tc.offset)
			c := sundayMatinsCorpus(d, nil, nil)
			c.ids = append(c.ids, midnightCorpus(d).ids...)
			c.ids = append(c.ids, complineCorpus(d).ids...)
			prefix := paschal + tc.name + "."
			c.ids = append(c.ids, ids...)
			if len(ids) == 0 {
				for _, k := range strings.Fields("title litiya.glory litiya.now lic.1 lic.2 lic.glory aposticha.glory joseph women kontakion ikos sedalen light light.now praise.glory prok verse alleluia.1 alleluia.2") {
					c.ids = append(c.ids, prefix+k)
				}
				for _, o := range odeOrder {
					b := fmt.Sprintf("%sode.%d.", prefix, o)
					for i := 1; i <= 8; i++ {
						c.ids = append(c.ids, b+"troparion."+itoa(i))
					}
					c.ids = append(c.ids, b+"katavasia")
				}
			}
			for _, o := range odeOrder {
				for i := 1; i <= 10; i++ {
					c.ids = append(c.ids, fmt.Sprintf("ir.ode.%d.sunday.%d", o, i))
				}
			}
			g := Generator{DataDir: dataDir(), Planner: &Planner{Rules: rules, Feasts: feasts, Menaion: c}, Texts: fakeCorpus{}}
			for _, svc := range strings.Fields("vespers compline midnight_office matins first_hour third_hour sixth_hour ninth_hour typika liturgy") {
				for _, full := range []bool{false, true} {
					p, err := g.Generate(t.Context(), Request{Date: d, Service: svc, Lang: "cu", Mode: "kliros", Params: Params{Priest: true, Typikon: full}}, io.Discard)
					if err != nil {
						t.Fatalf("%s typikon=%v: %v", svc, full, err)
					}
					if !strings.HasPrefix(p.Rule, "paschal_sundays.") {
						t.Fatal(p.Rule)
					}
					has := func(slot, key string, want bool) {
						t.Helper()
						if got := refs(p.Slots[slot]); strings.Contains(got, key) != want {
							t.Errorf("%s %s: %s presence %v in %s", svc, slot, key, want, got)
						}
					}
					switch svc {
					case "vespers":
						has("lord_i_call", prefix+"lic.1", true)
						has("lord_i_call", paschal+"midfeast.lic.3", tc.offset == 28)
						has("aposticha", prefix+"aposticha.glory", true)
					case "matins":
						has("gospel", "lect.zach."+tc.gospel, true)
						has("canon_1_3", "ir.ode.3.sunday.10", full)
						has("canon_7_8", paschal+"midfeast.ode.8.", tc.offset == 28)
						has("canon_9", prefix+"ode.9.katavasia", tc.offset == 35)
						has("kontakion", prefix+"ikos", true)
					case "liturgy", "typika":
						slot := "beatitudes"
						if svc == "liturgy" {
							slot = "antiphon_3"
							has("troparia", prefix+"kontakion", true)
						}
						has(slot, prefix+"ode.6.", tc.offset != 28)
						has(slot, paschal+"midfeast.ode.6.", tc.offset == 28)
					case "first_hour", "third_hour", "sixth_hour", "ninth_hour":
						has("troparion_first", fmt.Sprintf("oc.%d.sun.troparion", tc.offset/7), true)
						has("kontakion", prefix+"kontakion", tc.offset != 28 || svc == "first_hour" || svc == "sixth_hour")
					}
				}
			}
		})
	}
}
