package liturgy

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

// A saint with the polyeleos or a vigil on a Sunday of the Pentecostarion
// (Типикон, 23 апреля, 4-я Маркова глава; 8 мая, 2-я; Богослужебные
// указания, 2 июня 2024).
func TestPaschalSaintSunday(t *testing.T) {
	for _, tc := range []struct {
		date   calendar.JDate
		litiya bool
		name   string
	}{
		{calendar.Pascha(2024).AddDays(28), true, "samaritan"},
		{calendar.Pascha(2027).AddDays(14), false, "myrrh"},
		{calendar.Pascha(2027).AddDays(21), true, "paralytic"},
	} {
		day := calendar.NewDayContext(tc.date)
		me := "me." + pad(int(day.Menaion.Month)) + "." + pad(day.Menaion.Day) + "."
		prefix := paschal + tc.name + "."
		c := paschalSaintCorpus(tc.date, tc.litiya)
		c.ids = append(c.ids, sundayMatinsCorpus(tc.date, nil, nil).ids...)
		c.ids = append(c.ids, complineCorpus(tc.date).ids...)
		for _, k := range strings.Fields("title litiya.glory litiya.now lic.1 lic.2 lic.3 lic.glory aposticha.glory joseph women kontakion ikos sedalen light praise.glory prok verse alleluia.1 alleluia.2") {
			c.ids = append(c.ids, prefix+k)
		}
		for _, o := range odeOrder {
			b := fmt.Sprintf("%sode.%d.", prefix, o)
			for i := 1; i <= 8; i++ {
				c.ids = append(c.ids, b+"troparion."+itoa(i))
			}
		}
		g := Generator{DataDir: dataDir(), Planner: &Planner{Rules: mustRules(t), Feasts: mustFeasts(t), Menaion: c}, Texts: fakeCorpus{}}
		for _, s := range strings.Fields("vespers matins first_hour third_hour liturgy compline") {
			for _, full := range []bool{false, true} {
				t.Run(fmt.Sprint(tc.name, s, full), func(t *testing.T) {
					p, e := g.Generate(t.Context(), Request{Date: tc.date, Service: s, Params: Params{Priest: true, Typikon: full}, Mode: "kliros", Lang: "cu"}, io.Discard)
					var ue *UnsupportedError
					if e != nil && !(s == "compline" && errors.As(e, &ue)) {
						t.Fatal(e)
					}
					if e != nil {
						return
					}
					if !strings.HasPrefix(p.Rule, "paschal_sunday_saint.") {
						t.Fatalf("rule %s", p.Rule)
					}
					has := func(slot, key string, want bool) {
						t.Helper()
						if got := refs(p.Slots[slot]); strings.Contains(got, key) != want {
							t.Errorf("%s: %s presence %v in %s", slot, key, want, got)
						}
					}
					switch s {
					case "vespers":
						has("lord_i_call", prefix+"lic.3", true)
						has("lord_i_call", me+"gvespers.lic.sticheron.3", true)
						has("lord_i_call", "midfeast", false)
						has("lord_i_call_glory_now", prefix+"lic.glory", true)
						has("paremias", me+"gvespers.paremia.3", true)
						has("litiya", me+"gvespers.litiya.sticheron.1", tc.litiya)
						has("litiya", prefix+"litiya.glory", true)
						has("aposticha", me+"gvespers.aposticha.glory", true)
						has("aposticha", prefix+"aposticha.glory", true)
						has("aposticha", "tc.pascha.sticheron.glory_now", false)
					case "matins":
						has("troparia", me+"troparion.1", true)
						has("troparia", prefix+"women", tc.name == "myrrh")
						has("magnification", me+"matins.magnification", true)
						has("sedalny_p", me+"matins.k_sedalen.p.1", true)
						has("canon_1_3", me+"matins.canon.1.ode.3.troparion.2", true)
						has("canon_1_3", prefix+"ode.3.troparion.1", true)
						has("canon_1_3", "midfeast", false)
						has("canon_9", "tc.pascha.ode.9.irmos", true)
						has("sedalen", me+"kontakion.1", true)
						has("sedalen", prefix+"sedalen", true)
						has("kontakion", prefix+"kontakion", true)
						has("magnificat", "common.more_honorable", false)
						has("exapostilaria", me+"matins.exapostilarion.1", true)
						has("praises", me+"matins.praises.sticheron.3", true)
						has("praises", me+"gvespers.aposticha.verse.3", true)
						has("praises", prefix+"praise.glory", true)
					case "first_hour":
						has("troparion", me+"troparion.1", true)
						has("kontakion", prefix+"kontakion", true)
					case "third_hour":
						has("kontakion", me+"kontakion.1", true)
					case "liturgy":
						has("antiphon_3", prefix+"ode.3.troparion.4", true)
						has("antiphon_3", me+"matins.canon.1.ode.6.troparion.2", true)
						has("troparia", me+"kontakion.1", true)
						has("prokeimena", me+"lit.prokeimenon", true)
						has("apostles", me+"lit.apostle", true)
						has("gospels", me+"lit.gospel", true)
						has("kinonik", me+"lit.kinonik", true)
						has("kinonik", "tc.pascha.kinonik", false)
					case "compline":
						has("transferred_saint", me, false)
					}
				})
			}
		}
	}
}
