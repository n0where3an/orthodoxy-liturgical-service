package orthlib

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

// serviceEditor completes the units of a service of the Menaion with the
// texts the common parsers do not know, found by their words.
type serviceEditor struct {
	d             *Doc
	service       string // me.MM.DDpn
	units         []corpus.Unit
	byID          map[string]int
	texts, plains []string // the paragraphs, and folded (foldPlain)
	err           error    // the first text not found
}

// newServiceEditor: the units of service parsed from d, without those of
// the keys in drop.
func newServiceEditor(d *Doc, service string, units []corpus.Unit, drop ...string) *serviceEditor {
	e := &serviceEditor{d: d, service: service, byID: map[string]int{}}
	for _, u := range units {
		if slices.Contains(drop, strings.TrimPrefix(u.ID, service+".")) {
			continue
		}
		e.byID[u.ID] = len(e.units)
		e.units = append(e.units, u)
	}
	for _, p := range d.Paras {
		text := CleanText(p.Text())
		e.texts, e.plains = append(e.texts, text), append(e.plains, foldPlain(text))
	}
	return e
}

func foldPlain(s string) string {
	return strings.NewReplacer("й", "и", "и\u0306", "и").Replace(strings.ToLower(hip.PlainString(s)))
}

// put adds the unit service.key or replaces it.
func (e *serviceEditor) put(key, kind, body string, tone int, meta map[string]any) {
	if meta == nil {
		meta = map[string]any{}
	}
	meta["file"] = filepath.Base(e.d.Path)
	u := corpus.Unit{ID: e.service + "." + key, Book: "menaion", Kind: kind, Tone: tone, Lang: "cu",
		Body: body, SourceID: "orthlib.mineya", Meta: meta}
	if i, ok := e.byID[u.ID]; ok {
		e.units[i] = u
		return
	}
	e.byID[u.ID] = len(e.units)
	e.units = append(e.units, u)
}

// cut: the words of the paragraph with near from start up to end (folded;
// "" — to the end of the paragraph).
func (e *serviceEditor) cut(near, start, end string) string {
	for i, pl := range e.plains {
		if !strings.Contains(pl, near) {
			continue
		}
		plain, pos := hip.Plain(e.texts[i])
		plain = foldPlain(plain)
		a := strings.Index(plain, start)
		if a < 0 {
			continue
		}
		b := len(plain)
		if end != "" {
			k := strings.Index(plain[a:], end)
			if k < 0 {
				continue
			}
			b = a + k
		}
		return strings.TrimSpace(uni(e.texts[i], pos, plain, a, b))
	}
	if e.err == nil {
		e.err = fmt.Errorf("%s: no «%s…»", e.service, start)
	}
	return ""
}
