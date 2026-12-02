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
// Lazarus Saturday (sub_lasar.hip), for its hours and the Annunciation's on
// it and on Palm Sunday: tp.lazarus.troparion («Общее воскресение»),
// tp.lazarus.kontakion («Всех радость Христос»).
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
func ImportTriodionPalm(root string) ([]corpus.Unit, []string) {
	path := filepath.Join(root, "triodion", "pt", "ned_vayi.hip")
	d, err := LoadDoc(path)
	if err != nil {
		return nil, []string{err.Error()}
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
	inLit, ode9, ode6, nOde6 := false, false, false, 0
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
			ode6 = false
			continue
		case strings.HasPrefix(plain, "песнь") && strings.Contains(text, "ѕ҃"):
			ode6 = true
			continue
		case ode6 && !strings.Contains(plain, "ирмос:"):
			// The canon's troparia, for the beatitudes with the Annunciation
			// («и ваий песнь з, на д»): without the acrostic's letters.
			nOde6++
			add(fmt.Sprintf("canon.ode.6.troparion.%d", nOde6), "troparion", akathistLetter(text), 4, nil)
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
	units = append(units, importLazarus(root)...)
	var warnings []string
	for _, id := range []string{"tp.lazarus.troparion", "tp.lazarus.kontakion"} {
		found := false
		for _, u := range units {
			found = found || u.ID == id
		}
		if !found {
			warnings = append(warnings, "sub_lasar.hip: no "+id)
		}
	}
	for _, k := range []string{"troparion", "troparion.2", "kontakion", "lit.zadostoinik", "lit.entrance", "lit.rubric",
		"lit.antiphon.1.1", "lit.antiphon.2.1", "lit.antiphon.3.1"} {
		if !seen[k] {
			warnings = append(warnings, "ned_vayi.hip: no "+k)
		}
	}
	return units, warnings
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
func importLazarus(root string) []corpus.Unit {
	d, err := LoadDoc(filepath.Join(root, "triodion", "pt", "sub_lasar.hip"))
	if err != nil {
		return nil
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
		case strings.HasPrefix(plain, "кондак, глас") && len(units) == 1:
			expect, tone = "kontakion", toneOf(text)
		}
	}
	return units
}
