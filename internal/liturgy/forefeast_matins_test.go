package liturgy

import (
	"context"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/orthlib"
)

// menaionCorpus: the ids, tones and metadata of the imported Menaion,
// Octoechos and Triodion (the books themselves, not a made-up corpus: the
// orders below depend on what each day prints).
type menaionCorpus struct {
	mapCorpus
	meta map[string]map[string]any
}

func (c menaionCorpus) UnitMeta(_ context.Context, ids []string, key string) (map[string]string, error) {
	out := map[string]string{}
	for _, id := range ids {
		if v, ok := c.meta[id][key].(string); ok {
			out[id] = v
		}
	}
	return out, nil
}

// theCorpus: imported once for all the tests (it takes a while).
var theCorpus = sync.OnceValues(readCorpus)

func importedCorpus(t *testing.T) menaionCorpus {
	t.Helper()
	c, err := theCorpus()
	if os.IsNotExist(err) {
		t.Skip("no local Menaion")
	}
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func readCorpus() (menaionCorpus, error) { return readCorpusWith() }

func corpusRoot() string {
	if root := os.Getenv("ORTHLIB_EXTRACTED"); root != "" {
		return root
	}
	return filepath.Join(dataDir(), "..", "var", "orthlib")
}

func importUnits(root string, importers ...func(string) ([]corpus.Unit, []string, error)) ([]corpus.Unit, error) {
	var units []corpus.Unit
	for _, imp := range importers {
		u, _, err := imp(root)
		if err != nil {
			return nil, err
		}
		units = append(units, u...)
	}
	return units, nil
}

// baseUnits: parsed once, whatever is added to them.
var baseUnits = sync.OnceValues(func() ([]corpus.Unit, error) {
	root := corpusRoot()
	if _, err := os.Stat(root); err != nil {
		return nil, err
	}
	return importUnits(root,
		orthlib.ImportMenaion, orthlib.ImportGeneralMenaion, orthlib.ImportTypikonSigns,
		orthlib.ImportOctoechosVespers, orthlib.ImportOctoechosCompline, orthlib.ImportOctoechosMatins, orthlib.ImportOctoechosSaturdayMatins, orthlib.ImportOctoechosSundayMatins,
		orthlib.ImportParentalMatins, orthlib.ImportTriodionCheesefare, orthlib.ImportZachala)
})

// readCorpusWith: the Menaion, the Octoechos' weekdays and what else is given.
func readCorpusWith(more ...func(string) ([]corpus.Unit, []string, error)) (menaionCorpus, error) {
	root := corpusRoot()
	c := menaionCorpus{mapCorpus: mapCorpus{tones: map[string]int{}}, meta: map[string]map[string]any{}}
	base, err := baseUnits()
	if err != nil {
		return menaionCorpus{}, err
	}
	added, err := importUnits(root, more...)
	if err != nil {
		return menaionCorpus{}, err
	}
	var units []corpus.Unit
	for _, u := range append(slices.Clone(base), added...) {
		u.Meta = maps.Clone(u.Meta) // resolving the references fills it
		units = append(units, u)
	}
	units, _, err = orthlib.ResolveLiturgy(root, units)
	if err != nil {
		return menaionCorpus{}, err
	}
	units, _ = orthlib.SupplementFromGeneralMenaion(units)
	for _, u := range units {
		c.ids = append(c.ids, u.ID)
		c.tones[u.ID] = u.Tone
		c.meta[u.ID] = u.Meta
	}
	return c, nil
}

// The Saturdays with «Аллилуиа», the days of the forefeasts, and the vigils whose
// Gospel or sessional hymn the Menaion prints elsewhere than in the day's
// service.
func TestSaturdaysAndVigilsOfTheMenaion(t *testing.T) {
	c := importedCorpus(t)
	p := &Planner{Rules: mustRules(t), Feasts: mustFeasts(t), Menaion: c}
	temples, err := LoadTemples(dataDir())
	if err != nil {
		t.Fatal(err)
	}
	p.Temples = temples
	for _, tc := range []struct {
		year         int
		month        time.Month
		day          int
		temple, rule string
		want         map[string]string
	}{
		{2012, 6, 10, "", "matins.saturday.alleluia", map[string]string{ // no troparion of the saint in the Menaion
			"troparia": "tp.sat_lent2.matins.troparionx2,common.glory,tp.sat_lent2.matins.troparion.glory,common.and_now,tp.sat_lent2.matins.troparion.theotokion",
			"sedalen":  "me.06.10.matins.sedalen.1,common.glory_now,me.06.10.matins.sedalen.glory",
		}},
		{2012, 10, 21, "", "matins.saturday.alleluia", map[string]string{ // Dimitrievskaya
			"kontakion": "tp.sat_meatfare.kontakion,tp.sat_meatfare.ikos",
			"sedalen":   "me.10.21.kontakion.1,me.10.21.matins.ikos.1,me.10.21.matins.sedalen.1,common.glory_now,me.10.21.matins.sedalen.theotokion",
		}},
		{2014, 9, 7, "", "matins.forefeast", map[string]string{
			"troparia":       "me.09.07.forefeast.troparionx2,common.glory,me.09.07.troparion.1,common.and_now,me.09.07.forefeast.troparion",
			"sedalny_1":      "me.09.07.matins.k_sedalen.1.1,common.glory_now,me.09.07.matins.k_sedalen.1.1",
			"sedalen":        "me.09.07.kontakion.1,me.09.07.matins.ikos.1,me.09.07.matins.sedalen.1,common.glory_now,me.09.07.matins.sedalen.glory",
			"kontakion":      "me.09.07.kontakion.2,me.09.07.matins.ikos.2",
			"end_troparia":   "me.09.07.troparion.1,common.glory_now,me.09.07.forefeast.troparion",
			"great_doxology": "",
		}},
		{2015, 9, 13, "", "matins.forefeast", map[string]string{ // the Renewal: the great doxology
			"troparia":       "me.09.13.troparion.1x2,common.glory,me.09.13.troparion.2,common.and_now,me.09.13.renewal.troparion",
			"kontakion":      "me.09.13.kontakion.2,me.09.13.matins.ikos.1",
			"aposticha":      "",
			"great_doxology": "ch.matins.great_doxology.1",
		}},
		// The weekdays of the forefeasts: the Menaion alone, the day's kathismata.
		{2010, 8, 5, "", "matins.forefeast", map[string]string{ // the martyr has no troparion
			"troparia":     "me.08.05.troparion.1x3",
			"sedalny_1":    "me.08.05.matins.k_sedalen.1.1,common.glory_now,me.08.05.matins.k_sedalen.1.1",
			"sedalen":      "me.08.05.matins.sedalen.1,common.glory_now,me.08.05.matins.sedalen.glory",
			"end_troparia": "me.08.05.troparion.1",
		}},
		{2010, 8, 14, "", "matins.forefeast", map[string]string{ // not the troparion of St Theodosius
			"troparia": "me.08.14.troparion.1x3",
		}},
		{2011, 9, 13, "", "matins.forefeast", map[string]string{
			"troparia":       "me.09.13.troparion.1x2,common.glory,me.09.13.troparion.2,common.and_now,me.09.13.renewal.troparion",
			"kathisma_1":     "ps.kathisma.4.1,ps.kathisma.4.2,ps.kathisma.4.3",
			"sedalny_3":      "",
			"aposticha":      "",
			"great_doxology": "ch.matins.great_doxology.1",
		}},
		{2012, 11, 20, "", "matins.forefeast", map[string]string{ // three kathismata, two sessional hymns
			"kathisma_3": "ps.kathisma.6.1,ps.kathisma.6.2,ps.kathisma.6.3",
			"sedalny_2":  "me.11.20.matins.k_sedalen.2.1,common.glory_now,me.11.20.matins.k_sedalen.2.1",
			"sedalny_3":  "",
			"troparia":   "me.11.20.forefeast.troparionx2,common.glory,me.11.20.troparion.1,me.11.20.troparion.2,common.and_now,me.11.20.forefeast.troparion",
			"kontakion":  "me.11.20.kontakion.3,me.11.20.matins.ikos.1",
		}},
		{2012, 1, 3, "", "matins.forefeast", map[string]string{ // the prophet's and the martyr's kontakia
			"kathisma_3": "",
			"sedalen":    "me.01.03.kontakion.1,me.01.03.kontakion.2,me.01.03.matins.sedalen.1,common.glory,me.01.03.matins.sedalen.glory,common.and_now,me.01.03.matins.sedalen.theotokion",
			"kontakion":  "me.01.03.kontakion.3,me.01.03.matins.ikos.1",
		}},
		{2011, 2, 1, "", "matins.forefeast", map[string]string{ // before the Prodigal's week: the Triodion has nothing
			"troparia":  "me.02.01.troparion.2x2,common.glory,me.02.01.troparion.1,common.and_now,me.02.01.troparion.2",
			"sedalny_3": "",
		}},
		{2026, 8, 1, "", "matins.procession_of_cross", map[string]string{
			"troparia":     "me.08.01.troparion.2x2,common.glory,me.08.01.troparion.1,common.and_now,me.08.01.troparion.2",
			"sedalen":      "me.08.01.kontakion.1,me.08.01.matins.sedalen.1,common.glory_now,me.08.01.matins.sedalen.glory",
			"kontakion":    "me.08.01.kontakion.2,me.08.01.matins.ikos.1",
			"end_troparia": "me.08.01.troparion.2x3",
		}},
		{2026, 8, 1, "me.08.01m", "matins.vigil", map[string]string{ // a church of the All-merciful Saviour
			"troparia":      "me.08.01m.troparion.1x2,common.glory_now,me.08.01.troparion.2",
			"exapostilaria": "me.08.01m.matins.exapostilarion.1x2,common.glory_now,me.08.01m.matins.exapostilarion.2",
			"end_troparia":  "me.08.01m.troparion.1,common.glory_now,me.08.01.troparion.2",
			"gospel":        "me.08.01m.matins.gospel.announce,sl.lit.glory_to_thee_o_lord,lit.let_us_attend,me.08.01m.matins.gospel,sl.lit.glory_to_thee_o_lord",
		}},
		{2026, 8, 2, "", "matins.appended_vigil", map[string]string{
			"gospel":    "me.08.02a.matins.gospel.announce,sl.lit.glory_to_thee_o_lord,lit.let_us_attend,me.08.02a.matins.gospel,sl.lit.glory_to_thee_o_lord",
			"kontakion": "me.08.02a.matins.kontakion.1,me.08.02a.matins.ikos.1",
		}},
		{2027, 12, 21, "", "matins.appended_vigil", map[string]string{ // St Peter in the forefeast of the Nativity
			"troparia": "me.12.21.troparion.2x2,common.glory,me.12.21a.matins.troparion.1,me.12.21a.matins.troparion.2,common.and_now,me.12.21.troparion.2",
		}},
		{2012, 10, 19, "", "matins.weekday", map[string]string{ // St John of Rila's service is printed after the day's
			"sedalen": "me.10.19.matins.sedalen.1,common.glory,me.10.19.matins.sedalen.glory,common.and_now,me.10.19.matins.sedalen.theotokion",
		}},
		{2012, 10, 19, "me.10.19m", "matins.polyeleos", map[string]string{
			"sedalny_p": "me.10.19m.matins.k_sedalen.p.1,common.glory_now,me.10.19m.matins.k_sedalen.p.theotokion",
		}},
		{2026, 8, 29, "", "matins.vigil", map[string]string{
			"gospel": "me.08.29.matins.gospel.announce,sl.lit.glory_to_thee_o_lord,lit.let_us_attend,me.08.29.matins.gospel,sl.lit.glory_to_thee_o_lord",
		}},
	} {
		d := calendar.MustJDate(tc.year, tc.month, tc.day)
		plan, err := p.Plan(t.Context(), d, "matins", Params{Priest: true, Temple: tc.temple})
		if err != nil {
			t.Errorf("%v %s: %v", d, tc.temple, err)
			continue
		}
		if plan.Rule != tc.rule {
			t.Errorf("%v %s: rule %s, want %s", d, tc.temple, plan.Rule, tc.rule)
		}
		for slot, w := range tc.want {
			if got := refs(plan.Slots[slot]); got != w {
				t.Errorf("%v %s %s:\n got %s\nwant %s", d, tc.temple, slot, got, w)
			}
		}
	}

	// The other days that did not assemble.
	for _, d := range []calendar.JDate{
		calendar.MustJDate(2026, 8, 30), calendar.MustJDate(2027, 11, 14), calendar.MustJDate(2026, 10, 28),
		calendar.MustJDate(2015, 12, 20), calendar.MustJDate(2011, 11, 20),
	} {
		plan, err := p.Plan(t.Context(), d, "matins", Params{Priest: true})
		if err != nil {
			t.Errorf("%v: %v", d, err)
			continue
		}
		// Every hymn put in is in the books.
		have := map[string]bool{}
		for _, id := range c.ids {
			have[id] = true
		}
		for slot, items := range plan.Slots {
			for _, it := range items {
				if strings.HasPrefix(it.Ref, "me.") && !have[it.Ref] {
					t.Errorf("%v %s: %s is not in the Menaion", d, slot, it.Ref)
				}
			}
		}
	}
}
