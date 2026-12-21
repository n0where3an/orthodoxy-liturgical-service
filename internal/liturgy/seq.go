package liturgy

// Declarative slots: the order of the hymns written in data/rules instead of
// Go. A slot gives either `seq`, a list of items, or `cases`, of which the
// first whose `when` holds fills the slot (none: the slot stays empty).
//
//	after_6:
//	  cases:
//	    - when: pascha_offset == 5
//	      seq:
//	        - choir: tc.pascha.spring.kontakion
//	        - reader: tc.pascha.spring.ikos
//	    - seq:
//	        - choir: tc.pascha.kontakion
//	        - reader: tc.pascha.ikos
//
// An item is one text (choir, reader, priest, litanist, or ref without a
// performer; repeat), a loop (each: {var, index, in} over a list, with seq),
// a group (seq alone, usually under when), or one of the computations Go
// keeps: lord_i_call (stichera with the psalm verses, licWithVerses),
// prokeimenon (prokeimenonBlock) and readings (the day's lection with
// announcements). Any item may have `when`.
//
// Strings may hold CEL expressions as ${expr}; `when`, `in` and `let` are
// CEL. The expressions see the variables of the rules (dayEnv), `service`,
// `praises_verses`, the slot's `let` and the loop variables, and the
// functions ints(a, b) (a..b), ids(prefix, list) (prefix + each element),
// fill(list, n) (fill) and last(list, n).
// Everything is compiled when the rules are loaded.

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"cel.dev/cel-go/cel"
	"cel.dev/cel-go/common/types"
	"cel.dev/cel-go/common/types/ref"
	"cel.dev/cel-go/common/types/traits"
)

// SeqCase is one alternative of a slot: the first that holds fills it.
type SeqCase struct {
	When string    `yaml:"when"`
	Seq  []SeqItem `yaml:"seq"`

	when cel.Program
}

// SeqItem is one entry of a declarative slot.
type SeqItem struct {
	When string `yaml:"when"`

	Choir    string `yaml:"choir"`
	Reader   string `yaml:"reader"`
	Priest   string `yaml:"priest"`
	Litanist string `yaml:"litanist"`
	Ref      string `yaml:"ref"` // the performer of the slot's node
	Repeat   string `yaml:"repeat"`

	Each *SeqEach  `yaml:"each"`
	Seq  []SeqItem `yaml:"seq"`

	LordICall   string          `yaml:"lord_i_call"`
	Prokeimenon *SeqProkeimenon `yaml:"prokeimenon"`
	Readings    *SeqReadings    `yaml:"readings"`

	when       cel.Program
	performer  Performer
	text       textTemplate
	repeat     textTemplate
	in         cel.Program // each.in, lord_i_call, readings.extra
	tone       textTemplate
	ref, verse textTemplate
}

// SeqEach repeats its item's seq for every element of the list In, as Var
// (and Index, counted from 1).
type SeqEach struct {
	Var   string `yaml:"var"`
	Index string `yaml:"index"`
	In    string `yaml:"in"`
}

// SeqProkeimenon is prokeimenonBlock (Once: prokeimenonOnce).
type SeqProkeimenon struct {
	Tone  string `yaml:"tone"`
	Ref   string `yaml:"ref"`
	Verse string `yaml:"verse"`
	Once  bool   `yaml:"once"`
}

// SeqReadings: the day's lection of Part (apostle, gospel) and the readings
// of the list Extra, announced.
type SeqReadings struct {
	Part  string `yaml:"part"`
	Extra string `yaml:"extra"`
}

// declarative: the slot is written out in the rules.
func (sel *SlotSelector) declarative() bool { return len(sel.Seq) > 0 || len(sel.Cases) > 0 }

