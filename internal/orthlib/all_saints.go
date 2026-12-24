package orthlib

import "fmt"

// All Saints closes the Pentecostarion. The three Sunday canons are
// already in the Octoechos. Only the fourth is proper to this Sunday.
func allSaints(doc *Doc, add paschalAdd) {
	b := pentecostBook{doc, "allst", "all_saints.", add}
	b.put("title", "title", 0, 0)
	b.group("lic", "sticheron", 6, 29, 30, 31, 32)
	b.put("lic.glory", "sticheron", 34, 6)
	for i := 0; i < 3; i++ {
		k := fmt.Sprintf("reading.%d", i+1)
		b.put(k+".title", "title", 38+2*i, 0)
		b.put(k, "reading", 39+2*i, 0)
	}
	b.group("litiya", "sticheron", 1, 46, 47, 48)
	b.put("litiya.glory", "sticheron", 50, 5)
	b.put("litiya.now", "theotokion", 52, 5)
	b.put("eve.glory", "sticheron", 63, 6)
	b.put("eve.now", "theotokion", 65, 6)
	b.put("troparion", "troparion", 73, 4)
	b.group("sedalen", "sedalen", 8, 170, 172)
	b.put("kontakion", "kontakion", 239, 8)
	b.put("ikos", "ikos", 241, 8)
	for _, ode := range []struct {
		n          int
		paragraphs []int
	}{
		{1, []int{139, 140, 141, 143, 145}},
		{3, []int{163, 164, 166, 168}},
		{4, []int{187, 188, 189, 191, 193}},
		{5, []int{210, 211, 213, 215}},
		{6, []int{232, 233, 235, 237}},
		{7, []int{262, 263, 264, 266, 268}},
		{8, []int{285, 286, 288, 290}},
		{9, []int{310, 311, 313, 315}},
	} {
		b.group(fmt.Sprintf("ode.%d.troparion", ode.n), "troparion", 8, ode.paragraphs...)
	}
	b.put("light", "exapostilarion", 322, 0)
	b.put("light.now", "theotokion", 324, 0)
	b.group("praise", "sticheron", 4, 334, 336, 338)
	b.group("verse", "verse", 0, 335, 337)
	add(b.file, b.base+"prok", "prokeimenon", 348, 4, "и стым, глас д:", "апсл ко")
	add(b.file, b.base+"alleluia.2", "verse", 348, 4, "аллилуиа, глас д:|стих:", "еиглие")
}
