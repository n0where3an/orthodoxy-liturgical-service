package liturgy

import (
	"fmt"
	"slices"
	"time"
)

// The weekday apodosis (отдание) of a fixed twelve feast on which «поется вся
// служба праздника единаго» (the Menaion, 31 December, 14 January, 9
// February, 13 and 23 August, 12 and 21 September): nothing of the saint of
// the day, who is sung at compline («или како настоятель изволит»). At
// vespers (ap_vespers):
//
//   - «Господи, воззвах» on 6: the feast's stichera, «поемыя на самый
//     праздник»; «Слава, и ныне» the feast's — on Friday evening «Слава» it,
//     «И ныне» the dogmatikon of the current tone (the Menaion says it of all
//     but the Nativity and the Theophany);
//   - the prokeimenon of the day, no entrance, no readings;
//   - the aposticha of the feast with its verses; the feast's troparion.
//
// At compline the feast's kontakion; at the hours and the liturgy the feast's
// troparion and kontakion.

// aloneFeasts: the feasts with such an apodosis. Not the Entry of the
// Theotokos (25 November: with St Clement and St Peter) nor the Annunciation
// (26 March: the Triodion).
var aloneFeasts = map[string]bool{"nativity": true, "theophany": true, "meeting": true, "transfiguration": true,
	"dormition": true, "nativity_of_theotokos": true, "exaltation": true}

// feastAlone: a weekday or Saturday apodosis of the feast alone. The Meeting's
// on the Cheesefare Saturday is sung with the venerable fathers.
func feastAlone(f Facts) bool {
	return f.Feast != nil && aloneFeasts[f.Feast.ID] && f.Feast.IsApodosis(f.Day) &&
		f.Day.Weekday != time.Sunday && f.TriodionDay != "sat_cheesefare"
}

// feastLIC: the numbers of the different stichera of the feast among the
// Menaion's at «Господи, воззвах» (gvespers.lic.sticheron.<N>), which has the
// repeated ones written out.
var feastLIC = map[string][]int{
	"meeting":               {1, 4, 7},
	"transfiguration":       {1, 2, 3, 4},
	"dormition":             {1, 4, 7},
	"nativity_of_theotokos": {1, 2, 3, 5, 7, 8},
	"exaltation":            {1, 4, 7},
}

// eveFeast: the Nativity and the Theophany, whose stichera at «Господи,
// воззвах» are in the vespers of the eve (ev.<feast>.lic.*).
func eveFeast(f Facts) bool { return f.Feast.ID == "nativity" || f.Feast.ID == "theophany" }

// feastStichera: the feast's stichera at «Господи, воззвах», «поемыя на самый
// праздник», on n; fewer than n: the first ones twice.
func feastStichera(f Facts, n int) ([]string, error) {
	var st []string
	if eveFeast(f) {
		for i := 1; i <= 4; i++ {
			st = append(st, fmt.Sprintf("ev.%s.lic.%d", f.Feast.ID, i))
		}
	} else {
		have := mainMenaion(feastView(f), "gvespers.lic.sticheron")
		for _, i := range feastLIC[f.Feast.ID] {
			id := fmt.Sprintf("me.%02d.%02d.gvespers.lic.sticheron.%d", int(f.Feast.from.Month), f.Feast.from.Day, i)
			if !slices.Contains(have, id) {
				return nil, fmt.Errorf("no sticheron %s of the feast", id)
			}
			st = append(st, id)
		}
	}
	if len(st) == 0 {
		return nil, fmt.Errorf("no stichera of the feast %s at «Господи, воззвах»", f.Feast.ID)
	}
	twice := n - len(st)
	var out []string
	for i, id := range st {
		out = append(out, id)
		if i < twice {
			out = append(out, id)
		}
	}
	return out, nil
}

func apodosisVespersSlot(sel SlotSelector, f Facts) ([]SlotItem, error) {
	if !feastAlone(f) || f.FeastMenaion == nil {
		return nil, fmt.Errorf("no apodosis of a feast on %v", f.Day.Date)
	}
	fv := feastView(f)
	eve := eveFeast(f)
	switch sel.Section {
	case "lic":
		st, err := feastStichera(f, licCount)
		if err != nil {
			return nil, err
		}
		var items []SlotItem
		for _, id := range st {
			items = append(items, SlotItem{Ref: id})
		}
		return items, nil
	case "lic_glory_now":
		if eve {
			return []SlotItem{reader("common.glory_now"), {Ref: "ev." + f.Feast.ID + ".lic.glory_now"}}, nil
		}
		now := firstMain(fv, "gvespers.lic.now")
		if now == "" {
			return nil, fmt.Errorf("no «Слава, и ныне» of the feast %s at «Господи, воззвах»", f.Feast.ID)
		}
		if f.Day.Weekday == time.Saturday {
			dogmatikon := bogorTheotokion(f.Day.Tone, "lic")
			if dogmatikon == "" {
				return nil, fmt.Errorf("no dogmatikon of tone %d", f.Day.Tone)
			}
			return []SlotItem{reader("common.glory"), {Ref: now}, reader("common.and_now"), {Ref: dogmatikon}}, nil
		}
		return []SlotItem{reader("common.glory_now"), {Ref: now}}, nil
	case "aposticha":
		return vespersAposticha(festalAposticha(fv))
	case "aposticha_glory_now":
		return vespersGloryNow("aposticha", festalAposticha(fv))
	case "troparion":
		return []SlotItem{{Ref: f.Feast.Troparion}}, nil
	}
	return nil, fmt.Errorf("unknown section %q of the apodosis vespers", sel.Section)
}

// festalAposticha: the feast's service with the aposticha of its great
// vespers (else as printed under daily vespers: 6 January) as those of the
// daily vespers.
func festalAposticha(fv Facts) Facts {
	if len(mainMenaion(fv, "gvespers.aposticha.sticheron")) == 0 {
		return fv
	}
	men := map[string][]string{
		"vespers.aposticha.sticheron": mainMenaion(fv, "gvespers.aposticha.sticheron"),
		"vespers.aposticha.verse":     mainMenaion(fv, "gvespers.aposticha.verse"),
	}
	now := mainMenaion(fv, "gvespers.aposticha.now")
	if glory := mainMenaion(fv, "gvespers.aposticha.glory"); len(glory) > 0 {
		men["vespers.aposticha.glory"], men["vespers.aposticha.theotokion"] = glory, now
	} else {
		men["vespers.aposticha.glory_now"] = now
	}
	fv.Menaion = men
	return fv
}
