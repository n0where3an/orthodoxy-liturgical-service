package orthlib

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
)

// reServiceWarning: a warning about a service of the Menaion begins with the
// key of the service or of its unit («me.03.26: …», «me.10.03.lit.rubric: …»).
var reServiceWarning = regexp.MustCompile(`^(me\.(\d\d\.\d\d)([a-z]*))[.:]`)

// serviceGaps: what a warning misses → the unit that fills the gap.
var serviceGaps = []struct{ text, unit string }{
	{warnNoTroparion, "troparion.1"},
	{warnNoApostle, "lit.apostle"},
	{warnNoGospel, "lit.gospel"},
}

// commonTroparion: services with a sign whose saint has no troparion of his
// own: the General Menaion's is right, nothing to report (27 May: the
// doxology is for the relics of St Nilus, whose service is on 7 December).
var commonTroparion = map[string]bool{"me.05.27": true}

const (
	warnNoTroparion = "no troparion found"
	warnNoApostle   = "no Apostle pericope"
	warnNoGospel    = "no Gospel pericope"
)

// ServiceWarnings finishes the warnings about the services of the Menaion,
// after all the supplements:
//
//   - a service without a sign whose missing text the General Menaion gave:
//     no warning, this is the ordinary order; nor when another book gave
//     it (the Archangel's troparion of 26 March, from the Typikon);
//   - any other: with the sign and the title of the service, and what was
//     taken from the General Menaion.
//
// The other warnings are left as they are.
func ServiceWarnings(units []corpus.Unit, warnings []string) []string {
	signs := map[string]string{} // MM.DD → the highest sign of the Typikon
	titles := map[string]string{}
	great := map[string]bool{}
	from := map[string]string{} // unit → the General Menaion's
	own := map[string]bool{}    // the units other books gave
	for _, u := range units {
		switch {
		case strings.HasPrefix(u.ID, "ty."):
			parts := strings.Split(u.ID, ".")
			if sign, _ := u.Meta["sign"].(string); len(parts) == 5 && parts[3] == "sign" {
				if day := parts[1] + "." + parts[2]; signs[day] == "" || SignRank[sign] > SignRank[signs[day]] {
					signs[day] = sign
				}
			}
		case strings.HasPrefix(u.ID, "me."):
			parts := strings.SplitN(u.ID, ".", 4)
			if len(parts) < 4 {
				continue
			}
			p := strings.Join(parts[:3], ".")
			if parts[3] == "title" {
				titles[p] = strings.Join(strings.Fields(u.Body), " ")
			}
			// As SupplementFromGeneralMenaion: the stichera of great vespers.
			if strings.HasPrefix(parts[3], "gvespers.lic.") || strings.HasPrefix(parts[3], "gvespers.aposticha.") {
				if src, _ := u.Meta["copied_from"].(string); src == "" {
					great[p] = true
				}
			}
			if src, _ := u.Meta["copied_from"].(string); strings.HasPrefix(src, "om.") {
				from[u.ID] = src
			} else {
				own[u.ID] = true
			}
		}
	}
	var out []string
	for _, w := range warnings {
		m := reServiceWarning.FindStringSubmatch(w)
		if m == nil {
			out = append(out, w)
			continue
		}
		p, sign := m[1], ""
		if m[3] == "" { // the Typikon's sign is the main service's
			sign = signs[m[2]]
		}
		if sign == "none" {
			sign = ""
		}
		src, given := "", false
		for _, g := range serviceGaps {
			if strings.Contains(w, g.text) {
				src, given = from[p+"."+g.unit], own[p+"."+g.unit]
			}
		}
		if given || src != "" && (sign == "" && !great[p] || strings.Contains(w, warnNoTroparion) && commonTroparion[p]) {
			continue
		}
		label := "sign: " + sign
		switch {
		case sign == "" && great[p]:
			label = "no sign in the Typikon, great vespers in the Menaion"
		case sign == "":
			label = "no sign"
		}
		title := titles[p]
		if title == "" {
			title = "no title"
		} else {
			title = "«" + title + "»"
		}
		if src != "" {
			w += "; taken from the General Menaion: " + src
		}
		out = append(out, fmt.Sprintf("%s [%s; %s]", w, label, title))
	}
	return out
}
