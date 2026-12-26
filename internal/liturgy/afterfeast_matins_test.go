package liturgy

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

// afterfeastCorpus: 8 August, the afterfeast of the Transfiguration, as the
// Menaion gives it (the feast's canon and the saint's, the feast's sessional
// hymns and aposticha), with the feast day (6 August).
func afterfeastCorpus(saintTroparion bool) mapCorpus {
	me, fe := "me.08.08.", "me.08.06."
	ids := []string{me + "kontakion.1", me + "matins.k_sedalen.1.1", me + "matins.k_sedalen.2.1",
		me + "matins.sedalen.1", me + "matins.sedalen.glory", me + "matins.exapostilarion.1",
		me + "matins.aposticha.sticheron.1", me + "matins.aposticha.verse.2", me + "matins.aposticha.sticheron.2",
		me + "matins.aposticha.verse.3", me + "matins.aposticha.sticheron.3", me + "matins.aposticha.glory_now",
		fe + "troparion.1", fe + "kontakion.1", fe + "matins.ikos.1", fe + "matins.exapostilarion.1"}
	if saintTroparion {
		ids = append(ids, me+"troparion.1")
	}
	for _, o := range odeOrder {
		ids = append(ids, fmt.Sprintf("%smatins.canon.1.ode.%d.irmos", fe, o))
		b := fmt.Sprintf("%smatins.canon.1.ode.%d.", me, o)
		ids = append(ids, b+"irmos", b+"troparion.1", b+"troparion.2", b+"troparion.3")
		if o != 1 { // the saint's canon from the 3rd ode
			b = fmt.Sprintf("%smatins.canon.2.ode.%d.", me, o)
			ids = append(ids, b+"irmos", b+"troparion.1", b+"troparion.2", b+"theotokion")
		}
	}
	return mapCorpus{ids: ids, tones: map[string]int{me + "troparion.1": 1, fe + "troparion.1": 7}}
}

func TestAfterfeastMatinsPlan(t *testing.T) {
	d := calendar.MustJDate(2026, time.August, 8)
	if wd := d.Weekday(); wd == time.Saturday || wd == time.Sunday {
		t.Fatalf("test date: %v", wd)
	}
	me, fe := "me.08.08.", "me.08.06."
	plan, err := planMatins(t, afterfeastCorpus(true), d)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Rule != "matins.afterfeast" {
		t.Fatalf("rule %s", plan.Rule)
	}
	want := map[string]string{
		"troparia":      fe + "troparion.1x2,common.glory," + me + "troparion.1,common.and_now," + fe + "troparion.1",
		"sedalny_1":     me + "matins.k_sedalen.1.1,common.glory_now," + me + "matins.k_sedalen.1.1",
		"sedalen":       me + "kontakion.1," + me + "matins.sedalen.1,common.glory_now," + me + "matins.sedalen.glory",
		"kontakion":     fe + "kontakion.1," + fe + "matins.ikos.1",
		"exapostilaria": me + "matins.exapostilarion.1,common.glory_now," + fe + "matins.exapostilarion.1",
		"aposticha": me + "matins.aposticha.sticheron.1," + me + "matins.aposticha.verse.2," + me + "matins.aposticha.sticheron.2," +
			me + "matins.aposticha.verse.3," + me + "matins.aposticha.sticheron.3,common.glory_now," + me + "matins.aposticha.glory_now",
		"end_troparia": me + "troparion.1,common.glory_now," + fe + "troparion.1",
	}
	for slot, w := range want {
		if got := refs(plan.Slots[slot]); got != w {
			t.Errorf("%s:\n got %s\nwant %s", slot, got, w)
		}
	}
	// The 3rd ode: the feast's canon with its irmos on 8, the saint's on 4,
	// no Octoechos; the katavasia — the irmos of the feast's canon.
	c := strings.Split(refs(plan.Slots["canon_1_3"]), ",")
	odeThree := strings.Join(c[indexOf(c, "ch.canon.ode.3"):], ",")
	wantThree := "ch.canon.ode.3," + me + "matins.canon.1.ode.3.irmos," +
		strings.Repeat(me+"matins.canon.1.ode.3.troparion.1,"+me+"matins.canon.1.ode.3.troparion.2,"+me+"matins.canon.1.ode.3.troparion.3,", 2) +
		me + "matins.canon.1.ode.3.troparion.1," +
		me + "matins.canon.2.ode.3.troparion.1," + me + "matins.canon.2.ode.3.troparion.2," + me + "matins.canon.2.ode.3.troparion.1," +
		me + "matins.canon.2.ode.3.theotokion,ch.canon.katavasia," + fe + "matins.canon.1.ode.3.irmos"
	if odeThree != wantThree {
		t.Errorf("ode 3:\n got %s\nwant %s", odeThree, wantThree)
	}
	if strings.Contains(refs(plan.Slots["canon_1_3"]), "oc.") {
		t.Error("the Octoechos canon in the afterfeast")
	}

	// The saint without a troparion: the feast's thrice.
	if plan, err = planMatins(t, afterfeastCorpus(false), d); err != nil {
		t.Fatal(err)
	}
	if got := refs(plan.Slots["troparia"]); got != fe+"troparion.1x3" {
		t.Errorf("troparia without the saint's: %s", got)
	}
}

