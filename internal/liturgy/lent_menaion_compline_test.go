package liturgy

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/orthlib"
)

// The Menaion's services at the complines of Lent 2026 (Pascha 30 March
// O.S.), as the Богослужебные указания distribute them: the saints from
// Lazarus Saturday to Thomas Sunday from Monday evening of the 2nd week on,
// St Cassian on 28 February, the 4th week's Wednesday and Friday, the 5th
// week's Thursday, Saturday and Sunday, the Annunciation's forefeast and
// leave-taking (in Holy Week) on the 6th week; none at the cell compline
// before the Great Canon.
func TestLentMenaionCompline(t *testing.T) {
	g := lentMenaionGenerator(t)
	want := map[string]string{ // the day O.S. → the Menaion's day; "" — none
		"02.18": "03.22", "02.19": "03.23", "02.20": "03.27", "02.21": "03.28", "02.24": "03.29", "02.25": "03.30",
		"02.26": "03.31", "02.27": "04.01", "02.28": "02.29",
		"03.03": "04.02", "03.04": "04.03", "03.05": "03.05", "03.06": "04.04", "03.07": "03.07",
		"03.10": "03.13", "03.11": "03.15", "03.12": "03.16", "03.13": "", "03.14": "04.05",
		"03.17": "04.06", "03.18": "03.24", "03.19": "03.26", "03.20": "", "03.21": "",
	}
	for d, md := range want {
		var m, dd int
		fmt.Sscanf(d, "%d.%d", &m, &dd)
		date := calendar.MustJDate(2026, time.Month(m), dd)
		var b bytes.Buffer
		p, err := g.Generate(context.Background(), Request{Date: date, Service: "compline", Params: Params{Priest: true}, Mode: "kliros", Lang: "cu"}, &b)
		if err != nil {
			t.Errorf("%v: %v", date, err)
			continue
		}
		got := refs(p.Slots["moved_saint"]) + refs(p.Slots["saint_canon"])
		if md == "" {
			if got != "" {
				t.Errorf("%v (%s): moved_saint %.60s", date, p.Rule, got)
			}
			continue
		}
		if !strings.Contains(got, "me."+md+".matins.canon.") {
			t.Errorf("%v (%s): want me.%s, got %.80s", date, p.Rule, md, got)
		}
	}
}

// lentMenaionGenerator: the Lenten corpus with the Menaion of 18 February to
// 6 April (orthlib) and the Typikon's signs: none but the two polyeleos.
func lentMenaionGenerator(t *testing.T) Generator {
	g := lentenCorpusGenerator(t)
	// The Menaion of 18 February to 6 April.
	c := g.Planner.Menaion.(mapCorpus)
	c.ids = slices.Clone(c.ids)
	root := os.Getenv("ORTHLIB_EXTRACTED")
	for _, x := range []struct {
		m        int
		path     string
		from, to int
	}{{2, "feb/feb/Февраль", 18, 29}, {3, "mar/mar/Март", 1, 31}, {4, "apr/apr/Апрель", 1, 6}} {
		for d := x.from; d <= x.to; d++ {
			dd := fmt.Sprintf("%02d", d)
			us, err := orthlib.ParseMenaionDay(root+"/mineya/"+x.path+"/"+dd+".hip", x.m, dd)
			if err != nil {
				t.Fatal(err)
			}
			for _, u := range us {
				c.ids = append(c.ids, u.ID)
				c.tones[u.ID] = u.Tone
			}
		}
	}
	// The Typikon's signs: none but the two polyeleos.
	signs := map[string]string{}
	for k, v := range c.signs {
		signs[k] = v
	}
	for _, id := range c.ids {
		if strings.HasPrefix(id, "me.") && strings.HasSuffix(id, ".troparion.1") {
			md := id[3:8]
			if _, ok := signs["ty."+md+".sign.1"]; !ok {
				signs["ty."+md+".sign.1"] = "none"
			}
		}
	}
	signs["ty.02.24.sign.1"], signs["ty.03.09.sign.1"] = "polyeleos", "polyeleos"
	c.signs = signs
	pl := *g.Planner
	pl.Menaion = c
	g.Planner = &pl
	return g
}

