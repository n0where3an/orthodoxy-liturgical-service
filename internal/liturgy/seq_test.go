package liturgy

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
	"gopkg.in/yaml.v3"
)

func seqSlot(t *testing.T, src string) SlotSelector {
	t.Helper()
	var sel SlotSelector
	if err := yaml.Unmarshal([]byte(src), &sel); err != nil {
		t.Fatal(err)
	}
	day, err := dayEnv()
	if err != nil {
		t.Fatal(err)
	}
	env, err := seqEnv(day)
	if err != nil {
		t.Fatal(err)
	}
	if err := sel.compileSeq(env); err != nil {
		t.Fatal(err)
	}
	return sel
}

// brightDay: the facts of Bright Week day off (0 Pascha).
func brightDay(off int) Facts {
	return Facts{Day: calendar.NewDayContext(calendar.Pascha(2026).AddDays(off))}
}

func TestSeqItems(t *testing.T) {
	sel := seqSlot(t, `
let: {n: "pascha_offset == 5 ? 3 : 2"}
cases:
  - when: pascha_offset == 6
    seq:
      - ref: thomas
  - seq:
      - choir: a.${pascha_offset}
        repeat: "${n}"
      - when: pascha_offset == 5
        reader: spring
      - each: {var: x, index: i, in: "fill(ids('s.', ints(1, n)), 4)"}
        seq:
          - priest: ${x}.${i}
      - each: {var: v, in: "last(['v1', 'v2', 'v3'], 2)"}
        seq:
          - litanist: ${v}
`)
	tests := []struct {
		day  int
		want []SlotItem
	}{
		{1, []SlotItem{
			{Ref: "a.1", Performer: Choir, Repeat: 2},
			priest("s.1.1"), priest("s.1.2"), priest("s.2.3"), priest("s.2.4"),
			litanist("v2"), litanist("v3"),
		}},
		{5, []SlotItem{
			{Ref: "a.5", Performer: Choir, Repeat: 3}, reader("spring"),
			priest("s.1.1"), priest("s.1.2"), priest("s.2.3"), priest("s.3.4"),
			litanist("v2"), litanist("v3"),
		}},
		{6, []SlotItem{{Ref: "thomas"}}},
	}
	for _, tt := range tests {
		got, err := sel.resolveSeq(brightDay(tt.day), "matins", nil)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("day %d:\n got %v\nwant %v", tt.day, got, tt.want)
		}
	}
}

// No case holds, or every item is skipped: the slot is empty (nil, as the
// Go handlers returned).
func TestSeqEmpty(t *testing.T) {
	for _, src := range []string{
		"cases: [{when: pascha_offset == 0, seq: [{choir: a}]}]",
		"seq: [{when: pascha_offset == 0, choir: a}]",
	} {
		got, err := seqSlot(t, src).resolveSeq(brightDay(3), "matins", nil)
		if err != nil || got != nil {
			t.Errorf("%s: %v, %v; want nil", src, got, err)
		}
	}
}

