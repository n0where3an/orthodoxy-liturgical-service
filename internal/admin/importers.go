package admin

import (
	"fmt"
	"strings"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/orthlib"
)

// orthlibImporter reads one part of the orthlib tree into a book list.
type orthlibImporter struct {
	name string
	into *[]corpus.Unit
	run  func(root string) ([]corpus.Unit, []string, error)
}

func warns(f func(string) ([]corpus.Unit, []string)) func(string) ([]corpus.Unit, []string, error) {
	return func(root string) ([]corpus.Unit, []string, error) {
		u, w := f(root)
		return u, w, nil
	}
}

func fails(f func(string) ([]corpus.Unit, error)) func(string) ([]corpus.Unit, []string, error) {
	return func(root string) ([]corpus.Unit, []string, error) {
		u, err := f(root)
		return u, nil, err
	}
}

// orthlibImporters lists the importers in the order of the corpus (the
// Menaion's supplements, the Octoechos and Triodion, the Psalter, the
// dismissal theotokia).
func orthlibImporters(men, oct, psalter, theot *[]corpus.Unit) []orthlibImporter {
	return []orthlibImporter{
		{"octoechos vespers", oct, warns(orthlib.ImportOctoechosVespers)},
		{"resurrectional theotokia", men, fails(orthlib.ImportResurrectionalTheotokia)},
		{"feast compline", men, warns(orthlib.ImportFeastCompline)},
		{"eve vespers", men, warns(orthlib.ImportEveVespers)},
		{"royal hours", men, warns(orthlib.ImportRoyalHours)},
		{"special days", men, warns(orthlib.ImportSpecialDays)},
		{"general menaion", men, warns(orthlib.ImportGeneralMenaion)},
		{"octoechos matins", oct, warns(orthlib.ImportOctoechosMatins)},
		{"octoechos saturday matins", oct, warns(orthlib.ImportOctoechosSaturdayMatins)},
		{"saturday beatitudes", oct, warns(orthlib.ImportSaturdayBeatitudes)},
		{"octoechos compline", oct, warns(orthlib.ImportOctoechosCompline)},
		{"octoechos midnight office", oct, warns(orthlib.ImportOctoechosMidnight)},
		{"octoechos sunday vespers", oct, warns(orthlib.ImportOctoechosSundayVespers)},
		{"octoechos sunday liturgy", oct, warns(orthlib.ImportOctoechosSundayLiturgy)},
		{"octoechos sunday matins", oct, warns(orthlib.ImportOctoechosSundayMatins)},
		{"typikon signs", oct, fails(orthlib.ImportTypikonSigns)},
		{"irmologion odes", oct, warns(orthlib.ImportIrmologionOdes)},
		{"ode nine refrains", oct, fails(orthlib.ImportOdeNineRefrains)},
		{"irmoi", oct, warns(orthlib.ImportIrmoi)},
		{"great canon", oct, fails(orthlib.ImportGreatCanon)},
		{"triodion preparation", oct, warns(orthlib.ImportTriodionPrep)},
		{"parental matins", oct, warns(orthlib.ImportParentalMatins)},
		{"akathist matins", oct, warns(orthlib.ImportAkathistMatins)},
		{"lenten sixth hour", oct, warns(orthlib.ImportLentenSixthHour)},
		{"holy week hours", oct, warns(orthlib.ImportHolyWeekHours)},
		{"holy week vespers", oct, warns(orthlib.ImportHolyWeekVespers)},
		{"bridegroom matins", oct, warns(orthlib.ImportBridegroomMatins)},
		{"triodion lent", oct, warns(orthlib.ImportTriodionLent)},
		{"triodion palm", oct, warns(orthlib.ImportTriodionPalm)},
		{"great thursday", oct, warns(orthlib.ImportGreatThursday)},
		{"great friday", oct, warns(orthlib.ImportGreatFriday)},
		{"great saturday", oct, warns(orthlib.ImportGreatSaturday)},
		{"pascha", oct, warns(orthlib.ImportPascha)},
		{"triodion lent vespers", oct, warns(orthlib.ImportTriodionLentVespers)},
		{"annunciation", oct, warns(orthlib.ImportAnnunciation)},
		{"octoechos lent", oct, fails(orthlib.ImportOctoechosLent)},
		{"magnifications", oct, fails(orthlib.ImportMagnifications)},
		{"octoechos sunday appendix", oct, fails(orthlib.ImportOctoechosSundayAppendix)},
		{"psalter", psalter, warns(orthlib.ImportPsalter)},
		{"dismissal theotokia", theot, warns(orthlib.ImportDismissalTheotokia)},
		{"psalms 134, 135, 144", psalter, fails(func(root string) ([]corpus.Unit, error) { return orthlib.ImportPsalms(root, 134, 135, 144) })},
		{"resurrectional dismissal theotokia", theot, fails(orthlib.ImportResurrectionalDismissalTheotokia)},
	}
}

// runImporters runs every importer and fails when one returns an error or
// no units at all: re-import replaces whole books, so a part lost to a
// missing source file would silently vanish from the database.
func runImporters(root string, list []orthlibImporter) ([]string, error) {
	var warnings []string
	for _, im := range list {
		units, w, err := im.run(root)
		warnings = append(warnings, w...)
		if err == nil && len(units) == 0 {
			err = fmt.Errorf("no units")
			if len(w) > 0 {
				err = fmt.Errorf("no units: %s", strings.Join(w[:min(len(w), 3)], "; "))
			}
		}
		if err != nil {
			return warnings, fmt.Errorf("import %s from %s: %w", im.name, root, err)
		}
		*im.into = append(*im.into, units...)
	}
	return warnings, nil
}
