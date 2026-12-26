package orthlib

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

// The weekdays of the cheesefare week in the Triodion (sedm_syrn.hip): matins
// and vespers, Monday to Friday. The vespers «в X вечера» are those of the
// next day (as everywhere in the planner): «в неделю вечера» is Monday's.
// Units tp.cheesefare_<day>.*:
//
//	matins.sedalen.k2.1, .theotokion     after the 2nd kathisma («Слава, тойже»)
//	canon.<c>.ode.<o>.irmos              the irmos (often its first words)
//	canon.<c>.ode.<o>.<k>.<kind>         the places in the book's order, kind
//	                                     troparion | triadikon (the one with
//	                                     «Слава») | theotokion | refrain
//	canon.<c>.ode.<o>.katavasia          the irmos printed after the ode
//	matins.aposticha.idiomelon, .martyricon, .theotokion
//	vespers.aposticha.idiomelon, .martyricon, .glory_now
//	vespers.prokeimenon.<n>, .verse, vespers.reading.1, .title  (Thursday)
//
// Monday, Tuesday and Thursday have the triodes only (canons 1 and 2);
// Wednesday and Friday a full canon (canon 1) and the triodes (2 and 3).
// The sixth hour's prophecy of Wednesday and Friday: triodion_hours.go.

var (
	reCFVespers  = regexp.MustCompile(`^во? (?:тойже )?(неделю|понедельник|вторник|среду|четверток)(?: сырный)?,? вечера`)
	reCFMatins   = regexp.MustCompile(`^во? (понедельник сырный на|вторник сырный на|среду сырную полунощ|четверток на|пяток сыроястный на)`)
	reCFHours    = regexp.MustCompile(`^в (?:туюжде|тойже) (?:среду|пяток).*поем часы`)
	reCFOther    = regexp.MustCompile(`^(?:иный|таже трипеснец|трипеснец:)`)
	reCFOde      = regexp.MustCompile(`(?:^|\.\s)песнь ([а-ѳ])(?:[.,:]|\s|$)`)
	reCFRubric   = regexp.MustCompile(`^(?:по \S-|таже|и поем|поем |подобен|творение|и стихослов|и глаголем|глаголем|кондак|седален|зде |и чтем|чтем|стих|и паки|паки|и повторя|повторя|и паки|\{|ведомо|аще)`)
	reCFMartyrL  = regexp.MustCompile(`мученичен|мчнчен|мчничен`)
	reCFSameTone = regexp.MustCompile(`^[^:]{0,12}то́йже гла́съ:\s*`) // «мученичен в тойже глас: …»
	reCFTone     = regexp.MustCompile(`^глас \S+?:\s*`)
)

var cfVespersOf = map[string]string{"неделю": "mon", "понедельник": "tue", "вторник": "wed", "среду": "thu", "четверток": "fri"}

// ImportTriodionCheesefare parses the weekdays of the cheesefare week.
func ImportTriodionCheesefare(root string) ([]corpus.Unit, []string, error) {
	path := filepath.Join(root, "triodion", "pt", "sedm_syrn.hip")
	d, err := LoadDoc(path)
	if err != nil {
		return nil, nil, err
	}
	p := &cheesefareParser{file: filepath.Base(path), seen: map[string]bool{}}
	for _, par := range d.Paras {
		p.para(CleanText(pageRef.ReplaceAllString(par.Text(), "")))
	}
	return p.units, p.check(), nil
}

type cheesefareParser struct {
	file  string
	units []corpus.Unit
	seen  map[string]bool

	day    string // mon … fri; "" between the services
	vesp   bool   // the vespers of day, else its matins
	sec    string // "" | sedalen | canon | aposticha | reading
	expect string // the key (and kind) of the next paragraph's text
	kind   string
	ode    int
	c, k   int
	tones  map[int]int // of the day's canons
	prok   int
}

func (p *cheesefareParser) add(key, kind, body string, tone int) {
	id := "tp.cheesefare_" + p.day + "." + key
	body = capitalizeFirst(strings.TrimSpace(CleanText(body)))
	if p.day == "" || body == "" || p.seen[id] {
		return
	}
	p.seen[id] = true
	p.units = append(p.units, corpus.Unit{ID: id, Book: "triodion", Kind: kind, Tone: tone, Lang: "cu",
		Body: body, SourceID: "orthlib.triodion_postnaya", Meta: map[string]any{"file": p.file}})
}

func (p *cheesefareParser) has(key string) bool { return p.seen["tp.cheesefare_"+p.day+"."+key] }

func (p *cheesefareParser) start(day string, vespers bool) {
	p.day, p.vesp, p.sec, p.expect, p.ode, p.c, p.k, p.prok = day, vespers, "", "", 0, 0, 0, 0
	p.tones = map[int]int{}
}

