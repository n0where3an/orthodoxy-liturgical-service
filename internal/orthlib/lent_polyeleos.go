package orthlib

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

// Both services interleave rubrics for several possible weekdays. In
// particular, the second "Lord, I call" in March is for the following evening.
func lentPolyeleosMenaion(d *Doc, prefix string, units []corpus.Unit) ([]corpus.Unit, error) {
	martyrs := prefix == "me.03.09"
	last := 135
	if martyrs {
		last = 203
	}
	if len(d.Paras) <= last {
		return nil, fmt.Errorf("%s: incomplete polyeleos service", prefix)
	}
	text := func(i int) string { return CleanText(pageRef.ReplaceAllString(d.Paras[i].Text(), "")) }
	if !strings.Contains(hip.PlainString(text(12)), "исаиина чтение") || !strings.Contains(hip.PlainString(text(last)), "причастен") {
		return nil, fmt.Errorf("%s: unexpected Menaion layout", prefix)
	}
	byID := map[string]int{}
	for i, u := range units {
		byID[u.ID] = i
	}
	put := func(key, kind string, i, tone int) {
		id := prefix + "." + key
		u := corpus.Unit{ID: id, Book: "menaion", SourceID: "orthlib.mineya", Lang: "cu", Kind: kind, Tone: tone, Body: text(i), Meta: map[string]any{"paragraph": i, "file": filepath.Base(d.Path)}}
		if j, ok := byID[id]; ok {
			units[j] = u
		} else {
			byID[id] = len(units)
			units = append(units, u)
		}
	}
	for i := 1; i <= 3; i++ {
		b := fmt.Sprintf("gvespers.paremia.%d", i)
		put(b+".title", "reading_title", 10+2*i, 0)
		put(b, "reading", 11+2*i, 0)
	}
	st, glory, tone, gTone, ps := []int{5, 6, 7}, 9, 5, 6, 48
	if martyrs {
		st, glory, tone, gTone, ps = []int{5, 7, 9}, 5, 2, 2, 45
		put("vespers.aposticha.glory", "sticheron", 21, 6)
		put("matins.k_sedalen.1.1", "sedalen", 29, 4)
		put("matins.k_sedalen.1.theotokion", "theotokion", 36, 4)
		put("matins.k_sedalen.2.1", "sedalen", 31, 4)
		put("matins.k_sedalen.2.theotokion", "theotokion", 33, 4)
		for j, i := range []int{195, 198, 199} {
			put(fmt.Sprintf("presanctified.sticheron.%d", j+1), "sticheron", i, []int{1, 2, 2}[j])
		}
		put("presanctified.glory", "sticheron", 201, 2)
		body := text(last)
		plain, pos := hip.Plain(body)
		parseLiturgyRubric(body, plain, pos, func(key, kind, body string, meta map[string]any) {
			// The printed March Menaion has п (80). Typikon ch. 48,
			// 9 March, appoints Matthew н (50), the vineyard labourers.
			meta["gospel"] = 50
			meta["gospel_book"] = "mt"
			put("lit."+key, kind, last, 0)
			units[byID[prefix+".lit."+key]].Meta = meta
		})
	}
	for j, i := range st {
		put(fmt.Sprintf("vespers.lic.sticheron.%d", j+1), "sticheron", i, tone)
	}
	put("vespers.lic.glory", "sticheron", glory, gTone)
	put("matins.ps50.sticheron", "sticheron", ps, gTone)
	return units, nil
}

