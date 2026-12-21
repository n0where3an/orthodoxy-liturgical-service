package orthlib

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

// Great Thursday (Триодь постная, cht_vel.hip; Типикон, гл. 49), under
// tp.great_thu:
//
//	troparion, kontakion, ikos         «Егда славнии» (tone 8), «Хлеб прием», its ikos
//	canon.ode.N.irmos, .troparion.K    St Cosmas's canon (odes 1, 3–9)
//	matins.sedalen[.glory|.now]        after the 3rd ode
//	matins.exapostilarion              «Чертог Твой»
//	matins.praises.sticheron.1–4       the praises (tone 2), .glory_now «Егоже проповеда»
//	matins.aposticha.sticheron.1–4     (tone 8), .verse.2–4, .glory (a copy), .now (tone 5)
//	hour1.troparion                    the prophecy's «Заушенный» (tone 3)
//	hour1.prokeimenon.1, .2[.verse]    around the reading
//	hour1.reading[.title]              Jer 11:18–12:15
//	vespers.lic.sticheron.1–5          (tone 2), .glory_now «Рождение ехидново» (tone 6)
//	vespers.prokeimenon.1, .2[.verse]  before the 1st and the 2nd reading
//	vespers.paremia.1–3[.title]        Ex 19, Job 38 and 42, Is 50
//	lit.prokeimenon[.verse]            «Князи людстии» (tone 7)
//	lit.alleluia.verse.1–3             «Блажен разумеваяй» (tone 6) and its verses
//	lit.cherubic                       «Вечери Твоея тайныя» (tone 6)
//
// The readings that join pericopes (the Gospel of matins, Lk 22:1–39; the
// Apostle, 1 Cor 11:23–32; the composite Gospel of the liturgy): units
// lect.great_thu.{matins.gospel, lit.apostle, lit.gospel} with their
// announcements. Compline, the readings of the homilies and the synaxarion
// are left out.
var reTGTReading = regexp.MustCompile(`^(?:\S+ )?(?:\S+ )?чтение\. \[`)