func (p *cheesefareParser) para(text string) {
	low := strings.ToLower(hip.PlainString(text))
	if low == "" {
		return
	}
	_, pos := hip.Plain(text)
	from := func(i int) string { return uni(text, pos, low, i, len(low)) }
	// after: the text after the first colon («Ирмос: …»), "" without one.
	after := func(i int) string {
		j := strings.Index(low[i:], ":")
		if j < 0 {
			return ""
		}
		return strings.TrimSpace(from(i + j + 1))
	}
	words := len(strings.Fields(low))
	if m := reCFVespers.FindStringSubmatch(low); m != nil {
		p.start(cfVespersOf[m[1]], true)
		return
	}
	if m := reCFMatins.FindStringSubmatch(low); m != nil {
		word, _, _ := strings.Cut(m[1], " ")
		p.start(dayIDs[word], false)
		return
	}
	if reCFHours.MatchString(low) {
		p.start("", false)
		return
	}
	if p.day == "" {
		return
	}
	tone := toneOf(text)
	if p.expect != "" {
		if words < 6 || strings.HasPrefix(low, "подобен") && words < 9 {
			return // «Подобен: Камени запечатану:»
		}
		p.add(p.expect, p.kind, text, 0)
		p.expect = ""
		return
	}
	// labelled: the text after the label here, else in the next paragraph.
	labelled := func(key, kind string, label *regexp.Regexp) {
		if t := tlLabelled(text, low, label); t != "" {
			t = reCFSameTone.ReplaceAllString(t, "")
			p.add(key, kind, t, 0)
		} else {
			p.expect, p.kind = key, kind
		}
	}
	if strings.HasPrefix(low, "на стиховне") {
		p.sec = "aposticha"
		p.tones[0] = tone
		return
	}
	if p.vesp {
		if m := reTVProk.FindStringSubmatchIndex(low); m != nil && strings.HasPrefix(low, "прокимен") {
			p.prok++
			key := fmt.Sprintf("vespers.prokeimenon.%d", p.prok)
			p.add(key, "prokeimenon", uni(text, pos, low, m[4], m[5]), tone)
			p.add(key+".verse", "verse", uni(text, pos, low, m[6], m[7]), 0)
			return
		}
		if i := strings.Index(low, " чтение"); i > 0 && i < 40 && p.sec == "" {
			p.add("vespers.reading.1.title", "title", uni(text, pos, low, 0, i+len(" чтение")), 0)
			p.expect, p.kind = "vespers.reading.1", "paremia"
			return
		}
	}
	if p.sec == "aposticha" {
		p.aposticha(text, low, words, labelled)
		return
	}
	if p.vesp {
		return
	}
	if strings.HasPrefix(low, "по в-") || strings.Contains(low, "по в-м стихословии поем триод") {
		p.sec, p.expect, p.kind = "sedalen", "matins.sedalen.k2.1", "sedalen"
		return
	}
	if i := strings.Index(low, "по в-м"); i > 0 && p.ode == 0 && p.sec == "" { // Monday: in one rubric
		p.sec, p.expect, p.kind = "sedalen", "matins.sedalen.k2.1", "sedalen"
		return
	}
	if p.sec == "sedalen" && strings.Contains(low, "и ныне") && reTLTheotL.MatchString(low) {
		labelled("matins.sedalen.k2.theotokion", "theotokion", reTLTheotL)
		p.sec = "canon"
		return
	}
	if p.sec == "canon" {
		p.canon(text, low, words, tone, from, after)
	}
}

func (p *cheesefareParser) aposticha(text, low string, words int, labelled func(key, kind string, label *regexp.Regexp)) {
	sec, th := "matins.aposticha.", "theotokion"
	if p.vesp {
		sec, th = "vespers.aposticha.", "glory_now"
	}
	_, pos := hip.Plain(text)
	switch {
	case p.has(sec + th):
	case strings.HasPrefix(low, "слава"):
		labelled(sec+th, "theotokion", reTLTheotL)
	case reCFMartyrL.MatchString(low) && words < 60 && strings.Index(low, "м") < 12 && !strings.HasPrefix(low, "и повторя"):
		labelled(sec+"martyricon", "sticheron", reCFMartyrL)
	case reCFRubric.MatchString(low):
	case !p.has(sec + "idiomelon"):
		tone := p.tones[0]
		if m := reCFTone.FindStringIndex(low); m != nil { // «Глас ѕ: Прежде спасительнаго креста…»
			tone = toneOf(text)
			text = uni(text, pos, low, m[1], len(low))
		}
		p.add(sec+"idiomelon", "sticheron", text, tone)
	case words >= 6: // the martyricon without its label
		p.add(sec+"martyricon", "sticheron", text, 0)
	}
}

