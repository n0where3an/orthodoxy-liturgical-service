package liturgy

import (
	"fmt"
	"html/template"
	"io"
	"strings"
)

// View is the data passed to the HTML template.
type View struct {
	Commemoration string
	Lang          string
	Title         string
	Mode          string
	Plan          *Plan
	Items         []ViewItem
	UI            map[string]string
	StudyIntro    string
	Study         map[string]string // captions of the study guide, seminarian mode only
}

// ViewItem is one rendered block (a text or a rubric).
type ViewItem struct {
	Action ritualAction
	During string // incipit of the simultaneous chant in study mode
	Note   string
	Secret bool
	Study  map[string]string // captions of the study guide, seminarian mode only
	Lang   string            // set when the text is in a fallback language
	Class  string
	Who    string   // performer label, cinnabar
	Paras  []string // paragraphs of the text
	Repeat string   // repetition rubric, cinnabar, after the last paragraph
	Cue    bool
	Source string // the book the text is taken from, in the margin (when it changes)
}

// BuildView applies the mode to the expanded nodes.
func BuildView(nodes []RNode, plan *Plan, mode Mode, lang *Lang) View {
	return buildView(nodes, plan, mode, lang, studyGuide{})
}

func buildView(nodes []RNode, plan *Plan, mode Mode, lang *Lang, guide studyGuide) View {
	study := isStudy(mode)
	v := View{StudyIntro: guide.notes["intro"], Lang: lang.Code, Mode: mode.Name(), Plan: plan, UI: lang.UI}
	if study {
		v.Study = guide.labels
	}
	prevWho := Performer("")
	prevBook := ""
	seen := map[string]bool{}
	// Secret prayers and the accompanying chant are separate nodes in the template.
	var incipits map[string]string
	if study {
		incipits = make(map[string]string)
		for _, n := range nodes {
			if n.ID != "" && n.Incipit != "" && incipits[n.ID] == "" {
				incipits[n.ID] = n.Incipit
			}
		}
	}
	for i := 0; i < len(nodes); i++ {
		n := &nodes[i]
		d := mode.Detail(n)
		if d == Omit {
			continue
		}
		if d == Placeholder {
			// Consecutive secret prayers of one group collapse into one rubric.
			for i+1 < len(nodes) && nodes[i+1].Voice == Secret && nodes[i+1].Title == n.Title {
				i++
			}
			v.Items = append(v.Items, ViewItem{Class: "rubric placeholder", Paras: []string{lang.Placeholder(n.Title, n.DuringTitle)}})
			continue
		}
		// A slot can expand to several consecutive texts with the same ID.
		var it ViewItem
		if study {
			it.Study = guide.labels
		}
		if study && !seen[n.ID] {
			it.Note = guide.notes[n.ID]
			it.Action = guide.actions[n.ID]
			seen[n.ID] = true
		}
		switch n.Kind {
		case KindHeading:
			if v.Title == "" {
				v.Title = n.Body
			}
			continue
		case KindRubric:
			it.Class = "rubric " + string(n.Audience)
			it.Paras = []string{n.Body}
			v.Items = append(v.Items, it)
			continue
		}
		it.Secret = n.Voice == Secret && study
		it.Class = "text " + string(n.Performer)
		if it.Secret {
			if litany := guide.during[n.ID]; litany != "" {
				it.During = incipits[litany]
			} else if i == 0 || nodes[i-1].During != n.During || nodes[i-1].Voice != Secret || guide.during[nodes[i-1].ID] != "" {
				it.During = incipits[n.During]
			}
		}
		if n.Lang != "" && n.Lang != lang.Code {
			it.Lang = n.Lang
			it.Class += " fallback"
		}
		// Name the performer when it changes, and always for clergy.
		if n.Performer != "" && (n.Performer != prevWho || n.Performer == Priest || n.Performer == Deacon) {
			it.Who = lang.Performers[n.Performer]
		}
		prevWho = n.Performer
		// The book in the margin, where it changes (the fixed formulas have
		// none and do not interrupt it).
		if n.Book != "" {
			if n.Book != prevBook {
				it.Source = lang.Books[n.Book]
				if it.Source == "" {
					it.Source = n.Book
				}
			}
			prevBook = n.Book
		}
		switch d {
		case Cue:
			it.Cue = true
			it.Paras = []string{n.Incipit + "…"}
		case Heading:
			it.Paras = []string{n.Title}
		default:
			it.Paras = strings.Split(n.Body, "\n")
		}
		if n.Repeat > 1 {
			it.Repeat = lang.RepeatLabel(n.Repeat)
		}
		v.Items = append(v.Items, it)
	}
	return v
}

