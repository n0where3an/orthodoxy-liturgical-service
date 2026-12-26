package orthlib

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

// Matins of the Festal Menaion (mineya/pm/<Месяц>) the monthly one has not:
// the Sunday after the Nativity (ms.after_nativity.matins.*) and the canons
// of patronal feasts (me.temple.<id>.matins.canon.1.*).

const kinsmenPrefix = "ms.after_nativity"

// templeCanons: a church's canon (data/calendar/temples.yaml, canon) that no
// day of the Menaion gives alone; from: the beginning of the heading of the
// first canon at matins; canon: its number from there;
// red: the file has the headings in red.
var templeCanons = []struct {
	id, file, from string
	canon          int
	red            bool
}{
	{"kazan_icon", "pm/Октябрь/22kazan.hip", "канон престей бцде, одигитрию", 2, false}, // the 1st: of the Hodegetria
	{"sergius", "pm/Сентябрь/25serg.hip", "канон престыя бцды", 2, false},               // the 1st: of the Theotokos
	{"seraphim", "jan/02seraf/02seraf.hip", "канон первый", 2, true},                    // the 1st: of the forefeast
}

// ImportFestalMenaion reads the matins of the Sunday after the Nativity and
// the canons of the churches.
func ImportFestalMenaion(root string) ([]corpus.Unit, []string, error) {
	mineya := filepath.Join(root, "mineya")
	units, err := parseKinsmen(filepath.Join(mineya, "pm", "Декабрь", "nedpor.hip"))
	if err != nil {
		return nil, nil, err
	}
	var warns []string
	for _, t := range templeCanons {
		path := filepath.Join(mineya, filepath.FromSlash(t.file))
		d, err := matinsFrom(path, t.from)
		if err != nil {
			return nil, nil, err
		}
		prefix := "me.temple." + t.id
		from := fmt.Sprintf("%s.matins.canon.%d.", prefix, t.canon)
		odes := map[int]bool{}
		parse := parsePlainMatins
		if t.red {
			parse = parseMenaionMatins
		}
		for _, u := range parse(d, prefix, path) {
			if !strings.HasPrefix(u.ID, from+"ode.") {
				continue
			}
			u.ID = prefix + ".matins.canon.1." + strings.TrimPrefix(u.ID, from)
			var o, n int
			if k, _ := fmt.Sscanf(u.ID, prefix+".matins.canon.1.ode.%d.troparion.%d", &o, &n); k == 2 {
				odes[o] = true
			}
			units = append(units, u)
		}
		if len(odes) != 8 {
			warns = append(warns, fmt.Sprintf("%s: canon %d has %d odes of 8", t.file, t.canon, len(odes)))
		}
	}
	return units, warns, nil
}

// matinsFrom: the document from the paragraph beginning with heading: the
// canon of the matins, past the vespers and the rubrics.
func matinsFrom(path, heading string) (*Doc, error) {
	d, err := LoadDoc(path)
	if err != nil {
		return nil, err
	}
	for i, p := range d.Paras {
		if strings.HasPrefix(strings.ToLower(hip.PlainString(p.Text())), heading) {
			return newDoc(d.Path, d.Paras[i:]), nil
		}
	}
	return nil, fmt.Errorf("%s: «%s…» not found", filepath.Base(path), heading)
}

// parseKinsmen: the matins of the kinsmen of the Lord. The feast's kontakion
// and ikos printed after the 3rd ode are left out (me.12.25).
func parseKinsmen(path string) ([]corpus.Unit, error) {
	d, err := matinsFrom(path, "канон. творение космы")
	if err != nil {
		return nil, err
	}
	units := parsePlainMatins(d, kinsmenPrefix, path)
	for _, u := range units {
		if u.ID == kinsmenPrefix+".matins.praises.glory" {
			return units, nil
		}
	}
	return nil, fmt.Errorf("%s: «Слава» of the praises not found", filepath.Base(path))
}

var (
	rePMCanon  = regexp.MustCompile(`^(ин |другий )?канон`)
	rePMOde    = regexp.MustCompile(`^песнь \S+\.( ирмос тойже:)?$`)
	rePMOther  = regexp.MustCompile(`^ин\.?,?( ирмос тойже:)?$`)
	rePMInline = regexp.MustCompile(`^(ирмос|бгородичен|икос):`)
)

