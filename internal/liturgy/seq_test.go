package liturgy

import (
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
		got, err := sel.resolveSeq(brightDay(tt.day), "matins")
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
		got, err := seqSlot(t, src).resolveSeq(brightDay(3), "matins")
		if err != nil || got != nil {
			t.Errorf("%s: %v, %v; want nil", src, got, err)
		}
	}
}

func TestSeqService(t *testing.T) {
	got, err := seqSlot(t, "seq: [{ref: 'ch.${service}.title'}]").resolveSeq(brightDay(0), "compline")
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
