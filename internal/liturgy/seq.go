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
// performer; repeat), a loop (each: {var, index, in} over a list, or
// numbered: the day's numbered texts; with seq), a group (seq alone, usually
// under when), a check (assert, error), or one of the computations Go keeps:
// lord_i_call (stichera with the psalm verses, licWithVerses), prokeimenon
// (prokeimenonBlock) and readings (the day's lection with announcements).
// Any item may have `when`.
//
// A text is a unit id, or "@key": the unit of the day's book with that key
// (missing: an error), "@?key" the same if the day has it (else the item is
// left out). The book is the slot's or the rule's `book`: the Triodion
// (Facts.Triodion, the default), royal (Facts.Royal, the Royal Hours) or eve
// (Facts.Eve, the vespers and liturgy of the eve). An item {rule, slot}
// puts the declarative slot of another rule in its place.
//
// Strings may hold CEL expressions as ${expr}; `when`, `in`, `assert` and
// `let` are CEL. The expressions see the variables of the rules (dayEnv),
// `service`, `praises_verses`, `ode_verses` (by ode number), the slot's `let`, the loop variables and the
// loop's `let`, and the functions ints(a, b) (a..b), ids(prefix, list)
// (prefix + each element), fill(list, n) (fill), last(list, n); of the day:
// tp(key) (the book's unit, required), tp_has(key), numbered(prefix) (the
// book's units prefix+1, prefix+2, … in order), sequence(prefix, kinds)
// (the units prefix+kind+".N" of several kinds in the order of N, as maps
// {kind, n, id}), tone(id) (the tone of a unit, 0 when unknown) and
// next_menaion(kind) (the next day's Menaion units of the kind, for the
// vespers: Facts.NextMenaion); the feast of the eve: eve_troparion,
// eve_kontakion. Everything is compiled when the rules
// are loaded.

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

	// Assert: a condition the day's texts must meet, Error the message.
	Assert string `yaml:"assert"`
	Error  string `yaml:"error"`

	// Rule, Slot: the declarative slot of another rule, in place.
	Rule string `yaml:"rule"`
	Slot string `yaml:"slot"`

	LordICall   string          `yaml:"lord_i_call"`
	Prokeimenon *SeqProkeimenon `yaml:"prokeimenon"`
	Readings    *SeqReadings    `yaml:"readings"`

	when       cel.Program
	performer  Performer
	text       textTemplate
	repeat     textTemplate
	in         cel.Program // lord_i_call, readings.extra, assert
	tone       textTemplate
	ref, verse textTemplate
}

// SeqEach repeats its item's seq for every element of the list In, or of the
// day's Triodion units Numbered+1, Numbered+2, … (a template), as Var (and
// Index, counted from 1). Count: the list must have so many elements; Min:
// at least so many. Let: values computed for each element.
type SeqEach struct {
	Var      string            `yaml:"var"`
	Index    string            `yaml:"index"`
	In       string            `yaml:"in"`
	Numbered string            `yaml:"numbered"`
	Count    int               `yaml:"count"`
	Min      int               `yaml:"min"`
	Let      map[string]string `yaml:"let"`

	in       cel.Program
	numbered textTemplate
	let      map[string]cel.Program
}

