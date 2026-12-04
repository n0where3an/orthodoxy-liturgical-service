package liturgy

import (
	"fmt"
	"strings"
)

// Matins of an afterfeast day with a saint whose polyeleos (vigil) service
// is printed after the day's in the Menaion (the service "<DD>a", imported
// from the file of the day: 09.09 прп. Иосиф Волоцкий, 01.09 свт. Филипп, 01.12
// свт. Савва Сербский, 02.04 блгв. кн. Георгий Всеволодович, 08.16 the vigil of
// the Image not made by hands, 11.23 блгв. кн. Александр Невский). The
// appended services of 09.09, 01.09, 08.16 and 11.23 are written for the
// afterfeast:
//
//	«На утрени на Бог Господь, тропарь праздника дважды: Слава, стаго: И
//	ныне, праздника. По а-й стихологии седален… Слава, и ныне, праздника,
//	или богородичен… По полиелеи седален… Степенна… Прокимен… Евангелие…
//	По н-м псалме стихира… Канон праздника со ирмосом на 6: и стителя на 8…
//	Катавасиа праздника. По 3-й песни кондак и икос праздника. Таже седален
//	стаго… Слава, и ныне, праздника. По 6-й песни кондак и икос стаго…
//	Светилен… Слава, и ныне, праздника. На хвалитех стихиры… Слава… И ныне,
//	праздника. Славословие великое» (01.09).
//
// Those of 01.12 and 02.04 are the saints' own (with the canon of the
// Theotokos and «И ныне, богородичен»); in the afterfeast the feast's canon
// is sung instead of the Theotokos's, as in the others.
//
//   - «Бог Господь»: the feast's troparion twice, «Слава» the saint's, «И
//     ныне» the feast's (09.09: «тропарь праздника, и богоотцев. Слава,
//     прпдбнаго: И ныне, праздника»);
//   - the saint's sessional hymns, magnification, prokeimenon, Gospel and
//     the sticheron after Psalm 50;
//   - the canons by appendedCanons, the katavasia of the feast;
//   - after the 3rd ode the feast's kontakion and ikos and the saint's
//     sessional hymn, «Слава, и ныне» the feast's; after the 6th the
//     saint's kontakion and ikos;
//   - the saint's exapostilarion, «Слава, и ныне» the feast's; the saint's
//     stichera at the praises, «И ныне» the feast's; the great doxology,
//     the saint's troparion, «Слава, и ныне» the feast's.

// appendedCanon: a canon of the day's service ("m") or of the appended
// one ("a"), by its number.
type appendedCanon struct {
	appended bool
	n        int
}

// appendedCanons: the canons of matins by the Menaion of each day; the
// first is the feast's, with its irmos.
var appendedCanons = map[string][]appendedCanon{
	// «Каноны праздника и богоотцев, на 8. И прпдбнаго иосифа канон, на 6»
	// (the second canon of the saint is sung out of the afterfeast).
	"09.09": {{false, 1}, {false, 2}, {true, 1}},
	// «Канон праздника со ирмосом на 6: и стителя на 8».
	"01.09": {{false, 1}, {true, 1}},
	// «Канон успения а-го гласа, со ирмосом на 6: и образа два канона на 8».
	"08.16": {{false, 1}, {true, 1}, {true, 2}},
	// «Канон бцды на 6, и стаго два канона, на 8»: the feast's for the
	// Theotokos's.
	"01.12": {{false, 1}, {true, 2}, {true, 3}},
	// «Канон бцды на 6… Канон стаго на 8» (the Theotokos's not printed).
	"02.04": {{false, 1}, {true, 1}},
	// «Канон праздника, со ирмосом на 6: И стому два канона, на 8».
	"11.23": {{false, 1}, {true, 1}, {true, 2}},
}

// appendedKatavasia: the katavasia the appended service names when not the
// feast's: 09.09 «Катавасиа: Крст начертав».
var appendedKatavasia = map[string]string{
	"09.09": "me.09.14.matins.canon.1",
}

// appendedPrefix: the prefix of the appended service of the day.
func appendedPrefix(f Facts) string {
	return fmt.Sprintf("me.%02d.%02da.", int(f.Day.Menaion.Month), f.Day.Menaion.Day)
}

// hasAppendedService: the day's Menaion has an appended service with the
// Gospel of matins.
func hasAppendedService(f Facts) bool {
	p := appendedPrefix(f)
	for _, id := range f.Menaion["matins.gospel"] {
		if strings.HasPrefix(id, p) {
			return true
		}
	}
	return false
}

// appendedView: the facts with the appended service as the day's.
func appendedView(f Facts) Facts {
	v := f
	p := appendedPrefix(f)
	v.Menaion = map[string][]string{}
	for k, ids := range f.Menaion {
		for _, id := range ids {
			if strings.HasPrefix(id, p) {
				v.Menaion[k] = append(v.Menaion[k], id)
			}
		}
	}
	v.MainPrefix = p
	return v
}

// canonView: the facts with the canons of appendedCanons numbered 1, 2, 3.
func canonView(f Facts, key string) (Facts, error) {
	list, ok := appendedCanons[key]
	if !ok {
		return f, fmt.Errorf("no canons for the afterfeast with the appended service of %s", key)
	}
	main := fmt.Sprintf("me.%02d.%02d.", int(f.Day.Menaion.Month), f.Day.Menaion.Day)
	v := f
	v.Menaion = map[string][]string{}
	v.MainPrefix = "canons"
	for i, c := range list {
		p := main
		if c.appended {
			p = appendedPrefix(f)
		}
		from := fmt.Sprintf("matins.canon.%d.", c.n)
		to := fmt.Sprintf("matins.canon.%d.", i+1)
		found := false
		for k, ids := range f.Menaion {
			if !strings.HasPrefix(k, from) {
				continue
			}
			for _, id := range ids {
				if strings.HasPrefix(id, p) {
					nk := to + strings.TrimPrefix(k, from)
					v.Menaion[nk] = append(v.Menaion[nk], id)
					found = true
				}
			}
		}
		if !found {
			return f, fmt.Errorf("Menaion %s: no canon %d of the %s service", key, c.n, map[bool]string{false: "day's", true: "appended"}[c.appended])
		}
	}
	return v, nil
}