// seqEnv extends the rules' environment for declarative slots.
func seqEnv(day *cel.Env) (*cel.Env, error) {
	listOf := func(l ref.Val) ([]ref.Val, bool) {
		lister, ok := l.(traits.Lister)
		if !ok {
			return nil, false
		}
		var out []ref.Val
		for it := lister.Iterator(); it.HasNext() == types.True; {
			out = append(out, it.Next())
		}
		return out, true
	}
	return day.Extend(
		cel.Variable("service", cel.StringType),
		cel.Variable("praises_verses", cel.ListType(cel.StringType)),
		cel.Function("ints", cel.Overload("ints_int_int", []*cel.Type{cel.IntType, cel.IntType}, cel.ListType(cel.IntType),
			cel.BinaryBinding(func(a, b ref.Val) ref.Val {
				var out []int64
				for i := a.(types.Int); i <= b.(types.Int); i++ {
					out = append(out, int64(i))
				}
				return types.DefaultTypeAdapter.NativeToValue(out)
			}))),
		cel.Function("ids", cel.Overload("ids_string_list", []*cel.Type{cel.StringType, cel.ListType(cel.DynType)}, cel.ListType(cel.StringType),
			cel.BinaryBinding(func(p, l ref.Val) ref.Val {
				vals, ok := listOf(l)
				if !ok {
					return types.NewErr("ids: not a list")
				}
				ids := make([]string, len(vals))
				for i, v := range vals {
					ids[i] = fmt.Sprint(p.Value(), v.Value())
				}
				return types.DefaultTypeAdapter.NativeToValue(ids)
			}))),
		cel.Function("fill", cel.Overload("fill_list_int", []*cel.Type{cel.ListType(cel.DynType), cel.IntType}, cel.ListType(cel.StringType),
			cel.BinaryBinding(func(l, n ref.Val) ref.Val {
				vals, ok := listOf(l)
				if !ok {
					return types.NewErr("fill: not a list")
				}
				ids := make([]string, len(vals))
				for i, v := range vals {
					ids[i] = fmt.Sprint(v.Value())
				}
				return types.DefaultTypeAdapter.NativeToValue(fill(ids, int(n.(types.Int))))
			}))),
		cel.Function("last", cel.Overload("last_list_int", []*cel.Type{cel.ListType(cel.DynType), cel.IntType}, cel.ListType(cel.DynType),
			cel.BinaryBinding(func(l, n ref.Val) ref.Val {
				vals, ok := listOf(l)
				if !ok {
					return types.NewErr("last: not a list")
				}
				k := min(int(n.(types.Int)), len(vals))
				return types.DefaultTypeAdapter.NativeToValue(vals[len(vals)-k:])
			}))),
	)
}

// compileSeq compiles the declarative slot sel of rule r.
func (sel *SlotSelector) compileSeq(env *cel.Env) error {
	names := slices.Sorted(maps.Keys(sel.Let))
	scope, err := withVars(env, names...)
	if err != nil {
		return err
	}
	sel.let = map[string]cel.Program{}
	for _, k := range names {
		// A let sees the rules' variables, not the other lets.
		if sel.let[k], err = compileExpr(env, sel.Let[k], nil); err != nil {
			return fmt.Errorf("let %s: %w", k, err)
		}
	}
	if len(sel.Seq) > 0 && len(sel.Cases) > 0 {
		return fmt.Errorf("both seq and cases")
	}
	for i := range sel.Cases {
		c := &sel.Cases[i]
		if c.When != "" {
			if c.when, err = compileExpr(scope, c.When, cel.BoolType); err != nil {
				return fmt.Errorf("case %d: %w", i+1, err)
			}
		}
		if err := compileItems(scope, c.Seq); err != nil {
			return fmt.Errorf("case %d: %w", i+1, err)
		}
	}
	return compileItems(scope, sel.Seq)
}

func compileItems(env *cel.Env, items []SeqItem) error {
	for i := range items {
		if err := items[i].compile(env); err != nil {
			return fmt.Errorf("item %d: %w", i+1, err)
		}
	}
	return nil
}

func (it *SeqItem) compile(env *cel.Env) error {
	var err error
	if it.When != "" {
		if it.when, err = compileExpr(env, it.When, cel.BoolType); err != nil {
			return fmt.Errorf("when: %w", err)
		}
	}
	actions := 0
	for p, s := range map[Performer]string{Choir: it.Choir, Reader: it.Reader, Priest: it.Priest, Litanist: it.Litanist, "": it.Ref} {
		if s != "" {
			actions++
			it.performer = p
			if it.text, err = compileTemplate(env, s); err != nil {
				return err
			}
		}
	}
	if it.Repeat != "" {
		if it.repeat, err = compileTemplate(env, it.Repeat); err != nil {
			return fmt.Errorf("repeat: %w", err)
		}
	}
	switch {
	case it.Each != nil:
		actions++
		if it.in, err = compileExpr(env, it.Each.In, nil); err != nil {
			return fmt.Errorf("each: %w", err)
		}
		inner, err := withVars(env, it.Each.Var, it.Each.Index)
		if err != nil {
			return err
		}
		return checkActions(actions, compileItems(inner, it.Seq))
	case it.LordICall != "":
		actions++
		if it.in, err = compileExpr(env, it.LordICall, nil); err != nil {
			return fmt.Errorf("lord_i_call: %w", err)
		}
	case it.Prokeimenon != nil:
		actions++
		p := it.Prokeimenon
		if it.tone, err = compileTemplate(env, p.Tone); err != nil {
			return err
		}
		if it.ref, err = compileTemplate(env, p.Ref); err != nil {
			return err
		}
		if it.verse, err = compileTemplate(env, p.Verse); err != nil {
			return err
		}
	case it.Readings != nil:
		actions++
		if it.Readings.Part != "apostle" && it.Readings.Part != "gospel" {
			return fmt.Errorf("readings: part %q (apostle, gospel)", it.Readings.Part)
		}
		extra := it.Readings.Extra
		if extra == "" {
			extra = "[]"
		}
		if it.in, err = compileExpr(env, extra, nil); err != nil {
			return fmt.Errorf("readings: %w", err)
		}
	case len(it.Seq) > 0:
		actions++
		return checkActions(actions, compileItems(env, it.Seq))
	}
	return checkActions(actions, nil)
}

