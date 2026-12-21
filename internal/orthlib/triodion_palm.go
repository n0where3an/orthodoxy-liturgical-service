package orthlib

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

// Palm Sunday (неделя ваий, ned_vayi.hip): what its liturgy takes from the
// Triodion, under tp.palm:
//
//	troparion, troparion.2    «Общее воскресение» (tone 1), «Спогребшеся» (tone 4)
//	kontakion                 «На престоле на небеси»
//	lit.antiphon.<A>.<K>      the festal antiphons (Pss 114, 115, 117): verses
//	                          and refrains in order, as the Menaion's
//	                          (me.<MM>.<DD>.lit.antiphon.*)
//	lit.entrance              «Благословен грядый во имя Господне…»
//	lit.rubric                «прокимен апсла… причастен…» (ResolveLiturgy)
//	lit.zadostoinik           the irmos of the 9th ode «Бог Господь, и явися нам»
//	                          (the Typikon: sung instead of «Достойно есть»)
//
// Lazarus Saturday (sub_lasar.hip): tp.lazarus.troparion («Общее
// воскресение», printed at matins); its kontakion, canon and liturgy are
// ImportTriodionPrep's.
//
// The file prints no cinnabar: «антифон а, глас в, псалом рди.» heads a
// paragraph with the verses, refrains and «стих в:» labels inline.
var (
	reTPalmAntiphon = regexp.MustCompile(`^антифон ([а-г])[,.]`)
	// The labels inside an antiphon: «стих: в:», «стих г:», «стих: д:»,
	// «припев:», «тропарь:», «слава, и ныне:».
	reTPalmLabel = regexp.MustCompile(`(?:стих:?\s*[а-и]?:|припев:|тропарь:|слава, и ныне:)\s*`)
)

// palmRefrains: the first words of each antiphon's refrain.
var palmRefrains = map[int]string{1: "млтвами бцды", 2: "спси ны сне бжий", 3: "общее воскрсние"}

// ImportTriodionPalm parses the liturgy of Palm Sunday.
func ImportTriodionPalm(root string) ([]corpus.Unit, []string, error) {
	path := filepath.Join(root, "triodion", "pt", "ned_vayi.hip")
	d, err := LoadDoc(path)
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
		m := map[string]any{"file": "ned_vayi.hip"}
		for k, v := range meta {
			m[k] = v
		}
		units = append(units, corpus.Unit{ID: "tp.palm." + key, Book: "triodion", Kind: kind, Tone: tone, Lang: "cu",
			Body: body, SourceID: "orthlib.triodion_postnaya", Meta: m})
	}
	palmVigil(d, add)
	inLit, ode9 := false, false
	antiphon := 0
	taken := map[string]bool{} // the antiphon keys (an antiphon may span two paragraphs)
	for _, p := range d.Paras {
		text := CleanText(pageRef.ReplaceAllString(p.Text(), ""))
		plain := strings.ToLower(hip.PlainString(text))
		if plain == "" {
			continue
		}
		switch {
		case strings.HasPrefix(plain, "и тропари, глас"):
			add("troparion", "troparion", tlInline(text, plain), toneOf(text), nil)
			continue
		case strings.HasPrefix(plain, "и другий, глас"):
			add("troparion.2", "troparion", tlInline(text, plain), toneOf(text), nil)
			continue
		case strings.HasPrefix(plain, "кондак"):
			add("kontakion", "kontakion", tlInline(text, plain), toneOf(text), nil)
			continue
		case strings.HasPrefix(plain, "песнь ф"):
			ode9 = true
			continue
		case ode9 && strings.Contains(plain, "ирмос:"):
			i := strings.Index(plain, "ирмос:") + len("ирмос:")
			_, pos := hip.Plain(text)
			add("lit.zadostoinik", "irmos", capitalizeFirst(uni(text, pos, plain, i, len(plain))), 0, nil)
			ode9 = false
			continue
		case plain == "на литургии":
			inLit = true
			continue
		}
		if !inLit {
			continue
		}
		if m := reTPalmAntiphon.FindStringSubmatch(plain); m != nil {
			antiphon = map[string]int{"а": 1, "в": 2, "г": 3}[m[1]]
			continue
		}
		if strings.HasPrefix(plain, "вход:") {
			palmAfterEntrance(text, plain, add)
			break
		}
		if antiphon > 0 {
			palmAntiphon(antiphon, text, plain, taken, add)
		}
	}
	lazarus, err := importLazarus(root)
	if err != nil {
		return nil, nil, err
	}
	units = append(units, lazarus...)
	var warnings []string
	for _, id := range []string{"tp.lazarus.troparion"} {
		found := false
		for _, u := range units {
			found = found || u.ID == id
		}
		if !found {
			warnings = append(warnings, "sub_lasar.hip: no "+id)
		}
	}
	for _, k := range []string{"troparion", "troparion.2", "kontakion", "lit.zadostoinik", "lit.entrance", "lit.rubric",
		"lit.antiphon.1.1", "lit.antiphon.2.1", "lit.antiphon.3.1",
		"vespers.lic.sticheron.5", "vespers.paremia.3", "vespers.litiya.glory_now", "vespers.aposticha.sticheron.3",
		"matins.sedalen.k2.glory_now", "matins.sedalen.p", "matins.rubric", "matins.palms_prayer", "matins.ps50.glory",
		"matins.hypakoe", "ikos", "canon.ode.9.troparion.3", "matins.praises.sticheron.4", "matins.praises.glory_now"} {
		if !seen[k] {
			warnings = append(warnings, "ned_vayi.hip: no "+k)
		}
	}
	return units, warnings, nil
}

