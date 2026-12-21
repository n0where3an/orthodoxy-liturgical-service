package orthlib

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

// ImportHolyWeekHours reads the kontakion and Ezekiel prophecy from the
// Triodion. Gospel divisions follow Настольная книга священнослужителя,
// том 1, «Чтение Четвероевангелия» (nine readings over three days).
func ImportHolyWeekHours(root string) ([]corpus.Unit, []string, error) {
	var units []corpus.Unit
	var warnings []string
	books := map[string]*Book{}
	for _, day := range []struct {
		file, id string
		gospels  [3]string
	}{
		{"pn_vel.hip", "great_mon", [3]string{"Mt_1:1-16:12", "Mt_16:13-28:20", "Mk_1:1-9:16"}},
		{"vt_vel.hip", "great_tue", [3]string{"Mk_9:17-16:20", "Lk_1:1-8:39", "Lk_8:40-16:18"}},
		{"sr_vel.hip", "great_wed", [3]string{"Lk_16:19-24:53", "Jn_1:1-7:36", "Jn_7:37-13:32"}},
	} {
		path := filepath.Join(root, "triodion", "pt", day.file)
		d, err := LoadDoc(path)
		if err != nil {
			return nil, warnings, err
		}
		prefix := "tp." + day.id
		prophecy := parseSixthHour(d, 0, len(d.Paras), prefix, path)
		if len(prophecy) != 7 {
			warnings = append(warnings, fmt.Sprintf("%s: incomplete prophecy (%d units)", day.file, len(prophecy)))
		}
		units = append(units, prophecy...)
		found := false
		for i, p := range d.Paras {
			heading := CleanText(p.Text())
			if !strings.Contains(strings.ToLower(hip.PlainString(heading)), "кондак, глас") {
				continue
			}
			for _, next := range d.Paras[i+1:] {
				body := CleanText(next.Text())
				if body == "" || strings.HasPrefix(strings.ToLower(hip.PlainString(body)), "подобен") {
					continue
				}
				units = append(units, corpus.Unit{ID: prefix + ".kontakion", Book: "triodion", Kind: "kontakion", Tone: toneOf(heading), Lang: "cu", Body: body, SourceID: "orthlib.triodion_postnaya", Meta: map[string]any{"file": day.file}})
				found = true
				break
			}
			break
		}
		if !found {
			warnings = append(warnings, day.file+": missing kontakion")
		}
		for i, ref := range day.gospels {
			id := fmt.Sprintf("lect.%s.hour%d.gospel", day.id, 3*(i+1))
			if err := addReading(root, books, &units, &warnings, id, ref); err != nil {
				return nil, warnings, err
			}
		}
	}
	return units, warnings, nil
}
