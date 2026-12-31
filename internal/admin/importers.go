package admin

import (
	"fmt"
	"io"
	"strings"
	"sync"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/cli"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/orthlib"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/par"
)

// orthlibImporter reads one part of the orthlib tree into a book list.
type orthlibImporter struct {
	name string
	into *[]corpus.Unit
	run  func(root string) ([]corpus.Unit, []string, error)
}

// orthlibImporters lists the importers in the order of the corpus (the
// Menaion's supplements, the Octoechos and Triodion, the Psalter, the
// dismissal theotokia).
func orthlibImporters(men, oct, psalter, theot *[]corpus.Unit) []orthlibImporter {
	return []orthlibImporter{
		{"octoechos vespers", oct, orthlib.ImportOctoechosVespers},
		{"resurrectional theotokia", men, orthlib.ImportResurrectionalTheotokia},
		{"feast compline", men, orthlib.ImportFeastCompline},
		{"eve vespers", men, orthlib.ImportEveVespers},
		{"royal hours", men, orthlib.ImportRoyalHours},
		{"special days", men, orthlib.ImportSpecialDays},
		{"festal menaion", men, orthlib.ImportFestalMenaion},
		{"general menaion", men, orthlib.ImportGeneralMenaion},
		{"octoechos matins", oct, orthlib.ImportOctoechosMatins},
		{"octoechos saturday matins", oct, orthlib.ImportOctoechosSaturdayMatins},
		{"saturday beatitudes", oct, orthlib.ImportSaturdayBeatitudes},
		{"octoechos compline", oct, orthlib.ImportOctoechosCompline},
		{"octoechos midnight office", oct, orthlib.ImportOctoechosMidnight},
		{"octoechos sunday vespers", oct, orthlib.ImportOctoechosSundayVespers},
		{"octoechos sunday liturgy", oct, orthlib.ImportOctoechosSundayLiturgy},
		{"octoechos sunday matins", oct, orthlib.ImportOctoechosSundayMatins},
		{"typikon signs", oct, orthlib.ImportTypikonSigns},
		{"irmologion odes", oct, orthlib.ImportIrmologionOdes},
		{"ode nine refrains", oct, orthlib.ImportOdeNineRefrains},
		{"irmoi", oct, orthlib.ImportIrmoi},
		{"great canon", oct, orthlib.ImportGreatCanon},
		{"triodion preparation", oct, orthlib.ImportTriodionPrep},
		{"parental matins", oct, orthlib.ImportParentalMatins},
		{"akathist matins", oct, orthlib.ImportAkathistMatins},
		{"lenten sixth hour", oct, orthlib.ImportLentenSixthHour},
		{"holy week hours", oct, orthlib.ImportHolyWeekHours},
		{"holy week vespers", oct, orthlib.ImportHolyWeekVespers},
		{"bridegroom matins", oct, orthlib.ImportBridegroomMatins},
		{"triodion lent", oct, orthlib.ImportTriodionLent},
		{"cross week matins", oct, orthlib.ImportCrossWeekMatins},
		{"triodion compline", oct, orthlib.ImportTriodionCompline},
		{"triodion cheesefare", oct, orthlib.ImportTriodionCheesefare},
		{"triodion palm", oct, orthlib.ImportTriodionPalm},
		{"great thursday", oct, orthlib.ImportGreatThursday},
		{"great friday", oct, orthlib.ImportGreatFriday},
		{"great saturday", oct, orthlib.ImportGreatSaturday},
		{"pascha", oct, orthlib.ImportPascha},
		{"triodion lent vespers", oct, orthlib.ImportTriodionLentVespers},
		{"annunciation", oct, orthlib.ImportAnnunciation},
		{"octoechos lent", oct, orthlib.ImportOctoechosLent},
		{"magnifications", oct, orthlib.ImportMagnifications},
		{"octoechos sunday appendix", oct, orthlib.ImportOctoechosSundayAppendix},
		{"psalter", psalter, orthlib.ImportPsalter},
		{"dismissal theotokia", theot, orthlib.ImportDismissalTheotokia},
		{"psalms 134, 135, 136, 144", psalter, func(root string) ([]corpus.Unit, []string, error) {
			return orthlib.ImportPsalms(root, 134, 135, 136, 144)
		}},
		{"resurrectional dismissal theotokia", theot, orthlib.ImportResurrectionalDismissalTheotokia},
	}
}

// runImporters runs every importer, in parallel, and fails when one returns
// an error (a source file missing or truncated) or no units at all (a
// changed layout reported only in warnings): re-import replaces whole books,
// so a lost part would silently vanish from the database. The units and
// warnings are joined in the order of the list, whichever finishes first.
func runImporters(root string, list []orthlibImporter, progress io.Writer) ([]string, error) {
	type result struct {
		units    []corpus.Unit
		warnings []string
		err      error
	}
	results := make([]result, len(list))
	term, interactive := progress.(terminalProgress)
	var mu sync.Mutex
	done := 0
	if interactive && len(list) > 0 {
		term.bar("Orthlib", 0, len(list), "")
	}
	par.For(len(list), func(i int) {
		im := list[i]
		units, w, err := im.run(root)
		if err == nil && len(units) == 0 {
			err = fmt.Errorf("no units")
			if len(w) > 0 {
				err = fmt.Errorf("no units: %s", strings.Join(w[:min(len(w), 3)], "; "))
			}
		}
		results[i] = result{units, w, err}
		mu.Lock()
		defer mu.Unlock()
		done++
		if interactive {
			// Clear the previous name when the next one is shorter.
			term.bar("Orthlib", done, len(list), "\x1b[K "+im.name)
		} else if progress != nil {
			fmt.Fprintln(progress, paintProgress(progress, cli.Msg, fmt.Sprintf("Orthlib %d/%d: %s", done, len(list), im.name)))
		}
	})
	if interactive && len(list) > 0 {
		term.bar("Orthlib", len(list), len(list), "\x1b[K")
		fmt.Fprintln(term)
	}
	var warnings []string
	for i, r := range results {
		warnings = append(warnings, r.warnings...)
		if r.err != nil {
			return warnings, fmt.Errorf("import %s from %s: %w", list[i].name, root, r.err)
		}
		*list[i].into = append(*list[i].into, r.units...)
	}
	return warnings, nil
}
