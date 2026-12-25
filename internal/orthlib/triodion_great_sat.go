package orthlib

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

// Great Saturday (Триодь постная, sub_vel.hip; Типикон, гл. 49, «во святую
// и великую субботу»). Friday's compline, under tp.great_fri (the day it is
// planned for):
//
//	compline.canon.ode.N.irmos, .troparion.K, .glory, .now  Symeon the Logothete's canon «on the
//	                                       Lament of the Theotokos» (odes 1, 3–9)
//	compline.kontakion, compline.ikos      «Нас ради распятаго»
//
// Matins, the hours, vespers with the liturgy, under tp.great_sat:
//
//	troparion, troparion.glory, troparion.now  «Благообразный Иосиф», «Егда снизшел еси»,
//	                                       «Мироносицам женам» (at «Бог Господь»)
//	matins.stasis.S.opener                 the stanza (the 1st: «Благословен еси») that begins and ends stasis S
//	matins.stasis.S.verse.K, .stanza.K     Psalm 118's verse and its stanza of the Lamentations
//	matins.stasis.S.glory, .now
//	matins.sedalen, matins.sedalen.now     «Плащаницею чистою», «Ужасошася лицы»
//	canon.ode.N.irmos, .troparion.K        «Волною морскою» (the acrostic's letters left out)
//	canon.sedalen                          «Гроб Твой, Спасе» (after the 3rd ode)
//	kontakion, ikos                        «Бездну заключивый»
//	matins.praises.sticheron.1–4, .glory
//	matins.prophecy.troparion              «Содержай концы»
//	matins.prokeimenon.1, .2[.verse], matins.paremia[.title] (Ezekiel 37:1–14)
//	matins.alleluia.verse.1–3, matins.veneration («Приидите, ублажим Иосифа»)
//	vespers.lic.sticheron.1–8, .glory, .now  on 8: the Octoechos's four of the 1st tone, the
//	                                       Triodion's three (the first twice: the 6th copies the 5th)
//	vespers.paremia.N[.title] (N 1–15), vespers.paremia.4.cont (Jonah's prayer)
//	vespers.song.6.cue, .refrain, .verse.K Moses's song: the reader's «Поим Господеви», the refrain «Славно бо прославися»
//	vespers.song.15.refrain.K, .verse.K, .end  the song of the three youths
//	lit.prokeimenon[.verse], lit.arise.refrain, lit.arise.verse.1–6 («Воскресни, Боже»
//	                                       instead of the alleluia), lit.cherubic («Да молчит») and its two
//	                                       halves .1, .2 (before and after the great entrance), lit.kinonik
//
// The readings from the Gospel book and the Apostol: lect.great_sat.matins.
// {apostle, gospel} (1 Cor 5:6–8, Gal 3:13–14; Mt 27:62–66), lect.great_sat.
// lit.{apostle, gospel} (Rom 6:3–11; Mt 28:1–20). Left out: the synaxarion,
// the readings of the Fathers, the evlogitaria and the theotokion of the
// praises (the Octoechos's Sunday ones), the canon at the midnight office.
var (
	reGSOde     = regexp.MustCompile(`^песнь ([агдезиф])\.$`)
	reGSBracket = regexp.MustCompile(`^\[[^\]]*\]\s*`)
)

// gsOde: the ode of a heading; the 6th and the 7th are both «з» in the plain
// form.
func gsOde(letter string, prev int) int {
	if letter == "з" {
		if prev < 6 {
			return 6
		}
		return 7
	}
	return map[string]int{"а": 1, "г": 3, "д": 4, "е": 5, "и": 8, "ф": 9}[letter]
}

