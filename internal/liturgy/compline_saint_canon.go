package liturgy

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// The Menaion's service read at compline (Lent: lent_menaion_compline.go,
// lent_friday_compline.go; the Annunciation's days), in the order of the
// Богослужебные указания (3 марта 2026, after Никита Сырников, «Ключ к
// Церковному Уставу»; Типикон, гл. 49: «прежде поем канон богородицы, таже
// минеи. По 3-й песни, кондак и седален минеи. По 6-й песни, седален
// богородицы»):
//
//   - in each ode, without irmoi, the troparia of the Octoechos's canon of
//     the Theotokos with «Пресвятая Богородице, спаси нас», then the saint's
//     with his refrain (me.MM.DD.compline.refrain: «Преподобне отче (имя),
//     моли Бога о нас», generated at import); «Слава» the saint's last
//     troparion, «И ныне» his theotokion;
//   - after the 3rd ode «Господи, помилуй» thrice, the saint's sessional
//     hymn, «Слава, и ныне» its theotokion (the cross-theotokion for
//     Wednesday and Friday); with a kontakion of the saint the Theotokos's
//     sessional hymn there, and after the 6th ode the kontakion and ikos;
//     else after the 6th ode the Theotokos's sessional hymn;
//   - after the 9th ode the saint's stichera of «Господи, воззвах» with the
//     refrain, «Слава» his doxasticon (or the last sticheron), «И ныне» the
//     theotokion (or cross-theotokion); «Достойно есть» follows.
//
// Without the canon of the Theotokos (Sunday evening, Friday evening's canon
// of the departed sung apart) the saint's canon alone in the same order.
// Several services of an evening are read one after another in each ode.