func indexOf(l []string, s string) int {
	for i, x := range l {
		if x == s {
			return i
		}
	}
	return len(l)
}

// «Слава» the saint's, «И ныне» the feast's sticheron, not a theotokion.
func TestApostichaNowOfFeast(t *testing.T) {
	d := calendar.MustJDate(2026, time.September, 16)
	me := "me.09.16."
	f := Facts{Day: calendar.NewDayContext(d), Menaion: map[string][]string{
		"matins.aposticha.sticheron": {me + "matins.aposticha.sticheron.1"},
		"matins.aposticha.glory":     {me + "matins.aposticha.glory"},
		"matins.aposticha.now":       {me + "matins.aposticha.now"},
	}}
	items, err := matinsAposticha(f)
	if err != nil {
		t.Fatal(err)
	}
	want := me + "matins.aposticha.sticheron.1,common.glory," + me + "matins.aposticha.glory,common.and_now," + me + "matins.aposticha.now"
	if got := refs(items); got != want {
		t.Errorf("got %s\nwant %s", got, want)
	}
}

// A Saturday of the afterfeast (8 August 2027): the afterfeast's order with
// the Saturday's kathismata 16 and 17, no sessional hymns of a third.
func TestAfterfeastMatinsSaturday(t *testing.T) {
	d := calendar.MustJDate(2027, time.August, 8)
	if d.Weekday() != time.Saturday {
		t.Fatalf("test date: %v", d.Weekday())
	}
	plan, err := planMatins(t, afterfeastCorpus(true), d)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Rule != "matins.afterfeast" {
		t.Fatalf("rule %s", plan.Rule)
	}
	for slot, w := range map[string]string{
		"kathisma_1": "ps.kathisma.16.1,ps.kathisma.16.2,ps.kathisma.16.3",
		"kathisma_2": "ps.kathisma.17.1,ps.kathisma.17.2,ps.kathisma.17.3",
		"kathisma_3": "",
		"sedalny_3":  "",
		"sedalny_1":  "me.08.08.matins.k_sedalen.1.1,common.glory_now,me.08.08.matins.k_sedalen.1.1",
	} {
		if got := refs(plan.Slots[slot]); got != w {
			t.Errorf("%s: %s, want %s", slot, got, w)
		}
	}
}