func checkActions(n int, err error) error {
	if err != nil {
		return err
	}
	if n != 1 {
		return fmt.Errorf("an item needs exactly one of choir, reader, priest, litanist, ref, each, seq, lord_i_call, prokeimenon, readings (has %d)", n)
	}
	return nil
}

func withVars(env *cel.Env, names ...string) (*cel.Env, error) {
	var opts []cel.EnvOption
	for _, n := range names {
		if n != "" {
			opts = append(opts, cel.Variable(n, cel.DynType))
		}
	}
	if len(opts) == 0 {
		return env, nil
	}
	return env.Extend(opts...)
}

func compileExpr(env *cel.Env, expr string, want *cel.Type) (cel.Program, error) {
	ast, iss := env.Compile(expr)
	if iss != nil && iss.Err() != nil {
		return nil, fmt.Errorf("%q: %w", expr, iss.Err())
	}
	if want != nil && !ast.OutputType().IsExactType(want) && !ast.OutputType().IsExactType(cel.DynType) {
		return nil, fmt.Errorf("%q is %v, not %v", expr, ast.OutputType(), want)
	}
	return env.Program(ast)
}

// textTemplate is a string with ${expr} parts.
type textTemplate []struct {
	lit  string
	expr cel.Program
}

func compileTemplate(env *cel.Env, s string) (textTemplate, error) {
	var t textTemplate
	for s != "" {
		i := strings.Index(s, "${")
		if i < 0 {
			t = append(t, struct {
				lit  string
				expr cel.Program
			}{lit: s})
			break
		}
		if i > 0 {
			t = append(t, struct {
				lit  string
				expr cel.Program
			}{lit: s[:i]})
		}
		depth, j := 0, i+2
		for ; j < len(s); j++ {
			if s[j] == '{' {
				depth++
			} else if s[j] == '}' {
				if depth == 0 {
					break
				}
				depth--
			}
		}
		if j == len(s) {
			return nil, fmt.Errorf("%q: unclosed ${", s)
		}
		prg, err := compileExpr(env, s[i+2:j], nil)
		if err != nil {
			return nil, err
		}
		t = append(t, struct {
			lit  string
			expr cel.Program
		}{expr: prg})
		s = s[j+1:]
	}
	return t, nil
}

func (t textTemplate) render(vars map[string]any) (string, error) {
	var b strings.Builder
	for _, p := range t {
		if p.expr == nil {
			b.WriteString(p.lit)
			continue
		}
		v, err := evalValue(p.expr, vars)
		if err != nil {
			return "", err
		}
		fmt.Fprint(&b, v)
	}
	return b.String(), nil
}

func evalValue(prg cel.Program, vars map[string]any) (any, error) {
	v, _, err := prg.Eval(vars)
	if err != nil {
		return nil, err
	}
	return v.Value(), nil
}

func evalProgBool(prg cel.Program, vars map[string]any) (bool, error) {
	v, err := evalValue(prg, vars)
	if err != nil {
		return false, err
	}
	b, ok := v.(bool)
	if !ok {
		return false, fmt.Errorf("condition is %T, not bool", v)
	}
	return b, nil
}

func evalList(prg cel.Program, vars map[string]any) ([]any, error) {
	v, _, err := prg.Eval(vars)
	if err != nil {
		return nil, err
	}
	lister, ok := v.(traits.Lister)
	if !ok {
		return nil, fmt.Errorf("%v is not a list", v.Type())
	}
	var out []any
	for it := lister.Iterator(); it.HasNext() == types.True; {
		out = append(out, it.Next().Value())
	}
	return out, nil
}

