package liturgy

import "fmt"

// The matins of Lazarus Saturday (Триодь постная, sub_lasar.hip; Типикон,
// гл. 49, «в субботу стаго и прведнаго Лазаря»):
//
//   - «Бог Господь», the troparion «Общее воскресение» thrice;
//   - kathisma 16, the small litany, the sessional hymn «Ущедрив Марфины и
//     Мариины слезы» (tone 1), «Слава, и ныне» the same; kathisma 17
//     («Непорочны») with the resurrectional evlogitaria «Ангельский собор»,
//     the small litany, the sessional hymn «Источник премудрости» (tone 5),
//     «Слава, и ныне» the same; «Воскресение Христово видевше», Psalm 50
//     (no Gospel: «токмо во храме стаго Лазаря»);
//   - the canon: odes 1, 3–5 two canons (St Theophanes's with its irmos on
//     8, the monk John's on 6), odes 6–9 St Cosmas's four-ode canon (its
//     irmos twice, on 6) and Kyr John's (on 6); the katavasia «Воду прошед»
//     (the irmoi of the second canon), at the 9th «Воистину Богородицу»;
//     «Честнейшую» is not sung;
//   - after the 3rd ode the sessional hymn «Вкупе предстасте», «Слава, и
//     ныне» «Проведый вся»; after the 6th the kontakion «Всех радость
//     Христос» and the ikos;
//   - «Свят Господь Бог наш» thrice; the exapostilarion «Словом Твоим»
//     twice, «Слава, и ныне» «Лазарем Тя Христос»;
//   - the praises on 8 (the idiomela of the Triodion, with the verses
//     «Воскресни, Господи» and «Исповемся» at the last two), «Слава»
//     «Велие и преславное чудо», «И ныне» «Преблагословенна еси»; the great
//     doxology, the troparion; the litanies; the dismissal (the first hour).
//
// The readings (the commentary on John, the synaxarion) are left out.
func lazarusMatinsSlot(sel SlotSelector, f Facts) ([]SlotItem, error) {
	if f.TriodionDay != "lazarus" || len(f.Triodion) == 0 {
		return nil, fmt.Errorf("not Lazarus Saturday (%q)", f.TriodionDay)
	}
	tp := func(k string) string { return f.Triodion[k] }
	need := func(ks ...string) error {
		for _, k := range ks {
			if tp(k) == "" {
				return fmt.Errorf("Triodion lazarus: no %s in the corpus", k)
			}
		}
		return nil
	}
	twice := func(k string) []SlotItem { // «Слава, и ныне, тойже»
		return []SlotItem{choir(tp(k)), reader("common.glory_now"), choir(tp(k))}
	}
	switch sel.From {
	case "lz_troparia", "lz_end_troparia":
		if err := need("troparion"); err != nil {
			return nil, err
		}
		if sel.From == "lz_end_troparia" {
			return []SlotItem{choir(tp("troparion"))}, nil
		}
		return []SlotItem{{Ref: tp("troparion"), Repeat: 3, Performer: Choir}}, nil
	case "lz_sedalen_k1", "lz_sedalen_k2":
		k := map[string]string{"lz_sedalen_k1": "matins.sedalen.k1", "lz_sedalen_k2": "matins.sedalen.k2"}[sel.From]
		if err := need(k); err != nil {
			return nil, err
		}
		return twice(k), nil
	case "lz_canon":
		return lazarusCanon(f, sel.Section)
	case "lz_sedalen":
		if err := need("matins.sedalen.1", "matins.sedalen.theotokion"); err != nil {
			return nil, err
		}
		return []SlotItem{choir(tp("matins.sedalen.1")), reader("common.glory_now"), choir(tp("matins.sedalen.theotokion"))}, nil
	case "lz_kontakion":
		if err := need("kontakion", "ikos"); err != nil {
			return nil, err
		}
		return []SlotItem{reader(tp("kontakion")), reader(tp("ikos"))}, nil
	case "lz_exapostilaria":
		if err := need("matins.exapostilarion.1", "matins.exapostilarion.theotokion"); err != nil {
			return nil, err
		}
		return []SlotItem{{Ref: tp("matins.exapostilarion.1"), Repeat: 2, Performer: Choir}, reader("common.glory_now"),
			choir(tp("matins.exapostilarion.theotokion"))}, nil
	case "lz_praises":
		st := numbered(f.Triodion, "matins.praises.sticheron.")
		if len(st) != 8 {
			return nil, fmt.Errorf("Triodion lazarus: %d praises stichera, want 8", len(st))
		}
		if err := need("matins.praises.verse.7", "matins.praises.verse.8", "matins.praises.glory", "matins.praises.theotokion"); err != nil {
			return nil, err
		}
		// «Стих: Сотворити в них суд написан» before the first, then Psalm 150;
		// the last two the Triodion's own verses.
		verses := append(append([]string{}, praisesVerses[2:]...), tp("matins.praises.verse.7"), tp("matins.praises.verse.8"))
		var items []SlotItem
		for i, v := range verses {
			items = append(items, reader(v), choir(st[i]))
		}
		return append(items, reader("common.glory"), choir(tp("matins.praises.glory")), reader("common.and_now"),
			choir(tp("matins.praises.theotokion"))), nil
	}
	return nil, fmt.Errorf("unknown Lazarus matins selector %q", sel.From)
}

// lazarusCanon: the odes of section; see lazarusMatinsSlot. «Слава» and «И
// ныне» go before the glory and theotokion of the ode's last canon; the
// first canon's are sung as its troparia.
func lazarusCanon(f Facts, section string) ([]SlotItem, error) {
	odes, err := parseOdes(section)
	if err != nil {
		return nil, err
	}
	tp := func(k string) string { return f.Triodion[k] }
	var items []SlotItem
	for _, o := range odes {
		c1, c2 := fmt.Sprintf("canon.ode.%d.", o), fmt.Sprintf("canon2.ode.%d.", o)
		ir, kat := tp(c1+"irmos"), tp(c1+"katavasia")
		t1, t2 := numbered(f.Triodion, c1+"troparion."), numbered(f.Triodion, c2+"troparion.")
		if ir == "" || kat == "" || len(t1) == 0 || len(t2) == 0 {
			return nil, fmt.Errorf("Triodion lazarus: incomplete ode %d", o)
		}
		items = append(items, reader(fmt.Sprintf("ch.canon.ode.%d", o)))
		irmos := SlotItem{Ref: ir, Performer: Choir}
		if o >= 6 { // «ирмос по дважды»
			irmos.Repeat = 2
		}
		items = append(items, irmos)
		for _, t := range t1 {
			items = append(items, choir(t))
		}
		g2, n2 := tp(c2+"glory"), tp(c2+"theotokion")
		for _, k := range []string{"glory", "theotokion"} {
			if id := tp(c1 + k); id != "" {
				if g2 == "" && n2 == "" && k == "glory" { // the last canon's place
					items = append(items, reader("common.glory"))
				}
				if g2 == "" && n2 == "" && k == "theotokion" {
					items = append(items, reader("common.and_now"))
				}
				items = append(items, choir(id))
			}
		}
		for _, t := range t2 {
			items = append(items, choir(t))
		}
		if g2 != "" {
			items = append(items, reader("common.glory"), choir(g2))
		}
		if n2 != "" {
			items = append(items, reader("common.and_now"), choir(n2))
		}
		items = append(items, reader("ch.canon.katavasia"), choir(kat))
	}
	return items, nil
}