// parsePlainMatins: the canons and the hymns with them of a file without red
// text (parseMenaionMatins knows the headings by it): the headings stand in
// paragraphs of their own, or before the colon («Ирмос: …»). The ikos is that
// after the 6th ode; of the praises, «Слава».
func parsePlainMatins(d *Doc, prefix, path string) []corpus.Unit {
	var units []corpus.Unit
	add := func(key, kind, heading, body string, tone int) {
		units = append(units, corpus.Unit{ID: prefix + ".matins." + key, Book: "menaion", Kind: kind, Tone: tone,
			Podoben: podobenOf(heading), Lang: "cu", Body: body, SourceID: "orthlib.mineya",
			Meta: map[string]any{"heading": heading, "file": filepath.Base(path)}})
	}
	canon, canons, ode := 0, 0, 0
	tones, irmoi, n := map[int]int{}, map[int]string{}, map[string]int{}
	section, expect, heading, tone := "", "", "", 0
	for _, p := range d.Paras {
		text := CleanText(pageRef.ReplaceAllString(p.Text(), ""))
		plain := strings.ToLower(hip.PlainString(text))
		base := fmt.Sprintf("canon.%d.ode.%d", canon, ode)
		same := func() {
			if ir := irmoi[ode]; ir != "" && strings.Contains(plain, "ирмос тойже") {
				add(fmt.Sprintf("canon.%d.ode.%d.irmos", canon, ode), "irmos", text, ir, tones[canon])
			}
		}
		open := func(what string) {
			section, expect, heading, tone = what, what, text, toneOf(text)
		}
		switch {
		case text == "":
		case strings.HasPrefix(plain, "на хвалитех"):
			section, expect = "praises", ""
		case section != "praises" && rePMCanon.MatchString(plain):
			canons++
			canon, section = canons, "canon"
			if tones[canon] = toneOf(text); tones[canon] == 0 {
				tones[canon] = tones[canon-1] // «глас тойже»
			}
		case rePMOde.MatchString(plain):
			if o := odeNumber(text); o != ode {
				if ode = o; o > 1 {
					canon = 1
				}
			}
			section = "canon"
			same()
		case section == "canon" && rePMOther.MatchString(plain):
			canon++
			same()
		case rePMInline.MatchString(plain):
			head, body, _ := strings.Cut(text, ":")
			body = strings.TrimSpace(body)
			switch {
			case strings.HasPrefix(plain, "икос"):
				if ode == 6 {
					add("ikos.1", "ikos", head, body, 0)
				}
			case section != "canon":
			case strings.HasPrefix(plain, "ирмос"):
				if canon == 1 {
					irmoi[ode] = body
				}
				add(base+".irmos", "irmos", head, body, tones[canon])
			default:
				add(base+".theotokion", "theotokion", head, body, 0)
			}
		case strings.HasPrefix(plain, "катавасиа") || strings.HasPrefix(plain, "на ф-й песни"):
		case strings.HasPrefix(plain, "седален"):
			open("sedalen")
		case strings.HasPrefix(plain, "кондак"):
			section, expect = "kontakion", ""
		case strings.HasPrefix(plain, "светилен"):
			open("exapostilarion")
		case section != "canon" && expect != "" && strings.HasPrefix(plain, "подобен"):
			heading += " " + text
		case section != "canon" && strings.HasPrefix(plain, "слава"):
			expect, heading, tone = "glory", text, toneOf(text)
		case section != "canon" && strings.HasPrefix(plain, "и ныне"):
			expect, heading, tone = "theotokion", text, toneOf(text)
		case section == "canon" && ode == 0:
			if t := toneOf(text); t > 0 {
				tones[canon] = t // «Творение… Глас д.» under the title
			}
		case section == "canon":
			n[base]++
			add(fmt.Sprintf("%s.troparion.%d", base, n[base]), "canon_troparion", "", text, 0)
		case expect == "sedalen" || expect == "exapostilarion":
			add(section+".1", section, heading, text, tone)
			expect = ""
		case section == "sedalen" && expect != "":
			kind := "sedalen"
			if expect == "theotokion" {
				kind = expect
			}
			add("sedalen."+expect, kind, heading, text, tone)
			expect = ""
		case section == "praises" && expect == "glory":
			add("praises.glory", "sticheron", heading, text, tone)
			return units
		}
	}
	return units
}
