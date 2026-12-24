package orthlib

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/markchapters"
)

// The Annunciation (the Menaion, 25 March) falls always in the days of the
// Triodion: the Menaion gives its liturgy in the rubrics of each case («аще
// случится…»), not as «на литургии…». Units under me.03.25:
//
//	lit.rubric             the liturgy (the weekday's «прокимен, глас д.
//	                       Благовестите… вместо достойна, поем ирмос: яко
//	                       одушевленному: причастен…»), with «блаженна
//	                       праздника, песнь г-я, и з» (the Saturdays'):
//	                       resolved by ResolveLiturgy into lit.prokeimenon,
//	                       lit.apostle, lit.beatitudes.N, lit.zadostoinik…
//	lent.lic.<N>           the feast's three idiomela «на гдси, воззвах»
//	                       of the vespers joined to the liturgy on a weekday
//	lent.lic.archangel.<N> the archangel's three
//	lent.paremia.<N>       (.title) «вниде моисей» (Exodus), «гдсь созда
//	                       мя» (Proverbs): the feast's readings at those vespers
func ImportAnnunciation(root string) ([]corpus.Unit, []string, error) {
	path := filepath.Join(root, "mineya", "mar", "mar", "Март", "25.hip")
	d, err := LoadDoc(path)
	if err != nil {
		return nil, nil, err
	}
	var units []corpus.Unit
	seen := map[string]bool{}
	add := func(key, kind, body string, tone int, meta map[string]any) {
		body = CleanText(body)
		if body == "" || seen[key] {
			return
		}
		seen[key] = true
		m := map[string]any{"file": "25.hip"}
		for k, v := range meta {
			m[k] = v
		}
		units = append(units, corpus.Unit{ID: "me.03.25." + key, Book: "menaion", Kind: kind, Tone: tone, Lang: "cu",
			Body: body, SourceID: "orthlib.mineya", Meta: m})
	}
	section, n, tone := "", 0, 0
	paremia := 0
	for _, p := range d.Paras {
		text := CleanText(pageRef.ReplaceAllString(p.Text(), ""))
		plain := strings.ToLower(hip.PlainString(text))
		if plain == "" {
			continue
		}
		// The feast's paremias of the vespers with the liturgy.
		switch {
		case strings.HasPrefix(plain, "исхода чтение") && paremia == 0:
			paremia = 1
			add("lent.paremia.1.title", "title", text, 0, nil)
			continue
		case paremia == 1 && strings.HasPrefix(plain, "притчей чтение"):
			paremia = 2
			add("lent.paremia.2.title", "title", text, 0, nil)
			continue
		case paremia == 1 || paremia == 2:
			add(fmt.Sprintf("lent.paremia.%d", paremia), "reading", stripChapter(text), 0, nil)
			if paremia == 2 {
				paremia = 3
			}
			continue
		}
		// «На гдси, воззвах, поем триоди самогласен дне…»: the feast's and
		// the archangel's stichera, then «слава, и ныне».
		switch {
		case strings.HasPrefix(plain, "на гдси, воззвах, поем триоди самогласен дне"):
			section = "lic"
			continue
		case section == "lic" && strings.HasPrefix(plain, "стихиры праздника"):
			section, n, tone = "feast", 0, toneOf(text)
			continue
		case section == "feast" && strings.HasPrefix(plain, "архаггла стихиры"):
			section, n, tone = "archangel", 0, toneOf(text)
			continue
		case (section == "feast" || section == "archangel") && strings.HasPrefix(plain, "слава"):
			section = "rubric"
			continue
		case section == "archangel" && (strings.HasPrefix(plain, "к а") || len(strings.Fields(plain)) < 12):
			continue // «к аи стиху припев: творяй агглы своя дхи…»
		case section == "feast":
			n++
			add(fmt.Sprintf("lent.lic.%d", n), "sticheron", text, tone, nil)
			continue
		case section == "archangel":
			n++
			add(fmt.Sprintf("lent.lic.archangel.%d", n), "sticheron", text, tone, nil)
			continue
		}
		// «…прокимен, глас д. Благовестите… причастен: избра гдсь сиона…»
		if section == "rubric" && strings.Contains(plain, "прокимен, глас д. блговестите") {
			i := strings.Index(plain, "прокимен, глас д")
			_, pos := hip.Plain(text)
			sub := uni(text, pos, plain, i, len(plain)) + " Бл҃же́нна пра́здника, пѣ́снь г҃, и҆ пѣ́снь ѕ҃."
			sp := strings.ToLower(hip.PlainString(sub))
			_, spos := hip.Plain(sub)
			parseLiturgyRubric(sub, sp, spos, func(key, kind, body string, meta map[string]any) {
				add("lit."+key, kind, body, 0, meta)
			})
			section = "done"
		}
	}
	// The vigil shared by Saturday and Sunday combinations. The ordinary
	// Menaion importer also encounters later rubrics in the praises section.
	if len(d.Paras) < 149 || !strings.HasPrefix(hip.PlainString(d.Paras[15].Text()), "бытия чтение") || !strings.HasPrefix(hip.PlainString(d.Paras[148].Text()), "еже от века") {
		return units, []string{"03.25: unexpected vigil boundaries"}, nil
	}
	for j, i := range []int{15, 17, 19, 25, 27} {
		k := fmt.Sprintf("vigil.paremia.%d", j+1)
		add(k+".title", "title", d.Paras[i].Text(), 0, nil)
		add(k, "paremia", stripChapter(d.Paras[i+1].Text()), 0, nil)
	}
	for _, v := range []struct {
		key     string
		i, tone int
	}{
		{"praises.glory", 151, 8}, {"litiya.1", 33, 1}, {"litiya.2", 35, 1}, {"litiya.3", 36, 1}, {"litiya.glory", 39, 8}, {"litiya.now", 41, 2},
		{"sedalen.1", 60, 1}, {"sedalen.2", 63, 3}, {"sedalen.3", 66, 4}, {"sedalen.now", 68, 8},
		{"praises.1", 143, 1}, {"praises.2", 144, 1}, {"praises.3", 145, 1}, {"praises.4", 146, 1}, {"praises.now", 148, 2},
	} {
		kind := "sticheron"
		if strings.HasPrefix(v.key, "sedalen") {
			kind = "sedalen"
		}
		add("vigil."+v.key, kind, strings.ReplaceAll(d.Paras[v.i].Text(), " * ", " "), v.tone, nil)
	}
	var warnings []string
	for _, k := range []string{"lit.rubric", "lent.lic.3", "lent.lic.archangel.3", "lent.paremia.1", "lent.paremia.2"} {
		if !seen[k] {
			warnings = append(warnings, "03.25: no "+k)
		}
	}
	// Keep the full Mark chapters, including alternatives and cross-references.
	doc, err := LoadDoc(filepath.Join(root, "tipikon", "tipik", "Типикон", "48_03.hip"))
	if err != nil {
		return nil, warnings, err
	}
	if len(doc.Paras) <= 266 {
		return nil, warnings, fmt.Errorf("Typikon 48: incomplete March")
	}
	for _, check := range []struct {
		i      int
		needle string
	}{{142, "предпразднство"}, {172, "блговещение"}, {235, "кириопасха"}, {266, "отдания"}} {
		i, needle := check.i, check.needle
		if !strings.Contains(hip.PlainString(doc.Paras[i].Text()), needle) {
			return units, append(warnings, fmt.Sprintf("Typikon 48: unexpected March paragraph %d", i)), nil
		}
	}
	for _, ch := range markchapters.Annunciation {
		for i := ch.First; i <= ch.Last; i++ {
			body := CleanText(doc.Paras[i].Text())
			body = strings.ReplaceAll(body, "[[комм.]]", "")
			body = strings.TrimSpace(strings.TrimPrefix(body, `М\р`))
			if body == "" {
				warnings = append(warnings, "empty "+ch.ID(i))
				continue
			}
			units = append(units, corpus.Unit{ID: ch.ID(i), Body: body, Kind: "rubric", Lang: "cu", SourceID: "orthlib.tipikon", Book: "typikon", Meta: map[string]any{"file": "48_03.hip", "paragraph": i}})
		}
	}
	// The Archangel's troparion (26 March): the Menaion prints only his
	// kontakion.
	for i, p := range doc.Paras[:len(doc.Paras)-1] {
		if strings.HasPrefix(strings.ToLower(hip.PlainString(p.Text())), "тропарь архаггла, глас") {
			units = append(units, corpus.Unit{ID: "me.03.26.troparion.1", Book: "menaion", Kind: "troparion", Tone: toneOf(p.Text()),
				Lang: "cu", Body: CleanText(pageRef.ReplaceAllString(doc.Paras[i+1].Text(), "")),
				SourceID: "orthlib.tipikon", Meta: map[string]any{"file": "48_03.hip", "heading": CleanText(p.Text())}})
		}
	}
	triodes, w, err := annunciationTriodes(root)
	if err != nil {
		return nil, append(warnings, w...), err
	}
	return append(units, triodes...), append(warnings, w...), nil
}

