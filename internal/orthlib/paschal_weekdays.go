package orthlib

import (
	"fmt"
	"strings"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

// Paragraph addresses in the Moscow Pentecostarion. Vespers belongs to
// the following morning. The first Sunday evening is in antipaskha.hip.
type paschalWeekday struct {
	week                                         int
	day                                          string
	lic, licEnd, eve, eveEnd                     int // first sticheron and doxastikon
	session, sessionEnd, second                  int
	praises, praisesEnd, aposticha, apostichaEnd int
}

var paschalWeekdays = []paschalWeekday{
	{2, "mon", 0, 0, 0, 0, 5, 11, 15, 20, 24, 28, 34},
	{2, "tue", 41, 45, 48, 54, 60, 66, 69, 73, 77, 80, 86},
	{2, "wed", 91, 95, 97, 103, 108, 114, 117, 121, 125, 128, 134},
	{2, "thu", 138, 142, 144, 150, 156, 163, 166, 171, 175, 178, 184},
	{2, "fri", 189, 193, 195, 201, 205, 211, 213, 218, 222, 225, 231},
	{2, "sat", 236, 240, 245, 253, 260, 264, 267, 271, 276, 279, 285},
	{3, "mon", 4, 7, 10, 16, 22, 28, 32, 36, 40, 43, 49},
	{3, "tue", 55, 59, 62, 68, 72, 78, 81, 84, 89, 92, 98},
	{3, "wed", 103, 107, 109, 115, 119, 125, 128, 132, 137, 140, 146},
	{3, "thu", 151, 155, 158, 164, 170, 176, 179, 183, 188, 191, 197},
	{3, "fri", 203, 207, 210, 216, 221, 227, 230, 234, 240, 243, 249},
	{3, "sat", 253, 257, 260, 267, 273, 277, 280, 283, 288, 290, 296},
	{4, "mon", 4, 8, 10, 16, 21, 27, 30, 34, 39, 42, 48},
	{4, "tue", 53, 56, 59, 65, 69, 75, 78, 82, 86, 88, 94},
	{4, "thu", 313, 317, 320, 326, 333, 339, 342, 345, 349, 353, 359},
	{4, "fri", 363, 367, 369, 375, 379, 385, 388, 391, 396, 398, 404},
	{4, "sat", 409, 413, 417, 425, 429, 433, 436, 439, 444, 446, 452},
	{5, "mon", 3, 7, 9, 15, 20, 26, 28, 31, 36, 39, 45},
	{5, "tue", 49, 53, 55, 61, 65, 71, 74, 77, 82, 85, 91},
	{5, "thu", 122, 126, 128, 134, 139, 146, 149, 152, 157, 159, 165},
	{5, "fri", 169, 173, 175, 181, 185, 189, 192, 195, 200, 203, 209},
	{5, "sat", 213, 217, 221, 229, 232, 234, 237, 240, 245, 248, 254},
	{6, "mon", 3, 7, 9, 15, 19, 25, 28, 32, 37, 40, 46},
	{6, "tue", 50, 54, 56, 62, 66, 72, 75, 79, 84, 87, 93},
}

type paschalAdd func(file, key, kind string, i, tone int, bounds ...string)

func pentecostarionWeekdays(docs map[string]*Doc, add paschalAdd) {
	for _, d := range paschalWeekdays {
		file := fmt.Sprintf("%dsedmpaskh", d.week)
		base := fmt.Sprintf("w%d.%s.", d.week, d.day)
		put := func(key, kind string, i int) {
			plain := hip.PlainString(CleanText(docs[file].Paras[i].Text()))

			start, end := "", ""
			for _, label := range []string{"стих:", "воскресна:", "воскресен:", "крестная:", "крстная:", "апслом:", "умилителен:", "покаянен:", "умилительный:", "мученичен:", "мчнчен:", "мчниче:", "мчничен:", "стихира апостольская:", "глас в:"} {
				if strings.HasPrefix(plain, label) {
					start = label
					break
				}
			}
			if d.week == 3 && i == 7 {
				start = "глас а:"
			}
			if d.week == 3 && i == 267 {
				start = "глас е:"
			}
			if strings.Contains(plain, "[дважды") {
				end = "[дважды"
			}
			tone := 0
			if kind != "verse" {
				for n := i; n >= 0 && n >= i-10; n-- {
					if tone = toneOf(docs[file].Paras[n].Text()); tone > 0 {
						break
					}
				}
				if tone == 0 {
					tone = d.week - 1
				}
			}
			add(file, base+key, kind, i, tone, start, end)
		}
		// Alternate hymns and their own verses, in the order of the book.
		group := func(name string, first, last int) {
			n := 0
			for i := first; i <= last; i++ {
				kind := "sticheron"
				if strings.HasPrefix(hip.PlainString(docs[file].Paras[i].Text()), "стих:") {
					kind = "verse"
				} else if name == "session" {
					kind = "sedalen"
				}
				if hip.PlainString(CleanText(docs[file].Paras[i].Text())) == "мученичен:" || d.week == 2 && (i == 160 || i == 261) || d.week == 5 && i == 141 {
					continue
				}
				n++
				put(fmt.Sprintf("%s.%d", name, n), kind, i)
			}
		}
		if d.lic > 0 {
			group("lic", d.lic, min(d.lic+2, d.licEnd-2))
			if d.week == 3 && d.day == "mon" {
				put("lic.3", "sticheron", 6)
			}
			put("lic.end", "sticheron", d.licEnd)
			n := 5
			if d.day == "sat" {
				n = 7
			}
			group("eve", d.eve, d.eve+n-1)
			put("eve.end", "sticheron", d.eveEnd)
		}
		group("session", d.session, d.sessionEnd-2)
		put("session.now", "sedalen", d.sessionEnd)
		put("second", "sedalen", d.second)
		group("praise", d.praises, min(d.praises+3, d.praisesEnd-2))
		put("praise.end", "sticheron", d.praisesEnd)
		group("aposticha", d.aposticha, d.aposticha+4)
		put("aposticha.end", "sticheron", d.apostichaEnd)
	}
	midPentecost(add)
	paschalLeaveTaking(add)
}

// The second canon's irmoi are given in full at the katavasia.
// Its abridged Sunday selection already lives at midfeast.ode.*.
func midPentecost(add paschalAdd) {
	put := func(k, kind string, i, t int, b ...string) { add("prepol", "midfeast."+k, kind, i, t, b...) }
	put("title", "title", 31, 0, "", ", на утрени")
	put("lic.end", "sticheron", 8, 6)
	for j := 1; j <= 3; j++ {
		put(fmt.Sprintf("reading.%d.title", j), "title", 8+2*j, 0, "", " [")
		put(fmt.Sprintf("reading.%d", j), "reading", 9+2*j, 0)
		if j == 1 {
			put("praise.1", "sticheron", 205, 4, "", " [дважды")
		} else {
			put(fmt.Sprintf("praise.%d", j), "sticheron", 204+j, 4)
		}
	}
	put("praise.end", "sticheron", 209, 4)
	put("eve.1", "sticheron", 18, 1)
	put("eve.2", "verse", 19, 0, "стих:")
	put("eve.3", "sticheron", 20, 1)
	put("eve.4", "verse", 22, 0, "стих:")
	put("eve.5", "sticheron", 23, 2)
	put("eve.end", "sticheron", 25, 8)
	put("first", "sedalen", 33, 4)
	put("second", "sedalen", 38, 5)
	put("sedalen", "sedalen", 80, 8)
	put("sedalen.now", "sedalen", 82, 8)
	put("exapostilarion", "exapostilarion", 202, 0, "", " [трижды")
	put("prok", "prokeimenon", 211, 3, "прокимен, глас г.", " и до отдания")
	put("verse", "verse", 211, 0, "стих:", " апостол")
	put("alleluia.1", "verse", 211, 0, "аллилуиа, глас а:", " стих:")
	put("alleluia.2", "verse", 211, 0, "аллилуиа, глас а:|стих:", " еиглие")
	put("kinonik", "hymn", 211, 0, "причастен:", " аллилуиа")
	for _, o := range []struct {
		ode, irmos, katavasia int
		first, second         []int
	}{
		{1, 46, 63, []int{47, 48, 49, 50}, []int{55, 56, 57, 58, 60, 62}},
		{3, 65, 78, []int{66, 67, 68}, []int{70, 71, 72, 73, 75, 77}},
		{4, 84, 101, []int{85, 86, 87, 89}, []int{92, 93, 94, 95, 96, 98, 100}},
		{5, 103, 116, []int{104, 105, 107}, []int{109, 110, 111, 113, 115}},
		{6, 118, 132, []int{119, 120, 122}, []int{124, 125, 126, 127, 129, 131}},
		{7, 141, 158, []int{142, 143, 145}, []int{147, 148, 149, 150, 151, 152, 153, 155, 157}},
		{8, 160, 179, []int{161, 162, 163, 165}, []int{167, 168, 169, 170, 171, 172, 173, 175, 177}},
		{9, 182, 200, []int{183, 184, 185, 187}, []int{189, 190, 191, 192, 193, 194, 195, 197, 199}},
	} {
		b := fmt.Sprintf("ode.%d.", o.ode)
		put(b+"irmos", "irmos", o.irmos, 4, "ирмос:")
		start := "катавасиа:"
		if o.ode == 4 {
			start = "ирмос:"
		}
		put(b+"katavasia", "irmos", o.katavasia, 8, start)
		for n, i := range o.first {
			put(fmt.Sprintf("%sfirst.%d", b, n+1), "troparion", i, 4)
		}
		for n, i := range o.second {
			start := ""
			if i == 175 {
				start = "трочен:"
			}
			put(fmt.Sprintf("%ssecond.%d", b, n+1), "troparion", i, 8, start)
		}
	}
}

func paschalLeaveTaking(add paschalAdd) {
	put := func(k, kind string, i, t int, b ...string) { add("otdanie", "leave."+k, kind, i, t, b...) }
	put("title", "title", 0, 0, "во вторник вечера ")
	put("second", "sedalen", 21, 5, "", " [дважды")
	put("sedalen", "sedalen", 39, 1)
	put("sedalen.now", "sedalen", 41, 1)
	for j, pp := range [][]int{{27, 28, 29}, {33, 34, 35}, {44, 45, 47, 49}, {53, 55, 57}, {61, 63, 65}, {71, 72, 74, 76}, {80, 81, 83, 85}, {90, 91, 92, 94, 96}} {
		for n, i := range pp {
			end := ""
			if i == 53 || i == 61 {
				end = " [дважды"
			}
			put(fmt.Sprintf("forefeast.ode.%d.troparion.%d", []int{1, 3, 4, 5, 6, 7, 8, 9}[j], n+1), "troparion", i, 5, "", end)
		}
	}
}
