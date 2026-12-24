package orthlib

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

// ImportPascha follows the Moscow Pentecostarion. The embedded rubrics
// delimit individual verses in the HIP paragraphs. Slice the original
// text to retain accents and Church Slavonic letters.
func ImportPascha(root string) ([]corpus.Unit, []string, error) {
	var units []corpus.Unit
	var warnings []string
	docs := map[string]*Doc{}
	for _, src := range []struct {
		file string
		n    int
	}{{"paskha", 134}, {"svetlaya", 260}, {"chas_new", 17}, {"paskh_liturgy", 19}, {"mironos", 323}, {"razsl", 229}, {"sam", 284}, {"slep", 223}, {"prepol", 213}, {"otdanie", 105},
		{"2sedmpaskh", 288}, {"3sedmpaskh", 299}, {"4sedmpaskh", 454}, {"5sedmpaskh", 255}, {"6sedmpaskh", 492}, {"7sedmpaskh", 140}, {"troicsubb", 289}, {"pentikost", 197}, {"svduh", 191}, {"8sedmpaskh", 162}, {"voznes", 214}, {"svot", 325}, {"allst", 355}, {"antipaskha", 167}, {"tripesn_iwsif", 28}} {
		file, n := src.file, src.n
		d, e := LoadDoc(filepath.Join(root, "triodion", "tst", file+".hip"))
		if e != nil {
			return nil, nil, e
		}
		if len(d.Paras) < n {
			return nil, nil, fmt.Errorf("%s: incomplete Pentecostarion", file)
		}
		docs[file] = d
	}
	// Bounds name the text immediately before and after the hymn.
	// A sequence separated by | advances through repeated verse markers.
	file := "chas_new"
	prefix := "tc.pascha."
	add := func(key, kind string, i int, bounds ...string) {
		body := CleanText(pageRef.ReplaceAllString(docs[file].Paras[i].Text(), ""))
		plain, pos := hip.Plain(body)
		start, end := 0, len(plain)
		if len(bounds) > 0 && bounds[0] != "" {
			for _, mark := range strings.Split(bounds[0], "|") {
				n := strings.Index(plain[start:], mark)
				if n < 0 {
					start = -1
					break
				}
				start += n + len(mark)
			}
		}
		if start >= 0 && len(bounds) > 1 && bounds[1] != "" {
			end = strings.Index(plain[start:], bounds[1]) + start
		}
		if start < 0 || end <= start {
			warnings = append(warnings, fmt.Sprintf("%s:%d %s: missing boundary %q", file, i, key, bounds))
			return
		}
		body = uni(body, pos, plain, start, end)
		units = append(units, corpus.Unit{ID: prefix + key, Book: "triodion", SourceID: "orthlib.triodion_tsvetnaya", Kind: kind, Body: body, Lang: "cu", Meta: map[string]any{"file": file + ".hip", "paragraph": i}})
	}
	for j, k := range []string{"resurrection", "hypakoe", "in_tomb", "life_bearing", "theotokion"} {
		add(k, "hymn", []int{4, 6, 10, 12, 14}[j])
	}
	file = "paskha"
	add("procession", "sticheron", 6)
	add("verse.1", "verse", 15, ":")
	for j, i := range []int{17, 18, 19} {
		a := ":"
		if i == 19 {
			a = ""
		}
		add(fmt.Sprintf("verse.%d", j+2), "verse", i, a, " хрстос воскресе:")
	}
	add("first_half", "troparion", 22, ":", " и отверзает")
	add("second_half", "troparion", 132, "и мы поем:", " и абие")
	add("dismissal", "dismissal", 132, "глаголет отпуст:", " таже крст")
	add("greeting", "exclamation", 132, "крст возвышая, глаголет:", " трижды")
	add("response", "response", 132, "мы же отвещаем:", " трижды")
	add("final", "hymn", 132, "пением кончим:", " посем многолетны")
	add("refrain", "refrain", 29, ":")
	add("ikos", "ikos", 59)
	add("risen", "hymn", 66, "", "[")
	add("light", "exapostilarion", 105)
	add("homily", "reading", 129)
	add("chrysostom", "troparion", 131)
	add("sticheron.glory_now", "sticheron", 125, "", " хрстос воскресе из мертвых")
	for j := 0; j < 4; j++ {
		add(fmt.Sprintf("sticheron.%d", j+1), "sticheron", 117+2*j)
		add(fmt.Sprintf("praise.0.%d", j+1), "sticheron", 108+2*j)
	}
	for j, i := range []int{81, 83, 84, 86, 89, 90, 91, 92, 93, 94, 95, 96} {
		a, b := "", ""
		if j < 4 {
			if j > 0 {
				a = "припев:"
			}
			b = " и ирмос"
			if j > 1 {
				b = " и стих"
			}
		}
		add(fmt.Sprintf("magnify.%d", j+1), "refrain", i, a, b)
	}
	for j, o := range []int{1, 3, 4, 5, 6, 7, 8, 9} {
		k := fmt.Sprintf("ode.%d.", o)
		file = "paskha"
		add(k+"irmos", "irmos", []int{28, 34, 41, 47, 52, 68, 74, 100}[j], ":")
		for t, i := range [][]int{{30, 31}, {35, 36}, {42, 43, 44}, {48, 49}, {53, 54}, {69, 70, 71}, {75, 76, 78}, {101, 102}}[j] {
			add(fmt.Sprintf("%stroparion.%d", k, t+1), "troparion", i)
		}
		sep := "возглас:"
		if o == 7 {
			sep = "возглас."
		}
		add(k+"exclamation", "exclamation", []int{32, 37, 45, 50, 55, 72, 79, 103}[j], sep)
		file = "mironos"
		i := []int{115, 135, 161, 182, 203, 229, 247, 271}[j]
		add(k+"glory", "theotokion", i)
		add(k+"now", "theotokion", i+1)
		file = "svetlaya"
		n := 4
		if o == 9 {
			n = 5
		}
		for t := 0; t < n; t++ {
			add(fmt.Sprintf("%sspring.%d", k, t+1), "troparion", []int{145, 153, 164, 172, 180, 195, 203, 211}[j]+t, "]")
		}
	}
	file = "svetlaya"
	for j, k := range []string{"sedalen", "kontakion", "ikos", "light"} {
		add("spring."+k, k, []int{159, 185, 187, 218}[j])
	}
	for day, i := range []int{23, 49, 75, 101, 220, 251} {
		for j := 0; j < 4; j++ {
			add(fmt.Sprintf("praise.%d.%d", day+1, j+1), "sticheron", i+j)
		}
		if day == 4 {
			for j := 0; j < 4; j++ {
				add(fmt.Sprintf("praise.5.%d", j+5), "sticheron", 225+j)
			}
		}
		k := fmt.Sprintf("eve.%d.", day)
		base := []int{5, 33, 57, 83, 109, 233}[day]
		for t, off := range []int{0, 1, 2, 4, 5, 6} {
			add(fmt.Sprintf("%slic.%d", k, t+1), "sticheron", base+off)
		}
		if day == 4 {
			for t := 0; t < 3; t++ {
				add(fmt.Sprintf("%slic.%d", k, t+7), "sticheron", 117+t)
			}
			base += 5
			for j, v := range []int{129, 130, 131, 132, 133, 135} {
				sep := ""
				if v == 130 || v == 132 {
					sep = ":"
				}
				add(fmt.Sprintf("%sspring.%d", k, j+1), "sticheron", v, sep)
			}
		}
		add(k+"glory", "sticheron", base+8)
		add(k+"now", "theotokion", base+10)
		add(k+"aposticha", "sticheron", []int{18, 45, 70, 96, 127, 246}[day])
		marks := []string{"глас з:", " стих:", " стих:", " стих:", " и паки:"}
		if day == 0 {
			marks = []string{"глас з:", " стих а:", " стих в:", " стих г:", " и паки:"}
		}
		if day == 2 || day == 5 {
			marks[0] = "глас и:"
		}
		if day == 3 || day == 4 {
			marks[4] = " таже:"
		}
		for j := 1; j <= 4; j++ {
			add(fmt.Sprintf("%sprok.%d", k, j), "verse", base+11, strings.Join(marks[:j], "|"), marks[j])
		}
	}
	file = "antipaskha"
	for j, v := range []int{28, 29, 30, 31, 33, 34, 36, 39, 40, 42, 44, 45, 46, 47, 48, 50, 24} {
		sep := ""
		if v == 40 || v == 45 || v == 47 {
			sep = ":"
		}
		add(fmt.Sprintf("thomas.%d", j+1), "hymn", v, sep)
	}
	const th = "thomas."
	for _, h := range []struct {
		key  string
		para int
	}{
		{"sedalen.1", 55}, {"sedalen.2", 59}, {"hypakoe", 78}, {"kontakion", 97}, {"ikos", 99},
		{"light.1", 123}, {"light.2", 125}, {"praise.1", 128}, {"praise.2", 129}, {"praise.3", 130}, {"praise.glory", 132},
		{"eve.now", 154}, {"eve.aposticha.1", 157}, {"eve.aposticha.glory", 163},
	} {
		add(th+h.key, "hymn", h.para)
	}
	add(th+"sedalen.p", "hymn", 61, "гроб твой спсе:")
	add(th+"matins.prok", "prokeimenon", 63, "прокимен, глас д:", " стих:")
	add(th+"matins.verse", "verse", 63, " стих:", " всякое дыхание:")
	for _, ode := range []struct{ n, start, count int }{
		{1, 68, 3}, {3, 73, 3}, {4, 81, 4}, {5, 87, 3}, {6, 92, 3}, {7, 105, 4}, {8, 111, 3}, {9, 117, 3},
	} {
		b := fmt.Sprintf("%sode.%d.", th, ode.n)
		add(b+"irmos", "irmos", ode.start, "ирмос:")
		for j := 1; j <= ode.count; j++ {
			add(fmt.Sprintf("%stroparion.%d", b, j), "troparion", ode.start+j)
		}
	}
	add(th+"prok", "prokeimenon", 144, "прокимен апсла, глас г:", " стих:")
	add(th+"verse", "verse", 144, " стих:", " апсл в деяниих")
	add(th+"alleluia.1", "verse", 144, "аллилуиа, глас и.", " стих:")
	add(th+"alleluia.2", "verse", 144, "аллилуиа, глас и.| стих:", " еиглие")
	add(th+"kinonik", "hymn", 144, "причастный:", " аллилуиа.")
	add(th+"eve.aposticha.2", "hymn", 159, ":")
	add(th+"eve.aposticha.3", "hymn", 161, ":")
	// Sunday evening, the three odes for Monday of the second week.
	file = "tripesn_iwsif"
	for _, ode := range []struct{ n, start, count int }{{1, 4, 2}, {8, 12, 2}, {9, 20, 3}} {
		b := fmt.Sprintf("%scompline.ode.%d.", th, ode.n)
		add(b+"irmos", "irmos", ode.start, "ирмос:")
		for j := 1; j <= ode.count; j++ {
			add(fmt.Sprintf("%stroparion.%d", b, j), "troparion", ode.start+j, "]")
		}
		add(b+"glory", "troparion", ode.start+ode.count+2, "]")
		add(b+"theotokion", "troparion", ode.start+ode.count+4, "]")
	}
	file = "paskh_liturgy"
	add("entrance", "verse", 9, "мы же входное:", " и поем тропарь")
	add("angel", "refrain", 14)
	add("kinonik", "kinonik", 16, ":", " аллилуиа")
	for j, v := range []int{4, 6, 8} {
		k := fmt.Sprintf("antiphon.%d.", j+1)
		ref := []string{" млтвами бцды", " спаси ны сне", " хрстос воскресе:"}[j]
		add(k+"1", "verse", v, "стих а:", []string{" припев:", " припев:", " тропарь:"}[j])
		add(k+"2", "verse", v, []string{"лик тойжде стих:", "тойже стих:", "той же стих:"}[j], ref)
		add(k+"3", "verse", v, "стих в:", ref)
		add(k+"4", "verse", v, "стих г:", ref)
	}
	add("antiphon.1.refrain", "refrain", 4, "припев:", " и другий")
	add("antiphon.2.refrain", "refrain", 6, "припев:", " единожды")
	for day, v := range []int{11, 29, 54, 80, 105, 230, 256} {
		if day > 0 {
			file = "svetlaya"
		}
		k := fmt.Sprintf("lit.%d.", day)
		end := " апсл"
		if day == 5 {
			end = " и бцды:"
		}
		add(k+"prok", "prokeimenon", v, []string{"прокимен, глас и:", "прокимен апсла, глас и:", "песнь бцды:", "прокимен апсла, глас з:", "прокимен, глас г:", "прокимен дне, глас и:", "прокимен апсла, глас г:"}[day], " стих:")
		add(k+"verse", "verse", v, " стих:", end)
		a := []string{"аллилуиа, глас д:", "аллилуиа, глас а:", "аллилуиа, глас и:", "аллилуиа, глас в:", "аллилуиа, глас д:", "аллилуиа, глас а.", "аллилуиа, глас е:"}[day]
		add(k+"alleluia.1", "verse", v, a, " стих:")
		end = " еиглие"
		if day == 0 {
			end = ""
		}
		if day == 5 {
			end = " стих:"
			add(k+"alleluia.3", "verse", v, "в совете стых. стих:", " еиглие")
		}
		add(k+"alleluia.2", "verse", v, a+"| стих:", end)
	}
	// Светлая седмица, Sunday evening: «конец: не иму веры».
	if err := addReading(root, map[string]*Book{}, &units, &warnings, "tc.pascha.eve.gospel", "Jn_20:19-20:25"); err != nil {
		return nil, warnings, err
	}
	// Sundays 3–6. Paragraph numbers refer to the full hymns, not
	// the incipits at small vespers. Reuse the Octoechos for the tone.
	for _, day := range []struct {
		name, doc                                                     string
		tone, kontakionTone, sedalenTone                              int
		lic                                                           []int
		glory, aposticha, sedalen, now, kontakion, light, praise, lit int
		// First and last troparion of each ode, including Glory and Now.
		odes [8][2]int
	}{
		{"myrrh", "mironos", 2, 2, 2, []int{39, 41, 43}, 45, 61, 154, 156, 218, 292, 314, 322,
			[8][2]int{{120, 130}, {139, 151}, {165, 177}, {186, 198}, {207, 216}, {233, 242}, {251, 263}, {275, 288}}},
		{"paralytic", "razsl", 3, 3, 3, []int{28, 29}, 31, 44, 116, 118, 156, 203, 216, 228,
			[8][2]int{{93, 102}, {105, 113}, {121, 130}, {133, 142}, {145, 154}, {165, 174}, {177, 186}, {190, 199}}},
		{"samaritan", "sam", 4, 8, 4, []int{30, 32, 33}, 35, 44, 137, 139, 191, 254, 272, 283,
			[8][2]int{{110, 117}, {127, 134}, {148, 155}, {165, 172}, {182, 189}, {208, 215}, {225, 232}, {244, 251}}},
		{"blind", "slep", 5, 4, 8, []int{31, 32}, 34, 46, 115, 115, 151, 196, 212, 222,
			[8][2]int{{93, 100}, {104, 111}, {119, 126}, {130, 137}, {141, 148}, {161, 168}, {172, 179}, {185, 192}}},
	} {
		file = day.doc
		put := func(key, kind string, i, tone int, bounds ...string) {
			n := len(units)
			add(day.name+"."+key, kind, i, bounds...)
			if len(units) > n {
				units[n].Tone = tone
			}
		}
		if day.name == "myrrh" {
			put("title", "title", 1, 0)
		} else {
			put("title", "title", 0, 0)
		}
		for j, i := range day.lic {
			t := 2
			if day.tone == 3 || i == 30 {
				t = 1
			}
			put(fmt.Sprintf("lic.%d", j+1), "sticheron", i, t)
		}
		k := day.tone - 2
		if day.name == "myrrh" {
			for j := 1; j <= 3; j++ {
				put(fmt.Sprintf("litiya.%d", j), "sticheron", 49+j, 1)
			}
		}
		litiyaTone := []int{6, 5, 3, 4}[k]
		put("litiya.glory", "sticheron", []int{54, 37, 40, 39}[k], litiyaTone)
		if day.name != "samaritan" {
			put("litiya.now", "sticheron", []int{56, 39, 0, 41}[k], litiyaTone)
		}
		put("lic.glory", "sticheron", day.glory, []int{6, 5, 6, 5}[k])
		put("aposticha.glory", "sticheron", day.aposticha, []int{5, 8, 8, 8}[k])
		put("sedalen", "sedalen", day.sedalen, day.sedalenTone)
		if day.now != day.sedalen {
			put("sedalen.now", "sedalen", day.now, day.sedalenTone)
		}
		put("kontakion", "kontakion", day.kontakion, day.kontakionTone)
		put("ikos", "ikos", day.kontakion+2, 0)
		put("light", "exapostilarion", day.light, 0)
		put("praise.glory", "sticheron", day.praise, []int{2, 8, 6, 8}[k])
		put("prok", "prokeimenon", day.lit, []int{6, 1, 3, 8}[k], "прокимен, глас |:", " стих:")
		put("verse", "verse", day.lit, 0, "прокимен, глас |стих:", " апсл")
		put("alleluia.1", "verse", day.lit, 0, "аллилуиа, глас |:", " стих:")
		put("alleluia.2", "verse", day.lit, 0, "аллилуиа, глас |стих:", " еиглие")
		for j, r := range day.odes {
			o := []int{1, 3, 4, 5, 6, 7, 8, 9}[j]
			b := fmt.Sprintf("ode.%d.", o)
			mark := "ирмос:"
			if strings.HasPrefix(hip.PlainString(docs[file].Paras[r[0]-1].Text()), "ирмос.") {
				mark = "ирмос."
			}
			put(b+"irmos", "irmos", r[0]-1, day.tone, mark)
			n := 0
			for i := r[0]; i <= r[1]; i++ {
				if i == r[1]-3 || i == r[1]-1 {
					continue
				}
				n++
				start := ""
				if o == 8 && i == r[1]-2 && day.tone >= 4 {
					start = "трочен:"
				}
				put(fmt.Sprintf("%stroparion.%d", b, n), "troparion", i, day.tone, start)
			}
			if day.name == "blind" {
				put(b+"katavasia", "irmos", []int{101, 112, 127, 138, 149, 169, 181, 193}[j], 5, "катавасиа:")
			}
		}
		switch day.name {
		case "myrrh":
			put("joseph", "troparion", 70, 2)
			put("women", "troparion", 72, 2)
		case "samaritan":
			put("praise.7", "sticheron", 267, 3)
			put("praise.8", "sticheron", 270, 6)
			day.name = "midfeast"
			put("troparion", "troparion", 48, 8)
			put("light", "exapostilarion", 256, 0)
			for j, i := range []int{101, 120, 142, 158, 175, 201, 218, 237} {
				for t := 0; t < 4; t++ {
					p := i + t
					if t == 3 && i != 142 {
						p++
					}
					put(fmt.Sprintf("ode.%d.troparion.%d", []int{1, 3, 4, 5, 6, 7, 8, 9}[j], t+1), "troparion", p, 8)
				}
			}
			file = "prepol"
			for j := 1; j <= 3; j++ {
				put(fmt.Sprintf("lic.%d", j), "sticheron", 3+j, 4)
			}
			put("kontakion", "kontakion", 134, 4)
			put("ikos", "ikos", 135, 0, "икос:")
		case "blind":
			put("light.now", "exapostilarion", 198, 0)
			put("praise.8", "sticheron", 210, 8)
		}
	}
	put := func(doc, key, kind string, i, tone int, bounds ...string) {
		file = doc
		n := len(units)
		add(key, kind, i, bounds...)
		if len(units) > n {
			units[n].Tone = tone
		}
	}
	pentecostarionWeekdays(docs, put)
	ascensionServices(docs, put)
	pentecostServices(docs, put)
	allSaints(docs["allst"], put)
	// The appointed Gospel ends at «имже держите, держатся».
	if err := addReading(root, map[string]*Book{}, &units, &warnings, "tc.pascha.pentecost.gospel", "Jn_20:19-20:23"); err != nil {
		return nil, warnings, err
	}
	// Keep the existing namespace of the Saturday Liturgy (units.yaml).
	prefix = "tp.sat_trinity."
	trinitySaturday(docs, put)
	return units, warnings, nil
}
