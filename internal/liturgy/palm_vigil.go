package liturgy

import "fmt"

// The all-night vigil of Palm Sunday (Триодь постная, ned_vayi.hip; Типикон,
// гл. 49, «в неделю цветоносия»). The Sunday hymns of the Octoechos are not
// sung: the feast's service only.
//
// Great vespers (Saturday evening):
//
//   - «Блажен муж» — the whole kathisma; «Господи, воззвах» on 10, the
//     Triodion's five idiomela each twice, «Слава, и ныне» the first
//     («Днесь благодать Святаго Духа»); the entrance, «Господь воцарися»;
//   - three readings (Gen 49, Zeph 3, Zech 9);
//   - the litiya: the Triodion's idiomela, «Слава, и ныне» «Прежде шести дней»;
//   - the aposticha with the verses «Из уст младенец» and «Господи Господь
//     наш», «Слава, и ныне» «Днесь благодать»;
//   - «Общее воскресение» twice, «Спогребшеся» once; the blessing of loaves.
//
// Matins:
//
//   - «Бог Господь», «Общее воскресение» twice, «Слава, и ныне» «Спогребшеся»;
//   - the kathismata 2 and 3, each with the Triodion's sessional hymn and,
//     at «Слава, и ныне», another one; the polyeleos (no evlogitaria) and its
//     sessional hymn, «Слава, и ныне» the same; the first antiphon of the
//     4th tone, the prokeimenon «Из уст младенец», the Gospel (Mt 21:1–11,
//     15–17); «Воскресение Христово видевше» is not said, «но абие псалом
//     50»; the blessing of the palms («Господу помолимся», «Господи Боже
//     наш, седяй на херувимех»); «Слава, и ныне» «Днесь Христос входит»,
//     «Помилуй мя, Боже», «Днесь благодать»;
//   - the canon of St Cosmas «Явишася источницы» (odes 1, 3–9), the irmos
//     twice, the katavasia the irmos «оба лика»; after the 3rd ode the
//     hypakoe «С ветвьми воспевше», after the 6th the kontakion «На престоле
//     на небеси» and the ikos; «Честнейшую» is not sung; no exapostilarion,
//     «но абие: Свят Господь Бог наш» (in the template);
//   - the praises on 6: the four idiomela, the first two twice; «Слава, и
//     ныне» «Прежде шести дней»; the great doxology, «Общее воскресение».
//
// The readings at matins (the homilies, the synaxarion) are left out.
func palmVigilSlot(sel SlotSelector, f Facts) ([]SlotItem, error) {
	if f.TriodionDay != "palm" || len(f.Triodion) == 0 {
		return nil, fmt.Errorf("not Palm Sunday (%q)", f.TriodionDay)
	}
	tp := func(k string) string { return f.Triodion[k] }
	need := func(ks ...string) error {
		for _, k := range ks {
			if tp(k) == "" {
				return fmt.Errorf("Triodion palm: no %s in the corpus", k)
			}
		}
		return nil
	}
	first := tp("vespers.lic.sticheron.1") // «Днесь благодать Святаго Духа»
	switch sel.From {
	case "vv_lic":
		st := numbered(f.Triodion, "vespers.lic.sticheron.")
		if len(st) != 5 {
			return nil, fmt.Errorf("Triodion palm: %d stichera at «Господи, воззвах», want 5", len(st))
		}
		var refs []string
		for _, s := range st { // «самогласны е, повторяюще я»
			refs = append(refs, s, s)
		}
		return licWithVerses(f, refs), nil
	case "vv_glory_now":
		if err := need("vespers.lic.sticheron.1"); err != nil {
			return nil, err
		}
		return []SlotItem{reader("common.glory"), {Ref: first}, reader("common.and_now"), {Ref: first}}, nil
	case "vv_paremias":
		var items []SlotItem
		for n := 1; n <= 3; n++ {
			k := fmt.Sprintf("vespers.paremia.%d", n)
			if err := need(k, k+".title"); err != nil {
				return nil, err
			}
			items = append(items, litanist("lit.wisdom"), reader(tp(k+".title")), litanist("lit.let_us_attend"), reader(tp(k)))
		}
		return items, nil
	case "vv_litiya":
		st := numbered(f.Triodion, "vespers.litiya.sticheron.")
		if len(st) == 0 {
			return nil, fmt.Errorf("Triodion palm: no stichera at the litiya")
		}
		if err := need("vespers.litiya.glory_now"); err != nil {
			return nil, err
		}
		var items []SlotItem
		for _, s := range st {
			items = append(items, SlotItem{Ref: s})
		}
		return append(items, reader("common.glory_now"), SlotItem{Ref: tp("vespers.litiya.glory_now")}), nil
	case "vv_aposticha":
		st := numbered(f.Triodion, "vespers.aposticha.sticheron.")
		if len(st) == 0 {
			return nil, fmt.Errorf("Triodion palm: no stichera at the aposticha")
		}
		var items []SlotItem
		for i, s := range st {
			if v := tp(fmt.Sprintf("vespers.aposticha.verse.%d", i+1)); i > 0 && v != "" {
				items = append(items, reader(v))
			}
			items = append(items, SlotItem{Ref: s})
		}
		return append(items, reader("common.glory"), SlotItem{Ref: first}, reader("common.and_now"), SlotItem{Ref: first}), nil
	case "vv_troparia":
		if err := need("troparion", "troparion.2"); err != nil {
			return nil, err
		}
		return []SlotItem{{Ref: tp("troparion"), Repeat: 2}, {Ref: tp("troparion.2")}}, nil
	case "vm_troparia":
		if err := need("troparion", "troparion.2"); err != nil {
			return nil, err
		}
		return []SlotItem{{Ref: tp("troparion"), Repeat: 2, Performer: Choir}, choir("common.glory_now"), choir(tp("troparion.2"))}, nil
	case "vm_sedalny":
		k := "matins.sedalen." + sel.Section
		if err := need(k); err != nil {
			return nil, err
		}
		other := tp(k + ".glory_now") // «Слава, и ныне, иный седален»
		if other == "" {
			other = tp(k) // «Слава, и ныне, паки тойже»
		}
		return []SlotItem{choir(tp(k)), reader("common.glory_now"), choir(other)}, nil
	case "vm_prokeimenon":
		p, v := tp("matins.prokeimenon"), tp("matins.prokeimenon.verse")
		if p == "" || v == "" {
			return nil, fmt.Errorf("Triodion palm: no prokeimenon of matins")
		}
		tone := f.Tones[p]
		if tone == 0 {
			tone = 4
		}
		return []SlotItem{litanist(fmt.Sprintf("lit.prokeimenon.tone.%d", tone)), litanist(p), choir(p),
			litanist(v), choir(p), litanist(p), choir(p)}, nil
	case "vm_gospel":
		g := tp("matins.gospel")
		if g == "" {
			return nil, fmt.Errorf("Triodion palm: no Gospel of matins")
		}
		return []SlotItem{litanist(g + ".announce"), choir("sl.lit.glory_to_thee_o_lord"), litanist("lit.let_us_attend"),
			priest(g), choir("sl.lit.glory_to_thee_o_lord")}, nil
	case "vm_ps50":
		if err := need("matins.palms_prayer", "matins.ps50.glory", "vespers.lic.sticheron.1"); err != nil {
			return nil, err
		}
		g := tp("matins.ps50.glory")
		return []SlotItem{reader("ch.psalm.50"),
			litanist("lit.let_us_pray_to_the_lord"), choir("common.lord_have_mercy"), priest(tp("matins.palms_prayer")),
			choir("common.glory"), choir(g), choir("common.and_now"), choir(g), choir("ch.matins.ps50.verse"), choir(first)}, nil
	case "vm_canon":
		return palmCanon(f, sel.Section)
	case "vm_hypakoe":
		if err := need("matins.hypakoe"); err != nil {
			return nil, err
		}
		return []SlotItem{choir(tp("matins.hypakoe"))}, nil
	case "vm_kontakion":
		if err := need("kontakion", "ikos"); err != nil {
			return nil, err
		}
		return []SlotItem{reader(tp("kontakion")), reader(tp("ikos"))}, nil
	case "vm_praises":
		st := numbered(f.Triodion, "matins.praises.sticheron.")
		if len(st) != 4 {
			return nil, fmt.Errorf("Triodion palm: %d praises stichera, want 4", len(st))
		}
		if err := need("matins.praises.glory_now"); err != nil {
			return nil, err
		}
		// On 6: «самогласны д, повторяюще два» — the first two twice.
		stichera := []string{st[0], st[0], st[1], st[1], st[2], st[3]}
		verses := praisesVerses[len(praisesVerses)-len(stichera):]
		var items []SlotItem
		for i, v := range verses {
			items = append(items, reader(v), choir(stichera[i]))
		}
		return append(items, reader("common.glory_now"), choir(tp("matins.praises.glory_now"))), nil
	case "vm_end_troparia":
		if err := need("troparion"); err != nil {
			return nil, err
		}
		return []SlotItem{choir(tp("troparion"))}, nil
	}
	return nil, fmt.Errorf("unknown Palm Sunday selector %q", sel.From)
}

// palmCanon: the odes of section — the irmos twice, the troparia, the
// katavasia (the irmos again, «оба лика»).
func palmCanon(f Facts, section string) ([]SlotItem, error) {
	odes, err := parseOdes(section)
	if err != nil {
		return nil, err
	}
	var items []SlotItem
	for _, o := range odes {
		b := fmt.Sprintf("canon.ode.%d.", o)
		ir, tr := f.Triodion[b+"irmos"], numbered(f.Triodion, b+"troparion.")
		if ir == "" || len(tr) == 0 {
			return nil, fmt.Errorf("Triodion palm: incomplete ode %d", o)
		}
		items = append(items, reader(fmt.Sprintf("ch.canon.ode.%d", o)), SlotItem{Ref: ir, Repeat: 2, Performer: Choir})
		for _, t := range tr {
			items = append(items, choir(t))
		}
		items = append(items, reader("ch.canon.katavasia"), choir(ir))
	}
	return items, nil
}