// afterfeastAppendedCorpus: 9 January, the afterfeast of the Theophany with
// the vigil of St Philip of Moscow, whose service the Menaion prints after
// the day's (the service "09a"); the day's own saint (St Polyeuctus) has a
// canon of his own. The Theophany's troparion is its third (after those
// of the Royal Hours).
func afterfeastAppendedCorpus() mapCorpus {
	me, ap, fe := "me.01.09.", "me.01.09a.", "me.01.06."
	ids := []string{me + "troparion.1", me + "kontakion.1",
		me + "gvespers.paremia.1", me + "gvespers.paremia.2", me + "gvespers.paremia.3", me + "gvespers.litiya.sticheron.1",
		ap + "matins.troparion.1", ap + "matins.kontakion.1", ap + "matins.ikos.1",
		ap + "matins.k_sedalen.1.1", ap + "matins.k_sedalen.1.theotokion", ap + "matins.k_sedalen.2.1",
		ap + "matins.k_sedalen.2.theotokion", ap + "matins.k_sedalen.p.1", ap + "matins.k_sedalen.p.theotokion",
		ap + "matins.prokeimenon", ap + "matins.prokeimenon.verse", ap + "matins.gospel", ap + "matins.ps50.sticheron",
		ap + "matins.sedalen.1", ap + "matins.sedalen.glory", ap + "matins.exapostilarion.1", ap + "matins.exapostilarion.2",
		ap + "matins.praises.sticheron.1", ap + "matins.praises.sticheron.2", ap + "matins.praises.sticheron.3",
		ap + "matins.praises.sticheron.4", ap + "matins.praises.glory",
		fe + "troparion.3", fe + "kontakion.1", fe + "matins.ikos.1", fe + "matins.exapostilarion.1",
		fe + "matins.praises.now"}
	for _, o := range odeOrder {
		ids = append(ids, fmt.Sprintf("%smatins.canon.1.ode.%d.irmos", fe, o))
		for _, b := range []string{me + "matins.canon.1", me + "matins.canon.2", ap + "matins.canon.1"} {
			b = fmt.Sprintf("%s.ode.%d.", b, o)
			ids = append(ids, b+"irmos", b+"troparion.1", b+"troparion.2")
		}
	}
	return mapCorpus{ids: ids, tones: map[string]int{me + "troparion.1": 4, ap + "matins.troparion.1": 3,
		fe + "troparion.3": 1, ap + "matins.prokeimenon": 4}}
}

func TestAfterfeastAppendedVigilMatins(t *testing.T) {
	d := calendar.MustJDate(2026, time.January, 9)
	if wd := d.Weekday(); wd == time.Saturday || wd == time.Sunday {
		t.Fatalf("test date: %v", wd)
	}
	me, ap, fe := "me.01.09.", "me.01.09a.", "me.01.06."
	plan, err := planMatins(t, afterfeastAppendedCorpus(), d)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Rule != "matins.afterfeast.appended_vigil" {
		t.Fatalf("rule %s", plan.Rule)
	}
	want := map[string]string{
		"troparia":  fe + "troparion.3x2,common.glory," + ap + "matins.troparion.1,common.and_now," + fe + "troparion.3",
		"sedalny_1": ap + "matins.k_sedalen.1.1,common.glory_now," + ap + "matins.k_sedalen.1.theotokion",
		"sedalny_p": ap + "matins.k_sedalen.p.1,common.glory_now," + ap + "matins.k_sedalen.p.theotokion",
		"sedalen": fe + "kontakion.1," + fe + "matins.ikos.1," + ap + "matins.sedalen.1,common.glory_now," +
			ap + "matins.sedalen.glory",
		"kontakion":       ap + "matins.kontakion.1," + ap + "matins.ikos.1",
		"exapostilaria":   ap + "matins.exapostilarion.1,common.glory_now," + ap + "matins.exapostilarion.2",
		"end_troparia":    ap + "matins.troparion.1,common.glory_now," + fe + "troparion.3",
		"plain_beginning": "",
	}
	for slot, w := range want {
		if got := refs(plan.Slots[slot]); got != w {
			t.Errorf("%s:\n got %s\nwant %s", slot, got, w)
		}
	}
	gospel := refs(plan.Slots["gospel"])
	if !strings.Contains(gospel, ap+"matins.gospel") {
		t.Errorf("gospel: %s", gospel)
	}
	praises := refs(plan.Slots["praises"])
	if !strings.HasSuffix(praises, "common.glory,"+ap+"matins.praises.glory,common.and_now,"+fe+"matins.praises.now") {
		t.Errorf("praises: %s", praises)
	}
	// The feast's canon with its irmos, the saint's (the appended service's);
	// not the canon of the day's other saint.
	canon := refs(plan.Slots["canon_1_3"])
	for _, id := range []string{me + "matins.canon.1.ode.1.irmos", me + "matins.canon.1.ode.1.troparion.1",
		ap + "matins.canon.1.ode.1.troparion.1"} {
		if !strings.Contains(canon, id) {
			t.Errorf("canon_1_3: no %s in %s", id, canon)
		}
	}
	if strings.Contains(canon, me+"matins.canon.2.") || strings.Contains(canon, ap+"matins.canon.1.ode.1.irmos") {
		t.Errorf("canon_1_3: %s", canon)
	}
}
