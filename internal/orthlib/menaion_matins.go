package orthlib

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

// Matins of a Menaion service (files with red markup). Keys under
// me.<MM>.<DD>.matins:
//
//	canon.<C>.ode.<O>.irmos | .troparion.<N> | .theotokion | .cross_theotokion
//	canon.<C>.theotokos (a marker: the canon of the Theotokos the Menaion
//	    gives before the saint's, «канон бцды со ирмосом на 6, и стаго на 8»)
//	sedalen.<N>, sedalen.glory, sedalen.theotokion, sedalen.cross_theotokion
//	    (the sessional hymn after the 3rd ode)
//	ikos.<N>                                       (after the 6th ode)
//	exapostilarion.<N>, exapostilarion.theotokion  (after the 9th ode)
//	aposticha.sticheron.<N>, aposticha.verse.<N> (the verse before
//	    sticheron N), aposticha.glory | aposticha.glory_now, aposticha.now
//	    (the feast's at «И ныне»), aposticha.theotokion                       (when the Menaion has them:
//	    an afterfeast sings the feast's stichera instead of the Octoechos's)
//
// The kontakia are imported with the troparia (me.….kontakion.N).
var (
	reMCanon      = regexp.MustCompile(`^(иный |ин |другий )?канон`)
	reMTheotCanon = regexp.MustCompile(`^канон (бцды|бгородицы|престей бцде|пресвятей бгородице)([,.:]|$| кир| глас| егоже)`)
	reMOde        = regexp.MustCompile(`песнь\s`)
	reMOther      = regexp.MustCompile(`^(ин|иный)\.?\s*ирмос`)
	reMTheot      = regexp.MustCompile(`^(слава,?\s*)?(и ныне,?\s*)?(крсто?)?бгородичен`)
	reMCross      = regexp.MustCompile(`крстобгородичен`)
	reMTrinity    = regexp.MustCompile(`^(слава,?\s*)?тр(о|ои)?и?чен`)
	// «Кондак и икос праздника и седален, апостола» (10 May: the Triodion's
	// kontakion, the saint's sessional hymn).
	reMSedalen = regexp.MustCompile(`^(слава,? и ныне,? |и |таже,? (прпдбнаго |стаго |стителя |мученика )?|ин |кондак (?:и икос )?праздника,? (?:и икос,? )?и )?(седал(?:ен|ьн)|ипакои)`)
	// «Седален, глас и:» with only its initial in red.
	reMSedalenText = regexp.MustCompile(`^седален,? (глас|стаго|стых|прпдбн|пророка)[^*]{0,80}[:.]$`)
	reMForerunner  = regexp.MustCompile(`^и седален прдтечи\. слава, стых`)
	reMKontakion   = regexp.MustCompile(`^(таже,? |ин )?кондак`)
	reMIkos        = regexp.MustCompile(`^икос`)
	reMSvetilen    = regexp.MustCompile(`^(таже,? |ин )?(светилен|ексапостиларий)`)
	reMAposticha   = regexp.MustCompile(`^на стиховне`)
	reMGlory       = regexp.MustCompile(`^слава`)
	reMAndNow      = regexp.MustCompile(`^и ныне`)
	// «Кондак, глас и:» with a red initial only (26.03, after the 6th ode).
	reMHeadText    = regexp.MustCompile(`^(глас \S+ )?песнь \S+ ирмос:?$|^(ин\.? )?ирмос( тойже)?[.:]?$|^глас \S+ ирмос:?$|^кондак, глас \S+:$`)
	reMSame        = regexp.MustCompile(`ирмос тойже`)
	reMIrmosInline = regexp.MustCompile(`^(?:(?:ин|иный)\.?\s*)?ирмос\s*:`)
	reMOdeOnly     = regexp.MustCompile(`^песнь \S+?\.?$`)
	reMBodyInline  = regexp.MustCompile(`^(?:(?:слава,? )?и ныне,? )?(?:(?:крсто)?бгородичен|икос)\s*:`)
	reMOtherOnly   = regexp.MustCompile(`^ин\.?$`)
	reMIrmosOnly   = regexp.MustCompile(`^(глас \S+ )?ирмос:?$`)
	reMCompline    = regexp.MustCompile(`^на повечерии|поется на повечерии`) // «…поется на повечерии»: the canon of compline
	// 29 February: compline in a common year; «аще же есть висект…» heads the
	// service of the leap year (its canon is that of matins).
	reMLeapYear = regexp.MustCompile(`^аще же \S+ висект`)
	// The Royal Hours printed after matins (24 December, 5 January).
	reMRoyalHours = regexp.MustCompile(`о часех в навечерии|^последование час`)
	// The Typikon's list of the canons of matins, after a canon of compline.
	reMOctoechosCanon = regexp.MustCompile(`^канон октоиха`)
	reMMatinsNote     = regexp.MustCompile(`^на утрени`)
	reM9Refrains      = regexp.MustCompile(`^на ф-?й песни`)
	reM9Refrain       = regexp.MustCompile(`^(величай, душе моя|днесь влдка)`)
	reM9Rubric        = regexp.MustCompile(`^(таже|посем|вместо|и поклон|и вторый|и прочии|прочии)`)
	reMOtherSaint     = regexp.MustCompile(`^\S+( \S+)?:$`)
	reMKatavasia      = regexp.MustCompile(`^катавасиа:?$`)
	reMToneOnly       = regexp.MustCompile(`^глас \S+[:.]$`)
	reMPraises        = regexp.MustCompile(`^на хвалитех`)
	reMStop           = regexp.MustCompile(`^(на литургии|на велицем славословии|на 1-м часе|конец|на утрени|на вечерни|на малей вечерни|на велицей вечерни|месяца|в тойже день)`)
)