func (p *cheesefareParser) canon(text, low string, words, tone int, from func(int) string, after func(int) string) {
	base := func() string { return fmt.Sprintf("canon.%d.ode.%d", p.c, p.ode) }
	place := func(kind, body string) {
		p.k++
		p.add(fmt.Sprintf("%s.%d.%s", base(), p.k, kind), kind, body, p.tones[p.c])
	}
	irmos := func(body string) {
		if len(strings.Fields(body)) > 0 {
			p.add(base()+".irmos", "irmos", body, p.tones[p.c])
		}
	}
	if ms := reCFOde.FindAllStringSubmatchIndex(low, -1); ms != nil {
		m := ms[len(ms)-1]
		_, pos := hip.Plain(text)
		ode := uniNumeral(text, pos, low, m[2], m[3])
		if ode == 0 && low[m[2]:m[3]] == "а" { // «Песнь а.» printed without the titlo (Wednesday)
			ode = 1
		}
		if ode != p.ode {
			p.ode, p.c, p.k = ode, 1, 0
		}
		if t := toneOf(from(m[2])); t > 0 { // «Песнь а. Глас д. Творение…» at the end of a rubric
			tone = t
		}
		if tone > 0 {
			p.tones[p.c] = tone
		}
		if rest := low[m[1]:]; m[0] == 0 && strings.TrimSpace(rest) != "" { // «Песнь а: Воду прошед:»
			irmos(from(m[1]))
		}
		return
	}
	switch {
	case strings.HasPrefix(low, "светилен"):
		p.sec = ""
	case p.ode == 0: // the canon's heading
		if tone > 0 {
			p.tones[1] = tone
		}
	case reCFOther.MatchString(low) && words < 15:
		p.c, p.k = p.c+1, 0
		if tone > 0 {
			p.tones[p.c] = tone
		} else if p.tones[p.c] == 0 {
			p.tones[p.c] = p.tones[p.c-1]
		}
		irmos(after(0))
	case strings.HasPrefix(low, "ирмос, глас"):
		p.tones[p.c] = tone
		irmos(after(0))
	case strings.HasPrefix(low, "ирмос тойже"): // «Ирмос тойже: Се предотверзеся…» — the troparion
		place("troparion", after(0))
	case strings.HasPrefix(low, "ирмос"), strings.HasPrefix(low, "таже ирмос"), strings.HasPrefix(low, "таже, ирмос"),
		strings.HasPrefix(low, "катаваси"):
		if p.k == 0 && !p.has(base()+".irmos") {
			irmos(after(0))
		} else {
			p.add(base()+".katavasia", "irmos", after(0), p.tones[p.c])
		}
	case reTLRefrain.MatchString(low):
		place("refrain", text)
	case strings.HasPrefix(low, "слава"), reTLGlory.MatchString(low):
		place("triadikon", after(0))
	case reTLTheot.MatchString(low):
		place("theotokion", after(0))
	case words >= 6 && !reCFRubric.MatchString(low):
		place("troparion", text)
	}
}

// check: what every day must have.
func (p *cheesefareParser) check() []string {
	var warnings []string
	need := func(day string, keys ...string) {
		for _, k := range keys {
			if !p.seen["tp.cheesefare_"+day+"."+k] {
				warnings = append(warnings, fmt.Sprintf("%s: cheesefare %s: no %s", p.file, day, k))
			}
		}
	}
	odes := map[string][]int{"mon": {1, 8, 9}, "tue": {2, 8, 9}, "wed": {3, 8, 9}, "thu": {4, 8, 9}, "fri": {5, 8, 9}}
	for _, day := range []string{"mon", "tue", "wed", "thu", "fri"} {
		need(day, "vespers.aposticha.idiomelon", "vespers.aposticha.martyricon", "vespers.aposticha.glory_now",
			"matins.sedalen.k2.1", "matins.sedalen.k2.theotokion",
			"matins.aposticha.idiomelon", "matins.aposticha.martyricon", "matins.aposticha.theotokion")
		last := 2
		if day == "wed" || day == "fri" {
			last = 3
			for _, o := range []int{1, 3, 4, 5, 6, 7, 8, 9} {
				need(day, fmt.Sprintf("canon.1.ode.%d.irmos", o))
			}
		}
		for _, o := range odes[day] {
			need(day, fmt.Sprintf("canon.%d.ode.%d.irmos", last-1, o), fmt.Sprintf("canon.%d.ode.%d.katavasia", last, o))
		}
	}
	need("thu", "vespers.prokeimenon.1", "vespers.prokeimenon.1.verse", "vespers.prokeimenon.2", "vespers.prokeimenon.2.verse",
		"vespers.reading.1", "vespers.reading.1.title")
	return warnings
}