// The full order of a saint's service at compline (Богослужебные указания,
// 3 марта 2026, after Сырников): with the canon of the Theotokos, both without
// irmoi, the molebnye refrains, «Слава» and «И ныне» the saint's; the
// sessional hymns after the 3rd ode, the kontakion after the 6th, the
// stichera after the 9th; on Sunday evening the saint's canon alone.
func TestComplineSaintCanon(t *testing.T) {
	g := lentMenaionGenerator(t)
	for _, c := range []struct {
		date     calendar.JDate
		rule     string
		slot     string
		prefix   string
		contains []string
	}{
		// Monday evening (dated Tuesday): St Basil of Ancyra (22 March).
		{calendar.MustJDate(2026, time.February, 18), "compline.great.lent.mon_wed", "saint_canon",
			"ch.canon.ode.1,sl.vespers.most_holy_theotokos_save_us,oc.", []string{
				",me.03.22.compline.refrain,me.03.22.matins.canon.1.ode.1.troparion.1,",
				",common.and_now,me.03.22.matins.canon.1.ode.1.theotokion,ch.canon.ode.3,",
				// A kontakion of the saint: the Theotokos's sessional hymn after the 3rd ode.
				",common.lord_have_mercyx3,me.03.22.matins.sedalen.1,common.glory_now,oc.",
				",common.lord_have_mercyx3,me.03.22.kontakion.1,ch.canon.ode.7,",
				",me.03.22.compline.refrain,me.03.22.vespers.lic.sticheron.1,",
				",common.glory,me.03.22.vespers.lic.sticheron.3,common.and_now,me.03.22.vespers.lic.theotokion",
			}},
		// Tuesday evening (dated Wednesday): the cross-theotokion.
		{calendar.MustJDate(2026, time.February, 19), "compline.great.lent.tue_thu", "saint_canon",
			"ch.canon.ode.1,sl.vespers.most_holy_theotokos_save_us,oc.", []string{
				",me.03.23.compline.refrain,me.03.23.matins.canon.1.ode.1.troparion.1,",
				",common.and_now,me.03.23.vespers.lic.cross_theotokion",
			}},
		// The polyeleos on Monday: small compline on Sunday evening, the saint alone.
		{calendar.MustJDate(2026, time.February, 24), "polyeleos.sunday_evening_compline", "moved_saint",
			"ch.canon.ode.1,me.03.29.compline.refrain,me.03.29.matins.canon.1.ode.1.troparion.1,", []string{
				",common.lord_have_mercyx3,me.03.29.matins.sedalen.1,common.glory_now,me.03.29.matins.sedalen.theotokion,ch.canon.ode.4,",
			}},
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
		got := refs(p.Slots[c.slot])
		if !strings.HasPrefix(got, c.prefix) {
			t.Errorf("%v %s: %.200s, want %s…", c.date, c.slot, got, c.prefix)
		}
		for _, w := range c.contains {
			if !strings.Contains(got, w) {
				t.Errorf("%v %s: no %s", c.date, c.slot, w)
			}
		}
		if strings.Contains(got, ".irmos") {
			t.Errorf("%v %s: irmoi read", c.date, c.slot)
		}
		if c.slot == "saint_canon" && len(p.Slots["canon"]) > 0 {
			t.Errorf("%v: the canon of the Theotokos also apart", c.date)
		}
	}
}

// The 24th to the 26th of March outside Holy Week (Типикон, гл. 48): the
// forefeast on the 4th Saturday, the Annunciation on the Sunday (its vigil
// the evening before), the leave-taking on Monday with the 26th's canons.
func TestLentComplineAnnunciationDays(t *testing.T) {
	g := lentMenaionGenerator(t)
	for _, c := range []struct {
		date  calendar.JDate
		rule  string
		slots map[string]string // slot → prefix of its refs
	}{
		{calendar.MustJDate(2030, time.March, 24), "compline.lent.friday.forefeast", map[string]string{
			"troparia_1": "me.03.24.troparion.1", "kontakion": "me.03.24.kontakion.1",
			"canon": "ch.canon.ode.1,oc.", "moved_saint": "",
		}},
		{calendar.MustJDate(2030, time.March, 25), "compline.lent.vigil", nil},
		{calendar.MustJDate(2030, time.March, 26), "compline.lent.annunciation_leave", map[string]string{
			"canon": "", "moved_saint": "ch.canon.ode.1,me.03.26.compline.refrain,me.03.26.matins.canon.",
		}},
	} {
		var b bytes.Buffer
		p, err := g.Generate(context.Background(), Request{Date: c.date, Service: "compline", Params: Params{Priest: true}, Mode: "kliros", Lang: "cu"}, &b)
		if c.slots == nil {
			if err == nil || !strings.Contains(err.Error(), c.rule) {
				t.Errorf("%v: %v, want unsupported (%s)", c.date, err, c.rule)
			}
			continue
		}
		if err != nil {
			t.Errorf("%v: %v", c.date, err)
			continue
		}
		if p.Rule != c.rule {
			t.Errorf("%v: rule %s, want %s", c.date, p.Rule, c.rule)
		}
		for slot, want := range c.slots {
			if got := refs(p.Slots[slot]); want == "" && got != "" || !strings.HasPrefix(got, want) {
				t.Errorf("%v %s: %.120s, want %q…", c.date, slot, got, want)
			}
		}
	}
}
