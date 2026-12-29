package liturgy

import (
	"context"
	"io"
	"strings"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

// TextLoader loads translations (implemented by corpus.Store).
type TextLoader interface {
	Load(ctx context.Context, lang string, ids []string) (map[string]corpus.Text, error)
}

// Generator runs the whole pipeline: day context -> plan -> tree -> mode -> HTML.
type Generator struct {
	DataDir string
	Planner *Planner
	Texts   TextLoader
}

// Request selects what to generate.
type Request struct {
	Date    calendar.JDate
	Service string
	Params  Params
	Lang    string
	Lang2   string // optional second language for parallel output
	Mode    string
}

// Generate renders the requested service as HTML.
func (g *Generator) Generate(ctx context.Context, r Request, w io.Writer) (*Plan, error) {
	plan, err := g.Planner.Plan(ctx, r.Date, r.Service, r.Params)
	if err != nil {
		return nil, err
	}
	// plan.Service: the vespers of a Lenten Saturday are the Friday's
	// liturgy (Planner.Plan), its template the liturgy's by default.
	name := plan.Service
	if plan.Template != "" {
		name = plan.Template
	}
	t, err := LoadTemplate(g.DataDir, name)
	if err != nil {
		return plan, err
	}
	mode, err := ModeByName(r.Mode)
	if err != nil {
		return plan, err
	}
	var guide studyGuide
	if isStudy(mode) {
		guide, err = loadStudyGuide(g.DataDir, name, plan)
		if err != nil {
			return plan, err
		}
	}
	view := func(code string) (View, error) {
		lang, err := LoadLang(g.DataDir, code)
		if err != nil {
			return View{}, err
		}
		texts, err := g.loadTexts(ctx, t, plan, lang)
		if err != nil {
			return View{}, err
		}
		nodes, err := Expand(t, plan, texts, lang)
		if err != nil {
			return View{}, err
		}
		v := buildView(nodes, plan, mode, lang, guide)
		if v.Commemoration, err = g.feastName(lang, plan.commemorationFeast); err != nil {
			return View{}, err
		}
		if tx, ok := texts[plan.commemorationRef]; ok {
			v.Commemoration = commemorationTitle(tx.Body)
		}
		return v, nil
	}
	left, err := view(r.Lang)
	if err != nil {
		return plan, err
	}
	if r.Lang2 == "" {
		return plan, Render(w, left)
	}
	right, err := view(r.Lang2)
	if err != nil {
		return plan, err
	}
	pv, err := NewParallelView(left, right)
	if err != nil {
		return plan, err
	}
	return plan, RenderParallel(w, pv)
}

// loadTexts loads the texts of the service in lang, completing missing ones
// from the language's fallbacks (the text keeps its own Lang).
func (g *Generator) loadTexts(ctx context.Context, t *Template, plan *Plan, lang *Lang) (map[string]corpus.Text, error) {
	ids := t.Refs()
	if plan.commemorationRef != "" {
		ids = append(ids, plan.commemorationRef)
	}
	for _, items := range plan.Slots {
		for _, it := range items {
			ids = append(ids, it.Ref)
		}
	}
	texts, err := g.Texts.Load(ctx, lang.Code, ids)
	if err != nil {
		return nil, err
	}
	for _, fb := range lang.Fallback {
		var missing []string
		for _, id := range ids {
			if _, ok := texts[id]; !ok {
				missing = append(missing, id)
			}
		}
		if len(missing) == 0 {
			break
		}
		more, err := g.Texts.Load(ctx, fb, missing)
		if err != nil {
			return nil, err
		}
		for id, tx := range more {
			texts[id] = tx
		}
	}
	return texts, nil
}

// Some Menaion headings also include instructions for the start of vespers.
func commemorationTitle(body string) string {
	plain, positions := hip.Plain(body)
	for _, marker := range []string{" аще хощет", " на малей вечерни", " на велицей вечерни", " на вечерни", " стихиры глас"} {
		if i := strings.Index(plain, marker); i >= 0 {
			body = string([]rune(body)[:positions[len([]rune(plain[:i]))]])
			plain = plain[:i]
		}
	}
	return strings.Join(strings.Fields(body), " ")
}

// feastName: the name of the feast id in lang, else in its fallbacks ("" for
// none).
func (g *Generator) feastName(lang *Lang, id string) (string, error) {
	if id == "" {
		return "", nil
	}
	if s := lang.Feasts[id]; s != "" {
		return s, nil
	}
	for _, code := range lang.Fallback {
		fl, err := LoadLang(g.DataDir, code)
		if err != nil {
			return "", err
		}
		if s := fl.Feasts[id]; s != "" {
			return s, nil
		}
	}
	return "", nil
}