// Render writes the HTML page.
func Render(w io.Writer, v View) error {
	return pageTmpl.Execute(w, v)
}

// ParallelView shows the same service in two languages, block by block.
type ParallelView struct {
	Left, Right View
	Rows        []ParallelRow
}

// ParallelRow is one block in both languages.
type ParallelRow struct{ Left, Right ViewItem }

// NewParallelView zips two views built from the same plan and mode.
func NewParallelView(left, right View) (ParallelView, error) {
	if len(left.Items) != len(right.Items) {
		return ParallelView{}, fmt.Errorf("parallel views differ: %d and %d blocks", len(left.Items), len(right.Items))
	}
	pv := ParallelView{Left: left, Right: right}
	for i := range left.Items {
		r := right.Items[i]
		r.Source = "" // the book once, in the left margin
		pv.Rows = append(pv.Rows, ParallelRow{left.Items[i], r})
	}
	return pv, nil
}

// RenderParallel writes the two-language HTML page.
func RenderParallel(w io.Writer, pv ParallelView) error {
	return parallelTmpl.Execute(w, pv)
}

const pageStyle = `
:root { --ink: #1b1b1b; --cinnabar: #b3261e; --muted: #6b6b6b; --bg: #fffdf8; --line: #e6dfd2; }
@media (prefers-color-scheme: dark) { :root { --ink: #ece7dc; --cinnabar: #ff7a6b; --muted: #a59f94; --bg: #1a1814; --line: #3a352d; } }
body { background: var(--bg); color: var(--ink); margin: 0 auto; max-width: 46rem; padding: 1.5rem 1rem 4rem;
  font: 1.25rem/1.55 "Ponomar Unicode", "Monomakh Unicode", "Triodion Unicode", "Menaion Unicode", serif; }
body.parallel { max-width: 92rem; }
.study {font: .97rem/1.5 system-ui,sans-serif; margin:1.2rem 0; border-left:3px solid var(--cinnabar); padding:.3rem 1rem}
.actions {font:.96rem/1.5 system-ui,sans-serif; margin:1.3rem 0 .7rem; border:1px solid var(--line); padding:.85rem 1rem; border-radius:.4rem}
.actions h2 {font:600 1rem system-ui,sans-serif; margin:0 0 .55rem; color:var(--cinnabar)}
.actions small {font-weight:400; color:var(--muted)}
.actions p {margin:.55rem 0; break-inside:avoid}
.actions strong {display:block; font-size:.86rem; color:var(--cinnabar)}
.study summary {cursor:pointer}
@media print { .actions {break-inside: avoid} }
.study small {display:block; color:var(--muted); margin-top:.4rem}
.secret {font: .82rem system-ui,sans-serif; color:var(--cinnabar); margin-right:.5rem}
header { font-family: system-ui, sans-serif; font-size: .85rem; color: var(--muted); margin-bottom: 1.5rem; }
h1 { color: var(--cinnabar); text-align: center; font-weight: normal; font-size: 2rem; margin: .5rem 0 1rem; }
.item { margin: .55rem 0; }
.item p { margin: 0 0 .35rem; }
.who, .repeat, .rubric { color: var(--cinnabar); }
.who { margin-right: .35em; }
.repeat { margin-left: .35em; }
.cue { color: var(--muted); }
.fallback { border-left: 3px solid var(--line); padding-left: .5rem; }
.fallback-note { font-family: system-ui, sans-serif; font-size: .7rem; color: var(--muted); }
/* The source book in the margin (left of the text; above it on narrow screens). */
.item { position: relative; }
.src { position: absolute; right: 100%; top: .35rem; margin-right: .9rem; width: 7rem; text-align: right;
  font: .68rem/1.2 system-ui, sans-serif; color: var(--muted); letter-spacing: .02em; }
body.parallel .src { width: 5.5rem; }
@media (max-width: 62rem) { .src { position: static; display: block; width: auto; text-align: left; margin: .6rem 0 .1rem; } }
@media print { .src { color: #777; } }
:lang(en), :lang(de) { font-family: Georgia, "Times New Roman", serif; }
/* Church Slavonic in the civil script: an ordinary serif with good accents. */
:lang(cu-civil) { font-family: "PT Serif", "Noto Serif", Georgia, "Times New Roman", serif; }
.row { display: grid; grid-template-columns: 1fr 1fr; gap: 2rem; border-top: 1px solid var(--line); }
@media (max-width: 48rem) { .row { grid-template-columns: 1fr; gap: .25rem; } }
`