// palmAntiphon adds the lines of an antiphon paragraph (or of its «слава, и
// ныне: единородный сне:»): the verses, the refrain in full the first time
// and as a copy after, «Слава, и ныне», «Единородный Сыне», the troparion.
func palmAntiphon(n int, text, plain string, taken map[string]bool, add func(key, kind, body string, tone int, meta map[string]any)) {
	_, pos := hip.Plain(text)
	refrain := palmRefrains[n]
	k := 0
	// Continue the numbering after the paragraph(s) already added.
	next := func() string {
		for {
			k++
			key := fmt.Sprintf("lit.antiphon.%d.%d", n, k)
			if !taken[key] {
				taken[key] = true
				return key
			}
		}
	}
	full := fmt.Sprintf("tp.palm.lit.antiphon.%d.refrain", n)
	line := func(s string, a, b int) {
		s = strings.TrimSpace(s)
		if s == "" {
			return
		}
		body := capitalizeFirst(strings.TrimRight(uni(text, pos, plain, a, b), ": "))
		switch {
		case strings.HasPrefix(s, "единородный сне"):
			add(next(), "hymn", "", 0, map[string]any{"copy": "ch.typika.only_begotten"})
		case n == 3 && strings.HasPrefix(s, refrain):
			add(next(), "troparion", "", 0, map[string]any{"copy": "tp.palm.troparion"})
		case strings.HasPrefix(s, refrain) && taken[full]:
			add(next(), "verse", "", 0, map[string]any{"copy": full})
		case strings.HasPrefix(s, refrain):
			taken[full] = true
			add(strings.TrimPrefix(full, "tp.palm."), "verse", body, 0, nil)
			add(next(), "verse", "", 0, map[string]any{"copy": full})
		default:
			add(next(), "verse", body, 0, nil)
		}
	}
	// Split at the labels and, inside a piece, before the refrain.
	marks := reTPalmLabel.FindAllStringIndex(plain, -1)
	start := 0
	var pieces [][2]int
	for _, m := range marks {
		if strings.HasPrefix(plain[m[0]:], "слава, и ныне") {
			pieces = append(pieces, [2]int{start, m[0]}, [2]int{-1, -1})
		} else {
			pieces = append(pieces, [2]int{start, m[0]})
		}
		start = m[1]
	}
	pieces = append(pieces, [2]int{start, len(plain)})
	for _, pc := range pieces {
		if pc[0] < 0 {
			add(next(), "rubric", "", 0, map[string]any{"copy": "common.glory_now"})
			continue
		}
		s := plain[pc[0]:pc[1]]
		if i := strings.Index(s, refrain); i > 0 {
			line(s[:i], pc[0], pc[0]+i)
			line(s[i:], pc[0]+i, pc[1])
			continue
		}
		line(s, pc[0], pc[1])
	}
}

// palmAfterEntrance: «вход: Благословен грядый…, Бог Господь, и явися нам.
// тропарь: …» — the entrance verse, then the rubric of the readings.
func palmAfterEntrance(text, plain string, add func(key, kind, body string, tone int, meta map[string]any)) {
	_, pos := hip.Plain(text)
	a := len("вход:")
	b := strings.Index(plain, " тропарь:")
	if b < 0 {
		return
	}
	add("lit.entrance", "verse", capitalizeFirst(uni(text, pos, plain, a, b)), 0, nil)
	i := strings.Index(plain, "прокимен")
	if i < 0 {
		return
	}
	sub := uni(text, pos, plain, i, len(plain))
	sp := strings.ToLower(hip.PlainString(sub))
	_, spos := hip.Plain(sub)
	parseLiturgyRubricWith(reTPProk, sub, sp, spos, func(key, kind, body string, meta map[string]any) {
		delete(meta, "beatitudes")
		add("lit."+key, kind, body, 0, meta)
	})
}