func ImportGreatSaturday(root string) ([]corpus.Unit, []string, error) {
	d, err := LoadDoc(filepath.Join(root, "triodion", "pt", "sub_vel.hip"))
	if err != nil {
		return nil, nil, err
	}
	var units []corpus.Unit
	var warnings []string
	seen := map[string]bool{}
	tp := func(key, kind, body string, tone int, meta map[string]any) string {
		id := "tp.great_sat." + key
		if strings.HasPrefix(key, "compline.") { // Friday's compline: the day it is planned for
			id = "tp.great_fri." + key
		}
		body = CleanText(body)
		if seen[id] || body == "" && meta["copy"] == nil {
			return id
		}
		seen[id] = true
		m := map[string]any{"file": "sub_vel.hip"}
		for k, v := range meta {
			m[k] = v
		}
		units = append(units, corpus.Unit{ID: id, Book: "triodion", Kind: kind, Tone: tone, Lang: "cu",
			Body: body, SourceID: "orthlib.triodion_postnaya", Meta: m})
		return id
	}
	count := map[string]int{}
	next := func(prefix string) string {
		count[prefix]++
		return fmt.Sprintf("%s.%d", prefix, count[prefix])
	}

	sec, tone := "compline", 0
	ode := 0
	stasis, verse := 0, 0
	expect, expectKind, expectTone := "", "", 0
	repeatFirst := false // «повторяюще едину»
	song, refrainCue := 0, ""
	for _, p := range d.Paras {
		text := CleanText(pageRef.ReplaceAllString(p.Text(), ""))
		plain := strings.ToLower(hip.PlainString(text))
		if plain == "" {
			continue
		}
		_, pos := hip.Plain(text)
		after := func(i int) string { return capitalizeFirst(strings.TrimSpace(uni(text, pos, plain, i, len(plain)))) }
		colon := func() string { return after(strings.Index(plain, ":") + 1) }
		between := func(a, b string) string { // the text after a, up to b
			i := strings.Index(plain, a)
			if i < 0 {
				return ""
			}
			i += len(a)
			j := len(plain)
			if b != "" {
				if k := strings.Index(plain[i:], b); k >= 0 {
					j = i + k
				}
			}
			return capitalizeFirst(strings.TrimSpace(uni(text, pos, plain, i, j)))
		}
		unbracket := func() string { // «[к] Господи Боже мой»: the acrostic's letter, a verse's number
			if loc := reGSBracket.FindStringIndex(plain); loc != nil {
				return after(loc[1])
			}
			return text
		}
		if expect != "" {
			tp(expect, expectKind, text, expectTone, nil)
			if expect == "lit.cherubic" {
				// «Да молчит» is sung up to «в снедь верным» before the great
				// entrance and from «Предходят же Сему» after it.
				if i := strings.Index(plain, " предходят же"); i > 0 {
					tp("lit.cherubic.1", expectKind, uni(text, pos, plain, 0, i), expectTone, nil)
					tp("lit.cherubic.2", expectKind, after(i), expectTone, nil)
				}
			}
			expect = ""
			continue
		}
		switch {
		case plain == "во стую и великую субботу,":
			sec, tone = "matins", 0
			continue
		case strings.HasPrefix(plain, "во стую и великую субботу вечера"):
			sec, tone = "vespers", 0
			continue
		}
		switch sec {
		case "compline":
			switch {
			case reGSOde.MatchString(plain):
				ode = gsOde(reGSOde.FindStringSubmatch(plain)[1], ode)
			case strings.HasPrefix(plain, "на немже поем канон"):
				tone = toneOf(text)
			case strings.HasPrefix(plain, "ирмос:"):
				tp(fmt.Sprintf("compline.canon.ode.%d.irmos", ode), "irmos", colon(), tone, nil)
			case strings.HasPrefix(plain, "запев:"):
			case strings.HasPrefix(plain, "слава:"):
				tp(fmt.Sprintf("compline.canon.ode.%d.glory", ode), "canon_troparion", colon(), tone, nil)
			case strings.HasPrefix(plain, "и ныне:"):
				tp(fmt.Sprintf("compline.canon.ode.%d.now", ode), "canon_troparion", colon(), tone, nil)
			case strings.HasPrefix(plain, "кондак"):
				tp("compline.kontakion", "kontakion", tlInline(text, plain), toneOf(text), nil)
			case strings.HasPrefix(plain, "икос"):
				tp("compline.ikos", "ikos", tlInline(text, plain), 0, nil)
			case strings.HasPrefix(plain, "таже за достойно"):
				sec = ""
			case ode > 0:
				tp(next(fmt.Sprintf("compline.canon.ode.%d.troparion", ode)), "canon_troparion", text, tone, nil)
			}

		case "matins":
			switch {
			case strings.HasPrefix(plain, "на бг гдсь: тропарь"):
				tone = toneOf(text)
				expect, expectKind, expectTone = "troparion", "troparion", tone
			case strings.HasPrefix(plain, "слава:"):
				tp("troparion.glory", "troparion", colon(), tone, nil)
			case strings.HasPrefix(plain, "и ныне:"):
				tp("troparion.now", "troparion", colon(), tone, nil)
			case strings.HasPrefix(plain, "и начинаем пети непорочны"):
				sec, stasis, verse, tone = "stasis", 1, 0, toneOf(text)
			}

		case "stasis":
			s := fmt.Sprintf("matins.stasis.%d.", stasis)
			switch {
			case strings.HasPrefix(plain, "["):
				verse++
				tp(fmt.Sprintf("%sverse.%d", s, verse), "verse", unbracket(), 0, nil)
			case strings.HasPrefix(plain, "статия вторая"):
				stasis, verse = 2, 0
			case strings.HasPrefix(plain, "статия третия"):
				stasis, verse = 3, 0
			case strings.HasPrefix(plain, "начинает паки"): // «…на глас г-й»
				if i := strings.Index(plain, "глас "); i >= 0 {
					if t := toneLetters[[]rune(plain[i+len("глас "):])[0]]; t > 0 {
						tone = t
					}
				}
			case strings.HasPrefix(plain, "слава"):
				tp(s+"glory", "troparion", colon(), tone, nil)
			case strings.HasPrefix(plain, "и ныне"):
				tp(s+"now", "theotokion", colon(), tone, nil)
			case strings.HasPrefix(plain, "и абие поем тропари"):
				sec, tone = "evlogitaria", 0
			case strings.HasPrefix(plain, "и похвалы") || strings.HasPrefix(plain, "и паки") || strings.HasPrefix(plain, "таже") ||
				strings.HasPrefix(plain, "и возглас") || strings.HasPrefix(plain, "возглас") || strings.HasPrefix(plain, "яко блгословися") ||
				strings.HasPrefix(plain, "и покадив") || strings.HasPrefix(plain, "начинает") || strings.HasPrefix(plain, "и начинаем"):
			case verse == 0:
				tp(s+"opener", "troparion", text, tone, nil)
			default:
				k := fmt.Sprintf("%sstanza.%d", s, verse)
				if seen["tp.great_sat."+k] {
					warnings = append(warnings, fmt.Sprintf("sub_vel.hip: two stanzas on %s", k))
					continue
				}
				tp(k, "troparion", text, tone, nil)
			}

		case "evlogitaria":
			switch {
			case strings.HasPrefix(plain, "и поем седален"):
				tone = toneOf(text)
			case strings.HasPrefix(plain, "подобен") || strings.HasPrefix(plain, "слава, конец") || strings.HasPrefix(plain, "возглас"):
			case strings.HasPrefix(plain, "и ныне, другий"):
				expect, expectKind, expectTone = "matins.sedalen.now", "sedalen", tone
			case strings.HasPrefix(plain, "таже бывает чтение"):
				sec, ode = "canon", 0
				tone = 6 // «канон, глас ѕ» (Типикон)
			case tone > 0 && !seen["tp.great_sat.matins.sedalen"]:
				tp("matins.sedalen", "sedalen", text, tone, nil)
			}

		case "canon":
			switch {
			case reGSOde.MatchString(plain):
				ode = gsOde(reGSOde.FindStringSubmatch(plain)[1], ode)
			case strings.HasPrefix(plain, "синаксарь"):
				sec = "synaxarion"
			case strings.HasPrefix(plain, "седален"):
				tp("canon.sedalen", "sedalen", tlInline(text, plain), toneOf(text), nil)
			case strings.HasPrefix(plain, "слава"):
				if ode == 3 { // the 4th ode's heading is missing: its irmos follows the sessional hymn
					ode = 4
				}
			case strings.HasPrefix(plain, "кондак"):
				tp("kontakion", "kontakion", tlInline(text, plain), toneOf(text), nil)
			case strings.HasPrefix(plain, "икос"):
				tp("ikos", "ikos", tlInline(text, plain), 0, nil)
			case strings.HasPrefix(plain, "ексапостиларий"):
				sec = "praises"
			case strings.Contains(plain[:min(len(plain), 16)], "ирмос:"):
				tp(fmt.Sprintf("canon.ode.%d.irmos", ode), "irmos", after(strings.Index(plain, "ирмос:")+len("ирмос:")), tone, nil)
			default:
				tp(next(fmt.Sprintf("canon.ode.%d.troparion", ode)), "canon_troparion", unbracket(), tone, nil)
			}
		case "synaxarion":
			if reGSOde.MatchString(plain) {
				ode, sec = gsOde(reGSOde.FindStringSubmatch(plain)[1], ode), "canon"
			}

		case "praises":
			switch {
			case strings.HasPrefix(plain, "на хвалитех"):
				tone = toneOf(text)
			case strings.HasPrefix(plain, "глас "):
				tone = toneOf(text)
				tp(next("matins.praises.sticheron"), "sticheron", colon(), tone, nil)
			case strings.HasPrefix(plain, "слава, глас"):
				tp("matins.praises.glory", "sticheron", colon(), toneOf(text), nil)
			case strings.HasPrefix(plain, "и ныне"): // «Преблагословенна еси»: the Octoechos's
			case strings.HasPrefix(plain, "и глаголем тропарь пророчества"):
				expect, expectKind, expectTone = "matins.prophecy.troparion", "troparion", toneOf(text)
			case strings.HasPrefix(plain, "слава, конец"):
			case strings.HasPrefix(plain, "таже прокимен"): // «…стих Боже, ушима…» (no colon)
				t := toneOf(text)
				tp("matins.prokeimenon.1", "prokeimenon", between("глас д:", " стих"), t, nil)
				tp("matins.prokeimenon.1.verse", "verse", between(" стих", ""), 0, nil)
			case reTGTReading.MatchString(plain):
				tp("matins.paremia.title", "reading_title", readingTitle(text, plain), 0, nil)
				expect, expectKind, expectTone = "matins.paremia", "reading", 0
			case strings.HasPrefix(plain, "прокимен"):
				gfProkeimenon(text, plain, func(b, v string, t int) {
					tp("matins.prokeimenon.2", "prokeimenon", b, t, nil)
					tp("matins.prokeimenon.2.verse", "verse", v, 0, nil)
				})
			case strings.HasPrefix(plain, "апостол"):
				expect, expectKind = "", ""
				sec = "praises_apostle"
			case strings.HasPrefix(plain, "аллилуиа"):
				t := toneOf(text)
				parts := splitVerses(text, plain, strings.Index(plain, ":")+1)
				for n, v := range parts {
					tp(fmt.Sprintf("matins.alleluia.verse.%d", n+1), "verse", v, t, nil)
				}
			case strings.HasPrefix(plain, "и бывает целование"):
				expect, expectKind, expectTone = "matins.veneration", "sticheron", toneOf(text)
			case tone > 0 && len(strings.Fields(plain)) > 12 && count["matins.praises.sticheron"] < 4:
				tp(next("matins.praises.sticheron"), "sticheron", text, tone, nil)
			}
		case "praises_apostle": // the Apostle's text: from the Apostol
			sec = "praises"

		case "vespers":
			switch {
			case strings.HasPrefix(plain, "воскрсны, глас"):
				tone = toneOf(text)
				tp(next("vespers.lic.sticheron"), "sticheron", colon(), tone, nil)
			case strings.HasPrefix(plain, "ины стихиры самогласны"):
				tone, repeatFirst = toneOf(text), strings.Contains(plain, "повторяюще едину")
			case strings.HasPrefix(plain, "слава, глас"):
				tp("vespers.lic.glory", "sticheron", colon(), toneOf(text), nil)
			case strings.HasPrefix(plain, "и ныне, бгородичен"):
				tp("vespers.lic.now", "theotokion", colon(), toneOf(text), nil)
			case strings.HasPrefix(plain, "прокимен не глаголем"):
				sec = "vespers_readings"
			case strings.HasPrefix(plain, "о часе") || strings.HasPrefix(plain, "вход"):
			case tone > 0 && len(strings.Fields(plain)) > 12:
				id := tp(next("vespers.lic.sticheron"), "sticheron", text, tone, nil)
				if repeatFirst {
					tp(next("vespers.lic.sticheron"), "marker", "", tone, map[string]any{"copy": id})
					repeatFirst = false
				}
			}

		case "vespers_readings":
			n := count["vespers.paremia"]
			switch {
			case reTGTReading.MatchString(plain):
				k := next("vespers.paremia")
				tp(k+".title", "reading_title", readingTitle(text, plain), 0, nil)
				expect, expectKind, expectTone = k, "reading", 0
			case strings.HasPrefix(plain, "млтва:"):
				expect, expectKind, expectTone = fmt.Sprintf("vespers.paremia.%d.cont", n), "reading", 0
			case strings.HasPrefix(plain, "чтец глаголет: поим"):
				song, refrainCue = n, colon()
			case strings.HasPrefix(plain, "и поют на глас"):
				// «Чтец глаголет: Поим Господеви: И поют…: Славно бо прославися»:
				// the reader's cue and the choir's refrain.
				cue := strings.TrimRight(strings.TrimSpace(refrainCue), ":")
				tp(fmt.Sprintf("vespers.song.%d.cue", song), "refrain", cue, 0, nil)
				tp(fmt.Sprintf("vespers.song.%d.refrain", song), "refrain", colon(), toneOf(text), nil)
			case strings.HasPrefix(plain, "и чтец") || strings.HasPrefix(plain, "поим гдсви") || strings.HasPrefix(plain, "слава: поим") ||
				strings.HasPrefix(plain, "и людие"):
			case strings.HasPrefix(plain, "востаем зде"):
				song = n
			case strings.HasPrefix(plain, "чтец же глаголет") || plain == "и мы:":
			case song == 15 && strings.HasPrefix(plain, "гдса "):
				tp(fmt.Sprintf("vespers.song.15.refrain.%d", count["vespers.song.15.verse"]), "refrain", text, 0, nil)
			case song == 15 && strings.HasPrefix(plain, "хвалим"):
				refrainCue = text
			case song == 15 && strings.HasPrefix(plain, "поюще"):
				tp("vespers.song.15.end", "refrain", refrainCue+" "+lowerFirst(text), 0, nil)
			case strings.HasPrefix(plain, "таже, ектениа малая"):
				greatSaturdayLiturgy(text, plain, tp)
				sec = "liturgy"
			case song > 0:
				body := text
				if i := strings.LastIndex(plain, " поим гдсви:"); i > 0 { // «…вверже в море. Поим Господеви:»
					body = uni(text, pos, plain, 0, i)
				}
				tp(next(fmt.Sprintf("vespers.song.%d.verse", song)), "verse", body, 0, nil)
			}
		case "liturgy":
			switch {
			case strings.HasPrefix(plain, "вместо же херувимския"):
				expect, expectKind, expectTone = "lit.cherubic", "hymn", toneOf(text)
			case strings.HasPrefix(plain, "причастен"):
				tp("lit.kinonik", "kinonik", between(":", " аллилуиа"), toneOf(text), nil)
				sec = ""
			}
		}
	}
	books := map[string]*Book{}
	if err := addReading(root, books, &units, &warnings, "lect.great_sat.matins.apostle", "I Cor_5:6b-5:8", "Gal_3:13-14"); err != nil {
		return nil, warnings, err
	}
	if err := addReading(root, books, &units, &warnings, "lect.great_sat.matins.gospel", "Mt_27:62-66"); err != nil {
		return nil, warnings, err
	}
	if err := addReading(root, books, &units, &warnings, "lect.great_sat.lit.apostle", "Rom_6:3-11"); err != nil {
		return nil, warnings, err
	}
	if err := addReading(root, books, &units, &warnings, "lect.great_sat.lit.gospel", "Mt_28:1-20"); err != nil {
		return nil, warnings, err
	}

	need := []string{"compline.canon.ode.9.now", "compline.kontakion", "compline.ikos", "troparion", "troparion.glory", "troparion.now",
		"matins.stasis.1.opener", "matins.stasis.2.opener", "matins.stasis.3.opener", "matins.stasis.3.now",
		"matins.sedalen", "matins.sedalen.now", "canon.ode.1.irmos", "canon.ode.9.irmos", "canon.sedalen", "kontakion", "ikos",
		"matins.praises.sticheron.4", "matins.praises.glory", "matins.prophecy.troparion", "matins.prokeimenon.1.verse",
		"matins.paremia", "matins.prokeimenon.2.verse", "matins.alleluia.verse.3", "matins.veneration",
		"vespers.lic.sticheron.8", "vespers.lic.glory", "vespers.lic.now", "vespers.paremia.15", "vespers.paremia.4.cont",
		"vespers.song.6.cue", "vespers.song.6.refrain", "vespers.song.15.end", "lit.prokeimenon.verse", "lit.arise.verse.6",
		"lit.cherubic.1", "lit.cherubic.2", "lit.kinonik"}
	for _, k := range need {
		id := "tp.great_sat." + k
		if strings.HasPrefix(k, "compline.") {
			id = "tp.great_fri." + k
		}
		if !seen[id] {
			warnings = append(warnings, "sub_vel.hip: no "+id)
		}
	}
	// Each verse of the Lamentations with its stanza.
	for s := 1; s <= 3; s++ {
		for v := 1; seen[fmt.Sprintf("tp.great_sat.matins.stasis.%d.verse.%d", s, v)]; v++ {
			if !seen[fmt.Sprintf("tp.great_sat.matins.stasis.%d.stanza.%d", s, v)] {
				warnings = append(warnings, fmt.Sprintf("sub_vel.hip: no stanza on stasis %d, verse %d", s, v))
			}
		}
	}
	return units, warnings, nil
}

