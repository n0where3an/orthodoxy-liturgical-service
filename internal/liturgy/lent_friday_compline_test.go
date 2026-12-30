package liturgy

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
)

// Friday evenings of Great Lent (Типикон, гл. 49): great compline without the
// bows, the canon for the departed of the tone, «Со святыми упокой», the
// short dismissal; the coming Sunday's saint; the 1st week St Theodore's
// hymns, the 5th small compline, the 6th the Triodion's canon of Lazarus.
func TestLentFridayCompline(t *testing.T) {
	g := lentenCorpusGenerator(t)
	for _, c := range []struct {
		date             calendar.JDate
		rule             string
		slots            map[string]string // slot → prefix of its refs; "" — none
		inText, notInTxt []string
	}{
		{calendar.MustJDate(2026, time.February, 15), "compline.lent.theodore_eve", map[string]string{
			"troparia_1":  "me.02.17.troparion.1,common.glory_now,ch.theotokion.dismissal.2.sat",
			"canon":       "ch.canon.ode.1,oc.4.sat.matins.canon.2.ode.1.irmos,ch.canon.refrain.departed",
			"kontakion":   "tp.sat_lent1.kontakion",
			"moved_saint": "ch.canon.ode.1,me.02.16.compline.refrain,me.02.16.matins.canon.1.ode.1.troparion.1",
		}, []string{"ch.lit.it_is_truly_meet"}, []string{"ch.gcompline.ephrem.1", "ch.gcompline.lord_of_hosts", "ch.gcompline.prayer.enemies"}},
		{calendar.MustJDate(2026, time.March, 8), "compline.lent.friday", map[string]string{
			"troparia_1":  "ch.troparion.day.sat,common.glory,ch.troparion.day.sat.2,common.and_now,tp.sat_lent2.matins.troparion.theotokion",
			"kontakion":   "ch.kontakion.with_the_saints",
			"moved_saint": "", // the Forty Martyrs on the Sunday: their polyeleos
		}, []string{"ch.lit.it_is_truly_meet"}, []string{"ch.gcompline.ephrem.1", "ch.gcompline.lord_of_hosts"}},
		{calendar.MustJDate(2026, time.March, 15), "compline.lent.akathist_eve", map[string]string{
			"canon":       "ch.canon.ode.1,oc.8.sat.matins.canon.2.ode.1.irmos",
			"moved_saint": "", // the 5th Sunday's saint on Tuesday evening (lent_menaion_compline.go)
			"troparia":    "ch.troparion.day.sat",
		}, nil, []string{"ch.gcompline.ephrem.1"}},
		{calendar.MustJDate(2026, time.March, 22), "compline.lent.lazarus_eve", map[string]string{
			"troparia_1": "tp.lazarus.troparion",
			"canon":      "ch.canon.ode.1,tp.lazarus.compline.canon.ode.1.irmos,common.glory_to_thee_our_god,tp.lazarus.compline.canon.ode.1.troparion.1",
			"truly_meet": "tp.lazarus.compline.canon.ode.9.irmos",
			"kontakion":  "tp.lazarus.kontakion",
		}, nil, []string{"ch.lit.it_is_truly_meet", "ch.gcompline.lord_of_hosts"}},
	} {
		var b bytes.Buffer
		p, err := g.Generate(context.Background(), Request{Date: c.date, Service: "compline", Params: Params{Priest: true}, Mode: "kliros", Lang: "cu"}, &b)
		if err != nil {
			t.Errorf("%v: %v", c.date, err)
			continue
		}
		if p.Rule != c.rule {
			t.Errorf("%v: rule %s, want %s", c.date, p.Rule, c.rule)
		}
		for slot, want := range c.slots {
			got := refs(p.Slots[slot])
			if want == "" && got != "" || !strings.HasPrefix(got, want) {
				t.Errorf("%v %s: %.300s, want %s…", c.date, slot, got, want)
			}
		}
		all := planRefs(t, p)
		for _, r := range c.inText {
			if !strings.Contains(all, r) {
				t.Errorf("%v: no %s", c.date, r)
			}
		}
		for _, r := range c.notInTxt {
			if strings.Contains(all, r) {
				t.Errorf("%v: %s", c.date, r)
			}
		}
	}
	// The forefeast of the Annunciation on the Akathist Saturday: its four-ode
	// canons at Friday evening's compline.
	var b bytes.Buffer
	p, err := g.Generate(context.Background(), Request{Date: calendar.MustJDate(2041, time.March, 24), Service: "compline", Params: Params{Priest: true}, Mode: "kliros", Lang: "cu"}, &b)
	if err != nil {
		t.Fatal(err)
	}
	if got := refs(p.Slots["four_ode"]); p.Rule != "compline.lent.akathist_eve" || !strings.Contains(got, "tp.sat_akathist.canon.1.ode.6.irmos") {
		t.Errorf("2041-03-24: rule %s, four_ode %.200s", p.Rule, got)
	}
}

// planRefs: the units of the expanded plan, comma-separated.
func planRefs(t *testing.T, p *Plan) string {
	t.Helper()
	name := p.Template
	if name == "" {
		name = p.Service
	}
	tpl, err := LoadTemplate(dataDir(), name)
	if err != nil {
		t.Fatal(err)
	}
	lang, err := LoadLang(dataDir(), "cu")
	if err != nil {
		t.Fatal(err)
	}
	texts := map[string]corpus.Text{}
	for _, ref := range tpl.Refs() {
		texts[ref] = corpus.Text{UnitID: ref, Body: ref}
	}
	for _, items := range p.Slots {
		for _, it := range items {
			texts[it.Ref] = corpus.Text{UnitID: it.Ref, Body: it.Ref}
		}
	}
	nodes, err := Expand(tpl, p, texts, lang)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, n := range nodes {
		if n.UnitID != "" {
			out = append(out, n.UnitID)
		} else {
			out = append(out, "#"+n.ID) // a rubric, a heading
		}
	}
	return strings.Join(out, ",")
}