func ImportGreatThursday(root string) ([]corpus.Unit, []string, error) {
	d, err := LoadDoc(filepath.Join(root, "triodion", "pt", "cht_vel.hip"))
	if err != nil {
		return nil, nil, err
	}
	var units []corpus.Unit
	seen := map[string]bool{}
	add := func(key, kind, body string, tone int, meta map[string]any) {
		body = CleanText(body)
		if seen[key] || body == "" && meta["copy"] == nil {
			return
		}
		seen[key] = true
		m := map[string]any{"file": "cht_vel.hip"}
		for k, v := range meta {
			m[k] = v
		}
		units = append(units, corpus.Unit{ID: "tp.great_thu." + key, Book: "triodion", Kind: kind, Tone: tone, Lang: "cu",
			Body: body, SourceID: "orthlib.triodion_postnaya", Meta: m})
	}
	count := map[string]int{}
	next := func(prefix string) string {
		count[prefix]++
		return fmt.Sprintf("%s.%d", prefix, count[prefix])
	}
	// prokeimenon: «прокимен, глас а: … стих: …».
	prokeimenon := func(key, text, plain string) {
		_, pos := hip.Plain(text)
		i, j := strings.Index(plain, ":")+1, strings.Index(plain, " стих:")
		if i <= 0 || j < i {
			return
		}
		add(key, "prokeimenon", capitalizeFirst(strings.TrimSpace(uni(text, pos, plain, i, j))), toneOf(text), nil)
		add(key+".verse", "verse", capitalizeFirst(strings.TrimSpace(uni(text, pos, plain, j+len(" стих:"), len(plain)))), 0, nil)
	}
	odes := []int{1, 3, 4, 5, 6, 7, 8, 9}
	sec, expect, expectKind, tone, ode, inOde := "", "", "", 0, -1, false
	var aposticha []string // the plain beginnings of the aposticha
	for _, p := range d.Paras {
		text := CleanText(pageRef.ReplaceAllString(p.Text(), ""))
		plain := strings.ToLower(hip.PlainString(text))
		if plain == "" {
			continue
		}
		if expect != "" {
			add(expect, expectKind, text, tone, nil)
			expect = ""
			continue
		}
		switch {
		case strings.HasPrefix(plain, "во стый и великий четверток на утрени"):
			sec = "matins"
			continue
		case strings.HasPrefix(plain, "во стый и великий четверток вечера"):
			sec = "vespers"
			continue
		}
		switch sec {
		case "matins":
			switch {
			case strings.HasSuffix(plain, "трижды:") && strings.Contains(plain, "тропарь"):
				expect, expectKind, tone = "troparion", "troparion", 8 // «аллилуиа, на глас и. и тропарь глас и»
			case strings.HasPrefix(plain, "и начинаем канон"):
				sec = "canon"
			}
		case "canon":
			switch {
			case strings.HasPrefix(plain, "песнь "):
				ode++
				inOde = ode < len(odes)
			case strings.HasPrefix(plain, "седален"):
				expect, expectKind, tone, inOde = "matins.sedalen", "sedalen", toneOf(text), false
			case strings.HasPrefix(plain, "слава, глас"):
				expect, expectKind, tone = "matins.sedalen.glory", "sedalen", toneOf(text)
			case strings.HasPrefix(plain, "и ныне, глас"):
				expect, expectKind, tone = "matins.sedalen.now", "sedalen", toneOf(text)
			case strings.HasPrefix(plain, "кондак"):
				expect, expectKind, tone, inOde = "kontakion", "kontakion", toneOf(text), false
			case strings.HasPrefix(plain, "икос"):
				add("ikos", "ikos", tlInline(text, plain), 0, nil)
			case strings.HasPrefix(plain, "ексапостиларий"):
				expect, expectKind, tone, inOde = "matins.exapostilarion", "exapostilarion", 0, false
			case strings.HasPrefix(plain, "на хвалитех"):
				sec, tone, inOde = "praises", toneOf(text), false
			case !inOde:
			case strings.HasPrefix(plain, "последи") || strings.HasPrefix(plain, "синаксар"):
				inOde = false
			case strings.Contains(plain[:min(len(plain), 16)], "ирмос:"):
				i := strings.Index(plain, "ирмос:") + len("ирмос:")
				_, pos := hip.Plain(text)
				add(fmt.Sprintf("canon.ode.%d.irmos", odes[ode]), "irmos", capitalizeFirst(strings.TrimSpace(uni(text, pos, plain, i, len(plain)))), 6, nil)
			default:
				add(next(fmt.Sprintf("canon.ode.%d.troparion", odes[ode])), "canon_troparion", akathistLetter(text), 6, nil)
			}
		case "praises":
			switch {
			case strings.HasPrefix(plain, "слава, и ныне"):
				add("matins.praises.glory_now", "sticheron", tlInline(text, plain), tone, nil)
			case strings.HasPrefix(plain, "на стиховне"):
				sec, tone = "aposticha", toneOf(text)
			default:
				add(next("matins.praises.sticheron"), "sticheron", text, tone, nil)
			}
		case "aposticha":
			switch {
			case strings.HasPrefix(plain, "стих:"):
				_, pos := hip.Plain(text)
				add(fmt.Sprintf("matins.aposticha.verse.%d", count["matins.aposticha.sticheron"]+1), "verse",
					capitalizeFirst(strings.TrimSpace(uni(text, pos, plain, len("стих:"), len(plain)))), 0, nil)
			case strings.HasPrefix(plain, "слава, глас"):
				// «Слава, глас тойже: Нрав твой льсти:» — a sticheron again.
				cue := strings.TrimSpace(plain[strings.Index(plain, ":")+1:])
				cue = strings.TrimRight(cue, ":")
				for i, a := range aposticha {
					if cue != "" && strings.HasPrefix(a, cue) {
						add("matins.aposticha.glory", "sticheron", "", tone,
							map[string]any{"copy": fmt.Sprintf("tp.great_thu.matins.aposticha.sticheron.%d", i+1)})
					}
				}
			case strings.HasPrefix(plain, "и ныне, глас"):
				add("matins.aposticha.now", "sticheron", tlInline(text, plain), toneOf(text), nil)
			case strings.HasPrefix(plain, "блго есть"):
				sec, expect, expectKind, tone = "hour1", "hour1.troparion", "troparion", 0
				if i := strings.Index(plain, "тропарь пророчества"); i >= 0 {
					_, pos := hip.Plain(text)
					tone = toneOf(uni(text, pos, plain, i, len(plain)))
				}
			default:
				aposticha = append(aposticha, plain)
				add(next("matins.aposticha.sticheron"), "sticheron", text, tone, nil)
			}
		case "hour1":
			switch {
			case strings.HasPrefix(plain, "прокимен"):
				prokeimenon(next("hour1.prokeimenon"), text, plain)
			case reTGTReading.MatchString(plain):
				add("hour1.reading.title", "reading_title", readingTitle(text, plain), 0, nil)
				expect, expectKind, tone = "hour1.reading", "reading", 0
			}
		case "vespers":
			switch {
			case strings.HasPrefix(plain, "во светильничное"):
				tone = 2 // «стихиры самогласны дне, глас в»
			case strings.HasPrefix(plain, "слава, и ныне"):
				add("vespers.lic.glory_now", "sticheron", tlInline(text, plain), toneOf(text), nil)
				sec = "vespers_readings"
			default:
				add(next("vespers.lic.sticheron"), "sticheron", text, tone, nil)
			}
		case "vespers_readings":
			switch {
			case strings.HasPrefix(plain, "прокимен апсла"):
				greatLitRubric(text, plain, "lit.", "lit.", " апостол", add)
			case strings.HasPrefix(plain, "прокимен"):
				prokeimenon(next("vespers.prokeimenon"), text, plain)
			case reTGTReading.MatchString(plain):
				k := next("vespers.paremia")
				add(k+".title", "reading_title", readingTitle(text, plain), 0, nil)
				expect, expectKind, tone = k, "reading", 0
			case strings.HasPrefix(plain, "и по чину"):
				expect, expectKind, tone = "lit.cherubic", "troparion", toneOf(text)
				sec = ""
			}
		}
	}
	readings, warnings, err := greatThursdayReadings(root)
	if err != nil {
		return nil, warnings, err
	}
	units = append(units, readings...)
	for _, k := range []string{"troparion", "kontakion", "ikos", "canon.ode.1.irmos", "canon.ode.9.troparion.3",
		"matins.sedalen.now", "matins.exapostilarion", "matins.praises.sticheron.4", "matins.praises.glory_now",
		"matins.aposticha.sticheron.4", "matins.aposticha.glory", "matins.aposticha.now", "hour1.troparion",
		"hour1.prokeimenon.2.verse", "hour1.reading", "vespers.lic.sticheron.5", "vespers.lic.glory_now",
		"vespers.prokeimenon.2", "vespers.paremia.3", "lit.prokeimenon.verse", "lit.alleluia.verse.3", "lit.cherubic"} {
		if !seen[k] {
			warnings = append(warnings, "cht_vel.hip: no "+k)
		}
	}
	return units, warnings, nil
}

