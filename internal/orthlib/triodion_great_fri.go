package orthlib

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

// Great Friday (Триодь постная, pt_vel.hip; Типикон, гл. 49).
//
// Matins of the Passion (the Twelve Gospels) and vespers, under tp.great_fri:
//
//	antiphon.N.troparion.K, .theotokion   the 15 antiphons (N 1–15), each with its tone
//	matins.sedalen.N                      after the 3rd, 6th, 9th, 12th and 15th antiphons
//	beatitudes.troparion.1–7, .glory, .now  on the beatitudes (tone 4)
//	matins.prokeimenon[.verse]            «Разделиша ризы моя» before the 7th Gospel
//	canon.ode.{5,8,9}.irmos, .troparion.K St Cosmas's three-ode canon (the acrostic letters left out)
//	kontakion, ikos                       «Нас ради распятаго»
//	matins.exapostilarion                 «Разбойника благоразумнаго»
//	matins.praises.sticheron.1–3, .glory, .now
//	matins.aposticha.sticheron.1–4, .verse.2–4, .glory, .now
//	matins.troparion                      «Искупил ны еси» (tone 4)
//	vespers.lic.sticheron.1–6, .glory, .now  (the first sung twice: the 2nd copies it)
//	vespers.prokeimenon.1, .2[.verse], vespers.paremia.1–3[.title]
//	vespers.apostle.prokeimenon[.verse], vespers.alleluia.verse.1–3
//	vespers.aposticha.sticheron.1–4, .verse.2–4, .glory_now
//	vespers.troparion.1, .2              «Благообразный Иосиф», «Мироносицам женам»
//
// The Royal Hours under rh.great_fri, in the keys of ImportRoyalHours
// (<H>.psalm.1–3, <H>.troparion, <H>.hymn/verse.N, <H>.prokeimenon[.verse],
// <H>.reading.1–3[.title], kontakion); the Gospels of the hours from the
// Gospel book. The 9th hour's prophecy is Thursday's (Jer 11:18–12:15: «ищи
// в четверток великий на 1-м часе»).
//
// The Gospels: lect.great_fri.matins.gospel.1–12, lect.great_fri.vespers.
// {apostle, gospel} (1 Cor 1:18–2:2; the composite Gospel), with their
// announcements. Compline of Thursday, the synaxarion, the homilies and the
// hour prayers (the usual ones) are left out.
var (
	reGFAntiphon = regexp.MustCompile(`антифон ([а-я]{1,2})[.:,]`)
	reGFPsalm    = regexp.MustCompile(`псалом [а-я]{1,3}:$`)
	reGFHour     = regexp.MustCompile(`(третий|шестый|девятый) час`)
	reGFVerse    = regexp.MustCompile(`^(?:таже )?(?:глаголет )?стих(?: первый лик)?:`)
	reGFRepeat   = regexp.MustCompile(`^(?:и )?паки (?:туюж|тойж)`)
	reGFOde      = regexp.MustCompile(`^песнь ([еиф])\.`)
)

// greatFridayGospels: the Twelve Gospels of the Passion (Типикон, гл. 49).
var greatFridayGospels = []string{"Jn_13:31-18:1", "Jn_18:1-28", "Mt_26:57-75", "Jn_18:28-19:16", "Mt_27:3-32",
	"Mk_15:16-32", "Mt_27:33-54", "Lk_23:32-49", "Jn_19:25-37", "Mk_15:43-47", "Jn_19:38-42", "Mt_27:62-66"}

// greatFridayHourGospels: the Gospels of the Royal Hours.
var greatFridayHourGospels = map[int]string{1: "Mt_27:1-56", 3: "Mk_15:1-41", 6: "Lk_23:32-49", 9: "Jn_18:28-19:37"}