func afterfeastPolyeleosSlot(sel SlotSelector, f Facts) ([]SlotItem, error) {
	if f.Feast == nil {
		return nil, fmt.Errorf("no feast in the afterfeast on %v", f.Day.Date)
	}
	av := appendedView(f)
	key := fmt.Sprintf("%02d.%02d", int(f.Day.Menaion.Month), f.Day.Menaion.Day)
	saint := firstMain(av, "matins.troparion")
	if saint == "" {
		return nil, fmt.Errorf("Menaion %s: no troparion of the appended service", key)
	}
	feast := f.Feast.Troparion
	switch sel.From {
	case "afp_troparia":
		items := []SlotItem{{Ref: feast, Repeat: 2, Performer: Choir}}
		if key == "09.09" { // «тропарь праздника, и богоотцев»
			if t := saintHymn(f, "troparion"); t != "" {
				items = []SlotItem{choir(feast), choir(t)}
			}
		}
		return append(items, reader("common.glory"), choir(saint), reader("common.and_now"), choir(feast)), nil
	case "afp_sedalny", "afp_magnification", "afp_prokeimenon", "afp_gospel", "afp_ps50":
		gm := "gm_" + strings.TrimPrefix(sel.From, "afp_")
		return greatMatinsSlot(SlotSelector{From: gm, Section: sel.Section}, av)
	case "afp_canon":
		cv, err := canonView(f, key)
		if err != nil {
			return nil, err
		}
		return festalCanonKatavasia(cv, sel.Section, func(o int) string {
			if c := appendedKatavasia[key]; c != "" {
				return fmt.Sprintf("%s.ode.%d.irmos", c, o)
			}
			return smKatavasia(f, "afterfeast", o)
		})
	case "afp_sedalen":
		// The feast's kontakion and ikos, the saint's sessional hymn, «Слава,
		// и ныне» the feast's (when the Menaion gives none).
		items, err := afKontakion(f)
		if err != nil {
			return nil, err
		}
		for _, h := range mainMenaion(av, "matins.sedalen") {
			items = append(items, SlotItem{Ref: h})
		}
		g, th := firstMain(av, "matins.sedalen.glory"), theotokionFor(av, "matins.sedalen")
		switch {
		case g != "" && th != "":
			items = append(items, reader("common.glory"), SlotItem{Ref: g}, reader("common.and_now"), SlotItem{Ref: th})
		case g != "":
			items = append(items, reader("common.glory_now"), SlotItem{Ref: g})
		case th != "":
			items = append(items, reader("common.glory_now"), SlotItem{Ref: th})
		default:
			if s := feastMain(f, "matins.sedalen"); s != "" {
				items = append(items, reader("common.glory_now"), SlotItem{Ref: s})
			}
		}
		return items, nil
	case "afp_kontakion":
		k := firstMain(av, "matins.kontakion")
		if k == "" {
			return nil, fmt.Errorf("Menaion %s: no kontakion of the appended service", key)
		}
		items := []SlotItem{reader(k)}
		if ik := firstMain(av, "matins.ikos"); ik != "" {
			items = append(items, reader(ik))
		}
		return items, nil
	case "afp_exapostilaria":
		ex := mainMenaion(av, "matins.exapostilarion")
		if len(ex) == 0 {
			return nil, fmt.Errorf("Menaion %s: no exapostilarion of the appended service", key)
		}
		// 01.09, 08.16: «Слава, и ныне, праздника» printed last; else the
		// saint's (with «Слава» his second, 02.04), «И ныне» the feast day's.
		th := theotokionFor(av, "matins.exapostilarion")
		if th == "" && len(ex) > 1 {
			var items []SlotItem
			for _, x := range ex[:len(ex)-1] {
				items = append(items, SlotItem{Ref: x})
			}
			return append(items, reader("common.glory_now"), SlotItem{Ref: ex[len(ex)-1]}), nil
		}
		now := feastMain(f, "matins.exapostilarion")
		if now == "" {
			now = th
		}
		items := []SlotItem{{Ref: ex[0]}}
		if len(ex) > 1 {
			items = append(items, reader("common.glory"))
			for _, x := range ex[1:] {
				items = append(items, SlotItem{Ref: x})
			}
			if now != "" {
				items = append(items, reader("common.and_now"), SlotItem{Ref: now})
			}
			return items, nil
		}
		if now != "" {
			items = append(items, reader("common.glory_now"), SlotItem{Ref: now})
		}
		return items, nil
	case "afp_praises":
		// «И ныне, праздника»: printed (08.16), else the feast day's.
		pv := av
		if len(mainMenaion(av, "matins.praises.now")) == 0 {
			now := feastMain(f, "matins.praises.now")
			if now == "" {
				now = feastMain(f, "matins.praises.glory")
			}
			if now != "" {
				pv.Menaion = map[string][]string{}
				for k, v := range av.Menaion {
					pv.Menaion[k] = v
				}
				pv.Menaion["matins.praises.now"] = []string{now}
			}
		}
		return gmPraises(pv)
	case "afp_end_troparia":
		return []SlotItem{choir(saint), reader("common.glory_now"), choir(feast)}, nil
	}
	return nil, fmt.Errorf("unknown afterfeast polyeleos matins selector %q", sel.From)
}