func TestSeqService(t *testing.T) {
	got, err := seqSlot(t, "seq: [{ref: 'ch.${service}.title'}]").resolveSeq(brightDay(0), "compline", nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := []SlotItem{{Ref: "ch.compline.title"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// Mistakes in a slot are found when the rules are loaded.
func TestSeqCompileErrors(t *testing.T) {
	day, err := dayEnv()
	if err != nil {
		t.Fatal(err)
	}
	env, err := seqEnv(day)
	if err != nil {
		t.Fatal(err)
	}
	for src, want := range map[string]string{
		"seq: [{choir: a, reader: b}]":                               "exactly one",
		"seq: [{when: pascha_offset == 0}]":                          "exactly one",
		"seq: [{choir: '${no_such_var}'}]":                           "no_such_var",
		"seq: [{choir: '${pascha_offset'}]":                          "unclosed",
		"seq: [{when: pascha_offset, choir: a}]":                     "not bool",
		"seq: [{readings: {part: epistle}}]":                         "part",
		"seq: [{choir: a}]\ncases: [{seq: [{choir: b}]}]":            "both",
		"seq: [{each: {var: x, in: '[1]'}, seq: [{choir: '${y}'}]}]": "undeclared",
	} {
		var sel SlotSelector
		if err := yaml.Unmarshal([]byte(src), &sel); err != nil {
			t.Fatal(err)
		}
		err := sel.compileSeq(env)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: error %v, want %q", src, err, want)
		}
	}
}

// The day's Triodion: @key (required), @?key (if any), numbered(), each
// numbered with its count, assert, a loop's let.
func TestSeqTriodion(t *testing.T) {
	f := brightDay(-8)
	f.TriodionDay = "lazarus"
	f.Triodion = map[string]string{
		"troparion": "tp.lazarus.troparion", "glory": "tp.lazarus.glory",
		"st.1": "tp.lazarus.st.1", "st.2": "tp.lazarus.st.2", "st.10": "tp.lazarus.st.10",
	}
	f.Tones = map[string]int{"tp.lazarus.troparion": 1}
	sel := seqSlot(t, `
seq:
  - choir: "@troparion"
    repeat: "${tone(tp('troparion')) + 1}"
  - reader: "@?glory"
  - reader: "@?now"
  - assert: size(numbered('st.')) == 3
    error: want 3 stichera
  - each:
      var: s
      index: i
      numbered: st.
      count: 3
      let: {last: "i == 3"}
    seq:
      - choir: ${s}
      - when: last
        reader: common.glory_now
`)
	got, err := sel.resolveSeq(f, "matins", nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []SlotItem{{Ref: "tp.lazarus.troparion", Performer: Choir, Repeat: 2}, reader("tp.lazarus.glory"),
		choir("tp.lazarus.st.1"), choir("tp.lazarus.st.2"), choir("tp.lazarus.st.10"), reader("common.glory_now")}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v\nwant %v", got, want)
	}
	for src, msg := range map[string]string{
		`seq: [{choir: "@now"}]`:         "Triodion lazarus: no now in the corpus",
		`seq: [{choir: "${tp('now')}"}]`: "Triodion lazarus: no now in the corpus",
		`seq: [{assert: "size(numbered('st.')) == 4", error: want 4 stichera}]`:    "Triodion lazarus: want 4 stichera",
		`seq: [{each: {var: s, numbered: st., count: 4}, seq: [{choir: "${s}"}]}]`: "Triodion lazarus: 3 texts st.*, want 4",
		`seq: [{each: {var: s, numbered: none., min: 1}, seq: [{choir: "${s}"}]}]`: "Triodion lazarus: 0 texts none.*, want at least 1",
	} {
		if _, err := seqSlot(t, src).resolveSeq(f, "matins", nil); err == nil || !strings.Contains(err.Error(), msg) {
			t.Errorf("%s: error %v, want %q", src, err, msg)
		}
	}
}

// ruleSlot: Go code takes the declarative slot of another rule, with its
// let replaced.
func TestRuleSlot(t *testing.T) {
	f := brightDay(-7)
	f.TriodionDay = "palm"
	f.Triodion = map[string]string{"canon.ode.3.irmos": "tp.palm.canon.ode.3.irmos", "canon.ode.3.troparion.1": "tp.palm.canon.ode.3.troparion.1"}
	f.rules = mustRules(t)
	got, err := f.ruleSlot("matins.triodion.palm", "canon_1_3", map[string]any{"odes": []int64{3}})
	if err != nil {
		t.Fatal(err)
	}
	want := []SlotItem{reader("ch.canon.ode.3"), {Ref: "tp.palm.canon.ode.3.irmos", Performer: Choir, Repeat: 2},
		choir("tp.palm.canon.ode.3.troparion.1"), reader("ch.canon.katavasia"), choir("tp.palm.canon.ode.3.irmos")}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v\nwant %v", got, want)
	}
	if _, err := f.ruleSlot("matins.triodion.palm", "kathisma_17", nil); err == nil {
		t.Error("a slot that is not declarative")
	}
	if _, err := f.ruleSlot("no.such.rule", "canon_1_3", nil); err == nil {
		t.Error("an unknown rule")
	}
}

// prokeimenon: "@key" texts, the verse "@?key" left out when the day has
// none, tone_default when the corpus gives no tone.
func TestSeqProkeimenon(t *testing.T) {
	f := brightDay(-3)
	f.TriodionDay = "great_thu"
	f.Triodion = map[string]string{"p.1": "tp.great_thu.p.1", "p.1.verse": "tp.great_thu.p.1.verse", "p.2": "tp.great_thu.p.2"}
	f.Tones = map[string]int{"tp.great_thu.p.2": 6}
	sel := seqSlot(t, `
seq:
  - prokeimenon: {tone_default: 7, ref: "@p.1", verse: "@?p.1.verse"}
  - prokeimenon: {tone_default: 7, ref: "@p.2", verse: "@?p.2.verse"}
`)
	got, err := sel.resolveSeq(f, "liturgy", nil)
	if err != nil {
		t.Fatal(err)
	}
	want := append(prokeimenonBlock(7, "tp.great_thu.p.1", "tp.great_thu.p.1.verse"), prokeimenonBlock(6, "tp.great_thu.p.2", "")...)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v\nwant %v", got, want)
	}
	if _, err := seqSlot(t, `seq: [{prokeimenon: {tone_default: 7, ref: "@p.3"}}]`).resolveSeq(f, "liturgy", nil); err == nil ||
		!strings.Contains(err.Error(), "no p.3 in the corpus") {
		t.Errorf("a missing prokeimenon: %v", err)
	}
	day, _ := dayEnv()
	env, _ := seqEnv(day)
	for _, src := range []string{`seq: [{prokeimenon: {ref: a}}]`, `seq: [{prokeimenon: {tone: "4", tone_default: 4, ref: a}}]`} {
		var sel SlotSelector
		if err := yaml.Unmarshal([]byte(src), &sel); err != nil {
			t.Fatal(err)
		}
		if err := sel.compileSeq(env); err == nil || !strings.Contains(err.Error(), "one of tone, tone_default") {
			t.Errorf("%s: error %v", src, err)
		}
	}
}

// from: rule takes another rule's declarative slot; the rules are checked
// when loaded.
func TestFromRule(t *testing.T) {
	f := brightDay(-2)
	f.TriodionDay = "great_fri"
	f.Triodion = map[string]string{"vespers.troparion.1": "tp.great_fri.vespers.troparion.1", "vespers.troparion.2": "tp.great_fri.vespers.troparion.2"}
	f.rules = mustRules(t)
	sel := SlotSelector{From: "rule", Rule: "vespers.great_friday"}
	got, err := sel.resolve("troparia", f, "liturgy")
	if err != nil {
		t.Fatal(err)
	}
	want := []SlotItem{choir("tp.great_fri.vespers.troparion.1"), reader("common.glory_now"), choir("tp.great_fri.vespers.troparion.2")}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v\nwant %v", got, want)
	}
	target := &Rule{ID: "a", Slots: map[string]SlotSelector{"x": seqSlot(t, "{let: {n: '1'}, seq: [{choir: t}]}"), "y": {From: "none"}}}
	for slots, msg := range map[string]string{
		"z: {from: rule, rule: a, slot: x}":     "",
		"x: {from: rule, rule: a}":              "",
		"x: {from: rule, rule: a, let: {n: 2}}": "",
		"x: {from: rule, rule: a, let: {m: 2}}": "has no let m",
		"y: {from: rule, rule: a}":              "no declarative slot y",
		"x: {from: rule, rule: b}":              `no rule "b"`,
	} {
		r := &Rule{ID: "c"}
		if err := yaml.Unmarshal([]byte(slots), &r.Slots); err != nil {
			t.Fatal(err)
		}
		err := (&Rules{list: []*Rule{target, r}}).checkRuleRefs()
		if msg == "" && err != nil || msg != "" && (err == nil || !strings.Contains(err.Error(), msg)) {
			t.Errorf("%s: error %v, want %q", slots, err, msg)
		}
	}
}

