package orthlib

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

// Days of the Menaion whose file needs care before it is parsed: a second
// service printed whole after the day's, headings missing or misprinted.

// secondServices: the days with a second service printed after the day's
// under its own title: the beginning of that title. Such a service (a
// polyeleos, a vigil) is not sung with the day's: its praises, aposticha and
// readings are its own. It is kept apart as the local service <day>m, sung
// with -temple <day>m; the day keeps its own saint.
var secondServices = map[string]string{
	"me.06.27": "в тойже день поется служба", // of thanksgiving for the victory at Poltava; the day: St Sampson
	"me.07.28": "служба явлению",             // of the Smolensk icon; the day: the apostles Prochorus and others
	"me.08.24": "служба иже во стых",         // of St Peter of Moscow; the day: St Eutyches
	"me.10.19": "служба стаго",               // of St John of Rila; the day: the prophet Joel and the martyr Varus
}

// leadingSecondServices: the days whose second service, printed after the
// day's under its own title, is the day's main one (with the great vespers
// and the polyeleos); the first one becomes the additional service <day>p.
// 9 May: the translation of the relics of St Nicholas after the prophet
// Isaiah and the martyr Christopher (Типикон: «Служба святителя»).
var leadingSecondServices = map[string]string{
	"me.05.09": "служба иже во стых оца нашего николаа",
	// Мч. Фалалей и обретение мощей свт. Алексия (полиелей): «Служба его
	// писана по сей службе».
	"me.05.20": "служба на обретение мощей",
}

// parseLeadingSecondService parses such a day: the second service as the
// day's, the first one as <day>p.
func parseLeadingSecondService(d *Doc, path, prefix, service, heading string) ([]corpus.Unit, error) {
	n := 0
	for i, p := range d.Paras {
		if strings.HasPrefix(strings.ToLower(hip.PlainString(p.Text())), heading) {
			n = i
			break
		}
	}
	if n == 0 {
		return nil, fmt.Errorf("%s: the main service («%s…») not found", filepath.Base(path), heading)
	}
	first, err := parseServiceDoc(d.head(n), path, prefix+"p", service+"p")
	if err != nil {
		return nil, err
	}
	main, err := parseServiceDoc(newDoc(d.Path, d.Paras[n:]), path, prefix, service)
	if err != nil {
		return nil, err
	}
	return append(main, first...), nil
}

// parseSecondService parses such a day: its service and the second one.
func parseSecondService(d *Doc, path, prefix, service, heading string) ([]corpus.Unit, error) {
	n := 0
	for i, p := range d.Paras {
		if strings.HasPrefix(strings.ToLower(hip.PlainString(p.Text())), heading) {
			n = i
			break
		}
	}
	if n == 0 {
		return nil, fmt.Errorf("%s: the second service («%s…») not found", filepath.Base(path), heading)
	}
	units, err := parseServiceDoc(d.head(n), path, prefix, service)
	if err != nil {
		return nil, err
	}
	own, err := parseServiceDoc(newDoc(d.Path, d.Paras[n:]), path, prefix+"m", service+"m")
	if err != nil {
		return nil, err
	}
	title := strings.TrimRight(CleanText(pageRef.ReplaceAllString(d.Paras[n].Text(), "")), ".")
	for _, u := range own {
		// «И ныне, богородичен. Тропарь, глас а:»: the text under the heading
		// is the troparion, not the theotokion of the aposticha.
		if (u.ID == prefix+"m.vespers.aposticha.theotokion" || u.ID == prefix+"m.gvespers.aposticha.now") &&
			strings.Contains(hip.PlainString(fmt.Sprint(u.Meta["heading"])), "тропарь") {
			continue
		}
		if u.ID == prefix+"m.title" || strings.HasPrefix(u.ID, prefix+"m.vespers.lic.") && strings.HasPrefix(u.Body, "[") {
			continue // (the second: a reading after «И ныне», taken for the theotokion)
		}
		// The victory of Poltava gives two prokeimena with their verses to
		// choose from («Или: Господи сил с нами»): the first one.
		for _, k := range []string{"prok", "prok_verse"} {
			if v, ok := u.Meta[k].(string); ok {
				u.Meta[k], _, _ = strings.Cut(v, " И҆лѝ: ")
			}
		}
		if _, ok := u.Meta["title"]; ok {
			u.Meta["title"] = title
		}
		units = append(units, u)
	}
	return append(units, corpus.Unit{ID: prefix + "m.title", Book: "menaion", Kind: "title", Lang: "cu",
		Body: title, SourceID: "orthlib.mineya", Meta: map[string]any{"title": title, "file": filepath.Base(path)}}), nil
}

// headingFix restores a heading of an ode: before the paragraph beginning
// with `before` (plain text), or instead of the heading there.
type headingFix struct {
	before, heading string
	replace         bool
}

// headingErrata: the headings of odes the files lack or misprint; without
// them the odes run together and the canon has a gap.
var headingErrata = map[string]headingFix{
	"me.05.30": {before: "утверди наш ум и сердца", heading: "Пѣ́снь г҃. І҆рмо́съ:"},
	"me.10.10": {before: "руце распростер даниил", heading: "Пѣ́снь и҃. І҆рмо́съ:"},
	"me.08.24": {before: "седмерицею пещь халдейский", heading: "Пѣ́снь и҃. І҆рмо́съ:", replace: true}, // «Песнь з.» twice
}

func fixHeadings(d *Doc, prefix string) (*Doc, error) {
	if prefix == "me.09.01" {
		// After the service: «Подобает ведати: Аще прилучится первый день
		// месяца септемвриа в неделю…», its small and great vespers, matins and
		// liturgy in rubrics. They are the planner's, not the service's.
		for i, p := range d.Paras {
			if strings.Contains(strings.ToLower(hip.PlainString(p.Text())), "аще прилучится первый день") {
				return d.head(i), nil
			}
		}
		return nil, fmt.Errorf("%s: the rubric of a Sunday not found", filepath.Base(d.Path))
	}
	fix, ok := headingErrata[prefix]
	if !ok {
		return d, nil
	}
	for i, p := range d.Paras {
		if !strings.HasPrefix(strings.ToLower(hip.PlainString(p.Text())), fix.before) {
			continue
		}
		head := hip.Paragraph{{Text: fix.heading, Red: true}}
		k := i
		if fix.replace {
			k = i - 1
		}
		paras := append([]hip.Paragraph{}, d.Paras[:k]...)
		paras = append(paras, head)
		return newDoc(d.Path, append(paras, d.Paras[i:]...)), nil
	}
	return nil, fmt.Errorf("%s: «%s…» not found", filepath.Base(d.Path), fix.before)
}