func ImportGreatFriday(root string) ([]corpus.Unit, []string, error) {
	d, err := LoadDoc(filepath.Join(root, "triodion", "pt", "pt_vel.hip"))
	if err != nil {
		return nil, nil, err
	}
	var units []corpus.Unit
	var warnings []string
	seen := map[string]bool{}
	add := func(id, kind, body string, tone int, meta map[string]any) string {
		body = CleanText(body)
		if seen[id] || body == "" && meta["copy"] == nil {
			return id
		}
		seen[id] = true
		m := map[string]any{"file": "pt_vel.hip"}
		for k, v := range meta {
			m[k] = v
		}
		units = append(units, corpus.Unit{ID: id, Book: "triodion", Kind: kind, Tone: tone, Lang: "cu",
			Body: body, SourceID: "orthlib.triodion_postnaya", Meta: m})
		return id
	}
	tp := func(key, kind, body string, tone int, meta map[string]any) string {
		return add("tp.great_fri."+key, kind, body, tone, meta)
	}
	count := map[string]int{}
	next := func(prefix string) string {
		count[prefix]++
		return fmt.Sprintf("%s.%d", prefix, count[prefix])
	}
	books := map[string]*Book{}

	sec, tone := "", 0
	ant, ode, inOde := 0, 0, false
	expect, expectKind := "", ""
	pending := "" // a troparion split over two paragraphs
	// The Royal Hours.
	hour, hsec := 0, ""
	nHymn, lastHymn, lastVerse, repeated1, nRead := 0, "", "", false, 0
	hk := func(k string) string { return fmt.Sprintf("rh.great_fri.%d.%s", hour, k) }
	hymn := func(kind, body string, t int, meta map[string]any) string {
		nHymn++
		return add(hk(fmt.Sprintf("%s.%d", kind, nHymn)), map[string]string{"hymn": "sticheron", "verse": "verse"}[kind], body, t, meta)
	}
	marker := func(ref string) {
		nHymn++
		add(hk(fmt.Sprintf("hymn.%d", nHymn)), "marker", "", 0, map[string]any{"copy": ref})
		if ref == lastHymn && strings.HasSuffix(lastHymn, ".hymn.1") {
			repeated1 = true
		}
	}
	for _, p := range d.Paras {
		text := CleanText(pageRef.ReplaceAllString(p.Text(), ""))
		if pending != "" {
			text, pending = pending+" "+text, ""
		}
		plain := strings.ToLower(hip.PlainString(text))
		if plain == "" {
			continue
		}
		_, pos := hip.Plain(text)
		after := func(i int) string { return capitalizeFirst(strings.TrimSpace(uni(text, pos, plain, i, len(plain)))) }
		colon := func() string { return after(strings.Index(plain, ":") + 1) }
		if expect != "" {
			body := text
			if strings.HasPrefix(plain, "глас ") { // «глас з: на вечери…»
				tone, body = toneOf(text), colon()
			}
			t := tone
			if expectKind == "psalm" || expectKind == "reading" {
				t = 0
			}
			add(expect, expectKind, body, t, nil)
			expect = ""
			continue
		}
		switch {
		case strings.HasPrefix(plain, "последование стых и спсительных стрстей"):
			sec = "matins"
			continue
		case strings.HasPrefix(plain, "сказание часов"):
			sec, hour, hsec = "hours", 1, "psalms"
			continue
		case strings.HasPrefix(plain, "во стый и великий пяток вечера"):
			sec = "vespers"
			continue
		}
		switch sec {
		case "matins":
			if strings.HasPrefix(plain, "во в-й час нощи") {
				sec = "antiphons"
			}
		case "antiphons":
			if m := reGFAntiphon.FindStringSubmatchIndex(plain); m != nil {
				ant++
				if t := toneOf(uni(text, pos, plain, m[0], len(plain))); t > 0 {
					tone = t
				}
				continue
			}
			switch {
			case strings.HasPrefix(plain, "седален"):
				if t := toneOf(text); t > 0 {
					tone = t
				}
				k := next("matins.sedalen")
				if b := tlInline(text, plain); b != "" {
					tp(k, "sedalen", b, tone, nil)
				} else {
					expect, expectKind = "tp.great_fri."+k, "sedalen"
				}
			case strings.HasPrefix(plain, "слава, бгородичен"):
				tp(fmt.Sprintf("antiphon.%d.theotokion", ant), "theotokion", tlInline(text, plain), tone, nil)
			case strings.HasPrefix(plain, "слава") || strings.HasPrefix(plain, "и ныне") || strings.HasPrefix(plain, "еиглие"):
			case strings.HasPrefix(plain, "таже блженны"):
				sec, tone = "beatitudes", toneOf(text)
			case !strings.ContainsRune(".:;!?", []rune(plain)[len([]rune(plain))-1]):
				pending = text
			default:
				body := text
				switch {
				case strings.HasPrefix(plain, "глас "):
					tone, body = toneOf(text), colon()
				case strings.HasPrefix(plain, "тойже:"):
					body = colon()
				}
				tp(next(fmt.Sprintf("antiphon.%d.troparion", ant)), "troparion", body, tone, nil)
			}
		case "beatitudes":
			switch {
			case strings.HasPrefix(plain, "во црствии") || strings.HasPrefix(plain, "блжени") || strings.HasPrefix(plain, "радуйтеся"):
			case strings.HasPrefix(plain, "слава:"):
				tp("beatitudes.glory", "troparion", colon(), tone, nil)
			case strings.HasPrefix(plain, "и ныне"):
				tp("beatitudes.now", "theotokion", tlInline(text, plain), tone, nil)
			case strings.HasPrefix(plain, "прокимен"):
				gfProkeimenon(text, plain, func(b, v string, t int) {
					tp("matins.prokeimenon", "prokeimenon", b, t, nil)
					tp("matins.prokeimenon.verse", "verse", v, 0, nil)
				})
				sec = "matins_mid"
			default:
				tp(next("beatitudes.troparion"), "troparion", text, tone, nil)
			}
		case "matins_mid":
			if strings.HasPrefix(plain, "и абие поем трипеснец") {
				sec, tone = "canon", toneOf(text)
			}
		case "canon":
			switch {
			case reGFOde.MatchString(plain):
				ode, inOde = map[string]int{"е": 5, "и": 8, "ф": 9}[reGFOde.FindStringSubmatch(plain)[1]], true
			case strings.HasPrefix(plain, "кондак"):
				tp("kontakion", "kontakion", tlInline(text, plain), toneOf(text), nil)
				inOde = false
			case strings.HasPrefix(plain, "икос"):
				tp("ikos", "ikos", tlInline(text, plain), 0, nil)
			case strings.Contains(plain, "ексапостиларий"):
				expect, expectKind, tone, sec = "tp.great_fri.matins.exapostilarion", "exapostilarion", 0, "praises"
			case !inOde || strings.HasPrefix(plain, "синаксар"):
				inOde = false
			case strings.Contains(plain[:min(len(plain), 16)], "ирмос:"):
				tp(fmt.Sprintf("canon.ode.%d.irmos", ode), "irmos", after(strings.Index(plain, "ирмос:")+len("ирмос:")), tone, nil)
			default:
				body := text
				if r := []rune(plain); len(r) > 2 && r[1] == ' ' { // «Р умывше ноги»: the acrostic's letter
					body = after(len(string(r[:2])))
				}
				tp(next(fmt.Sprintf("canon.ode.%d.troparion", ode)), "canon_troparion", body, tone, nil)
			}
		case "praises":
			switch {
			case strings.HasPrefix(plain, "и абие: всякое дыхание"):
				tone = toneOf(text)
			case strings.HasPrefix(plain, "слава, глас"):
				tone = toneOf(text)
				tp("matins.praises.glory", "sticheron", tlInline(text, plain), tone, nil)
			case strings.HasPrefix(plain, "и ныне"):
				tp("matins.praises.now", "sticheron", tlInline(text, plain), tone, nil)
			case strings.HasPrefix(plain, "и поем стихиры самогласны"):
				sec = "aposticha"
			case strings.HasPrefix(plain, "таже") || tone == 0:
			default:
				tp(next("matins.praises.sticheron"), "sticheron", text, tone, nil)
			}
		case "aposticha", "vespers_aposticha":
			pfx := map[string]string{"aposticha": "matins.aposticha", "vespers_aposticha": "vespers.aposticha"}[sec]
			if strings.HasPrefix(plain, "глас ") { // «глас в: стих: разделиша…»
				tone, text = toneOf(text), colon()
				plain = strings.ToLower(hip.PlainString(text))
				_, pos = hip.Plain(text)
			}
			switch {
			case strings.HasPrefix(plain, "стих:"):
				tp(fmt.Sprintf("%s.verse.%d", pfx, count[pfx+".sticheron"]+1), "verse", after(len("стих:")), 0, nil)
			case strings.HasPrefix(plain, "слава, и ныне"):
				tp(pfx+".glory_now", "sticheron", tlInline(text, plain), toneOf(text), nil)
			case strings.HasPrefix(plain, "слава, глас"):
				tone = toneOf(text)
				tp(pfx+".glory", "sticheron", tlInline(text, plain), tone, nil)
			case strings.HasPrefix(plain, "и ныне, глас"):
				if t := toneOf(text); t > 0 {
					tone = t
				}
				tp(pfx+".now", "sticheron", tlInline(text, plain), tone, nil)
			case strings.HasPrefix(plain, "таже, блго есть"):
				sec = "matins_end"
			case strings.HasPrefix(plain, "таже") || strings.HasPrefix(plain, "премудрост"):
			case strings.HasPrefix(plain, "тропарь, глас"):
				tone = toneOf(text)
				tp("vespers.troparion.1", "troparion", tlInline(text, plain), tone, nil)
			case strings.HasPrefix(plain, "другий тропарь"):
				tp("vespers.troparion.2", "troparion", colon(), tone, nil)
			default:
				tp(next(pfx+".sticheron"), "sticheron", text, tone, nil)
			}
		case "matins_end":
			if strings.HasPrefix(plain, "тропарь, глас") {
				tp("matins.troparion", "troparion", tlInline(text, plain), toneOf(text), nil)
			}

		case "hours":
			if strings.HasPrefix(plain, "таже блженны скоро") {
				sec = "" // the typika
				continue
			}
			if m := reGFHour.FindStringSubmatch(plain); m != nil && hsec == "" {
				hour = map[string]int{"третий": 3, "шестый": 6, "девятый": 9}[m[1]]
				hsec, nHymn, lastHymn, lastVerse, repeated1, nRead = "psalms", 0, "", "", false, 0
			}
			switch {
			case reGFPsalm.MatchString(plain):
				count[hk("psalm")]++
				expect, expectKind = hk(fmt.Sprintf("psalm.%d", count[hk("psalm")])), "psalm"
				continue
			case strings.HasPrefix(plain, "слава, тропарь"):
				tone = toneOf(text)
				if b := tlInline(text, plain); b != "" {
					add(hk("troparion"), "troparion", b, tone, nil)
				} else {
					expect, expectKind = hk("troparion"), "troparion"
				}
				continue
			case strings.Contains(plain, "от двунадесяти"):
				hsec, tone = "hymns", toneOf(text)
				continue
			case strings.HasPrefix(plain, "кондак"):
				add("rh.great_fri.kontakion", "kontakion", tlInline(text, plain), toneOf(text), nil)
				continue
			case strings.HasPrefix(plain, "прокимен"):
				gfProkeimenon(text, plain, func(b, v string, t int) {
					add(hk("prokeimenon"), "prokeimenon", b, t, nil)
					add(hk("prokeimenon.verse"), "verse", verseEnd(v), 0, nil)
				})
				hsec = "readings"
				continue
			}
			switch hsec {
			case "hymns":
				words := len(strings.Fields(plain))
				switch {
				case strings.HasPrefix(plain, "стихира самогласна") || strings.HasPrefix(plain, "глас ") && words <= 3:
					tone = toneOf(text)
				case strings.HasPrefix(plain, "и поет паки и другий лик тойже стих"):
					nHymn++
					add(hk(fmt.Sprintf("verse.%d", nHymn)), "marker", "", 0, map[string]any{"copy": lastVerse})
					marker(lastHymn)
				case reGFRepeat.MatchString(plain):
					marker(lastHymn)
				case reGFVerse.MatchString(plain):
					if !repeated1 {
						marker(lastHymn) // «повторяюще я»: the first twice
					}
					lastVerse = hymn("verse", verseEnd(colon()), 0, nil)
				case strings.HasPrefix(plain, "слава"):
					if g := strings.Index(plain, "глас"); g >= 0 && g < strings.Index(plain, ":") {
						tone = toneOf(text)
					}
					marker("common.glory")
					lastHymn = hymn("hymn", colon(), tone, nil)
				case strings.HasPrefix(plain, "и ныне"):
					marker("common.and_now")
					marker(lastHymn)
				case words > 12:
					body, twice := text, false
					if strings.HasPrefix(plain, "глас ") {
						tone, body = toneOf(text), colon()
					}
					if loc := reTLTwice.FindStringIndex(plain); loc != nil {
						_, pos := hip.Plain(body)
						bp := strings.ToLower(hip.PlainString(body))
						if l := reTLTwice.FindStringIndex(bp); l != nil {
							body, twice = uni(body, pos, bp, 0, l[0]), true
						}
					}
					lastHymn = hymn("hymn", body, tone, nil)
					if twice {
						marker(lastHymn)
					}
				}
			case "readings":
				switch {
				case strings.Contains(plain, "ищи в четверток"):
					nRead++
					add(hk(fmt.Sprintf("reading.%d", nRead)), "reading", "", 0, map[string]any{"copy": "tp.great_thu.hour1.reading"})
					add(hk(fmt.Sprintf("reading.%d.title", nRead)), "announcement", "", 0,
						map[string]any{"copy": "tp.great_thu.hour1.reading.title"})
				case reTGTReading.MatchString(plain):
					nRead++
					add(hk(fmt.Sprintf("reading.%d.title", nRead)), "announcement", readingTitle(text, plain), 0, nil)
					expect, expectKind = hk(fmt.Sprintf("reading.%d", nRead)), "reading"
				case strings.HasPrefix(plain, "таже апостол") || strings.HasPrefix(plain, "апостол") || strings.HasPrefix(plain, "апсл"):
					code := ""
					for _, wc := range [][2]string{{"галат", "Gal"}, {"римлян", "Rom"}, {"евре", "Heb"}} {
						if strings.Contains(plain, wc[0]) {
							code = wc[1]
						}
					}
					if code == "" {
						warnings = append(warnings, "pt_vel.hip: an unknown Apostle: "+plain)
						continue
					}
					nRead++
					add(hk(fmt.Sprintf("reading.%d.title", nRead)), "announcement", hipAnnouncement(code), 0, nil)
					expect, expectKind = hk(fmt.Sprintf("reading.%d", nRead)), "reading"
				case strings.HasPrefix(plain, "таже еиглие") || strings.HasPrefix(plain, "еиглие"):
					nRead++
					refs := []string{greatFridayHourGospels[hour]}
					if err := loadBooks(root, books, refs); err != nil {
						return nil, warnings, err
					}
					body, code, err := compositeReading(books, refs)
					if err != nil {
						warnings = append(warnings, fmt.Sprintf("rh.great_fri.%d: %v", hour, err))
					} else {
						add(hk(fmt.Sprintf("reading.%d", nRead)), "reading", body, 0, map[string]any{"ref": greatFridayHourGospels[hour]})
						add(hk(fmt.Sprintf("reading.%d.title", nRead)), "announcement", hipAnnouncement(code), 0, nil)
					}
					hsec = ""
				}
			}

		case "vespers":
			switch {
			case strings.HasPrefix(plain, "вход со еиглием"):
				i := strings.Index(plain, "прокимен")
				gfProkeimenon(uni(text, pos, plain, i, len(plain)), plain[i:], func(b, v string, t int) {
					tp("vespers.prokeimenon.1", "prokeimenon", b, t, nil)
					tp("vespers.prokeimenon.1.verse", "verse", v, 0, nil)
				})
				sec = "vespers_readings"
			case strings.HasPrefix(plain, "глас ") || strings.HasPrefix(plain, "слава") || strings.HasPrefix(plain, "и ныне"):
				body := colon()
				if t := toneOf(text); t > 0 {
					tone = t
				}
				var k string
				switch {
				case strings.HasPrefix(plain, "слава"):
					k = "vespers.lic.glory"
				case strings.HasPrefix(plain, "и ныне"):
					k = "vespers.lic.now"
				default:
					k = next("vespers.lic.sticheron")
				}
				gfAddTwice(tp, k, body, tone, &count)
			case len(strings.Fields(plain)) > 12 && !strings.HasPrefix(plain, "о десятом"):
				gfAddTwice(tp, next("vespers.lic.sticheron"), text, tone, &count)
			}
		case "vespers_readings":
			switch {
			case strings.HasPrefix(plain, "прокимен апсла"):
				greatLitRubric(text, plain, "vespers.apostle.", "vespers.", " апсл", func(key, kind, body string, tone int, meta map[string]any) {
					tp(key, kind, body, tone, meta)
				})
				sec, tone = "vespers_aposticha", 0
			case strings.HasPrefix(plain, "прокимен"):
				gfProkeimenon(text, plain, func(b, v string, t int) {
					tp("vespers.prokeimenon.2", "prokeimenon", b, t, nil)
					tp("vespers.prokeimenon.2.verse", "verse", v, 0, nil)
				})
			case reTGTReading.MatchString(plain):
				k := next("vespers.paremia")
				tp(k+".title", "reading_title", readingTitle(text, plain), 0, nil)
				expect, expectKind = "tp.great_fri."+k, "reading"
			}
		}
	}
	// The readings joined from the Gospel book and the Apostol.
	for i, ref := range greatFridayGospels {
		if err := addReading(root, books, &units, &warnings, fmt.Sprintf("lect.great_fri.matins.gospel.%d", i+1), ref); err != nil {
			return nil, warnings, err
		}
	}
	if err := addReading(root, books, &units, &warnings, "lect.great_fri.vespers.apostle", "I Cor_1:18-2:2"); err != nil {
		return nil, warnings, err
	}
	if err := addReading(root, books, &units, &warnings, "lect.great_fri.vespers.gospel",
		"Mt_27:1-38", "Lk_23:39-43", "Mt_27:39-54", "Jn_19:31-37", "Mt_27:55-61"); err != nil {
		return nil, warnings, err
	}
	need := []string{"tp.great_fri.antiphon.15.theotokion", "tp.great_fri.matins.sedalen.5", "tp.great_fri.beatitudes.now",
		"tp.great_fri.matins.prokeimenon.verse", "tp.great_fri.canon.ode.9.troparion.4", "tp.great_fri.kontakion",
		"tp.great_fri.ikos", "tp.great_fri.matins.exapostilarion", "tp.great_fri.matins.praises.now",
		"tp.great_fri.matins.aposticha.now", "tp.great_fri.matins.troparion", "tp.great_fri.vespers.lic.now",
		"tp.great_fri.vespers.paremia.3", "tp.great_fri.vespers.alleluia.verse.3", "tp.great_fri.vespers.aposticha.glory_now",
		"tp.great_fri.vespers.troparion.2", "rh.great_fri.kontakion"}
	for _, h := range []int{1, 3, 6, 9} {
		for _, k := range []string{"psalm.3", "troparion", "hymn.1", "prokeimenon.verse", "reading.1", "reading.2", "reading.3", "reading.3.title"} {
			need = append(need, fmt.Sprintf("rh.great_fri.%d.%s", h, k))
		}
	}
	for _, k := range need {
		if !seen[k] {
			warnings = append(warnings, "pt_vel.hip: no "+k)
		}
	}
	return units, warnings, nil
}