// itemTmpl renders one block.
const itemTmpl = `{{define "study"}}{{with .Study}}<aside lang="ru" class="study"><strong>{{.title}}</strong><div>{{.caveat}}</div>{{with $.StudyIntro}}<div>{{.}}</div>
<small>{{$.Study.source}}</small>{{end}}</aside>{{end}}{{end}}
{{define "note"}}{{with .Action}}{{if .Steps}}<aside class="actions" lang="ru">
<h2>{{.Title}} <small>· {{$.Study.pages}} {{.Pages}}</small></h2>
{{range .Steps}}<p><strong>{{.Who}}</strong>{{.Text}}</p>{{end}}</aside>{{end}}{{end}}
{{with .Note}}<details lang="ru" class="study"><summary>{{$.Study.note}}</summary>{{.}}</details>{{end}}{{end}}
{{define "item"}}<div class="item {{.Class}}{{if .Cue}} cue{{end}}{{if notr .Lang}} notranslate{{end}}"{{if .Lang}} lang="{{.Lang}}"{{end}}{{if notr .Lang}} translate="no"{{end}}>
{{- if .Source}}<span class="src">{{.Source}}</span>{{end}}
{{- $it := .}}{{range $i, $p := .Paras}}<p>
{{- if and (eq $i 0) $it.Secret}}<span class="secret" lang="ru">{{$it.Study.secret}}{{with $it.During}} · {{$it.Study.during}} «{{.}}…»{{end}}</span>{{end}}
{{- if and (eq $i 0) $it.Who}}<span class="who">{{$it.Who}}</span>{{end}}{{$p}}
{{- if and $it.Repeat (last $i (len $it.Paras))}}<span class="repeat">{{$it.Repeat}}</span>{{end}}</p>{{end}}
{{- if .Lang}}<div class="fallback-note">{{.Lang}}</div>{{end}}</div>{{end}}`

// notr: Church Slavonic is not offered for machine translation — the
// browsers do not know "cu" and take the text for another language (Edge:
// Vietnamese, from the diacritics); a translation would be meaningless.
func notr(lang string) bool { return lang == "cu" || lang == "cu-civil" }

var funcs = template.FuncMap{"last": func(i, n int) bool { return i == n-1 }, "notr": notr}

var parallelTmpl = template.Must(template.New("parallel").Funcs(funcs).Parse(itemTmpl + `<!doctype html>
<html lang="{{.Left.Lang}}">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
{{with .Left.Commemoration}}<meta name="commemoration" content="{{.}}">{{end}}
<title>{{.Left.Title}} / {{.Right.Title}} — {{.Left.Plan.Civil}}</title>
<style>` + pageStyle + `</style>
</head>
<body class="parallel">
<header>{{.Left.Plan.Civil}} · {{.Left.UI.julian}} {{.Left.Plan.Date}} · {{.Left.UI.tone}} {{.Left.Plan.Day.Tone}} · {{.Left.UI.mode}}: {{.Left.Mode}} · {{.Left.UI.rule}}: {{.Left.Plan.Rule}}</header>
<div class="row"><h1 lang="{{.Left.Lang}}"{{if notr .Left.Lang}} translate="no" class="notranslate"{{end}}>{{.Left.Title}}</h1><h1 lang="{{.Right.Lang}}"{{if notr .Right.Lang}} translate="no" class="notranslate"{{end}}>{{.Right.Title}}</h1></div>
{{template "study" .Left}}
{{range .Rows}}{{template "note" .Left}}<div class="row"><div lang="{{$.Left.Lang}}"{{if notr $.Left.Lang}} translate="no" class="notranslate"{{end}}>{{template "item" .Left}}</div><div lang="{{$.Right.Lang}}"{{if notr $.Right.Lang}} translate="no" class="notranslate"{{end}}>{{template "item" .Right}}</div></div>
{{end}}</body>
</html>
`))

var pageTmpl = template.Must(template.New("page").Funcs(funcs).Parse(itemTmpl + `<!doctype html>
<html lang="{{.Lang}}"{{if notr .Lang}} translate="no" class="notranslate"{{end}}>
<head>
<meta charset="utf-8">
{{- if notr .Lang}}
<meta name="google" content="notranslate">{{end}}
<meta name="viewport" content="width=device-width, initial-scale=1">
{{with .Commemoration}}<meta name="commemoration" content="{{.}}">{{end}}
<title>{{.Title}} — {{.Plan.Civil}}</title>
<style>` + pageStyle + `</style>
</head>
<body>
<header>{{.Plan.Civil}} · {{.UI.julian}} {{.Plan.Date}} · {{.UI.tone}} {{.Plan.Day.Tone}} · {{.UI.mode}}: {{.Mode}} · {{.UI.rule}}: {{.Plan.Rule}}</header>
<h1>{{.Title}}</h1>
{{template "study" .}}
{{range .Items}}{{template "note" .}}{{template "item" .}}
{{end}}</body>
</html>
`))