func parseMenaionMatins(d *Doc, prefix, path string) []corpus.Unit {
	var units []corpus.Unit
	seen := map[string]bool{}
	canonTones := map[int]int{}
	canon, canons, ode := 0, 0, 0
	add := func(key, kind, heading, body string, meta map[string]any) {
		body = CleanText(body)
		if body == "" || seen[key] {
			return
		}
		seen[key] = true
		m := map[string]any{"heading": CleanText(heading), "file": filepath.Base(path)}
		for k, v := range meta {
			m[k] = v
		}
		tone := toneOf(heading)
		if kind == "irmos" {
			if tone == 0 {
				tone = canonTones[canon]
			} else {
				canonTones[canon] = tone
			}
		}
		units = append(units, corpus.Unit{
			ID: prefix + ".matins." + key, Book: "menaion", Kind: kind, Tone: tone,
			Podoben: podobenOf(heading), Lang: "cu", Body: body, SourceID: "orthlib.mineya", Meta: m,
		})
	}
	started := false
	section := ""             // canon | sedalen | kontakion | ikos | svetilen | aposticha
	expect, heading := "", "" // what the next body paragraph is
	nTrop := map[string]int{}
	nSed, nIkos, nSvet, nApost := 0, 0, 0, 0
	irmos := map[int]string{}
	sequential := false
	compline := false
	odes9 := false // the feast's 9th ode with its refrains
	for _, p := range d.Paras {
		text := CleanText(pageRef.ReplaceAllString(p.Text(), ""))
		red := hip.PlainString(p.RedPrefix())
		plain := hip.PlainString(text)
		if text == "" {
			continue // a page mark alone
		}
		// The 9th ode of a twelve feast («на ф-й песни… честнейшую не поем: но
		// поем припевы праздника»; the Theophany prints no heading after
		// it): the refrains are the Irmologion's (ir.pripev.*) — the short
		// lines and the instructions between the troparia are left out;
		// «…втораго канона припев» passes to the second canon.
		if started && (section == "canon" || ode == 9 && odes9) {
			lp := strings.ToLower(plain)
			words := len(strings.Fields(lp))
			head := len([]rune(strings.TrimSpace(red))) > 3 || reMHeadText.MatchString(plain)
			switch {
			case reM9Refrains.MatchString(lp):
				if ode != 9 {
					ode, canon = 9, 1
					odes9 = true
				}
				expect = ""
				continue
			case odes9 && ode == 9 && (strings.Contains(lp, "втораго канона") || strings.Contains(lp, "стаго припевы")) && canons >= 2:
				canon, expect = 2, ""
				continue
			case odes9 && ode == 9 && (lp == "и ирмос:" || strings.HasPrefix(lp, "и ирмос:")):
				expect, heading = "irmos", text
				if strings.Contains(lp, "тойже") {
					expect = ""
				}
				continue
			case odes9 && ode == 9 && reM9Rubric.MatchString(lp) && words <= 12:
				continue // «вместо, славы:», «вместо же, и ныне:» — not another canon
			case odes9 && ode == 9 && strings.Contains(lp, "припев") && words <= 5:
				continue // «другий припев:» — not another canon
			case odes9 && ode == 9 && !head && expect != "irmos" && (words <= 15 || reM9Rubric.MatchString(lp) || reM9Refrain.MatchString(lp)):
				continue
			}
		}
		// «Ирмос: Воду прошед…» — the irmos in the heading's paragraph (its
		// first letter in red with the heading: the paragraph reads as one).
		if lp := strings.ToLower(plain); started && section == "canon" && ode > 0 && reMIrmosInline.MatchString(lp) && !reMSame.MatchString(lp) {
			if k := strings.Index(text, ":"); k > 0 && len(strings.Fields(text[k+1:])) >= 6 {
				if reMOther.MatchString(lp) {
					canon++ // «Ин ирмос: …» — the next canon
				}
				if canon == 1 {
					irmos[ode] = strings.TrimSpace(text[k+1:])
				}
				add(fmt.Sprintf("canon.%d.ode.%d.irmos", canon, ode), "irmos", text[:k+1], strings.TrimSpace(text[k+1:]), nil)
				expect = ""
				continue
			}
		}
		// «Ин.» alone: the troparia of the next canon, under the same irmos.
		if started && section == "canon" && ode > 0 && reMOtherOnly.MatchString(strings.ToLower(plain)) {
			canon++
			expect = ""
			continue
		}
		// The General Menaion prints the theotokion and the ikos the same way
		// («Богородичен: Пречистая Мати…»): the heading and the body apart.
		inline := false
		if lp := strings.ToLower(plain); started && reMBodyInline.MatchString(lp) {
			// (Not a cue: «И ныне, богородичен: Иже нас ради рождейся от Девы:».)
			if k := strings.Index(text, ":"); k > 0 && len(strings.Fields(text[k+1:])) >= 6 && !strings.HasSuffix(text, ":") {
				expect, heading, text = inlineKind(lp), text[:k+1], strings.TrimSpace(text[k+1:])
				if expect == "ikos" {
					section = "ikos"
				}
				inline = true
			}
		}
		if !inline && (len([]rune(strings.TrimSpace(red))) > 3 || reMHeadText.MatchString(plain) || reMSedalenText.MatchString(plain)) { // a heading
			// "Канон Октоиха един, на 6: и святых два канона на 8" is the
			// Typikon's instruction, not a canon of this service.
			isCanon := reMCanon.MatchString(plain) && !strings.Contains(plain, "октоиха") &&
				!strings.Contains(plain, "со ирмосом") && strings.Count(plain, "канон") == 1 &&
				!strings.Contains(plain, "писан выше") && // «Канон предпразднства, писан выше» (12.21)
				!strings.HasPrefix(plain, "канона ")
			if compline && !started && reMOctoechosCanon.MatchString(plain) {
				compline = false // «Канон Октоиха един, и святых два»: matins begin (09.11)
				isCanon = false
			}
			if isCanon && compline && !started {
				isCanon = false // the canon of compline, before matins
			}
			if isCanon {
				started, section, expect = true, "canon", ""
				switch {
				case ode <= 1:
					canons++
					canon = canons
				case ode == 9:
					// Canons printed one after another, each with all its odes.
					canons++
					canon, ode, sequential = canons, 0, true
				}
				// «Канон преподобнаго…, глас и, на и:», the irmoi under it
				// having no tone of their own.
				if tone := toneOf(text); tone > 0 {
					canonTones[canon] = tone
				}
				if reMTheotCanon.MatchString(plain) {
					add(fmt.Sprintf("canon.%d.theotokos", canon), "marker", "", text, nil)
				}
			}
			switch {
			case reMLeapYear.MatchString(plain):
				compline = false
				continue
			case reMCompline.MatchString(plain):
				compline = true // the canon of compline (forefeasts) is not matins
				continue
			case !started && !compline && reMOdeOnly.MatchString(plain) && odeNumber(text) == 1:
				// No heading «Канон» (St Nina: «оба канона праздника… и святей
				// Нине на 6» and the odes at once).
				started, section, expect, heading = true, "canon", "", text
				canons, canon, ode = 1, 1, 1
				continue
			case !started && (compline || !(reMOde.MatchString(plain) && strings.Contains(plain, "ирмос"))):
				if reMMatinsNote.MatchString(plain) {
					compline = false
				}
				continue
			case reMStop.MatchString(plain) || section == "aposticha" && reMRoyalHours.MatchString(plain):
				return units
			case started && reMPraises.MatchString(plain):
				// The praises (imported with the festal matins); the aposticha
				// may follow them (an afterfeast).
				section, expect = "praises", ""
				continue
			case !started && reMPraises.MatchString(plain):
				return units
			case section == "canon" && reMSame.MatchString(plain):
				// "Ин. Ирмос тойже": the irmos of the first canon.
				if !isCanon && reMOther.MatchString(plain) {
					canon++
				}
				if ir := irmos[ode]; ir != "" && canon > 1 {
					add(fmt.Sprintf("canon.%d.ode.%d.irmos", canon, ode), "irmos", text, ir, map[string]any{"same_as": 1})
				}
				expect = ""
				continue
			case reMOde.MatchString(plain) && (section == "canon" || strings.Contains(plain, "ирмос") || started && reMOdeOnly.MatchString(plain)):
				started = true
				n := odeNumber(text)
				if n == 0 || canons <= 1 && n > 1 && n < ode && ode < 9 {
					n = nextOde(ode) // no number, or a misprint («песнь д.» after the 6th)
				}
				if n == 8 && ode == 8 && canons <= 1 && irmos[8] != "" && strings.Contains(plain, "ирмос") {
					n = 9 // the 9th printed as another «песнь и.» (02.13)
				}
				if n != ode {
					ode = n
					switch {
					case isCanon || n == 1: // the canon just opened
						// Its heading may have been in a paragraph of the
						// Typikon («канон праздника, со ирмосом на 6: и стых
						// на 6 же. канон праздника.»): count it.
						canons = max(canons, 1)
						canon = canons
					case !sequential:
						canon = 1
					}
				}
				section, expect, heading = "canon", "", text
				if strings.Contains(plain, "ирмос") {
					expect = "irmos"
				}
				continue
			case (section == "kontakion" || section == "ikos") && ode == 6 && reMOther.MatchString(plain):
				// «Ин. ирмос:» after the kontakion and ikos of the 6th ode: the
				// 7th, its heading missing (12.25).
				section, ode, canon, expect, heading = "canon", 7, 1, "irmos", text
				continue
			case section == "canon" && reMOther.MatchString(plain):
				canon++
				expect, heading = "irmos", text
				continue
			case section == "canon" && reMIrmosOnly.MatchString(plain):
				expect, heading = "irmos", text // "Глас тойже. Ирмос:" after «Ин канон»
				continue
			case isCanon:
				continue
			case section == "canon" && reMTrinity.MatchString(plain):
				expect, heading = "trinity", text
				continue
			case reMSedalen.MatchString(plain):
				section, expect, heading = "sedalen", "sedalen", text
				if reMForerunner.MatchString(plain) {
					// 30 August: the Forerunner's hymn of the day before, then
					// the saints' at «Слава».
					units = append(units, corpus.Unit{ID: prefix + ".matins.sedalen.1", Book: "menaion", Kind: "sedalen", Lang: "cu",
						SourceID: "orthlib.mineya", Meta: map[string]any{"heading": CleanText(text), "file": filepath.Base(path),
							"copy": "me.08.29.matins.sedalen.1"}})
					seen["sedalen.1"] = true
					nSed, expect = 1, "glory"
				}
				continue
			case reMKontakion.MatchString(plain):
				section, expect = "kontakion", ""
				continue
			case reMIkos.MatchString(plain):
				section, expect, heading = "ikos", "ikos", text
				continue
			case reMSvetilen.MatchString(plain):
				section, expect, heading = "svetilen", "svetilen", text
				continue
			case reMAposticha.MatchString(plain):
				section, heading = "aposticha", text
				expect = ""
				switch {
				case strings.Contains(plain, "слава"):
					expect = "glory"
				case !strings.Contains(plain, "октоиха"):
					expect = "sticheron" // «на стиховне стихиры, глас в. подобен: …»
				}
				continue
			case (section == "aposticha" && expect == "sticheron" || section == "sedalen" && expect != "") && strings.HasPrefix(plain, "под"):
				heading += " " + text // «Подобен: …» in a paragraph of its own
				continue
			case section == "aposticha" && strings.HasPrefix(plain, "стих"):
				// «Стих: Твоя суть небеса…» — the verse before the next sticheron.
				if k := strings.Index(text, ":"); k >= 0 && nApost > 0 {
					add(fmt.Sprintf("aposticha.verse.%d", nApost+1), "verse", text, text[k+1:], nil)
				}
				expect = "sticheron"
				continue
			case section == "aposticha" && reMGlory.MatchString(plain) && strings.Contains(plain, "и ныне"):
				expect, heading = "glory_now", text
				continue
			case section == "aposticha" && reMAndNow.MatchString(plain) && !strings.Contains(plain, "бгородичен"):
				// «И ныне, праздника:» — the feast's sticheron, not a theotokion.
				expect, heading = "now", text
				continue
			case (section == "sedalen" || section == "svetilen") && reMAndNow.MatchString(plain) && !strings.Contains(plain, "бгородичен"):
				// «И ныне, глас тойже» — the feast's hymn in the theotokion's place.
				expect, heading = "theotokion", text
				continue
			case reMTheot.MatchString(plain) || reMAndNow.MatchString(plain) && strings.Contains(plain, "бгородичен"):
				expect, heading = "theotokion", text
				if reMCross.MatchString(plain) && !strings.Contains(plain, "или") {
					expect = "cross_theotokion"
				}
				continue
			case reMGlory.MatchString(plain):
				expect, heading = "glory", text
				continue
			case section == "canon" && expect == "irmos" && reMOtherSaint.MatchString(plain):
				// A short cue can be entirely red («Неизреченною мудростию:»).
				// Fall through to the body parser below.
			case section == "canon" && ode > 0 && (reMKatavasia.MatchString(plain) || expect == "katavasia" && plain == "другий:" ||
				strings.HasPrefix(plain, "на девятой песни")):
				// The katavasia printed with the canon (09.01): the Irmologion
				// has it. A refrain of the 9th ode after the 8th (21 November).
				expect = "katavasia"
				continue
			case section == "canon" && ode == 1 && canon > 1 && reMToneOnly.MatchString(plain) &&
				!seen[fmt.Sprintf("canon.%d.ode.1.irmos", canon)]:
				continue // «Глас и:» under the title of a canon (09.01)
			case section == "canon" && ode > 0 && reMOtherSaint.MatchString(plain):
				// "Преподобнаго:" — the troparia of the second saint's canon,
				// printed under the same irmos. Right after the irmos it is the
				// author's name («Иосифово:», 07.28).
				if nTrop[fmt.Sprintf("canon.%d.ode.%d", canon, ode)] > 0 {
					canon++
				}
				expect = ""
				continue
			default:
				expect = ""
				continue
			}
		}
		if !started || expect == "" && section != "canon" {
			continue
		}
		switch section {
		case "canon":
			if ode == 0 {
				continue
			}
			base := fmt.Sprintf("canon.%d.ode.%d", canon, ode)
			switch expect {
			case "irmos":
				if canon == 1 {
					irmos[ode] = text
				}
				add(base+".irmos", "irmos", heading, text, nil)
			case "theotokion", "cross_theotokion":
				add(base+"."+expect, "theotokion", heading, text, nil)
			case "katavasia":
				continue // «Другий:» may follow
			default:
				nTrop[base]++
				var meta map[string]any
				if expect == "trinity" {
					meta = map[string]any{"label": "trinity"}
				}
				add(fmt.Sprintf("%s.troparion.%d", base, nTrop[base]), "canon_troparion", heading, text, meta)
			}
			expect = ""
		case "sedalen":
			switch expect {
			case "sedalen":
				nSed++
				add(fmt.Sprintf("sedalen.%d", nSed), "sedalen", heading, text, nil)
			case "glory":
				add("sedalen.glory", "sedalen", heading, text, nil)
			case "theotokion", "cross_theotokion":
				add("sedalen."+expect, "theotokion", heading, text, nil)
			}
			expect = ""
		case "ikos":
			nIkos++
			add(fmt.Sprintf("ikos.%d", nIkos), "ikos", heading, text, nil)
			expect = ""
		case "svetilen":
			switch expect {
			case "svetilen", "glory":
				nSvet++
				add(fmt.Sprintf("exapostilarion.%d", nSvet), "exapostilarion", heading, text, nil)
			case "theotokion", "cross_theotokion":
				add("exapostilarion."+expect, "theotokion", heading, text, nil)
			}
			expect = ""
		case "aposticha":
			switch expect {
			case "sticheron":
				nApost++
				add(fmt.Sprintf("aposticha.sticheron.%d", nApost), "sticheron", heading, text, nil)
			case "glory", "glory_now", "now":
				add("aposticha."+expect, "sticheron", heading, text, nil)
			case "theotokion", "cross_theotokion":
				add("aposticha."+expect, "theotokion", heading, text, nil)
			}
			expect = ""
		}
	}
	return units
}

// inlineKind: what the body after an inline heading (reMBodyInline) is.
func inlineKind(plain string) string {
	switch {
	case reMIkos.MatchString(plain):
		return "ikos"
	case reMCross.MatchString(plain):
		return "cross_theotokion"
	}
	return "theotokion"
}

// odeNumber reads the number after «Пѣ́снь» in a Unicode heading.
func odeNumber(text string) int {
	w := strings.Fields(text)
	for i := 0; i+1 < len(w); i++ {
		if hip.PlainString(w[i]) == "песнь" {
			return numeralOfWord(w[i+1])
		}
	}
	return 0
}