// readingTitle: «Пророчества иеремиина чтение.» without the bracketed
// chapter and verses.
func readingTitle(text, plain string) string {
	if i := strings.Index(plain, " ["); i > 0 {
		_, pos := hip.Plain(text)
		return uni(text, pos, plain, 0, i)
	}
	return text
}

// greatLitRubric: «Прокимен апсла, глас з: Князи людстии… Стих: Вскую…
// Апостол… Аллилуиа, глас ѕ: Блажен разумеваяй… Стих: Врази мои… Стих: Ядый
// хлебы моя… Евангелие…» — <prok>prokeimenon[.verse], <all>alleluia.verse.N;
// apostle: the word that begins the Apostle (« апостол», « апсл»).
func greatLitRubric(text, plain, prok, all, apostle string, add func(key, kind, body string, tone int, meta map[string]any)) {
	_, pos := hip.Plain(text)
	cut := func(a, b int) string { return capitalizeFirst(strings.TrimSpace(uni(text, pos, plain, a, b))) }
	i := strings.Index(plain, ":") + 1
	j := strings.Index(plain, " стих:")
	k := -1
	if j > 0 {
		if k = strings.Index(plain[j:], apostle); k >= 0 {
			k += j
		}
	}
	if i <= 0 || j < i || k < j {
		return
	}
	add(prok+"prokeimenon", "prokeimenon", cut(i, j), toneOf(uni(text, pos, plain, 0, i)), nil)
	add(prok+"prokeimenon.verse", "verse", cut(j+len(" стих:"), k), 0, nil)
	a := strings.Index(plain, "аллилуиа, глас")
	e := strings.Index(plain, " еиглие")
	if a < 0 || e < a {
		return
	}
	a2 := a + strings.Index(plain[a:], ":") + 1
	var marks []int
	for s := a2; ; {
		n := strings.Index(plain[s:e], " стих:")
		if n < 0 {
			break
		}
		marks = append(marks, s+n)
		s += n + len(" стих:")
	}
	if len(marks) != 2 {
		return
	}
	add(all+"alleluia.verse.1", "verse", cut(a2, marks[0]), toneOf(uni(text, pos, plain, a, a2)), nil)
	add(all+"alleluia.verse.2", "verse", cut(marks[0]+len(" стих:"), marks[1]), 0, nil)
	add(all+"alleluia.verse.3", "verse", cut(marks[1]+len(" стих:"), e), 0, nil)
}

// greatThursdayReadings: the readings that are not one pericope.
func greatThursdayReadings(root string) ([]corpus.Unit, []string, error) {
	var units []corpus.Unit
	var warnings []string
	books := map[string]*Book{}
	// «Еvглiе луки, зачало ри: …без преступки. Конец, въ зачалjь рf-мъ: По
	// немже идоша ученицы его».
	if err := addReading(root, books, &units, &warnings, "lect.great_thu.matins.gospel", "Lk_22:1-39"); err != nil {
		return nil, warnings, err
	}
	// «Апостол к коринфяном, зачало рмф» (1 Cor 11:23–32).
	if err := addReading(root, books, &units, &warnings, "lect.great_thu.lit.apostle", "I Cor_11:23-32"); err != nil {
		return nil, warnings, err
	}
	// «Еvглiе матфеа, зачало рз» — the composite Gospel of the day.
	if err := addReading(root, books, &units, &warnings, "lect.great_thu.lit.gospel",
		"Mt_26:1-20", "Jn_13:3-17", "Mt_26:21-39", "Lk_22:43-45", "Mt_26:40-27:2"); err != nil {
		return nil, warnings, err
	}
	return units, warnings, nil
}