// complineSaintCanon: the saints' services (views of their Menaion days) at
// compline, with the day's canon of the Theotokos when withTheotokos.
func complineSaintCanon(f Facts, saints []Facts, withTheotokos bool) []SlotItem {
	if len(saints) == 0 {
		return nil
	}
	cross := f.Day.Weekday == time.Wednesday || f.Day.Weekday == time.Friday
	theotokosRefrain := reader("sl.vespers.most_holy_theotokos_save_us")
	refrain := func(v Facts) []SlotItem {
		if r := firstMain(v, "compline.refrain"); r != "" {
			return []SlotItem{reader(r)}
		}
		return nil
	}
	pick := func(v Facts, kind string) string { // the cross-theotokion on Wednesday and Friday
		if cross {
			if id := firstMain(v, kind+".cross_theotokion"); id != "" {
				return id
			}
		}
		return firstMain(v, kind+".theotokion")
	}
	const sub = "compline"
	ocSedalen := map[int]string{} // ode → the Theotokos's sessional hymn
	if withTheotokos {
		for _, id := range f.Octoechos[sub+".sedalen"] {
			if o, err := strconv.Atoi(id[strings.LastIndex(id, ".")+1:]); err == nil {
				ocSedalen[o] = id
			}
		}
	}
	ocSedalenItems := func(o int) []SlotItem {
		s := ocSedalen[o]
		if th := first(f.Octoechos, fmt.Sprintf("%s.sedalen.%d.theotokion", sub, o)); th != "" {
			return []SlotItem{reader(s), reader("common.glory_now"), reader(th)}
		}
		return []SlotItem{reader("common.glory_now"), reader(s)}
	}
	kontakia := false
	for _, v := range saints {
		kontakia = kontakia || firstMain(v, "kontakion") != ""
	}
	last := len(saints) - 1
	lhm := SlotItem{Ref: "common.lord_have_mercy", Repeat: 3, Performer: Reader}

	var items []SlotItem
	for _, o := range odeOrder {
		items = append(items, reader(fmt.Sprintf("ch.canon.ode.%d", o)))
		if withTheotokos {
			b := fmt.Sprintf("%s.canon.ode.%d.", sub, o)
			for _, k := range []string{"troparion", "glory", "theotokion"} {
				for _, t := range f.Octoechos[b+k] {
					items = append(items, theotokosRefrain, reader(t))
				}
			}
		}
		for si, v := range saints {
			var trop []string
			theotokion := ""
			for c := 1; c <= 3; c++ {
				b := fmt.Sprintf("matins.canon.%d.ode.%d", c, o)
				t := mainMenaion(v, b+".troparion")
				if len(t) == 0 {
					continue
				}
				trop = append(trop, t...)
				theotokion = firstMain(v, b+".theotokion")
			}
			for i, t := range trop {
				if si == last && i == len(trop)-1 && (i > 0 || withTheotokos || si > 0) {
					items = append(items, reader("common.glory"))
				} else {
					items = append(items, refrain(v)...)
				}
				items = append(items, reader(t))
			}
			if si == last && theotokion != "" {
				items = append(items, reader("common.and_now"), reader(theotokion))
			}
		}
		switch o {
		case 3:
			var sed []SlotItem
			for _, v := range saints {
				if s := firstMain(v, "matins.sedalen"); s != "" {
					sed = append(sed, reader(s))
				}
			}
			if len(sed) == 0 {
				break
			}
			items = append(items, lhm)
			items = append(items, sed...)
			if kontakia && withTheotokos && ocSedalen[6] != "" {
				items = append(items, reader("common.glory_now"), reader(ocSedalen[6]))
			} else if th := pick(saints[last], "matins.sedalen"); th != "" {
				items = append(items, reader("common.glory_now"), reader(th))
			}
		case 6:
			if kontakia {
				items = append(items, lhm)
				for _, v := range saints {
					if k := firstMain(v, "kontakion"); k != "" {
						items = append(items, reader(k))
						if ik := firstMain(v, "ikos"); ik != "" {
							items = append(items, reader(ik))
						}
					}
				}
				break
			}
		case 9:
			for si, v := range saints {
				st := mainMenaion(v, "vespers.lic.sticheron")
				glory := firstMain(v, "vespers.lic.glory")
				for i, s := range st {
					if si == last && glory == "" && i == len(st)-1 && i > 0 {
						items = append(items, reader("common.glory"))
					} else {
						items = append(items, refrain(v)...)
					}
					items = append(items, reader(s))
				}
				if glory != "" {
					if si == last {
						items = append(items, reader("common.glory"))
					} else {
						items = append(items, refrain(v)...)
					}
					items = append(items, reader(glory))
				}
				if si == last {
					if th := pick(v, "vespers.lic"); th != "" {
						items = append(items, reader("common.and_now"), reader(th))
					}
				}
			}
		}
		// The Theotokos's sessional hymn after its ode (the 6th) when no
		// kontakion took its place.
		if s := ocSedalen[o]; s != "" && !(kontakia && o == 6 && firstSedalen(saints) != "") {
			items = append(items, lhm)
			items = append(items, ocSedalenItems(o)...)
		}
	}
	return items
}

// firstSedalen: the first saint's sessional hymn (the Theotokos's moves after
// the 3rd ode only beside it).
func firstSedalen(saints []Facts) string {
	for _, v := range saints {
		if s := firstMain(v, "matins.sedalen"); s != "" {
			return s
		}
	}
	return ""
}

// isComplineTheotokosCanon: the slot holds the Octoechos's canon of compline.
func isComplineTheotokosCanon(items []SlotItem) bool {
	for _, it := range items {
		if strings.HasPrefix(it.Ref, "oc.") && strings.Contains(it.Ref, ".compline.canon.") {
			return true
		}
	}
	return false
}

// setComplineSaints puts the saints' services into the compline's slots: with
// the canon of the Theotokos read together (saint_canon, the canon slot
// emptied), else alone (moved_saint).
func setComplineSaints(f Facts, slots map[string][]SlotItem, saints []Facts) {
	if len(saints) == 0 {
		return
	}
	if isComplineTheotokosCanon(slots["canon"]) {
		slots["saint_canon"] = complineSaintCanon(f, saints, true)
		slots["canon"] = []SlotItem{}
		return
	}
	slots["moved_saint"] = complineSaintCanon(f, saints, false)
}
