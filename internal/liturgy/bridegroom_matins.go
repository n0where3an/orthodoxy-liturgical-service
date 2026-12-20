package liturgy

import "fmt"

// Bridegroom Matins (Typikon, ch. 49). Tuesday has no ode before the
// kontakion. The other days begin with ode 1 (Monday) or 3 (Wednesday).
func bridegroomSlot(sel SlotSelector, f Facts) ([]SlotItem, error) {
	day := f.TriodionDay
	tp := f.Triodion
	switch sel.Part {
	case "alleluia":
		items := matinsAlleluia(8)
		for i := range items {
			if items[i].Performer == Litanist {
				items[i].Performer = Reader
			}
		}
		return items, nil
	case "sedalen":
		s := tp["matins.sedalen."+sel.Section]
		if s != "" {
			return []SlotItem{choir(s), reader("common.glory_now"), choir(s)}, nil
		}
	case "gospel":
		g := "lect." + day + ".matins.gospel"
		return []SlotItem{{Ref: g + ".announce"}, {Ref: g}}, nil
	case "canon":
		o := sel.Section
		if o == "first" {
			switch day {
			case "great_mon":
				o = "1"
			case "great_tue":
				return nil, nil
			case "great_wed":
				o = "3"
			}
		}
		base := "canon.ode." + o + "."
		ir, tr := tp[base+"irmos"], numbered(tp, base+"troparion.")
		if ir == "" || len(tr) == 0 {
			return nil, fmt.Errorf("Triodion %s: incomplete ode %s", day, o)
		}
		items := []SlotItem{reader("ch.canon.ode." + o), {Ref: ir, Repeat: 2, Performer: Choir}}
		// In the full order each refrain is repeated with its troparion.
		if f.Typikon {
			tr = fill(tr, 12)
		}
		for _, t := range tr {
			items = append(items, reader("common.glory_to_thee_our_god"), choir(t))
		}
		if o == "8" {
			items = append(items, reader("ir.ode.8.weekday.refrain"))
		}
		return append(items, reader("ch.canon.katavasia"), choir(ir)), nil
	case "kontakion":
		if tp["kontakion"] != "" && tp["ikos"] != "" {
			items := []SlotItem{reader(tp["kontakion"]), reader(tp["ikos"])}
			if f.Typikon {
				if tp["matins.synaxarion"] == "" {
					break
				}
				items = append(items, reader(tp["matins.synaxarion"]))
			}
			return items, nil
		}
	case "exapostilarion":
		if e := tp["matins.exapostilarion"]; e != "" {
			return []SlotItem{{Ref: e, Repeat: 3, Performer: Choir}}, nil
		}
	case "praises", "aposticha":
		base := "matins." + sel.Part + "."
		st := numbered(tp, base+"sticheron.")
		wed := day == "great_wed"
		var items []SlotItem
		if sel.Part == "praises" {
			if wed && len(st) != 4 || !wed && len(st) != 2 {
				break
			}
			items = append(items, reader("ch.matins.praises.149.verse"), reader("ch.matins.praises.150.1"))
			for i, s := range fill(st, 4) {
				items = append(items, reader(praisesVerses[len(praisesVerses)-4+i]), choir(s))
			}
			if wed {
				if tp[base+"glory"] == "" || tp[base+"now"] == "" {
					break
				}
				return append(items, reader("common.glory"), choir(tp[base+"glory"]), reader("common.and_now"), choir(tp[base+"now"])), nil
			}
		} else {
			if wed && len(st) != 4 || !wed && len(st) != 3 {
				break
			}
			for i, s := range st {
				if i > 0 {
					items = append(items, reader(fmt.Sprintf("ch.matins.aposticha.verse.%d", i+1)))
				}
				items = append(items, choir(s))
			}
		}
		if gn := tp[base+"glory_now"]; gn != "" {
			return append(items, reader("common.glory_now"), choir(gn)), nil
		}
	}
	return nil, fmt.Errorf("Triodion %s: incomplete %s %s", day, sel.Part, sel.Section)
}
