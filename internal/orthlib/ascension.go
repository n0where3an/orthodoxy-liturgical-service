package orthlib

import (
	"fmt"
	"strings"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

// Paragraph numbers in the Moscow Pentecostarion. The feast and its
// leave-taking use the same propers. The two calendar hymns are in units.yaml.
func ascensionServices(docs map[string]*Doc, add paschalAdd) {
	file, base := "voznes", "ascension."
	put := func(key, kind string, i, tone int) {
		plain := hip.PlainString(CleanText(docs[file].Paras[i].Text()))
		if tone == 0 && (kind == "sticheron" || kind == "sedalen") {
			for j := i; j >= 0 && j >= i-8; j-- {
				if tone = toneOf(docs[file].Paras[j].Text()); tone > 0 {
					break
				}
			}
		}
		start, end := "", ""
		for _, s := range []string{"стих:", "ирмос:", "ин. ирмос:", "катавасиа:", "глас д:", "слава:"} {
			if strings.HasPrefix(plain, s) {
				start = s
				break
			}
		}
		for _, s := range []string{"[дважды", "[трижды"} {
			if strings.Contains(plain, s) {
				end = s
			}
		}
		add(file, base+key, kind, i, tone, start, end)
	}
	group := func(name, kind string, tone int, paras ...int) {
		for j, i := range paras {
			put(fmt.Sprintf("%s.%d", name, j+1), kind, i, tone)
		}
	}
	readings := func(first int) {
		for n := 1; n <= 3; n++ {
			key := fmt.Sprintf("reading.%d", n)
			add(file, base+key+".title", "title", first, 0, "", " [")
			put(key, "reading", first+1, 0)
			first += 2
		}
	}

	group("lic", "sticheron", 6, 14, 15, 16, 17, 18)
	put("lic.end", "sticheron", 20, 6)
	readings(22)
	group("litiya", "sticheron", 1, 29, 30, 31)
	for i := 32; i <= 34; i++ {
		put(fmt.Sprintf("litiya.%d", i-28), "sticheron", i, 4)
	}
	put("litiya.end", "sticheron", 36, 4)
	group("eve", "sticheron", 2, 38, 40, 42)
	group("verse", "verse", 0, 39, 41)
	put("eve.end", "sticheron", 44, 6)
	put("first", "sedalen", 52, 1)
	put("second", "sedalen", 55, 3)
	put("poly", "sedalen", 57, 5)
	put("sedalen", "sedalen", 97, 8)
	put("ps50", "sticheron", 59, 6)
	put("ikos", "ikos", 146, 6)
	group("refrain", "refrain", 0, 184, 194)
	put("light", "exapostilarion", 203, 0)
	group("praise", "sticheron", 1, 205, 206, 207)
	put("praise.end", "sticheron", 210, 2)
	for _, o := range []struct{ n, first, second, kat int }{
		{1, 64, 72, 79}, {3, 81, 88, 95}, {4, 100, 106, 113}, {5, 115, 121, 128}, {6, 130, 136, 142}, {7, 152, 159, 166}, {8, 168, 174, 182}, {9, 186, 195, 201},
	} {
		b := fmt.Sprintf("ode.%d.", o.n)
		put(b+"irmos", "irmos", o.first, 5)
		// The second irmos is only a cue. ascension.yaml takes the
		// full text from the Irmologion (tone 4).
		put(b+"katavasia", "irmos", o.kat, 4)
		last := o.second - 1
		if o.n == 1 || o.n == 9 {
			last -= 2
		}
		var first []int
		for i := o.first + 1; i <= last; i++ {
			if i != last-1 {
				first = append(first, i)
			}
		}
		group(b+"first", "troparion", 5, first...)
		last = o.kat - 1
		if o.n == 8 {
			last--
		}
		group(b+"second", "troparion", 4, o.second+1, o.second+2, last-2, last)
	}
	// The entire Liturgy is one HIP paragraph.
	lit := func(k, kind, start, end string, tone int) { add(file, base+k, kind, 212, tone, start, end) }
	for j, anchor := range []string{"псалом мз, глас в:", "антифон в, псалом мз, глас в.|стих а:", "антифон г, псалом ми, глас д.|стих а."} {
		for i, mark := range []string{"", "|стих в:", "|стих г:", "|стих д:"} {
			end := []string{"молитвами", "спаси нас", "тропарь"}[j]
			if j == 1 && i == 0 {
				end = "спси нас"
			}
			lit(fmt.Sprintf("antiphon.%d.%d", j+1, i+1), "verse", anchor+mark, end, 0)
		}
	}
	lit("response.1", "refrain", "радования.", "стих в:", 2)
	lit("response.2", "refrain", "горе стей его.", "стих в:", 2)
	lit("prok", "prokeimenon", "прокимен, глас з:", "стих::", 6)
	lit("prok.verse", "verse", "стих::", "апсл в деяниих", 0)
	file, base = "svot", "fathers."
	put("title", "title", 1, 0)
	group("lic", "sticheron", 6, 26, 27, 28, 29)
	put("lic.glory", "sticheron", 31, 6)
	readings(35)
	put("litiya.glory", "sticheron", 44, 3)
	put("eve.glory", "sticheron", 57, 4)
	put("troparion", "troparion", 66, 8)
	group("sedalen", "sedalen", 0, 150, 152, 154)
	put("kontakion", "kontakion", 216, 8)
	put("ikos", "ikos", 218, 8)
	put("light", "exapostilarion", 290, 0)
	group("praise", "sticheron", 6, 301, 302, 304)
	group("verse", "verse", 0, 303, 305)
	put("praise.glory", "sticheron", 308, 8)
	group("blessed", "troparion", 6, 316, 317, 318, 319)
	put("prok", "prokeimenon", 322, 4)
	put("prok.verse", "verse", 323, 0)
	add(file, base+"alleluia.1", "verse", 324, 1, "аллилуиа, глас а:", "стих:")
	add(file, base+"alleluia.2", "verse", 324, 1, "стих:", "еиглие")
	for _, o := range []struct{ n, res, f, last int }{
		{1, 106, 121, 126}, {3, 129, 140, 146}, {4, 156, 167, 173}, {5, 176, 187, 193}, {6, 196, 207, 213}, {7, 226, 236, 242}, {8, 245, 256, 262}, {9, 267, 278, 284},
	} {
		b := fmt.Sprintf("ode.%d.", o.n)
		put(b+"irmos", "irmos", o.res, 6)
		group(b+"res", "troparion", 6, o.res+1, o.res+2, o.res+4)
		group(b+"fathers", "troparion", 6, o.f+1, o.f+2, o.last-2, o.last)
	}
	for _, d := range []struct {
		file, day                           string
		lic, end, eve, first, second, apost int
	}{
		{"6sedmpaskh", "w6.fri", 417, 422, 426, 439, 443, 448},
		{"6sedmpaskh", "w6.sat", 460, 464, 467, 477, 480, 483},
		{"7sedmpaskh", "w7.mon", 3, 9, 0, 19, 21, 24},
		{"7sedmpaskh", "w7.tue", 35, 39, 41, 51, 54, 57},
		{"7sedmpaskh", "w7.wed", 68, 72, 74, 84, 88, 93},
		{"7sedmpaskh", "w7.thu", 105, 109, 111, 122, 125, 129},
	} {
		file, base = d.file, d.day+"."
		group("lic", "sticheron", 0, d.lic, d.lic+1, d.lic+2)
		put("lic.end", "sticheron", d.end, 0)
		if d.eve == 0 {
			put("lic.glory", "sticheron", 7, 6)
			put("eve.glory", "sticheron", 12, 3)
			put("eve.end", "sticheron", 14, 6)
		} else {
			group("eve", "sticheron", 0, d.eve, d.eve+2, d.eve+4)
			put("eve.end", "sticheron", d.eve+6, 0)
		}
		put("first", "sedalen", d.first, 0)
		put("second", "sedalen", d.second, 0)
		group("aposticha", "sticheron", 0, d.apost, d.apost+2, d.apost+4)
		put("aposticha.end", "sticheron", d.apost+6, 0)
	}
	for j, b := range [][2]string{{"глас з:", "стих:"}, {"стих:", "стих:"}, {"стих:|стих:", "стих:"}, {"стих:|стих:|стих:", "и паки:"}} {
		add("6sedmpaskh", fmt.Sprintf("w6.fri.prok.%d", j+1), "verse", 423, 6, b[0], b[1])
	}
}
