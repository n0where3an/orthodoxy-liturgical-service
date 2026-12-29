package liturgy

import (
	"fmt"
	"time"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

// The Sunday after the Nativity (26–31 December): the holy kinsmen of the
// Lord, Joseph the Betrothed, David the king and James the brother of the
// Lord (Минея праздничная, «Неделя по Рождестве Христове»; the vespers in
// eveFeastApodosis). Their service is sung with the Sunday's and the feast's
// (part "kinsmen" of the Sunday selectors; ms.after_nativity.matins.*); the
// Menaion's saint of the date is left out.
//
//   - «Бог Господь»: the resurrectional troparion twice, «Слава, святых: И
//     ныне, праздника»;
//   - the canon: «воскрсн со ирмосом на 4: и бцде на два: и праздника на 4: и
//     настоящий на 4» (the feast's 1st canon on the 27th and 29th, the 2nd on
//     the 28th and 30th); on the 26th «праздника оба канона на 6: и бгоотцев
//     на 4», on the 31st «и стых на 4: и праздника оба канона на 6»; the
//     katavasia «Христос раждается»;
//   - after the 3rd ode the feast's kontakion and ikos and the kinsmen's
//     sessional hymns, after the 6th the kinsmen's kontakion and ikos; on the
//     31st the other way round;
//   - the exapostilaria: the Sunday's, «Слава, святых: И ныне, праздника»;
//   - the praises: the Sunday 4, the feast's 4 «с припевы праздника»; «Слава»
//     the kinsmen's «Кровь и огнь», «И ныне, Преблагословенна еси»; the
//     Gospel sticheron after the dismissal.

// kinsmenSunday: the Sunday after the Nativity; not when a church sings its
// own saint's service (-temple me.12.29m, localService).
func kinsmenSunday(f Facts) bool {
	return f.MainPrefix == "" && f.Special == "after_nativity" && f.Day.Weekday == time.Sunday && f.Feast != nil && f.Feast.ID == "nativity"
}

// kinsmenMonday: 26 December on Monday, the Nativity on Sunday: the
// kinsmen's service on the morrow of the feast (the Menaion, 26 December:
// «аще случится рождество христово в неделю, не совершаем памяти святых
// богоотец во грядущую неделю: занеже начало прияти ианнуарию месяцу, и
// праздник христова рождества уже отдается: но совершаем сию неделю в 26
// декемвриа месяца, наутрие праздника в понедельник»). Its units are the
// Sunday's (Facts.Special "after_nativity"); the vespers and compline of the
// date are those of Sunday evening.
func kinsmenMonday(day calendar.DayContext) bool {
	return day.Weekday == time.Monday && day.Menaion.Month == time.December && day.Menaion.Day == 26
}

// kinsmenTransferred: the kinsmen's service on Monday 26 December, not when a
// church sings its own saint's service.
func kinsmenTransferred(f Facts) bool {
	return f.MainPrefix == "" && f.Special == "after_nativity" && kinsmenMonday(f.Day) && f.Feast != nil && f.Feast.ID == "nativity"
}

// kinsmen: a unit of the kinsmen's service.
func kinsmen(f Facts, k string) (string, error) {
	if id := f.SpecialUnits[k]; id != "" {
		return id, nil
	}
	return "", fmt.Errorf("Sunday after the Nativity: no %s of the kinsmen of the Lord: reimport Menaion", k)
}

// kinsmenMatinsSlot: the parts of Sunday matins with the kinsmen's hymns.
func kinsmenMatinsSlot(sel SlotSelector, f Facts) ([]SlotItem, error) {
	fv := feastView(f)
	apodosis := f.Feast.IsApodosis(f.Day)
	kin := map[string]string{}
	for _, k := range []string{"troparion", "kontakion", "matins.ikos.1", "matins.sedalen.1", "matins.sedalen.glory", "matins.sedalen.theotokion",
		"matins.exapostilarion.1", "matins.praises.glory"} {
		id, err := kinsmen(f, k)
		if err != nil {
			return nil, err
		}
		kin[k] = id
	}
	feast := func(k string) (string, error) {
		if id := firstMain(fv, k); id != "" {
			return id, nil
		}
		return "", fmt.Errorf("no %s of the Nativity", k)
	}
	gloryNow := func(glory, now string) []SlotItem {
		return []SlotItem{reader("common.glory"), choir(glory), reader("common.and_now"), choir(now)}
	}
	switch sel.From {
	case "sm_troparia":
		res := first(f.Octoechos, "troparion")
		if res == "" {
			return nil, fmt.Errorf("Octoechos tone %d: no resurrectional troparion", f.Day.Tone)
		}
		return append([]SlotItem{{Ref: res, Repeat: 2, Performer: Choir}}, gloryNow(kin["troparion"], f.Feast.Troparion)...), nil
	case "sm_canon":
		if sel.Part == "kinsmen_monday" {
			return kinsmenMondayCanon(f, fv, sel.Section)
		}
		return kinsmenCanon(f, fv, sel.Section)
	case "sm_sedalen", "sm_kontakion":
		ikos, err := feast("matins.ikos")
		if err != nil {
			return nil, err
		}
		ofFeast, ofKin := []SlotItem{reader(f.Feast.Kontakion), reader(ikos)}, []SlotItem{reader(kin["kontakion"]), reader(kin["matins.ikos.1"])}
		if apodosis {
			ofFeast, ofKin = ofKin, ofFeast
		}
		if sel.From == "sm_kontakion" {
			return ofKin, nil
		}
		items := append(ofFeast, choir(kin["matins.sedalen.1"]))
		if apodosis { // «седален их. Слава, и ныне, праздника»
			s, err := feast("matins.sedalen")
			return append(items, reader("common.glory_now"), choir(s)), err
		}
		return append(items, gloryNow(kin["matins.sedalen.glory"], kin["matins.sedalen.theotokion"])...), nil
	case "sm_exapostilaria":
		if f.Eothinon < 1 {
			return nil, fmt.Errorf("no eothinon on %v", f.Day.Date)
		}
		ex, err := feast("matins.exapostilarion")
		return append([]SlotItem{choir(fmt.Sprintf("oc.eothinon.%d.exapostilarion", f.Eothinon))}, gloryNow(kin["matins.exapostilarion.1"], ex)...), err
	case "sm_praises":
		oct, st := f.Octoechos["matins.praises.sticheron"], mainMenaion(fv, "matins.praises.sticheron")
		if len(oct) < 4 || len(st) < 4 {
			return nil, fmt.Errorf("praises: %d stichera of the Octoechos and %d of the Nativity, want 4 and 4", len(oct), len(st))
		}
		// The psalms' last six verses, then the feast's («Рече Господь Господеви
		// моему», «Из чрева прежде денницы»).
		verses := append(append([]string{}, praisesVerses[len(praisesVerses)-6:]...), "gc.nativity.aposticha.verse.3", "gc.nativity.aposticha.verse.2")
		var items []SlotItem
		for i, s := range append(append([]string{}, oct[:4]...), st[:4]...) {
			items = append(items, reader(verses[i]), choir(s))
		}
		return append(items, gloryNow(kin["matins.praises.glory"], "oc.sun.praises.now")...), nil
	}
	return nil, fmt.Errorf("unknown selector %q of the Sunday after the Nativity", sel.From)
}

func kinsmenCanon(f, fv Facts, section string) ([]SlotItem, error) {
	odes, err := parseOdes(section)
	if err != nil {
		return nil, err
	}
	const kin = "kinsmen"
	type part struct {
		canon string // of the Octoechos (oc.<C>), of the feast (<C>) or the kinsmen's
		on    int
	}
	parts := []part{{"oc.1", 4}}
	switch d := f.Day.Menaion.Day; {
	case d == 26:
		parts = append(parts, part{"1", 3}, part{"2", 3}, part{kin, 4})
	case f.Feast.IsApodosis(f.Day):
		parts = append(parts, part{kin, 4}, part{"1", 3}, part{"2", 3})
	default:
		parts = append(parts, part{"oc.3", 2}, part{fmt.Sprint(2 - d%2), 4}, part{kin, 4})
	}
	var items []SlotItem
	for _, o := range odes {
		items = append(items, reader(fmt.Sprintf("ch.canon.ode.%d", o)))
		start := len(items)
		for _, p := range parts {
			var irmos, theotokion string
			var troparia []string
			switch {
			case p.canon == kin:
				b := fmt.Sprintf("matins.canon.1.ode.%d.", o)
				for i := 1; f.SpecialUnits[fmt.Sprintf("%stroparion.%d", b, i)] != ""; i++ {
					troparia = append(troparia, f.SpecialUnits[fmt.Sprintf("%stroparion.%d", b, i)])
				}
				theotokion = f.SpecialUnits[b+"theotokion"]
			case len(p.canon) > 1:
				b := fmt.Sprintf("matins.canon.%s.ode.%d.", p.canon[3:], o)
				troparia, theotokion = f.Octoechos[b+"troparion"], first(f.Octoechos, b+"theotokion")
				if p.canon == "oc.1" {
					irmos = first(f.Octoechos, b+"irmos")
				}
			default:
				b := fmt.Sprintf("matins.canon.%s.ode.%d.", p.canon, o)
				troparia, theotokion = mainMenaion(fv, b+"troparion"), firstMain(fv, b+"theotokion")
			}
			if len(troparia) == 0 {
				return nil, fmt.Errorf("Sunday after the Nativity: no troparia of the canon %s, ode %d", p.canon, o)
			}
			items = append(items, odeOn(irmos, troparia, theotokion, p.on)...)
		}
		if len(f.OdeVerses) > 0 { // -typikon: the verses of the biblical ode
			items = append(items[:start], withOdeVerses(f, "sunday", o, append([]SlotItem(nil), items[start:]...))...)
		}
		k := smKatavasia(f, "afterfeast", o)
		if k == "" {
			return nil, fmt.Errorf("no katavasia of ode %d", o)
		}
		items = append(items, reader("ch.canon.katavasia"), SlotItem{Ref: k})
	}
	return items, nil
}

// kinsmenMondayCanon: the canons on Monday 26 December (kinsmenMonday): «канон
// праздника 1-й со ирмосом на 6: ирмосы по дважды, тропари на 4: и другий
// канон праздника на 4: и святых на 4. катавасиа, ирмосы обою канонов… на 9
// песни, честнейшую не поем, но поем припевы праздника».
func kinsmenMondayCanon(f, fv Facts, section string) ([]SlotItem, error) {
	odes, err := parseOdes(section)
	if err != nil {
		return nil, err
	}
	var items []SlotItem
	for _, o := range odes {
		items = append(items, reader(fmt.Sprintf("ch.canon.ode.%d", o)))
		var irmoi [2]string
		var feast [2][]string
		for c := range 2 {
			b := fmt.Sprintf("matins.canon.%d.ode.%d.", c+1, o)
			irmoi[c], feast[c] = firstMain(fv, b+"irmos"), mainMenaion(fv, b+"troparion")
			if irmoi[c] == "" || len(feast[c]) == 0 {
				return nil, fmt.Errorf("the Nativity: no irmos or troparia of the canon %d, ode %d", c+1, o)
			}
		}
		b := fmt.Sprintf("matins.canon.1.ode.%d.", o)
		var kin []string
		for i := 1; f.SpecialUnits[fmt.Sprintf("%stroparion.%d", b, i)] != ""; i++ {
			kin = append(kin, f.SpecialUnits[fmt.Sprintf("%stroparion.%d", b, i)])
		}
		if len(kin) == 0 {
			return nil, fmt.Errorf("Monday after the Nativity: no troparia of the kinsmen's canon, ode %d: reimport Menaion", o)
		}
		if th := f.SpecialUnits[b+"theotokion"]; th != "" {
			kin = append(kin, th)
		}
		if o == 9 {
			canons := []odeCanon{{irmoi[0], feast[0], 1}, {irmoi[1], feast[1], 2}, {"", kin, 3}}
			if r, k, ok := odeNineRefrains(f, canons); ok {
				items = append(append(items, r...), reader("ch.canon.katavasia"))
				items = append(items, k...)
				continue
			}
			// Without the Irmologion's refrains in the corpus: as the other odes.
		}
		items = append(items, SlotItem{Ref: irmoi[0]}, SlotItem{Ref: irmoi[0]})
		items = append(items, odeOn("", feast[0], "", 4)...)
		items = append(items, odeOn("", feast[1], "", 4)...)
		items = append(items, odeOn("", kin, "", 4)...)
		items = append(items, reader("ch.canon.katavasia"), SlotItem{Ref: irmoi[0]}, SlotItem{Ref: irmoi[1]})
	}
	return items, nil
}