// importLazarus: the troparion (after «на утрени, на бг гдсь, тропарь, глас
// а:», without «трижды») and the kontakion (after «кондак, глас в.
// подобен:») of Lazarus Saturday.
func importLazarus(root string) ([]corpus.Unit, error) {
	d, err := LoadDoc(filepath.Join(root, "triodion", "pt", "sub_lasar.hip"))
	if err != nil {
		return nil, err
	}
	var units []corpus.Unit
	expect, tone := "", 0
	for _, p := range d.Paras {
		text := CleanText(pageRef.ReplaceAllString(p.Text(), ""))
		plain := strings.ToLower(hip.PlainString(text))
		switch {
		case expect != "":
			body := text
			if i := strings.LastIndex(plain, " трижды."); i > 0 && i+len(" трижды.") == len(plain) {
				_, pos := hip.Plain(text)
				body = uni(text, pos, plain, 0, i)
			}
			units = append(units, corpus.Unit{ID: "tp.lazarus." + expect, Book: "triodion", Kind: expect, Tone: tone, Lang: "cu",
				Body: CleanText(body), SourceID: "orthlib.triodion_postnaya", Meta: map[string]any{"file": "sub_lasar.hip"}})
			expect = ""
		case strings.HasPrefix(plain, "на утрени, на бг гдсь, тропарь"):
			expect, tone = "troparion", toneOf(text)
		}
	}
	return units, nil
}

// The vigil of Palm Sunday (ned_vayi.hip, «в субботу ваий вечера, на
// велицей вечерни…», «в неделю цветоносия»), under tp.palm:
//
//	vespers.lic.sticheron.1–5        the idiomela at «Господи, воззвах» (tone 6)
//	vespers.paremia.1–3[.title]      Gen 49, Zeph 3, Zech 9
//	vespers.litiya.sticheron.1–5     the litiya (tones 1, 2), .glory_now (tone 3)
//	vespers.aposticha.sticheron.1–3  the aposticha (tone 8), .verse.2–3
//	matins.sedalen.k1, .k2[.glory_now] the sessional hymns after the kathismata
//	matins.sedalen.p                 after the polyeleos
//	matins.rubric                    the prokeimenon «Из уст младенец», Mt 21 (ResolveLiturgy)
//	matins.palms_prayer              «Господи Боже наш, седяй на херувимех» (the palms)
//	matins.ps50.glory                «Днесь Христос входит» (tone 2)
//	canon.ode.N.irmos, .troparion.K  St Cosmas's canon (odes 1, 3–9)
//	matins.hypakoe, ikos             after the 3rd and the 6th ode
//	matins.praises.sticheron.1–4     the praises (tone 4), .glory_now (tone 6)
//
// The small vespers, the readings and the synaxarion are left out.
var (
	reTPalmParemia = regexp.MustCompile(`^(?:бытия|пророчества \S+) чтение\.`)
	reTPalmTone    = regexp.MustCompile(`^глас \S+:`)
)

