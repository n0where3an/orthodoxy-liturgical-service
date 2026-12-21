package orthlib

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

// The 6th hour of the Lenten weekdays and of Wednesday and Friday of the
// cheesefare week in the Triodion («на 6-м часе, тропарь пророчества…»):
// under tp.<day> (w<week>_<day>, cheesefare_wed, cheesefare_fri)
//
//	hour6.troparion                       the troparion of the prophecy
//	hour6.prokeimenon.<N>, .<N>.verse     the prokeimena before and after
//	hour6.reading.title, hour6.reading    «Пророчества Исаиина чтение.»
var (
	reHourBracket = regexp.MustCompile(`\s*\[[^\]]*\]`)
	// «на з-м часе тропарь пророчества», «таже поем тропарь пророчества»,
	// «на з-м часе тропарь, глас е» (Friday of the 1st week).
	reHourTroparion = regexp.MustCompile(`тропарь пророчества|^на з-м часе,? тропарь`)
	reHourProk      = regexp.MustCompile(`^(?:таже,? )?прокимен`)
)

// ImportLentenSixthHour parses the 6th hour's hymns and readings.
func ImportLentenSixthHour(root string) ([]corpus.Unit, []string, error) {
	var units []corpus.Unit
	var warnings []string
	type seg struct {
		id       string
		from, to int
	}
	parse := func(file string, segs func(d *Doc) []seg) error {
		path := filepath.Join(root, "triodion", "pt", file+".hip")
		d, err := LoadDoc(path)
		if err != nil {
			return err
		}
		for _, s := range segs(d) {
			got := parseSixthHour(d, s.from, s.to, "tp."+s.id, path)
			if len(got) < 6 {
				warnings = append(warnings, fmt.Sprintf("%s: %s: the 6th hour incomplete (%d units)", file, s.id, len(got)))
			}
			units = append(units, got...)
		}
		return nil
	}
	plainOf := func(d *Doc, i int) string { return strings.ToLower(hip.PlainString(CleanText(d.Paras[i].Text()))) }
	for _, lf := range triodionLentFiles {
		err := parse(lf.file, func(d *Doc) []seg {
			var out []seg
			for i := range d.Paras {
				plain := plainOf(d, i)
				m := reTLDay.FindStringSubmatch(plain)
				if m == nil || len(strings.Fields(plain)) > 12 {
					continue
				}
				if n := len(out); n > 0 && out[n-1].to < 0 {
					out[n-1].to = i
				}
				if strings.Contains(plain, "вечер") {
					continue
				}
				for _, dn := range lentDayNames {
					if dn.word == m[1] {
						out = append(out, seg{fmt.Sprintf("w%d_%s", lf.week, dn.id), i, -1})
					}
				}
			}
			if n := len(out); n > 0 && out[n-1].to < 0 {
				out[n-1].to = len(d.Paras)
			}
			return out
		})
		if err != nil {
			return nil, warnings, err
		}
	}
	// Wednesday and Friday of the cheesefare week: «в туюжде среду сырную
	// поем часы… с поклоны», «в тойже пяток сырный…».
	err := parse("sedm_syrn", func(d *Doc) []seg {
		var out []seg
		for i := range d.Paras {
			plain := plainOf(d, i)
			for _, x := range []struct{ head, id string }{{"в туюжде среду сырную", "cheesefare_wed"}, {"в тойже пяток сырный", "cheesefare_fri"}} {
				if strings.HasPrefix(plain, x.head) {
					out = append(out, seg{x.id, i, min(i+40, len(d.Paras))})
				}
			}
		}
		return out
	})
	if err != nil {
		return nil, warnings, err
	}
	return units, warnings, nil
}

func parseSixthHour(d *Doc, from, to int, prefix, path string) []corpus.Unit {
	var units []corpus.Unit
	seen := map[string]bool{}
	add := func(key, kind, body string, tone int) {
		body = strings.TrimSpace(CleanText(body))
		if body == "" || seen[key] {
			return
		}
		seen[key] = true
		units = append(units, corpus.Unit{ID: prefix + "." + key, Book: "triodion", Kind: kind, Tone: tone, Lang: "cu",
			Body: body, SourceID: "orthlib.triodion_postnaya", Meta: map[string]any{"file": filepath.Base(path)}})
	}
	// cut: the Unicode text of plain[a:b].
	cut := func(text, plain string, a, b int) string {
		_, pos := hip.Plain(text)
		return uni(text, pos, plain, a, b)
	}
	started, troparion := false, false
	nProk := 0
	var reading []string
	inReading := false
	for pi := from; pi < to && pi < len(d.Paras); pi++ {
		text := CleanText(pageRef.ReplaceAllString(d.Paras[pi].Text(), ""))
		plain := strings.ToLower(hip.PlainString(text))
		if plain == "" {
			continue
		}
		if !started {
			if m := reHourTroparion.FindStringIndex(plain); m != nil {
				i := m[0]
				started = true
				tone := toneOf(cut(text, plain, i, len(plain)))
				if j := strings.Index(plain[i:], ":"); j >= 0 && len(strings.Fields(plain[i+j+1:])) >= 4 {
					add("hour6.troparion", "troparion", cut(text, plain, i+j+1, len(plain)), tone)
					troparion = true
				}
				for pj := pi + 1; !troparion && pj < to; pj++ {
					t := CleanText(pageRef.ReplaceAllString(d.Paras[pj].Text(), ""))
					p := strings.ToLower(hip.PlainString(t))
					if len(strings.Fields(p)) < 4 {
						continue
					}
					if k := strings.Index(p, "слава, и ныне"); k > 0 { // «… слава, и ныне, тойже.»
						t = cut(t, p, 0, k)
					}
					add("hour6.troparion", "troparion", t, tone)
					troparion, pi = true, pj
				}
			}
			continue
		}
		switch {
		case reHourProk.MatchString(plain):
			if inReading && len(reading) > 0 {
				add("hour6.reading", "reading", strings.Join(reading, "\n"), 0)
				inReading = false
			}
			nProk++
			c := strings.Index(plain, ":")
			if c < 0 {
				continue
			}
			tone := toneOf(cut(text, plain, 0, c+1))
			body := plain[c+1:]
			prokEnd := len(plain)
			verse := ""
			if v := strings.Index(body, "стих"); v >= 0 {
				prokEnd = c + 1 + v
				vs := c + 1 + v + len("стих")
				if k := strings.Index(plain[vs:], ":"); k >= 0 {
					vs += k + 1
				}
				ve := len(plain)
				if k := strings.IndexAny(plain[vs:], ".;"); k >= 0 {
					ve = vs + k + 1
				}
				verse = cut(text, plain, vs, ve)
			}
			add(fmt.Sprintf("hour6.prokeimenon.%d", nProk), "prokeimenon", cut(text, plain, c+1, prokEnd), tone)
			add(fmt.Sprintf("hour6.prokeimenon.%d.verse", nProk), "verse", verse, 0)
			if nProk == 2 {
				return units
			}
		case nProk == 1 && !inReading && strings.Contains(plain, "чтение") &&
			len(strings.Fields(reHourBracket.ReplaceAllString(plain, ""))) <= 8:
			// «Пророчества Исаиина чтение. [Глава а, ст. а-к.]»
			_, pos := hip.Plain(text)
			title := reHourBracket.ReplaceAllString(uni(text, pos, plain, 0, strings.Index(plain, "чтение")+len("чтение")), "")
			add("hour6.reading.title", "title", strings.TrimSpace(title)+".", 0)
			inReading = true
		case inReading:
			reading = append(reading, text)
		}
	}
	return units
}