// book: royal / eve read Facts.Royal / Facts.Eve; sequence() orders
// several kinds by their common number.
func TestSeqBook(t *testing.T) {
	f := brightDay(-60)
	f.RoyalHours = "nativity"
	f.Royal = map[string]string{
		"1.hymn.1": "rh.nativity.1.hymn.1", "1.verse.2": "rh.nativity.1.verse.2", "1.hymn.10": "rh.nativity.1.hymn.10",
		"1.canonarch.3": "rh.nativity.1.canonarch.3", "1.title.1": "rh.nativity.1.title.1", "kontakion": "rh.nativity.kontakion",
	}
	sel := seqSlot(t, `
book: royal
seq:
  - reader: "@kontakion"
  - each: {var: x, in: "sequence('1.', ['hymn', 'verse', 'canonarch'])"}
    seq:
      - when: x.kind == 'hymn'
        choir: ${x.id}
      - when: x.kind != 'hymn'
        reader: ${x.n}
`)
	got, err := sel.resolveSeq(f, "first_hour", nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []SlotItem{reader("rh.nativity.kontakion"), choir("rh.nativity.1.hymn.1"), reader("2"), reader("3"), choir("rh.nativity.1.hymn.10")}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v\nwant %v", got, want)
	}
	if _, err := seqSlot(t, `{book: royal, seq: [{reader: "@none"}]}`).resolveSeq(f, "first_hour", nil); err == nil ||
		!strings.Contains(err.Error(), "Royal Hours nativity: no none in the corpus") {
		t.Errorf("a missing text: %v", err)
	}
	f.EveOf = "theophany"
	f.Eve = map[string]string{"lit.gospel": "ev.theophany.lit.gospel"}
	f.EveFeast = &Feast{Troparion: "fe.theophany.troparion"}
	got, err = seqSlot(t, `{book: eve, seq: [{litanist: "@lit.gospel"}, {choir: "${eve_troparion}"}]}`).resolveSeq(f, "liturgy", nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := []SlotItem{litanist("ev.theophany.lit.gospel"), choir("fe.theophany.troparion")}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v\nwant %v", got, want)
	}
}