func palmVigil(d *Doc, add func(key, kind, body string, tone int, meta map[string]any)) {
	sec, tone, expect, expectKind, sedalen := "", 0, "", "", ""
	odes := []int{1, 3, 4, 5, 6, 7, 8, 9}
	ode, inOde := -1, false
	count := map[string]int{}
	next := func(prefix string) string {
		count[prefix]++
		return fmt.Sprintf("%s.%d", prefix, count[prefix])
	}
	after := func(text, plain, label string) string {
		_, pos := hip.Plain(text)
		return capitalizeFirst(strings.TrimSpace(uni(text, pos, plain, len(label), len(plain))))
	}
	for _, p := range d.Paras {
		text := CleanText(pageRef.ReplaceAllString(p.Text(), ""))
		plain := strings.ToLower(hip.PlainString(text))
		if plain == "" {
			continue
		}
		if expect != "" {
			if strings.HasPrefix(plain, "подобен:") {
				continue
			}
			add(expect, expectKind, text, tone, nil)
			expect = ""
			continue
		}
		switch {
		case strings.HasPrefix(plain, "на велицей вечерни"):
			sec = "lic"
			continue
		case strings.HasPrefix(plain, "в неделю цветоносия"):
			sec = "matins"
			continue
		case plain == "на литургии":
			return
		}
		switch sec {
		case "lic":
			switch {
			case reTPalmTone.MatchString(plain) && len(plain) < 16:
				tone = toneOf(text)
			case strings.HasPrefix(plain, "слава, а-ю стихиру"):
				sec = "paremias"
			default:
				add(next("vespers.lic.sticheron"), "sticheron", text, tone, nil)
			}
		case "paremias":
			switch {
			case reTPalmParemia.MatchString(plain):
				k := next("vespers.paremia")
				title := text
				if i := strings.Index(plain, " ["); i > 0 {
					_, pos := hip.Plain(text)
					title = uni(text, pos, plain, 0, i)
				}
				add(k+".title", "reading_title", title, 0, nil)
				expect, expectKind, tone = k, "reading", 0
			case strings.HasPrefix(plain, "на литии стихиры"):
				sec, tone = "litiya", toneOf(text)
			}
		case "litiya":
			switch {
			case strings.HasPrefix(plain, "слава и ныне") || strings.HasPrefix(plain, "слава, и ныне"):
				add("vespers.litiya.glory_now", "sticheron", tlInline(text, plain), toneOf(text), nil)
			case strings.HasPrefix(plain, "на стиховне стихиры"):
				sec, tone = "aposticha", toneOf(text)
			case strings.HasPrefix(plain, "и обычныя"):
			case reTPalmTone.MatchString(plain):
				tone = toneOf(text)
				add(next("vespers.litiya.sticheron"), "sticheron", tlInline(text, plain), tone, nil)
			default:
				add(next("vespers.litiya.sticheron"), "sticheron", text, tone, nil)
			}
		case "aposticha":
			switch {
			case strings.HasPrefix(plain, "стих:"):
				add(fmt.Sprintf("vespers.aposticha.verse.%d", count["vespers.aposticha.sticheron"]+1), "verse",
					after(text, plain, "стих:"), 0, nil)
			case strings.HasPrefix(plain, "слава"):
				sec = ""
			default:
				add(next("vespers.aposticha.sticheron"), "sticheron", text, tone, nil)
			}
		case "matins":
			switch {
			case strings.HasPrefix(plain, "по а-м стихословии седален"):
				sedalen, tone = "matins.sedalen.k1", toneOf(text)
				expect, expectKind = sedalen, "sedalen"
			case strings.HasPrefix(plain, "по в-м стихословии седален"):
				sedalen, tone = "matins.sedalen.k2", toneOf(text)
				expect, expectKind = sedalen, "sedalen"
			case strings.HasPrefix(plain, "слава, и ныне, иный седален"):
				tone = toneOf(text)
				expect, expectKind = sedalen+".glory_now", "sedalen"
			case strings.HasPrefix(plain, "и по полиелеи седален"):
				tone = toneOf(text)
				expect, expectKind = "matins.sedalen.p", "sedalen"
			case strings.HasPrefix(plain, "прокимен"):
				parseMatinsRubric(text, plain, func(key, kind, _, body string, meta map[string]any) {
					add("matins."+key, kind, body, 0, meta)
				})
			case strings.HasPrefix(plain, "мы же: гдси помилуй"):
				tone = 0
				expect, expectKind = "matins.palms_prayer", "prayer"
			case strings.HasPrefix(plain, "слава, глас"):
				add("matins.ps50.glory", "sticheron", tlInline(text, plain), toneOf(text), nil)
			case strings.HasPrefix(plain, "и по возгласе, канон"):
				sec = "canon"
			}
		case "canon":
			switch {
			case strings.HasPrefix(plain, "песнь "):
				ode++
				inOde = ode < len(odes)
			case strings.HasPrefix(plain, "светильна"):
				sec, inOde, tone = "praises", false, 0
			case strings.HasPrefix(plain, "ипакои"):
				add("matins.hypakoe", "hymn", tlInline(text, plain), toneOf(text), nil)
				inOde = false
			case strings.HasPrefix(plain, "икос"):
				add("ikos", "ikos", tlInline(text, plain), 0, nil)
				inOde = false
			case !inOde:
			case strings.HasPrefix(plain, "катавасиа") || strings.HasPrefix(plain, "кондак") ||
				strings.HasPrefix(plain, "чстнейшую") || strings.HasPrefix(plain, "и чтение"):
				inOde = false
			case strings.Contains(plain[:min(len(plain), 16)], "ирмос:"):
				k := fmt.Sprintf("canon.ode.%d.irmos", odes[ode])
				if odes[ode] == 9 { // the zadostoinik of the liturgy
					add(k, "irmos", "", 4, map[string]any{"copy": "tp.palm.lit.zadostoinik"})
					break
				}
				i := strings.Index(plain, "ирмос:") + len("ирмос:")
				_, pos := hip.Plain(text)
				add(k, "irmos", capitalizeFirst(strings.TrimSpace(uni(text, pos, plain, i, len(plain)))), 4, nil)
			default:
				add(next(fmt.Sprintf("canon.ode.%d.troparion", odes[ode])), "canon_troparion", akathistLetter(text), 4, nil)
			}
		case "praises":
			switch {
			case strings.HasPrefix(plain, "трижды, на глас"):
				tone = 4
			case strings.HasPrefix(plain, "слава, и ныне"):
				add("matins.praises.glory_now", "sticheron", tlInline(text, plain), toneOf(text), nil)
				sec = ""
			case tone == 4:
				add(next("matins.praises.sticheron"), "sticheron", text, tone, nil)
			}
		}
	}
}
