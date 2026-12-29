package liturgy

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"cel.dev/cel-go/cel"
	"gopkg.in/yaml.v3"

	civilscript "github.com/n0where3an/orthodoxy-liturgical-service/internal/civil"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

// Kind of a resolved node.
type Kind string

const (
	KindText    Kind = "text"
	KindRubric  Kind = "rubric"
	KindHeading Kind = "heading"
)

// RNode is a resolved node of the expanded service tree (flattened).
type RNode struct {
	ID        string
	Kind      Kind
	Performer Performer
	Voice     Voice
	Audience  Audience
	Title     string
	During    string
	UnitID    string
	Body      string
	Incipit   string
	Repeat    int
	// DuringTitle: the title key of the node this one is said during.
	DuringTitle string
	// Lang of the text (differs from the requested one on fallback).
	Lang string
	// Book the text is taken from (see SourceBook).
	Book string
}

// Lang holds the localised strings of one language. Strings in the YAML
// file are written in HIP for Church Slavonic and converted on load.
type Lang struct {
	Code string `yaml:"lang"`
	Name string `yaml:"name"`
	// Fallback: languages to take a text from when it is not translated.
	Fallback []string `yaml:"fallback"`
	HIP      bool     `yaml:"hip"`
	// From: take every string from another language's file; Script
	// "civil" writes them in the civil script (cu-civil from cu).
	From       string               `yaml:"from"`
	Script     string               `yaml:"script"`
	Performers map[Performer]string `yaml:"performers"`
	Repeat     map[int]string       `yaml:"repeat"`
	Rubrics    map[string]string    `yaml:"rubrics"`
	UI         map[string]string    `yaml:"ui"`
	// Books: the names of the source books, shown in the margin (plain text).
	Books map[string]string `yaml:"books"`
	// Titles of prayers and parts (HIP, kept raw), and placeholder rubrics
	// with "TITLE" / "DURING" to substitute before conversion.
	Titles       map[string]string `yaml:"titles"`
	Placeholders map[string]string `yaml:"placeholders"`
	// Feasts: the names of the feasts (ids of data/calendar/feasts.yaml,
	// and pascha, palm_sunday), shown with the service.
	Feasts map[string]string `yaml:"feasts"`
}

// Placeholder builds the rubric standing for secret prayers.
func (l *Lang) Placeholder(title, during string) string {
	tpl, t := l.Placeholders["generic"], l.Titles[title]
	if d := l.Titles[during]; d != "" && l.Placeholders["during"] != "" {
		tpl = strings.ReplaceAll(l.Placeholders["during"], "DURING", d)
	}
	if t == "" {
		t = l.Titles["secret_prayers"]
	}
	s := strings.ReplaceAll(tpl, "TITLE", t)
	if l.HIP {
		s = hip.ToUnicode(s)
	}
	if l.Script == "civil" {
		s = civilscript.Text(s)
	}
	return s
}

// LoadLang reads data/i18n/<code>.yaml.
func LoadLang(dataDir, code string) (*Lang, error) {
	path, err := dataFile(dataDir, "i18n", code)
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var l Lang
	if err := yaml.Unmarshal(b, &l); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if l.From != "" {
		return derivedLang(dataDir, &l)
	}
	if l.HIP {
		conv := func(m map[string]string) {
			for k, v := range m {
				m[k] = hip.ToUnicode(v)
			}
		}
		conv(l.Rubrics)
		conv(l.Feasts)
		for k, v := range l.Performers {
			l.Performers[k] = hip.ToUnicode(v)
		}
		for k, v := range l.Repeat {
			l.Repeat[k] = hip.ToUnicode(v)
		}
	}
	return &l, nil
}

