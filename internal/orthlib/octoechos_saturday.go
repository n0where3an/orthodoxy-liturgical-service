package orthlib

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

var saturdayHeading = regexp.MustCompile(`^в субботу,? (на литургии )?бл(а)?женн[ыа]`)

// ImportSaturdayBeatitudes reads the six hymns, skipping the interleaved
// verses (unlabelled in tone 1, omitted in tone 8).
func ImportSaturdayBeatitudes(root string) ([]corpus.Unit, []string) {
	var units []corpus.Unit
	var warnings []string
	for tone := 1; tone <= 8; tone++ {
		file := fmt.Sprintf("%d_7sb.hip", tone)
		d, err := LoadDoc(filepath.Join(root, "octoih", "oc", file))
		if err != nil {
			warnings = append(warnings, err.Error())
			continue
		}
		var hymns []corpus.Unit
		started := false
		for _, p := range d.Paras {
			body := CleanText(p.Text())
			s := strings.ToLower(hip.PlainString(body))
			if !started {
				started = saturdayHeading.MatchString(s)
				continue
			}
			if strings.HasPrefix(s, "конец ") {
				break
			}
			key, kind := fmt.Sprint(len(hymns)+1), "troparion"
			switch {
			case strings.HasPrefix(s, "стих:"), strings.HasPrefix(s, "блжени "), strings.HasPrefix(s, "радуйтеся и веселитеся"), s == "":
				continue
			case reSLGlory.MatchString(s):
				key = "glory"
				body = afterColon(body, 5)
			case reSLNow.MatchString(s):
				key, kind = "now", "theotokion"
				body = afterColon(body, 5)
			}
			if body == "" || (len(hymns) == 4) != (key == "glory") || (len(hymns) == 5) != (key == "now") {
				break
			}
			hymns = append(hymns, corpus.Unit{ID: fmt.Sprintf("oc.%d.sat.lit.beatitudes.%s", tone, key), Book: "octoechos", Kind: kind, Tone: tone, Lang: "cu", Body: body, SourceID: "orthlib.octoechos", Meta: map[string]any{"file": file}})
		}
		if len(hymns) != 6 {
			warnings = append(warnings, fmt.Sprintf("%s: got %d Saturday beatitudes, want 6", file, len(hymns)))
			continue
		}
		units = append(units, hymns...)
	}
	return units, warnings
}
