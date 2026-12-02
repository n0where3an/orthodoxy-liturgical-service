package orthlib

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

// The Annunciation (the Menaion, 25 March) falls always in the days of the
// Triodion: the Menaion gives its liturgy in the rubrics of each case («аще
// случится…»), not as «на литургии…». Units under me.03.25:
//
//	lit.rubric             the liturgy (the weekday's «прокимен, глас д.
//	                       Благовестите… вместо достойна, поем ирмос: яко
//	                       одушевленному: причастен…»), with «блаженна
//	                       праздника, песнь г-я, и з» (the Saturdays'):
//	                       resolved by ResolveLiturgy into lit.prokeimenon,
//	                       lit.apostle, lit.beatitudes.N, lit.zadostoinik…
//	lent.lic.<N>           the feast's three idiomela «на гдси, воззвах»
//	                       of the vespers joined to the liturgy on a weekday
//	lent.lic.archangel.<N> the archangel's three
//	lent.paremia.<N>       (.title) «вниде моисей» (Exodus), «гдсь созда
//	                       мя» (Proverbs): the feast's readings at those vespers
func ImportAnnunciation(root string) ([]corpus.Unit, []string) {
	path := filepath.Join(root, "mineya", "mar", "mar", "Март", "25.hip")
	d, err := LoadDoc(path)
	if err != nil {
		return nil, []string{err.Error()}
	}
	var units []corpus.Unit
	seen := map[string]bool{}
	add := func(key, kind, body string, tone int, meta map[string]any) {
		body = CleanText(body)
		if body == "" || seen[key] {
			return
		}
		seen[key] = true
		m := map[string]any{"file": "25.hip"}
		for k, v := range meta {
			m[k] = v
		}
		units = append(units, corpus.Unit{ID: "me.03.25." + key, Book: "menaion", Kind: kind, Tone: tone, Lang: "cu",
			Body: body, SourceID: "orthlib.mineya", Meta: m})
	}
	section, n, tone := "", 0, 0
	paremia := 0
	for _, p := range d.Paras {
		text := CleanText(pageRef.ReplaceAllString(p.Text(), ""))
		plain := strings.ToLower(hip.PlainString(text))
		if plain == "" {
			continue
		}
		// The feast's paremias of the vespers with the liturgy.
		switch {
		case strings.HasPrefix(plain, "исхода чтение") && paremia == 0:
			paremia = 1
			add("lent.paremia.1.title", "title", text, 0, nil)
			continue
		case paremia == 1 && strings.HasPrefix(plain, "притчей чтение"):
			paremia = 2
			add("lent.paremia.2.title", "title", text, 0, nil)
			continue
		case paremia == 1 || paremia == 2:
			add(fmt.Sprintf("lent.paremia.%d", paremia), "reading", stripChapter(text), 0, nil)
			if paremia == 2 {
				paremia = 3
			}
			continue
		}
		// «На гдси, воззвах, поем триоди самогласен дне…»: the feast's and
		// the archangel's stichera, then «слава, и ныне».
		switch {
		case strings.HasPrefix(plain, "на гдси, воззвах, поем триоди самогласен дне"):
			section = "lic"
			continue
		case section == "lic" && strings.HasPrefix(plain, "стихиры праздника"):
			section, n, tone = "feast", 0, toneOf(text)
			continue
		case section == "feast" && strings.HasPrefix(plain, "архаггла стихиры"):
			section, n, tone = "archangel", 0, toneOf(text)
			continue
		case (section == "feast" || section == "archangel") && strings.HasPrefix(plain, "слава"):
			section = "rubric"
			continue
		case section == "archangel" && (strings.HasPrefix(plain, "к а") || len(strings.Fields(plain)) < 12):
			continue // «к аи стиху припев: творяй агглы своя дхи…»
		case section == "feast":
			n++
			add(fmt.Sprintf("lent.lic.%d", n), "sticheron", text, tone, nil)
			continue
		case section == "archangel":
			n++
			add(fmt.Sprintf("lent.lic.archangel.%d", n), "sticheron", text, tone, nil)
			continue
		}
		// «…прокимен, глас д. Благовестите… причастен: избра гдсь сиона…»
		if section == "rubric" && strings.Contains(plain, "прокимен, глас д. блговестите") {
			i := strings.Index(plain, "прокимен, глас д")
			_, pos := hip.Plain(text)
			sub := uni(text, pos, plain, i, len(plain)) + " Бл҃же́нна пра́здника, пѣ́снь г҃, и҆ пѣ́снь ѕ҃."
			sp := strings.ToLower(hip.PlainString(sub))
			_, spos := hip.Plain(sub)
			parseLiturgyRubric(sub, sp, spos, func(key, kind, body string, meta map[string]any) {
				add("lit."+key, kind, body, 0, meta)
			})
			section = "done"
		}
	}
	var warnings []string
	for _, k := range []string{"lit.rubric", "lent.lic.3", "lent.lic.archangel.3", "lent.paremia.1", "lent.paremia.2"} {
		if !seen[k] {
			warnings = append(warnings, "03.25: no "+k)
		}
	}
	return units, warnings
}

// stripChapter drops a leading «[глава г]» of a reading.
func stripChapter(text string) string {
	t := strings.TrimSpace(text)
	if strings.HasPrefix(t, "[") {
		if i := strings.Index(t, "]"); i > 0 {
			return capitalizeFirst(strings.TrimSpace(t[i+1:]))
		}
	}
	return t
}