// SeqProkeimenon is prokeimenonBlock (Once: prokeimenonOnce). Ref and Verse
// may be "@key" / "@?key" (no verse: none); without Tone the tone is the
// corpus's of the prokeimenon, else ToneDefault.
type SeqProkeimenon struct {
	Tone        string `yaml:"tone"`
	ToneDefault int    `yaml:"tone_default"`
	Ref         string `yaml:"ref"`
	Verse       string `yaml:"verse"`
	Once        bool   `yaml:"once"`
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
	late := func(name string, arg, result *cel.Type) cel.EnvOption {
		return cel.Function(name, cel.Overload(name+"_string", []*cel.Type{arg}, result, cel.LateFunctionBinding()))
	}
	return day.Extend(
		cel.Variable("service", cel.StringType),
		cel.Variable("temple_troparion", cel.StringType),
		cel.Variable("temple_kontakion", cel.StringType),
		cel.Variable("ode_verses", cel.MapType(cel.IntType, cel.ListType(cel.StringType))),
		cel.Variable("praises_verses", cel.ListType(cel.StringType)),
		cel.Variable("eve_troparion", cel.StringType), // the troparion of the feast of the eve (Facts.EveFeast), ""
		cel.Variable("eve_kontakion", cel.StringType),
		cel.Function("sequence", cel.Overload("sequence_string_list", []*cel.Type{cel.StringType, cel.ListType(cel.StringType)},
			cel.ListType(cel.MapType(cel.StringType, cel.DynType)), cel.LateFunctionBinding())),
		cel.Function("places", cel.Overload("places_string_list", []*cel.Type{cel.StringType, cel.ListType(cel.StringType)},
			cel.ListType(cel.MapType(cel.StringType, cel.DynType)), cel.LateFunctionBinding())),
		late("tp", cel.StringType, cel.StringType),
		late("tp_has", cel.StringType, cel.BoolType),
		late("numbered", cel.StringType, cel.ListType(cel.StringType)),
		late("tone", cel.StringType, cel.IntType),
		late("next_menaion", cel.StringType, cel.ListType(cel.StringType)),
		late("octoechos", cel.StringType, cel.ListType(cel.StringType)),
		late("main_menaion", cel.StringType, cel.ListType(cel.StringType)), // the day's own Menaion (mainMenaion)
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
	if err := sel.compileLet(env); err != nil {
		return err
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

// compileLet compiles the slot's let: of a declarative slot, or the values
// `from: rule` gives the other rule's slot.
func (sel *SlotSelector) compileLet(env *cel.Env) error {
	sel.let = map[string]cel.Program{}
	for _, k := range slices.Sorted(maps.Keys(sel.Let)) {
		// A let sees the rules' variables, not the other lets.
		var err error
		if sel.let[k], err = compileExpr(env, sel.Let[k], nil); err != nil {
			return fmt.Errorf("let %s: %w", k, err)
		}
	}
	return nil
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
		return checkActions(actions, it.Each.compile(env, it.Seq))
	case it.Rule != "" || it.Slot != "":
		actions++
		if it.Rule == "" || it.Slot == "" {
			return fmt.Errorf("an included slot needs rule and slot")
		}
	case it.Assert != "":
		actions++
		if it.Error == "" {
			return fmt.Errorf("assert without error")
		}
		if it.in, err = compileExpr(env, it.Assert, cel.BoolType); err != nil {
			return fmt.Errorf("assert: %w", err)
		}
	case it.LordICall != "":
		actions++
		if it.in, err = compileExpr(env, it.LordICall, nil); err != nil {
			return fmt.Errorf("lord_i_call: %w", err)
		}
	case it.Prokeimenon != nil:
		actions++
		p := it.Prokeimenon
		if (p.Tone == "") == (p.ToneDefault == 0) {
			return fmt.Errorf("prokeimenon: one of tone, tone_default")
		}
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

// compile compiles the loop and its body (the item's seq).
func (e *SeqEach) compile(env *cel.Env, body []SeqItem) error {
	var err error
	if (e.In == "") == (e.Numbered == "") {
		return fmt.Errorf("each: one of in, numbered")
	}
	if e.Var == "" {
		return fmt.Errorf("each: no var")
	}
	if e.In != "" {
		if e.in, err = compileExpr(env, e.In, nil); err != nil {
			return fmt.Errorf("each: %w", err)
		}
	} else if e.numbered, err = compileTemplate(env, e.Numbered); err != nil {
		return fmt.Errorf("each: %w", err)
	}
	inner, err := withVars(env, e.Var, e.Index)
	if err != nil {
		return err
	}
	names := slices.Sorted(maps.Keys(e.Let))
	e.let = map[string]cel.Program{}
	for _, k := range names {
		// A let sees the loop's variables, not the other lets.
		if e.let[k], err = compileExpr(inner, e.Let[k], nil); err != nil {
			return fmt.Errorf("each: let %s: %w", k, err)
		}
	}
	if inner, err = withVars(inner, names...); err != nil {
		return err
	}
	return compileItems(inner, body)
}

func checkActions(n int, err error) error {
	if err != nil {
		return err
	}
	if n != 1 {
		return fmt.Errorf("an item needs exactly one of choir, reader, priest, litanist, ref, each, seq, rule, assert, lord_i_call, prokeimenon, readings (has %d)", n)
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

func (t textTemplate) render(sc seqScope) (string, error) {
	var b strings.Builder
	for _, p := range t {
		if p.expr == nil {
			b.WriteString(p.lit)
			continue
		}
		v, err := sc.eval(p.expr)
		if err != nil {
			return "", err
		}
		fmt.Fprint(&b, v)
	}
	return b.String(), nil
}

// seqScope is what the expressions of a slot see: the variables, and the
// functions over the day's texts.
type seqScope struct {
	f        Facts
	bookName string            // triodion (""), royal, eve: Facts.Triodion, Royal, Eve
	units    map[string]string // the book's units by key
	vars     map[string]any
	funcs    map[string]cel.LateBoundFunction
}

// books: the books of the day a slot may read ("@key", tp(), numbered()).
var books = map[string]bool{"": true, "triodion": true, "royal": true, "eve": true}

func newSeqScope(f Facts, book string, vars map[string]any) seqScope {
	sc := seqScope{f: f, bookName: book, vars: vars}
	switch book {
	case "royal":
		sc.units = f.Royal
	case "eve":
		sc.units = f.Eve
	default:
		sc.units = f.Triodion
	}
	str := func(args []ref.Val) string { return fmt.Sprint(args[0].Value()) }
	sc.funcs = map[string]cel.LateBoundFunction{
		"tp": func(_ string, args ...ref.Val) ref.Val {
			id, err := sc.book(str(args))
			if err != nil {
				return types.NewErrFromString(err.Error())
			}
			return types.String(id)
		},
		"tp_has": func(_ string, args ...ref.Val) ref.Val {
			return types.Bool(sc.units[str(args)] != "")
		},
		"numbered": func(_ string, args ...ref.Val) ref.Val {
			return types.DefaultTypeAdapter.NativeToValue(numbered(sc.units, str(args)))
		},
		"sequence": func(_ string, args ...ref.Val) ref.Val {
			var kinds []string
			for _, k := range args[1].Value().([]ref.Val) {
				kinds = append(kinds, fmt.Sprint(k.Value()))
			}
			return types.DefaultTypeAdapter.NativeToValue(sequence(sc.units, str(args), kinds))
		},
		"places": func(_ string, args ...ref.Val) ref.Val {
			var kinds []string
			for _, k := range args[1].Value().([]ref.Val) {
				kinds = append(kinds, fmt.Sprint(k.Value()))
			}
			list, err := places(sc.units, str(args), kinds)
			if err != nil {
				return types.NewErrFromString(sc.label() + ": " + err.Error())
			}
			return types.DefaultTypeAdapter.NativeToValue(list)
		},
		"tone": func(_ string, args ...ref.Val) ref.Val {
			return types.Int(f.Tones[str(args)])
		},
		"octoechos": func(_ string, args ...ref.Val) ref.Val {
			return types.DefaultTypeAdapter.NativeToValue(append([]string{}, f.Octoechos[str(args)]...))
		},
		"main_menaion": func(_ string, args ...ref.Val) ref.Val {
			return types.DefaultTypeAdapter.NativeToValue(append([]string{}, mainMenaion(f, str(args))...))
		},
		"next_menaion": func(_ string, args ...ref.Val) ref.Val {
			return types.DefaultTypeAdapter.NativeToValue(append([]string{}, f.NextMenaion[str(args)]...))
		},
	}
	return sc
}

// with returns the scope with more variables.
func (sc seqScope) with(more map[string]any) seqScope {
	vars := maps.Clone(sc.vars)
	maps.Copy(vars, more)
	sc.vars = vars
	return sc
}

// text renders a text template: a unit id, "@key" (the day's Triodion,
// required) or "@?key" (optional: "" when the day has none).
func (sc seqScope) text(t textTemplate) (ref string, optional bool, err error) {
	if ref, err = t.render(sc); err != nil {
		return "", false, err
	}
	if key, ok := strings.CutPrefix(ref, "@?"); ok {
		return sc.units[key], true, nil
	}
	if key, ok := strings.CutPrefix(ref, "@"); ok {
		ref, err = sc.book(key)
		return ref, false, err
	}
	return ref, false, nil
}

// label names the book in errors: "Triodion great_fri", "Royal Hours
// nativity", "Eve theophany".
func (sc seqScope) label() string {
	switch sc.bookName {
	case "royal":
		return "Royal Hours " + sc.f.RoyalHours
	case "eve":
		return "Eve " + sc.f.EveOf
	}
	return "Triodion " + sc.f.TriodionDay
}

// sequence: the units prefix+kind+"."+N of the kinds, in the order of N
// (one numbering across the kinds: the stichera and verses of a Royal
// Hour, the readings and troparia of the eve), as {kind, n, id}.
func sequence(units map[string]string, prefix string, kinds []string) []map[string]any {
	type entry struct {
		n, k int
		kind string
		id   string
	}
	var list []entry
	for key, id := range units {
		rest, ok := strings.CutPrefix(key, prefix)
		if !ok {
			continue
		}
		kind, num, ok := strings.Cut(rest, ".")
		k := slices.Index(kinds, kind)
		n, err := strconv.Atoi(num)
		if ok && k >= 0 && err == nil {
			list = append(list, entry{n, k, kind, id})
		}
	}
	slices.SortFunc(list, func(a, b entry) int {
		if a.n != b.n {
			return a.n - b.n
		}
		return a.k - b.k
	})
	out := make([]map[string]any, len(list))
	for i, e := range list {
		out[i] = map[string]any{"kind": e.kind, "n": int64(e.n), "id": e.id}
	}
	return out
}

// places: the units prefix+"<n>.<kind>" of the day's book, by n, as
// sequence gives them; a kind not among kinds is an error.
func places(units map[string]string, prefix string, kinds []string) ([]map[string]any, error) {
	var keys []string
	for key := range units {
		if strings.HasPrefix(key, prefix) {
			keys = append(keys, key)
		}
	}
	type entry struct {
		n    int
		kind string
		id   string
	}
	list := make([]entry, 0, len(keys))
	for _, key := range keys {
		num, kind, ok := strings.Cut(strings.TrimPrefix(key, prefix), ".")
		n, err := strconv.Atoi(num)
		if err != nil && !strings.Contains(num, ".") && !ok {
			continue // the ode's own irmos or katavasia (canon.1.ode.8.irmos)
		}
		if !ok || err != nil || !slices.Contains(kinds, kind) {
			return nil, fmt.Errorf("unknown place %s", key)
		}
		list = append(list, entry{n, kind, units[key]})
	}
	slices.SortFunc(list, func(a, b entry) int { return a.n - b.n })
	out := make([]map[string]any, len(list))
	for i, e := range list {
		out[i] = map[string]any{"kind": e.kind, "n": int64(e.n), "id": e.id}
	}
	return out, nil
}

// book: the unit of the day's book with key.
func (sc seqScope) book(key string) (string, error) {
	if id := sc.units[key]; id != "" {
		return id, nil
	}
	return "", fmt.Errorf("%s: no %s in the corpus", sc.label(), key)
}

func (sc seqScope) eval(prg cel.Program) (any, error) {
	act, err := cel.FunctionVars(sc.vars, sc.funcs)
	if err != nil {
		return nil, err
	}
	v, _, err := prg.Eval(act)
	if err != nil {
		return nil, err
	}
	return v.Value(), nil
}

func (sc seqScope) evalBool(prg cel.Program) (bool, error) {
	v, err := sc.eval(prg)
	if err != nil {
		return false, err
	}
	b, ok := v.(bool)
	if !ok {
		return false, fmt.Errorf("condition is %T, not bool", v)
	}
	return b, nil
}

func (sc seqScope) evalList(prg cel.Program) ([]any, error) {
	act, err := cel.FunctionVars(sc.vars, sc.funcs)
	if err != nil {
		return nil, err
	}
	v, _, err := prg.Eval(act)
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

func (sc seqScope) evalStrings(prg cel.Program) ([]string, error) {
	vals, err := sc.evalList(prg)
	if err != nil {
		return nil, err
	}
	out := make([]string, len(vals))
	for i, v := range vals {
		out[i] = fmt.Sprint(v)
	}
	return out, nil
}

// resolveSeq fills a declarative slot; vars replace the slot's let of the
// same name.
func (sel SlotSelector) resolveSeq(f Facts, service string, vars map[string]any) ([]SlotItem, error) {
	sc := slotScope(f, sel.Book, service)
	lets, err := sel.evalLet(sc, vars)
	if err != nil {
		return nil, err
	}
	maps.Copy(sc.vars, lets)
	maps.Copy(sc.vars, vars)
	if len(sel.Cases) == 0 {
		return runSeq(sel.Seq, sc)
	}
	for _, c := range sel.Cases {
		if c.when != nil {
			ok, err := sc.evalBool(c.when)
			if err != nil {
				return nil, fmt.Errorf("when %q: %w", c.When, err)
			}
			if !ok {
				continue
			}
		}
		return runSeq(c.Seq, sc)
	}
	return nil, nil
}

// slotScope: the variables of a declarative slot of service, the units of
// book.
func slotScope(f Facts, book, service string) seqScope {
	v := f.vars()
	v["service"] = service
	v["temple_troparion"], v["temple_kontakion"] = "", ""
	if f.Temple != nil {
		v["temple_troparion"], v["temple_kontakion"] = f.Temple.Troparion, f.Temple.Kontakion
	}
	v["praises_verses"] = praisesVerses
	v["ode_verses"] = f.OdeVerses
	v["eve_troparion"], v["eve_kontakion"] = "", ""
	if f.EveFeast != nil {
		v["eve_troparion"], v["eve_kontakion"] = f.EveFeast.Troparion, f.EveFeast.Kontakion
	}
	return newSeqScope(f, book, v)
}

// evalLet: the values of the slot's let in sc, but for those of skip.
func (sel SlotSelector) evalLet(sc seqScope, skip map[string]any) (map[string]any, error) {
	out := map[string]any{}
	for k, prg := range sel.let {
		if _, ok := skip[k]; ok {
			continue
		}
		x, err := sc.eval(prg)
		if err != nil {
			return nil, fmt.Errorf("let %s: %w", k, err)
		}
		out[k] = x
	}
	return out, nil
}

func runSeq(items []SeqItem, sc seqScope) ([]SlotItem, error) {
	var out []SlotItem
	for _, it := range items {
		if it.when != nil {
			ok, err := sc.evalBool(it.when)
			if err != nil {
				return nil, fmt.Errorf("when %q: %w", it.When, err)
			}
			if !ok {
				continue
			}
		}
		got, err := it.run(sc)
		if err != nil {
			return nil, err
		}
		out = append(out, got...)
	}
	return out, nil
}

func (it SeqItem) run(sc seqScope) ([]SlotItem, error) {
	f := sc.f
	switch {
	case it.text != nil:
		ref, optional, err := sc.text(it.text)
		if err != nil {
			return nil, err
		}
		if ref == "" && optional {
			return nil, nil
		}
		if ref == "" {
			return nil, fmt.Errorf("empty text in %q", it.Choir+it.Reader+it.Priest+it.Litanist+it.Ref)
		}
		item := SlotItem{Ref: ref, Performer: it.performer}
		if it.repeat != nil {
			r, err := it.repeat.render(sc)
			if err != nil {
				return nil, err
			}
			if item.Repeat, err = strconv.Atoi(r); err != nil {
				return nil, fmt.Errorf("repeat %q: %w", it.Repeat, err)
			}
		}
		return []SlotItem{item}, nil
	case it.Each != nil:
		return it.Each.run(it.Seq, sc)
	case it.Rule != "":
		service, _ := sc.vars["service"].(string)
		return f.ruleSlotIn(it.Rule, it.Slot, service, nil)
	case it.Assert != "":
		ok, err := sc.evalBool(it.in)
		if err != nil {
			return nil, fmt.Errorf("assert %q: %w", it.Assert, err)
		}
		if !ok {
			return nil, fmt.Errorf("%s: %s", sc.label(), it.Error)
		}
		return nil, nil
	case it.LordICall != "":
		st, err := sc.evalStrings(it.in)
		if err != nil {
			return nil, fmt.Errorf("lord_i_call: %w", err)
		}
		return licWithVerses(f, st), nil
	case it.Prokeimenon != nil:
		ref, _, err := sc.text(it.ref)
		if err != nil {
			return nil, err
		}
		if ref == "" {
			return nil, fmt.Errorf("prokeimenon: empty text in %q", it.Prokeimenon.Ref)
		}
		tone := it.Prokeimenon.ToneDefault
		if t := f.Tones[ref]; t > 0 {
			tone = t
		}
		if it.Prokeimenon.Tone != "" {
			t, err := it.tone.render(sc)
			if err != nil {
				return nil, err
			}
			if tone, err = strconv.Atoi(t); err != nil {
				return nil, fmt.Errorf("prokeimenon tone %q: %w", t, err)
			}
		}
		if it.Prokeimenon.Once {
			return prokeimenonOnce(tone, ref), nil
		}
		verse, _, err := sc.text(it.verse)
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
		extra, err := sc.evalStrings(it.in)
		if err != nil {
			return nil, fmt.Errorf("readings: %w", err)
		}
		return announcedReadings(which, append([]string{fmt.Sprintf("lect.%s.%d.%d", key, l.Week, l.Weekday)}, extra...))
	default:
		return runSeq(it.Seq, sc)
	}
}

// run runs body for every element of the loop's list.
func (e *SeqEach) run(body []SeqItem, sc seqScope) ([]SlotItem, error) {
	var list []any
	if e.numbered != nil {
		prefix, err := e.numbered.render(sc)
		if err != nil {
			return nil, err
		}
		for _, id := range numbered(sc.units, prefix) {
			list = append(list, id)
		}
		if e.Count > 0 && len(list) != e.Count || len(list) < e.Min {
			want := fmt.Sprint(e.Count)
			if e.Count == 0 {
				want = fmt.Sprintf("at least %d", e.Min)
			}
			return nil, fmt.Errorf("%s: %d texts %s*, want %s", sc.label(), len(list), prefix, want)
		}
	} else {
		var err error
		if list, err = sc.evalList(e.in); err != nil {
			return nil, fmt.Errorf("each %q: %w", e.In, err)
		}
		if e.Count > 0 && len(list) != e.Count || len(list) < e.Min {
			return nil, fmt.Errorf("each %q: %d elements", e.In, len(list))
		}
	}
	var out []SlotItem
	for i, v := range list {
		vars := map[string]any{e.Var: v}
		if e.Index != "" {
			vars[e.Index] = int64(i + 1)
		}
		inner := sc.with(vars)
		for k, prg := range e.let {
			x, err := inner.eval(prg)
			if err != nil {
				return nil, fmt.Errorf("each: let %s: %w", k, err)
			}
			vars[k] = x
		}
		got, err := runSeq(body, sc.with(vars))
		if err != nil {
			return nil, err
		}
		out = append(out, got...)
	}
	return out, nil
}
