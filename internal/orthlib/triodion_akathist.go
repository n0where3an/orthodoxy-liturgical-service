package orthlib

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

// The matins of the Akathist Saturday (the 5th Saturday of Great Lent,
// «Похвала Пресвятой Богородицы»; Триодь постная, sub_akaf), under
// tp.sat_akathist:
//
//	akathist.ikos.<N>, akathist.kontakion.<N>  the ikoi 1–12 and kontakia
//	                                           2–13 of the Akathist
//	akathist_canon.ode.<O>.irmos, .troparion.<K>, .katavasia
//	                                           Joseph's canon «Радости
//	                                           приятелище…» (the acrostic's
//	                                           letters left out)
//	canon.<c>.ode.<o>.irmos, .<k>.<kind>, .katavasia
//	                                           the Triodion's four-ode canons
//	                                           of the odes 6–9 (as the Lenten
//	                                           weekdays' triodes)
//	matins.akathist.sedalen                    after the 3rd ode
//	matins.praises.sticheron.<N>, matins.praises.glory_now
//
// The Saturday's rubrics (the Akathist read in four stations, the canons)
// are the template's (internal/liturgy/akathist_matins.go).

var (
	reAkStation = regexp.MustCompile(`^\S{1,3} (икос|кондак) \S{1,3}:`)
	reAkIrmos   = regexp.MustCompile(`^(?:иный\.?\s*)?ирмос(?:,\s*глас [^:]*)?:\s*(.*)$`)
)

// akathistLetter drops the letter of the acrostic printed before a
// troparion («Х Христову книгу…», «АЧистоты сокровище…»).
func akathistLetter(text string) string {
	rs := []rune(strings.TrimSpace(text))
	if len(rs) > 2 && unicode.IsUpper(rs[0]) {
		i := 1
		for i < len(rs) && unicode.Is(unicode.Mn, rs[i]) {
			i++
		}
		switch {
		case i < len(rs) && rs[i] == ' ':
			return strings.TrimSpace(string(rs[i+1:]))
		case i < len(rs) && unicode.IsUpper(rs[i]):
			return string(rs[i:])
		}
	}
	return string(rs)
}

// ImportAkathistMatins parses the Akathist Saturday's matins.
func ImportAkathistMatins(root string) ([]corpus.Unit, []string) {
	path := filepath.Join(root, "triodion", "pt", "sub_akaf.hip")
	d, err := LoadDoc(path)
	if err != nil {
		return nil, []string{err.Error()}
	}
	units := parseAkathistMatins(d, "tp.sat_akathist", path)
	have := map[string]bool{}
	for _, u := range units {
		have[strings.TrimPrefix(u.ID, "tp.sat_akathist.")] = true
	}
	var warnings []string
	for _, k := range []string{"akathist.ikos.12", "akathist.kontakion.13", "akathist_canon.ode.1.troparion.1",
		"akathist_canon.ode.4.troparion.1", "akathist_canon.ode.9.troparion.1", "canon.2.ode.9.katavasia",
		"matins.akathist.sedalen", "matins.praises.sticheron.3", "matins.praises.glory_now"} {
		if !have[k] {
			warnings = append(warnings, "sub_akaf: no "+k)
		}
	}
	return units, warnings
}

