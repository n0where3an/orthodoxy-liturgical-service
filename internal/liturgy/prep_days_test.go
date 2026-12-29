package liturgy

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/orthlib"
)

// prepCorpus: with the Triodion's preparatory days and the Sunday Octoechos.
var prepCorpus = sync.OnceValues(func() (menaionCorpus, error) {
	manifest := func(root string) ([]corpus.Unit, []string, error) {
		m, err := orthlib.LoadManifest(filepath.Join(dataDir(), "orthlib", "units.yaml"))
		if err != nil {
			return nil, nil, err
		}
		units, err := m.Extract(root)
		return units, nil, err
	}
	return readCorpusWith(orthlib.ImportTriodionPrep, orthlib.ImportOctoechosSundayVespers, orthlib.ImportOctoechosMidnight,
		orthlib.ImportOctoechosSundayLiturgy, orthlib.ImportIrmologionOdes, orthlib.ImportSpecialDays, orthlib.ImportFestalMenaion, manifest)
})

func prepPlanner(t *testing.T) *Planner {
	t.Helper()
	c, err := prepCorpus()
	if os.IsNotExist(err) {
		t.Skip("no local texts")
	}
	if err != nil {
		t.Fatal(err)
	}
	k, err := LoadKatavasia(dataDir())
	if err != nil {
		t.Fatal(err)
	}
	temples, err := LoadTemples(dataDir())
	if err != nil {
		t.Fatal(err)
	}
	return &Planner{Rules: mustRules(t), Feasts: mustFeasts(t), Menaion: c, Katavasia: k, Temples: temples}
}

// The Sundays of the Publican, of the Prodigal Son, of Meatfare and of
// Cheesefare: the Octoechos and the Triodion alone and with a saint, a
// forefeast and the Meeting.
func TestPreparatorySundays(t *testing.T) {
	p := prepPlanner(t)
	checkPlans(t, p, Params{Priest: true}, []planCase{
		// The Triodion alone.
		{2013, 2, 18, "vespers", "vespers.prep_sunday", map[string]string{
			"lord_i_call_glory_now": "~common.glory,tp.prodigal.gvespers.lic.glory,common.and_now,oc.",
			"aposticha":             "~common.glory,tp.prodigal.gvespers.aposticha.glory,common.and_now",
			"troparia":              "ch.theotokos_rejoicex3",
			"litiya":                "",
		}},
		{2013, 2, 18, "matins", "matins.prep_sunday", map[string]string{
			"polyeleos_third": "ps.psalm.136",
			"canon_1_3":       "~tp.prodigal.canon.ode.1.troparion.1",
			"kontakion":       "~tp.prodigal.kontakion",
			"canon_7_8":       "~tp.prodigal.canon.ode.8.glory",
			"praises":         "~common.glory,tp.prodigal.matins.praises.glory,common.and_now,oc.sun.praises.now",
		}},
		{2013, 2, 11, "matins", "matins.prep_sunday", map[string]string{"polyeleos_third": ""}}, // Psalm 136 from the Prodigal Sunday
		{2013, 3, 4, "matins", "matins.prep_sunday", map[string]string{"canon_1_3": "~tp.cheesefare.canon.ode.1.katavasia"}},
		{2013, 2, 18, "compline", "compline.prep_sunday", map[string]string{"canon": "*", "troparia": "~tp.prodigal.kontakion"}},
		{2013, 2, 18, "midnight_office", "midnight.sunday", nil},
		// The Three Hierarchs.
		{2012, 1, 30, "vespers", "vespers.prep_sunday", map[string]string{
			"litiya":    "~common.glory,me.01.30.gvespers.litiya.glory,common.and_now,tp.prodigal.gvespers.litiya.glory",
			"aposticha": "~common.glory,me.01.30.gvespers.aposticha.glory,common.and_now,tp.prodigal.gvespers.aposticha.glory",
			"troparia":  "ch.theotokos_rejoicex2,me.01.30.troparion.1",
		}},
		{2012, 1, 30, "matins", "matins.prep_sunday", map[string]string{
			"kontakion": "~tp.prodigal.kontakion", "sedalen": "~me.01.30.kontakion.1"}},
		// The forefeast of the Meeting and the Meeting. On Clean Monday (2010)
		// the Meeting is sung on the cheesefare Sunday (the Menaion, 2
		// February), so the forefeast falls on a Sunday only before the
		// Prodigal's or the Publican's Monday (2055, 2038).
		{2055, 2, 1, "vespers", "vespers.prep_sunday", map[string]string{
			"lord_i_call": "~me.02.01.vespers.lic.sticheron.1", "aposticha": "~common.and_now,me.02.01.vespers.aposticha.glory_now"}},
		{2055, 2, 1, "compline", "compline.prep_sunday", map[string]string{
			"troparia": "tp.prodigal.kontakion,common.glory_now,me.02.01.kontakion.2"}},
		{2010, 2, 1, "vespers", "vespers.prep_sunday", map[string]string{
			"lord_i_call": "~tp.cheesefare.gvespers.lic.sticheron.3,ch.vespers.lic.verse.27,me.02.02.gvespers.lic.sticheron.1",
			"troparia":    "me.02.02.troparion.1x3"}},
		{2010, 2, 1, "compline", "compline.prep_sunday", map[string]string{
			"troparia": "tp.cheesefare.kontakion,common.glory_now,me.02.02.kontakion.1"}},
		{2015, 2, 2, "vespers", "vespers.prep_sunday", map[string]string{
			"lord_i_call_glory_now": "common.glory,tp.meatfare.gvespers.lic.glory,common.and_now,me.02.02.gvespers.lic.now",
			"troparia":              "me.02.02.troparion.1x3",
			"kathisma":              "ps.kathisma.1.1,ps.kathisma.1.2,ps.kathisma.1.3", // «кафисму всю»
		}},
		// Богослужебные указания, 2 February 2026: the hypakoe, the feast's
		// sessional hymns each once, «Молитвами Богородицы» twice, the
		// dismissal theotokion after the 1st kathisma.
		{2015, 2, 2, "matins", "matins.prep_sunday", map[string]string{
			"kontakion": "~me.02.02.kontakion.1", "sedalen": "~tp.meatfare.kontakion",
			"canon_1_3": "~ch.canon.katavasia,me.02.02.matins.canon.1.ode.1.irmos",
			"hypakoe":   "*",
			"sedalny_p": "me.02.02.matins.k_sedalen.1.1,me.02.02.matins.k_sedalen.2.1,common.glory_now,me.02.02.matins.k_sedalen.p.1",
			"ps50":      "~common.glory,ch.matins.ps50.now,common.and_now,ch.matins.ps50.now",
			"sedalny_1": "~common.glory_now,ch.theotokion.dismissal."}},
	})
}

