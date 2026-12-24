package orthlib

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
)

// The Sundays of the holy fathers of the councils: of the six (the Menaion,
// 16 July) and of the seventh (11 October), printed after the service of the
// day's saint and sung on the nearest Sunday (internal/liturgy/council.go).
// Their units are those of a service "<DD>pn", as of the New Martyrs' Sunday.

// councilKinonik: October prints only its first word.
const councilKinonik = "Ра́дꙋйтесѧ, пра́веднїи ѡ҆ гдⷭ҇ѣ"

// councilTexts: where the texts the common parsers do not know are.
var councilTexts = map[string]struct {
	title      [3]string // near, start, end (serviceEditor.cut)
	prokEnd    string
	verse      string // the prokeimenon's, if printed
	theotokion string // of the sessional hymn
}{
	"me.07.16pn": {title: [3]string{"память совершаем", "стых", ":"}, prokEnd: " апсл", theotokion: "обновила еси"},
	"me.10.11pn": {title: [3]string{"память совершаем", "стых", ", святых"}, prokEnd: " стих", verse: "яко праведен", theotokion: "скоро нас предвари"},
}

// councilSunday: the units of the service of the fathers printed in the
// day's file, if it has one.
func councilSunday(d *Doc, path, prefix, service string) ([]corpus.Unit, error) {
	for i, p := range d.Paras {
		if !isCouncilNote(p) {
			continue
		}
		prefix += "pn"
		own := newDoc(d.Path, d.Paras[i+1:])
		units, err := parseServiceDoc(own, path, prefix, service+"pn")
		if err != nil {
			return nil, err
		}
		t, ok := councilTexts[prefix]
		if !ok {
			return units, nil
		}
		e := newServiceEditor(newDoc(d.Path, d.Paras[i:]), prefix, units,
			// Cues («Призри на моления:», «Преблагословенна еси:») taken with
			// the paragraph after them.
			"vespers.aposticha.theotokion", "matins.praises.now", "gvespers.litiya.sticheron.1")
		title := e.cut(t.title[0], t.title[1], t.title[2])
		if r, n := utf8.DecodeRuneInString(title); n > 0 {
			title = string(unicode.ToUpper(r)) + title[n:]
		}
		e.put("title", "title", title, 0, map[string]any{"title": title})
		e.put("troparion.1", "troparion", e.cut("препрославлен еси", "препрославлен", ""), 8, nil)
		e.put("gvespers.litiya.glory", "sticheron", e.cut("апсльских предании", "апсльских", ""), 3, nil)
		e.put("matins.sedalen.1", "sedalen", e.cut("светильницы пресветлии", "светильницы", ""), 4, nil)
		e.put("matins.sedalen.theotokion", "theotokion", e.cut(t.theotokion, t.theotokion, ""), 4, nil)
		e.put("matins.praises.verse.3", "verse", e.cut("стих: блгословен еси", "блгословен", ""), 0, nil)
		e.put("matins.praises.verse.4", "verse", e.cut("стих: соберите", "соберите", ""), 0, nil)
		for i, u := range e.units {
			if strings.HasPrefix(u.ID, prefix+".matins.praises.sticheron.") {
				e.units[i].Tone = 6
			}
		}
		// ResolveLiturgy makes the texts and the readings of the rubric.
		const lit = "зачало тлд"
		meta := map[string]any{
			"prok": e.cut(lit, "блгословен еси", t.prokEnd), "prok_tone": 4,
			"alleluia": e.cut(lit, "бг богов", " стих"), "alleluia_tone": 1,
			"alleluia_verse": e.cut(lit, "соберите", " еиглие"),
			"kinonik":        councilKinonik,
			"apostle":        334, "gospel": 56, "gospel_book": "jn",
		}
		if t.verse != "" {
			meta["prok_verse"] = e.cut(lit, t.verse, " апсл")
		}
		e.put("lit.rubric", "marker", e.cut(lit, "на литургии", ""), 0, meta)
		return e.units, e.err
	}
	return nil, nil
}