// stripChapter drops a leading «[глава г]» of a reading.
func stripChapter(text string) string {
	t := strings.TrimSpace(text)
	if strings.HasPrefix(t, "[") {
		if i := strings.Index(t, "]"); i > 0 {
			return capitalizeFirst(strings.TrimSpace(t[i+1:]))
		}
	}
	return t
}

// On these days the ordinary Triodion importer skips the special service
// of the Cross or the Great Canon. March 25 retains the weekday triodes.
func annunciationTriodes(root string) ([]corpus.Unit, []string, error) {
	var units []corpus.Unit
	for _, s := range []struct {
		day, file string
		// Ode number, first and second series, end (exclusive), katavasia.
		odes [3][5]int
	}{
		{"w4_wed", "4sedm", [3][5]int{{3, 214, 220, 226, 226}, {8, 266, 271, 278, 278}, {9, 286, 291, 297, 297}}},
		{"w4_fri", "4sedm", [3][5]int{{5, 466, 471, 477, 477}, {8, 501, 506, 513, 513}, {9, 522, 527, 533, 533}}},
		{"w5_thu", "5sedm", [3][5]int{{4, 454, 459, 464, 453}, {8, 613, 618, 623, 612}, {9, 654, 659, 664, 653}}},
	} {
		d, err := LoadDoc(filepath.Join(root, "triodion", "pt", s.file+".hip"))
		if err != nil {
			return nil, nil, err
		}
		if len(d.Paras) <= s.odes[2][4] {
			return nil, nil, fmt.Errorf("%s: incomplete Annunciation triodes", s.file)
		}
		text := func(i int) string { return CleanText(pageRef.ReplaceAllString(d.Paras[i].Text(), "")) }
		add := func(key string, i int, body string) {
			units = append(units, corpus.Unit{ID: "tp." + s.day + "." + key, Body: body, Kind: "hymn", Lang: "cu", SourceID: "orthlib.triodion_postnaya", Book: "triodion", Meta: map[string]any{"file": s.file + ".hip", "paragraph": i}})
		}
		if s.day == "w4_wed" {
			for _, row := range []struct {
				key string
				i   int
			}{{"sedalen.k2.1", 189}, {"sedalen.k2.theotokion", 191}, {"sedalen.k3.1", 194}, {"sedalen.k3.theotokion", 197}, {"aposticha.idiomelon", 303}} {
				key, i := row.key, row.i
				add("matins."+key, i, text(i))
			}
			add("matins.aposticha.martyricon", 304, afterColon(text(304), 1))
		}
		for _, row := range s.odes {
			o, a, b, end, k := row[0], row[1], row[2], row[3], row[4]
			if !strings.HasPrefix(hip.PlainString(text(k)), "ирмос:") {
				return units, []string{fmt.Sprintf("%s: unexpected katavasia %d", s.day, k)}, nil
			}
			add(fmt.Sprintf("canon.2.ode.%d.katavasia", o), k, afterColon(text(k), 1))
			for c, start := range []int{a, b} {
				stop := end
				if c == 0 {
					stop = a + 4
				}
				for i := start; i < stop; i++ {
					body := text(i)
					plain := hip.PlainString(body)
					kind := "troparion"
					switch {
					case strings.HasPrefix(plain, "трочен:"):
						kind = "triadikon"
						body = afterColon(body, 1)
					case strings.HasPrefix(plain, "бгородичен:") || strings.HasPrefix(plain, "и ныне:"):
						kind = "theotokion"
						body = afterColon(body, 1)
					case strings.HasPrefix(plain, "бгородичен "):
						kind = "theotokion"
					case strings.HasPrefix(plain, "слава тебе бже наш") || strings.HasPrefix(plain, "блгословим оца"):
						kind = "refrain"
					case i == 274 && s.day == "w4_wed" || i == 509 && s.day == "w4_fri":
						kind = "triadikon"
					}
					add(fmt.Sprintf("canon.%d.ode.%d.%d.%s", c+1, o, i-start+1, kind), i, body)
				}
			}
		}
	}
	return units, nil, nil
}