func evalStrings(prg cel.Program, vars map[string]any) ([]string, error) {
	vals, err := evalList(prg, vars)
	if err != nil {
		return nil, err
	}
	out := make([]string, len(vals))
	for i, v := range vals {
		out[i] = fmt.Sprint(v)
	}
	return out, nil
}

// resolveSeq fills a declarative slot.
func (sel SlotSelector) resolveSeq(f Facts, service string) ([]SlotItem, error) {
	vars := f.vars()
	vars["service"] = service
	vars["praises_verses"] = praisesVerses
	for k, prg := range sel.let {
		v, err := evalValue(prg, vars)
		if err != nil {
			return nil, fmt.Errorf("let %s: %w", k, err)
		}
		vars[k] = v
	}
	if len(sel.Cases) == 0 {
		return runSeq(f, sel.Seq, vars)
	}
	for _, c := range sel.Cases {
		if c.when != nil {
			ok, err := evalProgBool(c.when, vars)
			if err != nil || !ok {
				if err != nil {
					return nil, fmt.Errorf("when %q: %w", c.When, err)
				}
				continue
			}
		}
		return runSeq(f, c.Seq, vars)
	}
	return nil, nil
}

func runSeq(f Facts, items []SeqItem, vars map[string]any) ([]SlotItem, error) {
	var out []SlotItem
	for _, it := range items {
		if it.when != nil {
			ok, err := evalProgBool(it.when, vars)
			if err != nil {
				return nil, fmt.Errorf("when %q: %w", it.When, err)
			}
			if !ok {
				continue
			}
		}
		got, err := it.run(f, vars)
		if err != nil {
			return nil, err
		}
		out = append(out, got...)
	}
	return out, nil
}

func (it SeqItem) run(f Facts, vars map[string]any) ([]SlotItem, error) {
	switch {
	case it.text != nil:
		ref, err := it.text.render(vars)
		if err != nil {
			return nil, err
		}
		item := SlotItem{Ref: ref, Performer: it.performer}
		if it.repeat != nil {
			r, err := it.repeat.render(vars)
			if err != nil {
				return nil, err
			}
			if item.Repeat, err = strconv.Atoi(r); err != nil {
				return nil, fmt.Errorf("repeat %q: %w", it.Repeat, err)
			}
		}
		return []SlotItem{item}, nil
	case it.Each != nil:
		list, err := evalList(it.in, vars)
		if err != nil {
			return nil, fmt.Errorf("each %q: %w", it.Each.In, err)
		}
		var out []SlotItem
		for i, v := range list {
			inner := make(map[string]any, len(vars)+2)
			for k, x := range vars {
				inner[k] = x
			}
			inner[it.Each.Var] = v
			if it.Each.Index != "" {
				inner[it.Each.Index] = int64(i + 1)
			}
			got, err := runSeq(f, it.Seq, inner)
			if err != nil {
				return nil, err
			}
			out = append(out, got...)
		}
		return out, nil
	case it.LordICall != "":
		st, err := evalStrings(it.in, vars)
		if err != nil {
			return nil, fmt.Errorf("lord_i_call: %w", err)
		}
		return licWithVerses(f, st), nil
	case it.Prokeimenon != nil:
		t, err := it.tone.render(vars)
		if err != nil {
			return nil, err
		}
		tone, err := strconv.Atoi(t)
		if err != nil {
			return nil, fmt.Errorf("prokeimenon tone %q: %w", t, err)
		}
		ref, err := it.ref.render(vars)
		if err != nil {
			return nil, err
		}
		if it.Prokeimenon.Once {
			return prokeimenonOnce(tone, ref), nil
		}
		verse, err := it.verse.render(vars)
		if err != nil {
			return nil, err
		}
		return prokeimenonBlock(tone, ref, verse), nil
	case it.Readings != nil:
		which := it.Readings.Part
		l, err := lection(f, which)
		if err != nil {
			return nil, err
		}
		key := map[string]string{"apostle": "ap", "gospel": "gos"}[which]
		extra, err := evalStrings(it.in, vars)
		if err != nil {
			return nil, fmt.Errorf("readings: %w", err)
		}
		return announcedReadings(which, append([]string{fmt.Sprintf("lect.%s.%d.%d", key, l.Week, l.Weekday)}, extra...))
	default:
		return runSeq(f, it.Seq, vars)
	}
}