// greatSaturdayLiturgy: «Таже, ектениа малая. Вместо же Трисвятаго: Елицы
// во Христа… Прокимен, глас ѕ… Вся земля… Стих: Воскликните… Апостол…
// вместо аллилуиа, глас з: Воскресни, Боже… Стих: Бог ста… Евангелие…»
func greatSaturdayLiturgy(text, plain string, tp func(key, kind, body string, tone int, meta map[string]any) string) {
	_, pos := hip.Plain(text)
	seg := func(a, b int) string { return capitalizeFirst(strings.TrimSpace(uni(text, pos, plain, a, b))) }
	if i := strings.Index(plain, "абие прокимен:"); i >= 0 {
		i += len("абие прокимен:")
		j := strings.Index(plain[i:], " стих:") + i
		k := strings.Index(plain[j:], " апсл") + j
		tone := toneOf(uni(text, pos, plain, strings.Index(plain, "прокимен"), i))
		tp("lit.prokeimenon", "prokeimenon", seg(i, j), tone, nil)
		tp("lit.prokeimenon.verse", "verse", seg(j+len(" стих:"), k), 0, nil)
	}
	i := strings.Index(plain, "вместо аллилуиа")
	if i < 0 {
		return
	}
	tone := toneOf(uni(text, pos, plain, i, len(plain)))
	a := strings.Index(plain[i:], ":") + i + 1
	b := strings.Index(plain[a:], ":") + a
	tp("lit.arise.refrain", "refrain", strings.TrimRight(seg(a, b), ",")+".", tone, nil)
	end := strings.Index(plain, " и паки:")
	if end < 0 {
		end = len(plain)
	}
	n := 0
	for s := b; ; {
		k := strings.Index(plain[s:end], "стих:")
		if k < 0 {
			break
		}
		s += k + len("стих:")
		e := end
		for _, stop := range []string{" и певцы", " воскрсни бже", " и паки", " стих:"} {
			if x := strings.Index(plain[s:end], stop); x >= 0 && s+x < e {
				e = s + x
			}
		}
		n++
		tp(fmt.Sprintf("lit.arise.verse.%d", n), "verse", seg(s, e), 0, nil)
	}
}

// splitVerses: «Да воскреснет Бог… Стих: Яко исчезает дым… Стих: Тако да
// погибнут…» — the verses from offset i on.
func splitVerses(text, plain string, i int) []string {
	_, pos := hip.Plain(text)
	var out []string
	for {
		j := strings.Index(plain[i:], " стих:")
		if j < 0 {
			out = append(out, capitalizeFirst(strings.TrimSpace(uni(text, pos, plain, i, len(plain)))))
			return out
		}
		out = append(out, capitalizeFirst(strings.TrimSpace(uni(text, pos, plain, i, i+j))))
		i += j + len(" стих:")
	}
}