// An item {rule, slot} puts another rule's declarative slot in place; the
// rules are checked when loaded, a rule's book reaches its slots.
func TestSeqInclude(t *testing.T) {
	f := brightDay(-60)
	f.EveOf = "nativity"
	f.Eve = map[string]string{"lic.glory_now": "ev.nativity.lic.glory_now"}
	f.rules = mustRules(t)
	got, err := seqSlot(t, `seq: [{rule: vespers.nativity_theophany.weekend, slot: lord_i_call_glory_now}]`).resolveSeq(f, "liturgy", nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := []SlotItem{choir("common.glory_now"), choir("ev.nativity.lic.glory_now")}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v\nwant %v", got, want)
	}
	target := &Rule{ID: "a", Slots: map[string]SlotSelector{"x": seqSlot(t, "seq: [{choir: t}]")}}
	r := &Rule{ID: "c", Slots: map[string]SlotSelector{"y": {Seq: []SeqItem{{Seq: []SeqItem{{Rule: "a", Slot: "z"}}}}}}}
	if err := (&Rules{list: []*Rule{target, r}}).checkRuleRefs(); err == nil || !strings.Contains(err.Error(), "no declarative slot z") {
		t.Errorf("a nested include of a missing slot: %v", err)
	}
}

// next_menaion: the next day's Menaion (the vespers of Thomas Sunday).
func TestSeqNextMenaion(t *testing.T) {
	f := brightDay(7)
	f.NextMenaion = map[string][]string{"troparion": {"me.04.27.troparion.1"}}
	sel := seqSlot(t, `
let: {saint: "next_menaion('troparion')", none: "next_menaion('vespers.lic.glory')"}
seq:
  - when: size(saint) > 0
    choir: ${saint[0]}
  - when: size(none) == 0
    reader: common.glory_now
`)
	got, err := sel.resolveSeq(f, "vespers", nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := []SlotItem{choir("me.04.27.troparion.1"), reader("common.glory_now")}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v\nwant %v", got, want)
	}
}

// main_menaion: the day's own Menaion, not the appended commemorations of
// other days.
func TestSeqMainMenaion(t *testing.T) {
	f := brightDay(-34)
	own := fmt.Sprintf("me.%02d.%02d.vespers.lic.glory", int(f.Day.Menaion.Month), f.Day.Menaion.Day)
	f.Menaion = map[string][]string{"vespers.lic.glory": {"me.00.00.vespers.lic.glory", own}}
	sel := seqSlot(t, `
let: {glory: "main_menaion('vespers.lic.glory')"}
seq:
  - each: {var: g, in: glory}
    seq: [{choir: "${g}"}]
`)
	got, err := sel.resolveSeq(f, "vespers", nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := []SlotItem{choir(own)}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v\nwant %v", got, want)
	}
}