// derivedLang builds a language from the strings of another (l.From),
// rewritten in l.Script.
func derivedLang(dataDir string, l *Lang) (*Lang, error) {
	base, err := LoadLang(dataDir, l.From)
	if err != nil {
		return nil, err
	}
	if l.Script != "civil" {
		return nil, fmt.Errorf("i18n %s: unknown script %q", l.Code, l.Script)
	}
	// Titles and placeholders stay as in base (HIP): Placeholder converts
	// them after "TITLE" and "DURING" are put in.
	out := &Lang{Code: l.Code, Name: l.Name, Fallback: l.Fallback, HIP: base.HIP, Script: l.Script,
		Performers: map[Performer]string{}, Repeat: map[int]string{}, Rubrics: map[string]string{},
		UI: map[string]string{}, Books: map[string]string{}, Titles: map[string]string{}, Placeholders: map[string]string{},
		Feasts: map[string]string{}}
	for k, v := range base.Performers {
		out.Performers[k] = civilscript.Text(v)
	}
	for k, v := range base.Repeat {
		out.Repeat[k] = civilscript.Text(v)
	}
	for k, v := range base.Rubrics {
		out.Rubrics[k] = civilscript.Text(v)
	}
	for k, v := range base.UI {
		out.UI[k] = civilscript.Text(v)
	}
	for k, v := range base.Books {
		out.Books[k] = civilscript.Text(v)
	}
	for k, v := range base.Feasts {
		out.Feasts[k] = civilscript.Text(v)
	}
	for k, v := range base.Titles {
		out.Titles[k] = v
	}
	for k, v := range base.Placeholders {
		out.Placeholders[k] = v
	}
	return out, nil
}

// RepeatLabel returns the rubric for a repetition count ("три́жды", "м҃").
func (l *Lang) RepeatLabel(n int) string {
	if s, ok := l.Repeat[n]; ok {
		return s
	}
	return "×" + strconv.Itoa(n)
}

func paramEnv() (*cel.Env, error) {
	return cel.NewEnv(cel.Variable("priest", cel.BoolType), cel.Variable("standalone", cel.BoolType),
		cel.Variable("typikon", cel.BoolType), cel.Variable("deacon", cel.BoolType),
		cel.Variable("sunday", cel.BoolType), // the liturgical day is a Sunday (its vespers: Saturday evening)
		cel.Variable("pascha_offset", cel.IntType),
		cel.Variable("saturday", cel.BoolType),       // the liturgical day is a Saturday
		cel.Variable("ordinary", cel.BoolType),       // out of the Triodia (Plan.Day.Period)
		cel.Variable("great_doxology", cel.BoolType), // the great doxology is sung (the red sign; slot great_doxology)
		cel.Variable("basil", cel.BoolType),          // the liturgy of St Basil the Great (slot basil)
		cel.Variable("royal", cel.BoolType),          // the Royal Hours (slot royal_psalms)
		cel.Variable("lent_polyeleos", cel.BoolType),
		cel.Variable("cheesefare", cel.StringType), // Monday to Friday of the cheesefare week: mon … fri; ""
		cel.Variable("three_bows", cel.BoolType),   // its Wednesday or Friday in the days of the Meeting
		cel.Variable("feast_day", cel.BoolType),    // the day of a twelve feast itself (the Annunciation in Lent)
		cel.Variable("psalmody", cel.StringType),   // short | sung | read (Params.Psalmody)
		cel.Variable("rule", cel.StringType))       // the id of the plan's rule (Plan.Rule)
}