// gfAddTwice adds a sticheron; «…дважды.» at its end: the next one copies it.
func gfAddTwice(tp func(key, kind, body string, tone int, meta map[string]any) string, key, body string, tone int, count *map[string]int) {
	bp := strings.ToLower(hip.PlainString(body))
	l := reTLTwice.FindStringIndex(bp)
	if l == nil {
		tp(key, "sticheron", body, tone, nil)
		return
	}
	_, pos := hip.Plain(body)
	id := tp(key, "sticheron", uni(body, pos, bp, 0, l[0]), tone, nil)
	if i := strings.LastIndex(key, "."); i > 0 {
		prefix := key[:i]
		(*count)[prefix]++
		tp(fmt.Sprintf("%s.%d", prefix, (*count)[prefix]), "marker", "", tone, map[string]any{"copy": id})
	}
}

// verseEnd: «Глаголы моя внуши, Господи:» — a cue to the verse, said whole.
func verseEnd(s string) string {
	if t := strings.TrimRight(s, ": "); t != s {
		return t + "."
	}
	return s
}

// gfProkeimenon: «прокимен, глас д: … стих: …».
func gfProkeimenon(text, plain string, put func(body, verse string, tone int)) {
	_, pos := hip.Plain(text)
	i, j := strings.Index(plain, ":")+1, strings.Index(plain, " стих:")
	if i <= 0 || j < i {
		return
	}
	put(capitalizeFirst(strings.TrimSpace(uni(text, pos, plain, i, j))),
		capitalizeFirst(strings.TrimSpace(uni(text, pos, plain, j+len(" стих:"), len(plain)))), toneOf(text))
}

