package orthlib

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

// newMartyrsService is the service of the New Martyrs and Confessors of
// Russia (Минея, январь, 25pn.hip), sung on the Sunday nearest to 25 January.
const newMartyrsService = "me.01.25pn"

// The canon is not printed: «канон новомучеников поем из Общей Минеи» — that
// of the martyrs (ch. 15).
const newMartyrsCanon = "martyrs"

// newMartyrsHymns: the hymns whose headings the common parsers do not know,
// by the first words of the hymn. The Sunday order takes from the small
// vespers the last two stichera at the praises.
var newMartyrsHymns = []struct {
	start, key, kind string
	tone             int
}{
	{"начало ныне положим, о братие", "gvespers.lic.glory", "sticheron", 1}, // «Слава, глас а: Начало ныне положим»
	{"величаем вас, стии новомчницы", "matins.magnification", "magnification", 0},
	{"проидосте сквозе огнь", "matins.k_sedalen.p.1", "sedalen", 1},
	{"яко любящым бга", "matins.k_sedalen.p.2", "sedalen", 1},
	{"возсияли есте на тверди", "matins.k_sedalen.p.glory", "sedalen", 3},
	{"красоте двства твоего", "matins.k_sedalen.p.theotokion", "theotokion", 3},
	{"днесь новомчницы россиистии", "kontakion.1", "kontakion", 3},
	{"новии страстотерпцы россиистии", "kontakion.2", "kontakion", 2},
	{"радуются новомчницы", "matins.sedalen.theotokion", "theotokion", 8}, // «Слава, и ныне: предпразднства»
	{"о, славнии новомчницы", "matins.praises.sticheron.3", "sticheron", 1},
	{"не человецы спсают црковь, и", "matins.praises.sticheron.4", "sticheron", 1},
	{"помяни гдси, страшная мучения", "lit.beatitudes.1", "troparion", 0},
	{"отверзл еси, судие", "lit.beatitudes.2", "troparion", 0},
	{"о троце пребжственная", "lit.beatitudes.glory", "troparion", 0},
	{"расточенныя собери", "lit.beatitudes.theotokion", "theotokion", 0},
}

// newMartyrs completes the units of the service: the hymns above, the
// verses at the praises and the rubric of the liturgy.
func newMartyrs(d *Doc, units []corpus.Unit) ([]corpus.Unit, error) {
	byID := map[string]int{}
	kept := units[:0]
	for _, u := range units {
		// «Слава, и ныне», taken for «Слава»; matins.sedalen.theotokion below.
		if u.ID == newMartyrsService+".matins.sedalen.glory" {
			continue
		}
		byID[u.ID] = len(kept)
		kept = append(kept, u)
	}
	units = kept
	put := func(key, kind, body string, tone int, meta map[string]any) {
		if meta == nil {
			meta = map[string]any{}
		}
		meta["file"] = filepath.Base(d.Path)
		u := corpus.Unit{ID: newMartyrsService + "." + key, Book: "menaion", Kind: kind, Tone: tone, Lang: "cu",
			Body: body, SourceID: "orthlib.mineya", Meta: meta}
		if i, ok := byID[u.ID]; ok {
			units[i] = u
			return
		}
		byID[u.ID] = len(units)
		units = append(units, u)
	}
	fold := func(s string) string {
		return strings.NewReplacer("й", "и", "и\u0306", "и").Replace(strings.ToLower(hip.PlainString(s)))
	}
	found := map[string]bool{}
	var texts, plains []string
	for _, p := range d.Paras {
		text := CleanText(p.Text())
		texts, plains = append(texts, text), append(plains, fold(text))
	}
	for _, h := range newMartyrsHymns {
		for i, pl := range plains {
			if strings.HasPrefix(pl, fold(h.start)) && !found[h.key] {
				put(h.key, h.kind, texts[i], h.tone, nil)
				found[h.key] = true
			}
		}
		if !found[h.key] {
			return nil, fmt.Errorf("%s: no «%s…» (%s)", newMartyrsService, h.start, h.key)
		}
	}
	// between: the words of the text from start (folded) up to end.
	between := func(near, start, end string) (string, error) {
		for i, pl := range plains {
			if !strings.Contains(pl, near) {
				continue
			}
			plain, pos := hip.Plain(texts[i])
			plain = fold(plain)
			a := strings.Index(plain, start)
			if a < 0 {
				continue
			}
			b := len(plain)
			if end != "" {
				k := strings.Index(plain[a:], end)
				if k < 0 {
					continue
				}
				b = a + k
			}
			return strings.TrimSpace(uni(texts[i], pos, plain, a, b)), nil
		}
		return "", fmt.Errorf("%s: no «%s…»", newMartyrsService, start)
	}
	var err error
	cut := func(near, start, end string) string {
		s, e := between(near, start, end)
		if e != nil && err == nil {
			err = e
		}
		return s
	}
	put("matins.praises.verse.3", "verse", cut("разжегл ны", "разжегл ны", " о славнии"), 0, nil)
	put("matins.praises.verse.4", "verse", cut("зри на малои", "воззваша", " не человецы"), 0, nil)
	// ResolveLiturgy makes the texts and the readings of the rubric.
	put("lit.rubric", "marker", cut("прокимен гласа", "прокимен гласа", ""), 0, map[string]any{
		"prok": cut("прокимен гласа", "тебе ради", " апсл"), "prok_tone": 7,
		"prok_verse": cut("аще храм стым", "вменихомся", " еиглие"),
		"alleluia":   cut("прокимен гласа", "воззваша", " еиглие"), "alleluia_tone": 4,
		"kinonik": strings.TrimRight(cut("прокимен гласа", "радуитеся", ""), ":"),
		"apostle": 99, "gospel": 106, "gospel_book": "lk",
	})
	return units, err
}