// Expand fills the template with the plan's slots and the loaded texts.
func Expand(t *Template, plan *Plan, texts map[string]corpus.Text, lang *Lang) ([]RNode, error) {
	env, err := paramEnv()
	if err != nil {
		return nil, err
	}
	vars := map[string]any{"priest": plan.Params.Priest, "standalone": plan.Params.Standalone, "typikon": plan.Params.Typikon,
		"deacon": plan.Params.Deacon, "sunday": plan.Day.Weekday == time.Sunday.String(),
		"pascha_offset":  plan.Day.PaschaOffset,
		"saturday":       plan.Day.Weekday == time.Saturday.String(),
		"ordinary":       plan.Day.Period == "ordinary",
		"great_doxology": len(plan.Slots["great_doxology"]) > 0, "psalmody": plan.Params.PsalmodyOrDefault(),
		"basil": len(plan.Slots["basil"]) > 0, "royal": len(plan.Slots["royal_psalms"]) > 0,
		"lent_polyeleos": plan.Day.LentPolyeleos, "feast_day": plan.Day.FeastDay,
		"cheesefare": plan.Day.Cheesefare, "three_bows": plan.Day.ThreeBows, "rule": plan.Rule}
	var out []RNode
	missing := map[string]bool{}
	titles := map[string]string{}
	var index func([]Node)
	index = func(ns []Node) {
		for _, n := range ns {
			if n.ID != "" {
				titles[n.ID] = n.Title
			}
			index(n.Children)
		}
	}
	index(t.Nodes)
	performer := func(p Performer) Performer {
		if p == Litanist {
			if plan.Params.Deacon {
				return Deacon
			}
			return Priest
		}
		return p
	}

	text := func(n Node, ref string, repeat int, perf Performer) {
		tx, ok := texts[ref]
		if !ok {
			missing[ref] = true
			return
		}
		kind := KindText
		if n.Heading {
			kind = KindHeading
		}
		if repeat == 0 {
			repeat = n.Repeat
		}
		if perf == "" {
			perf = n.Performer
		}
		out = append(out, RNode{
			ID: n.ID, Kind: kind, Performer: performer(perf), Voice: n.Voice, Title: n.Title,
			During: n.During, DuringTitle: titles[n.During], UnitID: ref, Body: tx.Body, Incipit: tx.Incipit, Repeat: repeat,
			Lang: tx.Lang, Book: marginBook(tx, repeat, plan.Service),
		})
	}

	var walk func([]Node) error
	walk = func(ns []Node) error {
		for _, n := range ns {
			if n.When != "" {
				ok, err := evalBool(env, n.When, vars)
				if err != nil {
					return fmt.Errorf("node %q: %w", n.ID, err)
				}
				if !ok {
					continue
				}
			}
			switch {
			case n.Ref != "":
				text(n, n.Ref, 0, "")
			case n.Slot != "":
				items, ok := plan.Slots[n.Slot]
				if !ok {
					return fmt.Errorf("plan has no slot %q", n.Slot)
				}
				if n.Index > 0 {
					if n.Index > len(items) {
						continue
					}
					items = items[n.Index-1 : n.Index]
				}
				for _, it := range items {
					node := n
					node.Heading = node.Heading || it.Heading
					text(node, it.Ref, it.Repeat, it.Performer)
				}
			case n.Rubric != "":
				s, ok := lang.Rubrics[n.Rubric]
				if !ok {
					return fmt.Errorf("no rubric %q for language %s", n.Rubric, lang.Code)
				}
				out = append(out, RNode{ID: n.ID, Kind: KindRubric, Audience: n.Audience, Body: s, Performer: performer(n.Performer)})
			default:
				if n.IfSlot != "" && len(plan.Slots[n.IfSlot]) == 0 ||
					n.UnlessSlot != "" && len(plan.Slots[n.UnlessSlot]) > 0 {
					continue
				}
				if err := walk(n.Children); err != nil {
					return err
				}
			}
		}
		return nil
	}
	if err := walk(t.Nodes); err != nil {
		return nil, err
	}
	if len(missing) > 0 {
		var ids []string
		for id := range missing {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		return out, fmt.Errorf("texts missing in the corpus (%s): %v", lang.Code, ids)
	}
	return out, nil
}

func evalBool(env *cel.Env, expr string, vars map[string]any) (bool, error) {
	ast, iss := env.Compile(expr)
	if iss != nil && iss.Err() != nil {
		return false, iss.Err()
	}
	prg, err := env.Program(ast)
	if err != nil {
		return false, err
	}
	v, _, err := prg.Eval(vars)
	if err != nil {
		return false, err
	}
	b, ok := v.Value().(bool)
	if !ok {
		return false, fmt.Errorf("condition %q is not boolean", expr)
	}
	return b, nil
}
