package orthlib

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

// ImportHolyWeekVespers extracts the evening sections of the first three
// days of Holy Week. Each has two readings (Exodus, Job) and a Gospel.
func ImportHolyWeekVespers(root string) ([]corpus.Unit, []string, error) {
	var units []corpus.Unit
	var warnings []string
	books := map[string]*Book{}
	for _, day := range []struct {
		file, id, gospel string
		count            int
	}{
		{"pn_vel.hip", "great_mon", "Mt_24:3-35", 6},
		{"vt_vel.hip", "great_tue", "Mt_24:36-26:2", 6},
		{"sr_vel.hip", "great_wed", "Mt_26:6-16", 10},
	} {
		d, err := LoadDoc(filepath.Join(root, "triodion", "pt", day.file))
		if err != nil {
			return nil, warnings, err
		}
		start := len(units)
		add := func(key, kind, body string, tone int) {
			units = append(units, corpus.Unit{ID: "tp." + day.id + ".vespers." + key, Book: "triodion", Kind: kind, Tone: tone, Lang: "cu", Body: strings.TrimSpace(body), SourceID: "orthlib.triodion_postnaya", Meta: map[string]any{"file": day.file}})
		}
		active, glory, reading := false, false, false
		tone, n, prok := 1, 0, 0
		for _, p := range d.Paras {
			text := CleanText(pageRef.ReplaceAllString(p.Text(), ""))
			plain := hip.PlainString(text)
			if plain == "" {
				continue
			}
			if !active {
				active = strings.Contains(plain, "на гдси воззвах") && strings.Contains(plain, "поставим стихов")
				continue
			}
			if reading {
				add(fmt.Sprintf("reading.%d", prok), "reading", text, 0)
				if prok == 2 {
					break
				}
				reading = false
				continue
			}
			if strings.HasPrefix(plain, "прокимен") {
				prok++
				key := fmt.Sprintf("prokeimenon.%d", prok)
				gfProkeimenon(text, plain, func(body, verse string, t int) {
					add(key, "prokeimenon", body, t)
					add(key+".verse", "verse", verse, 0)
				})
				continue
			}
			if strings.HasPrefix(plain, "исхода чтение") || strings.HasPrefix(plain, "иова чтение") {
				add(fmt.Sprintf("reading.%d.title", prok), "title", readingTitle(text, plain), 0)
				reading = true
				continue
			}
			if strings.Contains(plain, "вход со еиглием") || prok > 0 {
				continue
			}
			_, pos := hip.Plain(text)
			from, to := 0, len(plain)
			if strings.HasPrefix(plain, "слава, и ныне") {
				glory = true
				if t := toneOf(text); t != 0 {
					tone = t
				}
				if !strings.Contains(plain, ":") {
					continue
				} // Wednesday: the heading names Kassia.
				from = strings.Index(plain, ":") + 1
			} else if m := reTVTone.FindStringIndex(plain); m != nil {
				tone = toneOf(text)
				from = m[1]
			}
			if strings.HasSuffix(plain, " дважды.") {
				to -= len(" дважды.")
			}
			body := capitalizeFirst(strings.TrimSpace(uni(text, pos, plain, from, to)))
			if glory {
				add("lic.glory_now", "sticheron", body, tone)
				glory = false
			} else {
				n++
				add(fmt.Sprintf("lic.sticheron.%d", n), "sticheron", body, tone)
			}
		}
		if n != day.count || len(units)-start != day.count+9 {
			warnings = append(warnings, fmt.Sprintf("%s: %d stichera, %d vespers units", day.file, n, len(units)-start))
		}
		if err := addReading(root, books, &units, &warnings, "lect."+day.id+".vespers.gospel", day.gospel); err != nil {
			return nil, warnings, err
		}
	}
	return units, warnings, nil
}