// addReading joins pericopes into one reading with its announcement. A book
// that cannot be loaded is an error, a pericope it lacks a warning.
func addReading(root string, books map[string]*Book, units *[]corpus.Unit, warnings *[]string, id string, parts ...string) error {
	if err := loadBooks(root, books, parts); err != nil {
		return err
	}
	body, code, err := compositeReading(books, parts)
	if err != nil {
		*warnings = append(*warnings, fmt.Sprintf("%s: %v", id, err))
		return nil
	}
	*units = append(*units,
		corpus.Unit{ID: id, Book: "lectionary", Kind: "reading", Lang: "cu", Body: body,
			SourceID: "orthlib.lectionary", Meta: map[string]any{"ref": strings.Join(parts, "; "), "book": code}},
		corpus.Unit{ID: id + ".announce", Book: "lectionary", Kind: "announcement", Lang: "cu", Body: hipAnnouncement(code),
			SourceID: "orthlib.lectionary"})
	return nil
}

// loadBooks parses the books that parts cite and books lacks.
func loadBooks(root string, books map[string]*Book, parts []string) error {
	for _, ref := range parts {
		code, _, err := ParseRef(ref)
		if err != nil || books[code] != nil {
			continue // compositeReading reports the reference
		}
		b, err := ParseBook(filepath.Join(root, bookFiles[code]))
		if err != nil {
			return err
		}
		books[code] = b
	}
	return nil
}

// compositeReading: the pericopes one after another — the first with its
// incipit, the rest continuing it; the book code of the first. The books
// are loaded (loadBooks).
func compositeReading(books map[string]*Book, parts []string) (string, string, error) {
	var texts []string
	var first string
	for i, ref := range parts {
		code, ranges, err := ParseRef(ref)
		if err != nil {
			return "", "", err
		}
		b := books[code]
		if b == nil {
			return "", "", fmt.Errorf("%s: book not loaded", ref)
		}
		var t string
		if i == 0 {
			first = code
			t, err = b.Reading(ranges)
		} else {
			t, err = b.Continuation(ranges)
		}
		if err != nil {
			return "", "", fmt.Errorf("%s: %v", ref, err)
		}
		texts = append(texts, t)
	}
	return CleanText(strings.Join(texts, " ")), first, nil
}