// The Meatfare Saturday (or the Saturday before the Prodigal Sunday, when the
// Meeting takes its place) and the Cheesefare Saturday.
func TestPreparatorySaturdays(t *testing.T) {
	p := prepPlanner(t)
	departed := map[string]string{
		"alleluia":    "~tp.sat_meatfare.vespers.alleluia.verse.1",
		"prokeimenon": "",
		"troparia":    "tp.sat_meatfare.troparion,common.glory_now,tp.sat_meatfare.theotokion",
	}
	checkPlans(t, p, Params{Priest: true}, []planCase{
		{2013, 2, 24, "vespers", "vespers.departed_saturday", departed},
		{2031, 1, 26, "vespers", "vespers.departed_saturday", departed},
		{2013, 2, 24, "compline", "compline.departed_saturday", map[string]string{"canon": "", "troparia": "ch.kontakion.with_the_saints"}},
		{2013, 2, 24, "midnight_office", "midnight.saturday", nil},

		{2010, 1, 31, "vespers", "vespers.cheesefare_saturday", map[string]string{
			"triodion_reading": "~tp.sat_cheesefare.vespers.reading.1",
			"thursday_end":     "~ch.typika.psalm_33",
			"troparia":         "~tp.sat_cheesefare.troparion",
		}},
		{2010, 1, 31, "matins", "matins.cheesefare_saturday", map[string]string{
			"canon_1_3":      "~tp.sat_cheesefare.canon.ode.1.katavasia,ch.canon.ode.2,tp.sat_cheesefare.canon.ode.2.irmos",
			"great_doxology": "ch.matins.great_doxology.1",
			"aposticha":      "",
		}},
		{2010, 1, 31, "compline", "compline.cheesefare_saturday", map[string]string{"canon": "*", "troparia": "~tp.sat_cheesefare.kontakion"}},
		// With a great saint and in the afterfeast of the Meeting.
		{2019, 2, 24, "vespers", "vespers.cheesefare_saturday.great", map[string]string{
			"lord_i_call": "~me.02.24.vespers.lic.sticheron.3,ch.vespers.lic.verse.28,tp.sat_cheesefare.vespers.lic.sticheron.1"}},
		{2019, 2, 24, "matins", "matins.cheesefare_saturday.polyeleos", map[string]string{"kontakion": "~tp.sat_cheesefare.kontakion"}},
		{2018, 2, 4, "matins", "matins.cheesefare_saturday", map[string]string{
			"canon_1_3": "~ch.canon.katavasia,me.02.02.matins.canon.1.ode.1.irmos", "exapostilaria": "~common.glory_now,me.02.02."}},
	})
}

// By the Typikon the litiya of these Sundays has the church's stichera; on the
// Meeting it is the feast's.
func TestPreparatorySundayTempleLitiya(t *testing.T) {
	p := prepPlanner(t)
	for _, tc := range []struct {
		year, month, day int
		temple           bool
	}{{2013, 2, 18, true}, {2015, 2, 2, false}} {
		d := calendar.MustJDate(tc.year, time.Month(tc.month), tc.day)
		plan, err := p.Plan(t.Context(), d, "vespers", Params{Priest: true, Typikon: true, Temple: "nativity"})
		if err != nil {
			t.Fatal(err)
		}
		if got := refs(plan.Slots["litiya"]); strings.Contains(got, "me.12.25.") != tc.temple || got == "" {
			t.Errorf("%v: litiya %s", d, got)
		}
	}
}

// Every one of these days has its services, whatever the Menaion brings.
func TestPreparatoryDaysPlanned(t *testing.T) {
	p := prepPlanner(t)
	for y := 2010; y <= 2043; y++ {
		t.Run(strconv.Itoa(y), func(t *testing.T) {
			t.Parallel()
			for _, offset := range []int{-70, -63, -57, -56, -50, -49} {
				d := calendar.Pascha(y).AddDays(offset)
				for _, service := range []string{"vespers", "matins", "compline", "midnight_office"} {
					_, err := p.Plan(t.Context(), d, service, Params{Priest: true})
					if err != nil && !strings.Contains(err.Error(), "не совершается") {
						t.Errorf("%v %s: %v", d, service, err)
					}
				}
			}
		})
	}
}
