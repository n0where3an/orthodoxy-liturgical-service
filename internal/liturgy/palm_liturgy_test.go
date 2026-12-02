package liturgy

import (
	"fmt"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

func TestPalmSunday(t *testing.T) {
	d := calendar.Pascha(2027).AddDays(-7)
	tp := "tp.palm."
	c := sundayCorpus(d, nil)
	c.ids = append(c.ids, tp+"troparion", tp+"troparion.2", tp+"kontakion", tp+"lit.entrance", tp+"lit.zadostoinik",
		tp+"lit.kinonik", tp+"lit.prokeimenon", tp+"lit.prokeimenon.verse", tp+"lit.alleluia.verse.1", tp+"lit.alleluia.verse.2")
	c.tones[tp+"lit.prokeimenon"], c.tones[tp+"lit.alleluia.verse.1"] = 4, 1
	for a, n := range map[int]int{1: 10, 2: 10, 3: 8} {
		for k := 1; k <= n; k++ {
			c.ids = append(c.ids, fmt.Sprintf("%slit.antiphon.%d.%d", tp, a, k))
		}
	}
	t.Run("liturgy", func(t *testing.T) {
		p, err := planLiturgy(t, c, d)
		if err != nil {
			t.Fatal(err)
		}
		if p.Rule != "liturgy.triodion.palm" || len(p.Slots["basil"]) > 0 {
			t.Fatalf("rule %s, basil %v", p.Rule, p.Slots["basil"])
		}
		check(t, p, map[string]string{
			"entrance":   tp + "lit.entrance",
			"troparia":   tp + "troparion,common.glory," + tp + "troparion.2,common.and_now," + tp + "kontakion",
			"prokeimena": "lit.prokeimenon.tone.4," + strings.Repeat(tp+"lit.prokeimenon,", 2) + tp + "lit.prokeimenon.verse," + strings.Repeat(tp+"lit.prokeimenon,", 2) + tp + "lit.prokeimenon",
			"alleluia": "lit.alleluia.tone.1,common.alleluia.thrice," + tp + "lit.alleluia.verse.1,common.alleluia.thrice," +
				tp + "lit.alleluia.verse.2,common.alleluia.thrice",
			"apostles":   "lit.wisdom,lect.ap.42.0.announce,lit.let_us_attend,lect.ap.42.0",
			"gospels":    "lect.gos.42.0.announce,sl.lit.glory_to_thee_o_lord,lit.let_us_attend,lect.gos.42.0",
			"truly_meet": tp + "lit.zadostoinik",
			"kinonik":    tp + "lit.kinonik,common.alleluia.thrice",
		})
		for a, n := range map[string]int{"antiphon_1": 10, "antiphon_2": 10, "antiphon_3": 8} {
			if got := len(p.Slots[a]); got != n || !strings.HasPrefix(refs(p.Slots[a]), tp+"lit.antiphon.") {
				t.Errorf("%s: %s", a, refs(p.Slots[a]))
			}
		}
	})
	t.Run("hours", func(t *testing.T) {
		p := planHour(t, c, d, "third_hour")
		check(t, p, map[string]string{
			"troparion_first": tp + "troparion",
			"troparion":       tp + "troparion.2",
			"kontakion":       tp + "kontakion",
		})
	})
}
