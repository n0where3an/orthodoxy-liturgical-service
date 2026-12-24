package liturgy

import (
	"context"
	"fmt"
	"time"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

// The Sundays of the holy fathers of the councils (Минея, 16 июля и 11
// октября; Типикон, гл. 48): of the six councils on the Sunday nearest to 16
// July — «аще случится неделя… в сию неделю; аще же в среду или вторник… в
// мимошедшую неделю; аще же в четверток… в приидущую неделю» — and of the
// seventh on the one nearest to 11 October. Their service stands for the
// Menaion of the date («прилучившагося же стаго поем на повечерии»; «рядоваго
// же стаго служба оставляется, и поется, егда рассудит екклисиарх»).
//
// It is a Sunday vigil (part "council" of the Sunday selectors):
//
//   - «Господи, воззвах» on 10: the Octoechos 4, the fathers' 6; the litiya:
//     the temple's sticheron, «Слава» the fathers', «И ныне» the theotokion of
//     its tone; «Богородице Дево» twice and the fathers' troparion;
//   - no magnification; the canon: resurrectional 4, of the Theotokos 2, the
//     fathers' two on 8 (July); resurrectional 4, of the Cross and
//     Resurrection 2, of the Theotokos 2, the fathers' 6 (October). After the
//     3rd ode the Sunday kontakion and ikos and the fathers' sessional hymn
//     twice, after the 6th the fathers' kontakion and ikos;
//   - the praises: the Octoechos 4, the fathers' 4 with their own verses,
//     «Слава» the fathers'; the Gospel sticheron after the dismissal;
//   - the hours: «Слава» the fathers' troparion; the resurrectional
//     kontakion (July), it and the fathers' alternately (October);
//   - the liturgy: the beatitudes of the tone 6, the fathers' 3rd ode 4; «И
//     ныне» the kontakion of a church of the Theotokos, else
//     «Предстательство»; no hymns of a saint's church.
type councilSunday struct {
	id, prefix string
	month      time.Month
	day        int // the Sunday nearest to it
}

var councilSundays = []councilSunday{
	{"six", "me.07.16pn.", time.July, 16},
	{"seventh", "me.10.11pn.", time.October, 11},
}

func councilSundayOf(day calendar.DayContext) *councilSunday {
	for i, c := range councilSundays {
		if day.Weekday == time.Sunday && day.Menaion.Month == c.month &&
			day.Menaion.Day >= c.day-3 && day.Menaion.Day <= c.day+3 {
			return &councilSundays[i]
		}
	}
	return nil
}

// sundayService: the service sung for the Menaion of the date on a Sunday
// near it: of the New Martyrs or of the fathers of a council; nil when there
// is none (or it is not in the corpus).
func sundayService(ctx context.Context, l MenaionLister, day calendar.DayContext) (units map[string][]string, prefix, council string, err error) {
	if newMartyrsSunday(day) {
		units, err = newMartyrsFacts(ctx, l)
		return units, newMartyrsPrefix, "", err
	}
	c := councilSundayOf(day)
	if c == nil {
		return nil, "", "", nil
	}
	units, err = menaionFacts(ctx, l, c.prefix, func(string) bool { return true })
	if err != nil || len(units["troparion"]) == 0 || len(units["gvespers.lic.sticheron"]) == 0 {
		return nil, "", "", err
	}
	return units, c.prefix, c.id, nil
}

// councilBeatitudes: the tone's on 6 and the 3rd ode of the fathers' (first)
// canon on 4, its theotokion at «И ныне».
func councilBeatitudes(f Facts, oct []string) ([]SlotItem, error) {
	ode := mainMenaion(f, "matins.canon.1.ode.3.troparion")
	th := firstMain(f, "matins.canon.1.ode.3.theotokion")
	if len(ode) < 3 || th == "" {
		return nil, fmt.Errorf("no 3rd ode of the fathers: reimport the Menaion")
	}
	return beatitudesWithTroparia(append(append(append([]string{}, oct[:6]...), ode[:3]...), th)), nil
}

func councilTroparia(f Facts) ([]SlotItem, error) {
	res, resK := first(f.Octoechos, "troparion"), first(f.Octoechos, "kontakion")
	t, k := firstMain(f, "troparion"), firstMain(f, "kontakion")
	if res == "" || resK == "" || t == "" || k == "" {
		return nil, fmt.Errorf("no resurrectional or the fathers' troparion or kontakion (tone %d)", f.Day.Tone)
	}
	now := "ch.kontakion.protection"
	if f.Temple != nil && f.Temple.Kind == TempleTheotokos {
		now = f.Temple.Kontakion
	}
	return []SlotItem{choir(res), choir(t), choir(resK), choir("common.glory"), choir(k), choir("common.and_now"), choir(now)}, nil
}