// from: rule fills the other rule's slot for the current service: one
// Lenten troparion slot for all the hours.
func TestFromRuleService(t *testing.T) {
	f := brightDay(-40)
	f.rules = mustRules(t)
	got, err := SlotSelector{From: "rule", Rule: "hours.lenten.first", Slot: "troparion"}.resolve("troparion", f, "ninth_hour")
	if err != nil {
		t.Fatal(err)
	}
	want := []SlotItem{choir("ch.none.troparion.lenten"), reader("ch.none.verse.1"), choir("ch.none.troparion.lenten"),
		reader("ch.none.verse.2"), choir("ch.none.troparion.lenten")}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v\nwant %v", got, want)
	}
}

// from: rule with let: the caller's values, computed for its own day,
// replace the other slot's.
func TestFromRuleLet(t *testing.T) {
	f := brightDay(2)
	f.rules = &Rules{list: []*Rule{{ID: "a", Slots: map[string]SlotSelector{
		"x": seqSlot(t, "{let: {n: '1'}, seq: [{each: {var: i, in: 'ints(1, n)'}, seq: [{choir: 't${i}'}]}]}"),
	}}}}
	day, err := dayEnv()
	if err != nil {
		t.Fatal(err)
	}
	env, err := seqEnv(day)
	if err != nil {
		t.Fatal(err)
	}
	for let, want := range map[string][]SlotItem{
		"":                           {choir("t1")},
		"pascha_offset == 2 ? 3 : 0": {choir("t1"), choir("t2"), choir("t3")},
	} {
		sel := SlotSelector{From: "rule", Rule: "a", Slot: "x"}
		if let != "" {
			sel.Let = map[string]string{"n": let}
		}
		if err := sel.compileLet(env); err != nil {
			t.Fatal(err)
		}
		got, err := sel.resolve("y", f, "matins")
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("let %q: got %v, want %v", let, got, want)
		}
	}
}

// places() orders the places of an ode by their number; an unknown kind is
// an error.
func TestSeqPlaces(t *testing.T) {
	f := brightDay(-17)
	f.Triodion = map[string]string{"o.1.010.now": "u.now", "o.1.002.mary": "u.mary", "o.1.001.irmos": "u.irmos", "o.10.001.irmos": "u.other"}
	sel := seqSlot(t, "seq: [{each: {var: x, in: \"places('o.1.', ['irmos', 'mary', 'now'])\"}, seq: [{choir: '${x.kind}:${x.n}:${x.id}'}]}]")
	got, err := sel.resolveSeq(f, "matins", nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []SlotItem{choir("irmos:1:u.irmos"), choir("mary:2:u.mary"), choir("now:10:u.now")}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v\nwant %v", got, want)
	}
	sel = seqSlot(t, "seq: [{each: {var: x, in: \"places('o.1.', ['irmos', 'now'])\"}, seq: [{choir: '${x.id}'}]}]")
	if _, err := sel.resolveSeq(f, "matins", nil); err == nil || !strings.Contains(err.Error(), "unknown place o.1.002.mary") {
		t.Errorf("error %v, want an unknown place", err)
	}
}

// St Theodore's Saturday: his exapostilarion, «Слава, и ныне» the
// theotokion only if the day has one; none at all is an error.
func TestTheodoreExapostilaria(t *testing.T) {
	f := brightDay(-43)
	f.rules = mustRules(t)
	f.MainPrefix = "tp.sat_lent1."
	ex, th := "tp.sat_lent1.matins.exapostilarion", "tp.sat_lent1.matins.exapostilarion.theotokion"
	for _, c := range []struct {
		men  map[string][]string
		want []SlotItem
	}{
		{map[string][]string{"matins.exapostilarion": {ex}, "matins.exapostilarion.theotokion": {th}},
			[]SlotItem{choir(ex), reader("common.glory_now"), choir(th)}},
		{map[string][]string{"matins.exapostilarion": {ex}}, []SlotItem{choir(ex)}},
		{map[string][]string{}, nil},
	} {
		f.Menaion = c.men
		got, err := f.ruleSlotIn("matins.triodion.saturday", "exapostilaria", "matins", nil)
		if c.want == nil {
			if err == nil || !strings.Contains(err.Error(), "no exapostilarion of the day") {
				t.Errorf("error %v, want no exapostilarion", err)
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("got %v\nwant %v", got, c.want)
		}
	}
}