func parseAkathistMatins(d *Doc, prefix, path string) []corpus.Unit {
	var units []corpus.Unit
	seen := map[string]bool{}
	tone := 0 // the tone of the canon being read
	add := func(key, kind, body string) {
		body = strings.TrimSpace(CleanText(body))
		if body == "" || seen[key] {
			return
		}
		seen[key] = true
		t := 0
		if kind == "irmos" {
			t = tone
		}
		units = append(units, corpus.Unit{ID: prefix + "." + key, Book: "triodion", Kind: kind, Tone: t, Lang: "cu",
			Body: body, SourceID: "orthlib.triodion_postnaya", Meta: map[string]any{"file": filepath.Base(path)}})
	}
	// cue: the irmos's first words after its heading («Иный. Ирмос, глас
	// е: От кита пророка:»).
	cue := func(text, plain string) string {
		i := strings.Index(plain, ":")
		if i < 0 {
			return text
		}
		_, pos := hip.Plain(text)
		return uni(text, pos, plain, i+1, len(plain))
	}
	// rest: the text after the first colon, "" when little follows.
	rest := func(text, plain string) string {
		i := strings.Index(plain, ":")
		if i < 0 || len(strings.Fields(plain[i+1:])) < 3 {
			return ""
		}
		_, pos := hip.Plain(text)
		return uni(text, pos, plain, i+1, len(plain))
	}
	var (
		ikos, kontakion = 0, 1
		ode, c, k, n    int
		part            string // ak (the Akathist's canon) | tri (a triode)
		fourOde         bool   // «таже четверопеснец»: the next ode is the triodes'
		expect          string
		section         string // praises
	)
	for _, p := range d.Paras {
		text := CleanText(pageRef.ReplaceAllString(p.Text(), ""))
		plain := strings.ToLower(hip.PlainString(text))
		if plain == "" {
			continue
		}
		words := len(strings.Fields(plain))
		if expect != "" && !strings.HasPrefix(plain, "подобен") {
			add(expect, "sedalen", text)
			expect = ""
			continue
		}
		switch {
		case strings.HasPrefix(plain, "на трапезе"), strings.HasPrefix(plain, "на литургии"):
			return units
		case reAkStation.MatchString(plain):
			if strings.Contains(plain[:strings.Index(plain, ":")], "икос") {
				ikos++
				add(fmt.Sprintf("akathist.ikos.%d", ikos), "ikos", rest(text, plain))
			} else {
				kontakion++
				add(fmt.Sprintf("akathist.kontakion.%d", kontakion), "kontakion", rest(text, plain))
			}
		case strings.HasPrefix(plain, "таже четверопеснец"):
			fourOde = true
			tone = toneOf(text)
		case strings.HasPrefix(plain, "творение") && strings.Contains(plain, "радости приятелище"):
			tone = 4 // «[аще ли храм бцды…] глас д.»: the Akathist's canon
		case reTPOde.MatchString(plain) && words <= 4:
			m := reTPOde.FindStringSubmatchIndex(plain)
			_, pos := hip.Plain(text)
			ode = uniNumeral(text, pos, plain, m[2], m[3])
			part, c, n = "ak", 0, 0
			if fourOde {
				part, fourOde = "tri", false
			}
		case ode == 0:
		case strings.HasPrefix(plain, "седален"):
			expect = "matins.akathist.sedalen"
		case strings.HasPrefix(plain, "катавасиа"):
			add(fmt.Sprintf("akathist_canon.ode.%d.katavasia", ode), "irmos", rest(text, plain))
			part = "" // the ode ends; rubrics, the Akathist's stations follow
		case reAkIrmos.MatchString(plain):
			short := words <= 8 && strings.HasSuffix(strings.TrimSpace(plain), ":")
			switch {
			case strings.HasPrefix(plain, "иный") || part == "tri" && c == 0:
				part, c, k = "tri", c+1, 0
				if t := toneOf(text); t > 0 {
					tone = t
				}
				add(fmt.Sprintf("canon.%d.ode.%d.irmos", c, ode), "irmos", cue(text, plain))
			case part == "ak" && short:
				tone = 4
				add(fmt.Sprintf("akathist_canon.ode.%d.irmos", ode), "irmos", cue(text, plain))
			case part == "tri" && !short: // the irmos in full after the triodes ends the ode
				add(fmt.Sprintf("canon.%d.ode.%d.katavasia", c, ode), "irmos", rest(text, plain))
				part = ""
			}
		case strings.HasPrefix(plain, "на хвалитех"):
			section, n = "praises", 0
		case section == "praises" && strings.HasPrefix(plain, "слава"):
			expect = "matins.praises.glory_now"
		case section == "praises" && words >= 8:
			n++
			add(fmt.Sprintf("matins.praises.sticheron.%d", n), "sticheron", text)
		case strings.HasPrefix(plain, "ексапостиларий"), strings.HasPrefix(plain, "славословие"):
			part = ""
		case part == "ak" && words >= 8 && !reTPRubricPara.MatchString(plain) && !strings.HasPrefix(plain, "ектени"):
			n++
			add(fmt.Sprintf("akathist_canon.ode.%d.troparion.%d", ode, n), "troparion", akathistLetter(text))
		case part == "tri":
			kind, body := "troparion", text
			switch {
			case strings.HasPrefix(plain, "трочен"):
				kind, body = "triadikon", rest(text, plain)
			case strings.HasPrefix(plain, "бгородичен"):
				kind, body = "theotokion", rest(text, plain)
			case strings.HasPrefix(plain, "стих"):
				kind, body = "refrain", rest(text, plain)
			case reTLRefrain.MatchString(plain):
				kind = "refrain"
			case words < 6 || strings.HasPrefix(plain, "ектени"):
				continue
			}
			k++
			add(fmt.Sprintf("canon.%d.ode.%d.%d.%s", c, ode, k, kind), kind, body)
		}
	}
	return units
}
