package orthlib

import (
	"fmt"
	"strings"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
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
	// «Слава, и ныне», taken for «Слава»; matins.sedalen.theotokion below.
	e := newServiceEditor(d, newMartyrsService, units, "matins.sedalen.glory")
	found := map[string]bool{}
	for _, h := range newMartyrsHymns {
		for i, pl := range e.plains {
			if strings.HasPrefix(pl, foldPlain(h.start)) && !found[h.key] {
				e.put(h.key, h.kind, e.texts[i], h.tone, nil)
				found[h.key] = true
			}
		}
		if !found[h.key] {
			return nil, fmt.Errorf("%s: no «%s…» (%s)", newMartyrsService, h.start, h.key)
		}
	}
	e.put("matins.praises.verse.3", "verse", e.cut("разжегл ны", "разжегл ны", " о славнии"), 0, nil)
	e.put("matins.praises.verse.4", "verse", e.cut("зри на малои", "воззваша", " не человецы"), 0, nil)
	// ResolveLiturgy makes the texts and the readings of the rubric.
	e.put("lit.rubric", "marker", e.cut("прокимен гласа", "прокимен гласа", ""), 0, map[string]any{
		"prok": e.cut("прокимен гласа", "тебе ради", " апсл"), "prok_tone": 7,
		"prok_verse": e.cut("аще храм стым", "вменихомся", " еиглие"),
		"alleluia":   e.cut("прокимен гласа", "воззваша", " еиглие"), "alleluia_tone": 4,
		"kinonik": strings.TrimRight(e.cut("прокимен гласа", "радуитеся", ""), ":"),
		"apostle": 99, "gospel": 106, "gospel_book": "lk",
	})
	return e.units, e.err
}
