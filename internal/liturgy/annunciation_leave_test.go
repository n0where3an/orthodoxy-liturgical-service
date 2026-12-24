package liturgy

import (
	"strings"
	"testing"
	"time"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

func TestAnnunciationLeave(t *testing.T) {
	const arT, arK, fT, fK = "me.03.26.troparion.1", "me.03.26.kontakion.1", "me.03.25.troparion.1", "me.03.25.kontakion.1"
	for _, c := range []struct {
		id        string
		offset    int
		archangel bool
	}{{"lent3", -28, false}, {"lent4", -21, true}, {"lent5", -14, true}} {
		t.Run(c.id, func(t *testing.T) {
			var d calendar.JDate
			for y := 1900; ; y++ {
				if d = calendar.MustJDate(y, time.March, 26); calendar.NewDayContext(d).PaschaOffset == c.offset {
					break
				}
				if y > 2500 {
					t.Skip("26 March never falls there")
				}
			}
			oc, tp := "oc."+itoa(calendar.NewDayContext(d).Tone)+".sun.", "tp."+c.id+"."
			corpus := triodionCorpus(d, c.id, true)
			corpus.ids = append(corpus.ids, arT, arK, fT, fK)
			p, err := planLiturgy(t, corpus, d)
			if err != nil {
				t.Fatal(err)
			}
			want := strings.Join([]string{oc + "troparion", fT, arT, oc + "kontakion", "common.glory", arK, "common.and_now", fK}, ",")
			if !c.archangel {
				want = strings.Join([]string{oc + "troparion", tp + "troparion", fT, "common.glory", tp + "kontakion", "common.and_now", fK}, ",")
			}
			check(t, p, map[string]string{"troparia": want})
			for i, h := range []string{"first_hour", "third_hour", "sixth_hour", "ninth_hour"} {
				trop, kon := fT, fK
				if !c.archangel && i == 0 {
					trop = tp + "troparion"
				}
				if !c.archangel && i%2 == 0 {
					kon = tp + "kontakion"
				}
				check(t, planHour(t, corpus, d, h), map[string]string{"troparion_first": oc + "troparion", "troparion": trop, "kontakion": kon})
			}
			f := Facts{Day: calendar.NewDayContext(d), TriodionDay: c.id,
				Menaion:   map[string][]string{"troparion": {arT}, "kontakion": {arK}},
				Octoechos: map[string][]string{"troparion": {"res"}}}
			glory := arT
			if !c.archangel {
				glory = "cross"
			}
			if !annunciationLeave(f) {
				t.Fatal("not the leave-taking")
			}
			items, err := annunciationLeaveMatins(f, "cross")
			if got := refs(items); err != nil || got != "resx2,common.glory,"+glory+",common.and_now,"+fT {
				t.Errorf("matins: %s, %v", got, err)
			}
		})
	}
	if annunciationLeave(Facts{Day: calendar.NewDayContext(calendar.MustJDate(2001, time.March, 26)), TriodionDay: "palm"}) {
		t.Error("Palm Sunday has no leave-taking")
	}
}
