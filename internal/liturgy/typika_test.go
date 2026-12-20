package liturgy

import (
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

func TestTypika(t *testing.T) {
	p := calendar.Pascha(2027)
	plan := func(off int, temple *Temple) *Plan {
		t.Helper()
		d := p.AddDays(off)
		pr := Params{Priest: true}
		ts := &Temples{}
		if temple != nil {
			ts.List, pr.Temple = []*Temple{temple}, temple.ID
		}
		pl, err := (&Planner{Rules: mustRules(t), Feasts: mustFeasts(t), Menaion: matinsCorpus(d, 1), Temples: ts}).Plan(t.Context(), d, "typika", pr)
		if err != nil {
			t.Fatalf("%d: %v", off, err)
		}
		return pl
	}
	const tail = ",common.glory,ch.kontakion.with_the_saints,common.and_now,"
	// A weekday of the preparatory weeks (Tuesday after the Publican).
	pl := plan(-68, nil)
	if pl.Rule != "typika.weekday" || pl.Template != "weekday_typika" {
		t.Fatalf("rule %s, template %s", pl.Rule, pl.Template)
	}
	check(t, pl, map[string]string{"kontakion": transfigurationKontakion + ",ch.kontakion.day.tue" + tail + "ch.kontakion.protection"})
	// Saturday: «И ныне» the martyrs'.
	check(t, plan(-64, nil), map[string]string{"kontakion": transfigurationKontakion + tail + "ch.kontakion.day.sat"})
	// A Lenten Thursday in a church of the Lord: the temple's first, the
	// day's (the apostles', St Nicholas's), the saint's.
	lord := &Temple{ID: "resurrection", Kind: TempleLord, Kontakion: "me.x.lord.kontakion"}
	pl = plan(-45, lord)
	if pl.Rule != "typika.lenten" {
		t.Fatalf("rule %s", pl.Rule)
	}
	k := refs(pl.Slots["kontakion"])
	if !strings.HasPrefix(k, "me.x.lord.kontakion,ch.kontakion.day.thu,ch.kontakion.day.thu.2,me.") || !strings.HasSuffix(k, "ch.kontakion.protection") {
		t.Errorf("Lord's temple kontakia = %s", k)
	}
	// A church of the Theotokos: its kontakion at «И ныне».
	theotokos := &Temple{ID: "dormition", Kind: TempleTheotokos, Kontakion: "me.x.theotokos.kontakion"}
	check(t, plan(-47, theotokos), map[string]string{"kontakion": transfigurationKontakion + ",ch.kontakion.day.tue" + tail + "me.x.theotokos.kontakion"})
	// Lent: «Помяни нас, Господи» to every verse; the cheesefare Wednesday reads them.
	if b := refs(plan(-47, nil).Slots["beatitudes"]); strings.Count(b, "ch.typika.remember_us.1") != 12 {
		t.Errorf("Lenten beatitudes = %s", b)
	}
	if b := refs(plan(-53, nil).Slots["beatitudes"]); strings.Count(b, "ch.typika.remember_us.1") != 1 {
		t.Errorf("cheesefare beatitudes = %s", b)
	}
	saint := &Temple{ID: "saint", Kind: TempleSaint, Kontakion: "me.x.saint.kontakion"}
	check(t, plan(-6, lord), map[string]string{"kontakion": "tp.great_mon.kontakion" + tail + "ch.kontakion.protection"})
	check(t, plan(-5, saint), map[string]string{"kontakion": "tp.great_tue.kontakion,me.x.saint.kontakion" + tail + "ch.kontakion.protection"})
	check(t, plan(-4, theotokos), map[string]string{"kontakion": "tp.great_wed.kontakion" + tail + "me.x.theotokos.kontakion"})
}
