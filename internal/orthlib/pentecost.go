package orthlib

import (
	"fmt"
	"strings"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

// Retain the HIP text, dropping the rubrics and the acrostic letters.
// Numbers are paragraph addresses, not verse numbers.
type pentecostBook struct {
	doc        *Doc
	file, base string
	add        paschalAdd
}

func (b pentecostBook) put(k, kind string, i, t int) {
	plain := hip.PlainString(CleanText(b.doc.Paras[i].Text()))
	start, end := "", ""
	for _, s := range []string{"ирмос:", "стих:", "слава:", "мученичен:", "слава, и ныне: бгородичен:"} {
		if strings.HasPrefix(plain, s) {
			start = s
			break
		}
	}
	if strings.HasPrefix(plain, "[") {
		start = "]"
	}
	for _, s := range []string{"[дважды", "[трижды", "[глава"} {
		if strings.Contains(plain, s) {
			end = s
			break
		}
	}
	if t == 0 && (kind == "sticheron" || kind == "sedalen") {
		for j := i; j >= 0 && j >= i-8; j-- {
			if t = toneOf(b.doc.Paras[j].Text()); t > 0 {
				break
			}
		}
	}
	b.add(b.file, b.base+k, kind, i, t, start, end)
}
func (b pentecostBook) group(k, kind string, t int, paras ...int) {
	for j, i := range paras {
		b.put(fmt.Sprintf("%s.%d", k, j+1), kind, i, t)
	}
}
func (b pentecostBook) aposticha(k string, i int) {
	b.group(k, "sticheron", 0, i, i+2, i+4)
	b.put(k+".end", "sticheron", i+6, 0)
}

func pentecostServices(docs map[string]*Doc, add paschalAdd) {
	b := pentecostBook{docs["pentikost"], "pentikost", "pentecost.", add}
	b.group("lic", "sticheron", 0, 22, 23, 24, 26, 27, 28, 29, 30)
	b.put("lic.end", "sticheron", 32, 8)
	for j := 0; j < 3; j++ {
		k := fmt.Sprintf("reading.%d", j+1)
		b.put(k+".title", "title", 34+2*j, 0)
		b.put(k, "reading", 35+2*j, 0)
	}
	b.put("litiya.end", "sticheron", 45, 8)
	b.aposticha("eve", 47)
	b.group("verse", "verse", 0, 48, 50)
	b.put("first", "sedalen", 62, 4)
	b.put("second", "sedalen", 65, 8)
	b.put("poly", "sedalen", 67, 8)
	b.put("sedalen", "sedalen", 93, 8)
	b.put("ikos", "ikos", 121, 8)
	b.group("light", "exapostilarion", 0, 156, 158)
	b.group("praise", "sticheron", 4, 160, 161, 162)
	b.put("praise.end", "sticheron", 164, 6)
	b.put("dismissal", "prayer", 167, 0)
	cut := func(k, kind string, i, t int, a, z string) { add(b.file, b.base+k, kind, i, t, a, z) }
	cut("matins.prok", "prokeimenon", 68, 4, "глас д:", "стих:")
	cut("matins.verse", "verse", 68, 0, "стих:", "всякое дыхание:")
	for _, o := range []struct{ n, one, two, end int }{
		{1, 75, 81, 83}, {3, 86, 89, 91}, {4, 96, 100, 103}, {5, 105, 108, 110}, {6, 112, 115, 117}, {7, 128, 132, 135}, {8, 137, 141, 144}, {9, 147, 151, 153},
	} {
		k := fmt.Sprintf("ode.%d.", o.n)
		b.put(k+"irmos", "irmos", o.one, 6)
		b.put(k+"second_irmos", "irmos", o.two, 4)
		last := o.two - 2
		if o.n == 1 {
			last = 77
		}
		for i := o.one + 1; i <= last; i++ {
			b.put(fmt.Sprintf("%sfirst.%d", k, i-o.one), "troparion", i, 6)
		}
		for i := o.two + 1; i <= o.end; i++ {
			b.put(fmt.Sprintf("%ssecond.%d", k, i-o.two), "troparion", i, 4)
		}
	}
	for j, first := range []int{171, 178, 185} {
		end := []string{"молитвами", "спаси ны", "тропарь"}[j]
		for n, i := range []int{first, first + 2, first + 3, first + 4} {
			start := ""
			if n != 1 {
				start = ":"
			}
			cut(fmt.Sprintf("antiphon.%d.%d", j+1, n+1), "verse", i, 0, start, end)
		}
	}
	cut("response.1", "refrain", 171, 0, "бжию.", "")
	cut("response.2", "refrain", 178, 0, "печали.", "")
	cut("entrance", "verse", 190, 0, "входное:", "таже,")
	cut("prok", "prokeimenon", 194, 8, "глас и:", "[и до")
	cut("prok.verse", "verse", 194, 0, "стих:", "")
	cut("alleluia.1", "verse", 195, 1, "глас а:", "стих:")
	cut("alleluia.2", "verse", 195, 1, "стих:", "еиглие")
	cut("kinonik", "kinonik", 195, 0, "причастный:", "аллилуиа.")
	b = pentecostBook{docs["svduh"], "svduh", "spirit.", add}
	b.put("title", "title", 161, 0)
	b.group("petition", "petition", 0, 12, 13, 14, 15, 16, 17)
	cut("kneel", "petition", 24, 0, "диакон:", "")
	b.group("prayer", "prayer", 0, 27, 29, 60, 62, 70, 72, 74)
	b.put("arise", "petition", 31, 0)
	b.put("exclamation.1", "exclamation", 35, 0)
	cut("exclamation.2", "exclamation", 64, 0, "молитве:", ", аминь.")
	cut("exclamation.3", "exclamation", 76, 0, "возглашает:", "")
	b.aposticha("eve", 82)
	b.put("dismissal", "prayer", 91, 0)
	for j, i := range []int{96, 105, 112, 119, 127, 137, 145, 153} {
		k := fmt.Sprintf("compline.ode.%d.", []int{1, 3, 4, 5, 6, 7, 8, 9}[j])
		b.put(k+"irmos", "irmos", i, 1)
		if j == 0 {
			i++
		}
		glory := i + 4
		if j == 1 || j == 2 {
			glory--
		}
		b.group(k+"troparion", "troparion", 1, i+1, i+2, glory, glory+2)
	}
	b.put("compline.sedalen", "sedalen", 135, 8)
	b.put("sedalen", "sedalen", 173, 8)
	b.group("praise", "sticheron", 2, 182, 183, 184)
	b.put("praise.end", "sticheron", 186, 8)
	cut("prok", "prokeimenon", 188, 6, "глас з:", "стих:")
	cut("prok.verse", "verse", 188, 0, "стих:", "апсл ко")
	cut("alleluia.1", "verse", 188, 2, "аллилуиа, глас в:", "стих:")
	cut("alleluia.2", "verse", 188, 2, "аллилуиа, глас в:|стих:", "еиглие")
	for _, d := range []struct {
		day                                 string
		lic, end, eve, first, second, apost int
	}{
		{"tue", 2, 6, 9, 19, 23, 28}, {"wed", 39, 43, 46, 58, 62, 67}, {"thu", 79, 83, 87, 98, 102, 107}, {"fri", 120, 124, 128, 140, 144, 149},
	} {
		b = pentecostBook{docs["8sedmpaskh"], "8sedmpaskh", "w8." + d.day + ".", add}
		b.group("lic", "sticheron", 0, d.lic, d.lic+1, d.lic+2)
		b.put("lic.end", "sticheron", d.end, 0)
		b.aposticha("eve", d.eve)
		b.put("first", "sedalen", d.first, 0)
		b.put("second", "sedalen", d.second, 0)
		b.aposticha("aposticha", d.apost)
	}
}

func trinitySaturday(docs map[string]*Doc, add paschalAdd) {
	b := pentecostBook{docs["troicsubb"], "troicsubb", "", add}
	b.put("title", "title", 1, 0)
	b.group("lic", "sticheron", 0, 4, 5, 6, 8, 9, 10)
	b.put("lic.glory", "sticheron", 12, 8)
	b.put("lic.now", "sticheron", 14, 6)
	b.group("alleluia", "verse", 0, 17, 18)
	b.group("eve", "sticheron", 6, 21, 24, 26)
	b.group("verse", "verse", 0, 23, 25)
	b.put("eve.glory", "sticheron", 28, 6)
	b.put("eve.now", "sticheron", 30, 6)
	b.group("session", "sedalen", 6, 119, 121, 123, 125, 127)
	b.group("session.verse", "verse", 0, 120, 122)
	b.group("departed", "sedalen", 0, 149, 150)
	b.group("sedalen", "sedalen", 0, 189, 192)
	b.put("ikos", "ikos", 227, 8)
	b.group("light", "exapostilarion", 0, 264, 266)
	b.group("praise", "sticheron", 0, 269, 270, 271, 272)
	b.put("praise.glory", "sticheron", 274, 0)
	b.put("praise.now", "sticheron", 276, 0)
	b.group("aposticha", "sticheron", 6, 278, 280, 282)
	b.put("aposticha.glory", "sticheron", 284, 0)
	b.put("aposticha.now", "sticheron", 286, 0)
	for j, i := range []int{155, 167, 178, 194, 204, 214, 229, 240, 252} {
		k := fmt.Sprintf("canon.ode.%d.", j+1)
		b.put(k+"irmos", "irmos", i, 8)
		n := []int{5, 4, 4, 4, 4, 5, 5, 4, 5}[j]
		// The beatitudes of the Liturgy already use these units in units.yaml.
		for x := 1; x <= n; x++ {
			if j == 2 || j == 5 && x <= 2 {
				continue
			}
			b.put(fmt.Sprintf("%stroparion.%d", k, x), "troparion", i+x, 8)
		}
		if j != 5 {
			b.put(k+"glory", "troparion", i+n+2, 8)
			b.put(k+"theotokion", "troparion", i+n+4, 8)
		}
	}
	for j, i := range []int{39, 47, 61, 69, 77, 88, 95, 102} {
		k := fmt.Sprintf("memorial.ode.%d.", []int{1, 3, 4, 5, 6, 7, 8, 9}[j])
		// Ode 9 cites ir.irmos.6.9.1.
		if i != 102 {
			b.put(k+"irmos", "irmos", i, 6)
		}
		if j < 5 {
			b.group(k+"troparion", "troparion", 6, i+1, i+2, i+4, i+6)
		} else {
			b.group(k+"troparion", "troparion", 6, i+1, i+2, i+3, i+5)
		}
	}
	b.group("memorial.sedalen", "sedalen", 6, 57, 59)
}
