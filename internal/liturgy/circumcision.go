package liturgy

import (
	"fmt"
	"time"
)

// January 1 (Menaion, Dec 26 and Jan 1). The Saturday's readings
// follow the Circumcision's. The Sunday's, including transfers, precede them.
func circumcisionSlot(sel SlotSelector, f Facts) ([]SlotItem, error) {
	sunday, saturday := f.Day.Weekday == time.Sunday, f.Day.Weekday == time.Saturday
	const before = "ms.before_theophany.lit."
	const day = "me.01.01."
	switch sel.From {
	case "lit_antiphon":
		var hymns []string
		if sunday {
			oct := f.Octoechos["lit.beatitudes"]
			if len(oct) < 4 {
				return nil, fmt.Errorf("missing Sunday beatitudes")
			}
			hymns = append(hymns, oct[:4]...)
		}
		for i := 1; i <= 2; i++ {
			ode, err := canonFour(f, i, 3*i, false)
			if err != nil {
				return nil, err
			}
			hymns = append(hymns, ode...)
		}
		return beatitudesWithTroparia(hymns), nil
	case "lit_entrance":
		if sunday {
			return []SlotItem{choir("ch.lit.come_let_us_worship.sunday")}, nil
		}
		return []SlotItem{choir("ch.lit.come_let_us_worship.weekday")}, nil
	case "lit_troparia":
		var items []SlotItem
		if sunday {
			items = append(items, choir(first(f.Octoechos, "troparion")))
		}
		return append(items, choir(day+"circumcision.troparion"), choir(day+"troparion.1"), choir("common.glory"), choir(day+"kontakion.2"), choir("common.and_now"), choir(day+"kontakion.1")), nil
	case "lit_prokeimena":
		p := before + "prokeimenon"
		if saturday {
			p = day + "lit.prokeimenon"
		}
		return append(prokeimenonBlock(6, p, before+"prokeimenon.verse"), prokeimenonOnce(1, "sl.hierarch.prokeimenon")...), nil
	case "lit_apostles", "lit_gospels":
		which := "apostle"
		if sel.From == "lit_gospels" {
			which = "gospel"
		}
		own := day + "lit." + which
		if saturday {
			return announcedReadings(which, []string{own, "ms.sat_before_theophany.lit." + which})
		}
		return announcedReadings(which, []string{before + which, own})
	case "lit_alleluia":
		if saturday {
			return litAlleluia(f, true)
		}
		return []SlotItem{reader("lit.alleluia.tone.8"), choir("common.alleluia.thrice"), reader(before + "alleluia.verse.1"), choir("common.alleluia.thrice"), reader(day + "lit.alleluia.verse.1"), choir("common.alleluia.thrice")}, nil
	case "lit_kinonik":
		return []SlotItem{choir("sl.kinonik.sun"), choir("sl.hierarch.kinonik"), choir("common.alleluia.thrice")}, nil
	}
	return nil, fmt.Errorf("unknown Circumcision slot %s", sel.From)
}