// The Sunday evenings of Great Lent («в неделю вечера»), keyed by the
// Monday they begin (w1_mon: Forgiveness Sunday, ned_syrn): the Triodion's
// prosomoia at «Господи, воззвах», the idiomelon of the aposticha (twice, or
// two), the martyricon and «Слава, и ныне» the theotokion. Even weeks repeat
// the great prokeimenon of Forgiveness Sunday, odd ones that of the Cross.
func lentPolyeleosEvenings(root string) ([]corpus.Unit, []string, error) {
	var us []corpus.Unit
	var warnings []string
	for _, s := range []struct {
		file, base                 string
		lic                        [3]int
		first, second, mart, theot int
	}{
		{"ned_1sedm", "w2_mon", [3]int{131, 132, 135}, 137, 137, 138, 139},
		{"ned_2sedm", "w3_mon", [3]int{136, 138, 141}, 145, 145, 146, 147},
		{"ned_krest", "w4_mon", [3]int{161, 163, 165}, 168, 168, 171, 172},
		{"ned_4sedm", "w5_mon", [3]int{138, 139, 141}, 144, 146, 147, 148},
		{"ned_5sedm", "w6_mon", [3]int{124, 125, 128}, 131, 131, 132, 133}, // самогласен «дважды»
		{"ned_syrn", "w1_mon", [3]int{112, 113, 115}, 121, 121, 125, 127},
		{"ned_syrn", "w3_mon", [3]int{}, 0, 0, 0, 0},
		{"4sedm", "w4_fri", [3]int{}, 0, 0, 0, 0},
	} {
		d, e := LoadDoc(filepath.Join(root, "triodion", "pt", s.file+".hip"))
		if e != nil {
			return nil, warnings, e
		}
		add := func(key string, i int, start, end string) {
			if i >= len(d.Paras) {
				warnings = append(warnings, s.file+": missing "+key)
				return
			}
			body := CleanText(pageRef.ReplaceAllString(d.Paras[i].Text(), ""))
			plain, pos := hip.Plain(body)
			a, b := 0, len(plain)
			if start != "" {
				a = strings.Index(plain, start)
				if a >= 0 {
					a += len(start)
				}
			}
			if end != "" && a >= 0 {
				b = a + strings.Index(plain[a:], end)
			}
			if a < 0 || b <= a {
				warnings = append(warnings, s.file+": invalid "+key)
				return
			}
			us = append(us, corpus.Unit{ID: "tp." + s.base + "." + key, Book: "triodion", SourceID: "orthlib.triodion_postnaya", Kind: "hymn", Lang: "cu", Body: uni(body, pos, plain, a, b), Meta: map[string]any{"file": s.file + ".hip", "paragraph": i}})
		}
		if s.file == "4sedm" {
			add("matins.sedalen.k2.1", 427, "", "")
			add("matins.sedalen.k2.theotokion", 428, ":", "")
			add("matins.sedalen.k3.1", 431, "", "")
			add("matins.sedalen.k3.theotokion", 433, "", "")
			add("matins.aposticha.idiomelon", 536, "", "")
			add("matins.aposticha.martyricon", 537, ":", "")
			add("matins.aposticha.theotokion", 539, "", "")
			continue
		}
		if s.first > 0 {
			for i, j := range s.lic {
				add(fmt.Sprintf("eve.lic.%d", i+1), j, "", "")
			}
			sep := ""
			if s.first == 137 || s.first == 145 {
				sep = ":"
			}
			add("eve.idiomelon", s.first, sep, "")
			add("eve.second", s.second, sep, "")
			add("eve.martyr", s.mart, ":", "")
			sep = ":"
			if s.file == "ned_syrn" {
				sep = ""
			}
			add("eve.theotokion", s.theot, sep, "")
		}
		if s.file == "ned_krest" || s.file == "ned_syrn" {
			i, end := 166, ""
			if s.file == "ned_syrn" {
				i, end = 117, " и паки"
			}
			add("eve.prok", i, "глас и:", " стих:")
			add("eve.verse.1", i, " стих:", " стих:")
			add("eve.verse.2", i, []string{"воззвах. стих:", "приимет мя. стих:"}[i%2], " стих:")
			add("eve.verse.3", i, []string{"крил твоих. стих:", "возвеселятся. стих:"}[i%2], end)
		}
	}
	return us, warnings, nil
}
