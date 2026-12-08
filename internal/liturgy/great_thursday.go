package liturgy

import "fmt"

// Great Thursday (Триодь постная, cht_vel.hip; Типикон, гл. 49, «во святый и
// великий четверток»; tp.great_thu.*, lect.great_thu.*,
// orthlib.ImportGreatThursday).
//
// Matins («начинаем абие по обычаю, якоже писася в четверток 5-я недели»):
//
//   - «Аллилуиа» in the 8th tone, the troparion «Егда славнии ученицы» thrice;
//     no kathismata; the Gospel Lk 22:1–39 («без преступки»), Psalm 50
//     («Спаси, Боже, люди Твоя» is not said);
//   - St Cosmas's canon in the 6th tone (odes 1, 3–9), the irmos twice, the
//     katavasia the irmos «оба лика вкупе»; after the 3rd ode the sessional
//     hymn (1st tone), «Слава» (3rd), «И ныне» (4th); after the 6th the
//     kontakion «Хлеб прием» and the ikos; after the 9th the exapostilarion
//     «Чертог Твой» thrice;
//   - the praises on 4 (idiomela in the 2nd tone), «Слава, и ныне» «Егоже
//     проповеда Агнца Исаиа»; the aposticha (8th tone) with the verses «Ядый
//     хлебы моя», «Исхождаше вон», «Слово законопреступное»; «Слава» «Нрав
//     твой льсти», «И ныне» «Тайноводствуя»; «Благо есть», the Trisagion,
//     the troparion, the litany; the 1st hour joined.
//
// The 1st hour: the troparion, «И ныне» the theotokion of the hour; the
// prophecy's troparion «Заушенный» («Слава, и ныне» the same), the
// prokeimenon, Jeremiah 11:18–12:15, the prokeimenon; the kontakion «Хлеб
// прием». The 3rd, 6th and 9th hours «просто», with the troparion and the
// kontakion; the typika («блаженны скоро без пения»), the kontakion. No
// prostrations: «оупраждняются совершенно в церкви бываемыя поклоны» from
// Wednesday's Presanctified liturgy on.
//
// Vespers with St Basil's liturgy: no kathisma; «Господи, воззвах» on 10, the
// five idiomela in the 2nd tone each twice, «Слава, и ныне» «Рождение
// ехидново»; the entrance with the Gospel, three readings (Ex 19:10–19, Job
// 38:1–23, 42:1–5, Is 50:4–11) with two prokeimena; the small litany, the
// Trisagion; the prokeimenon «Князи людстии», 1 Cor 11:23–32, the alleluia
// with three verses, the composite Gospel (Mt 26:1–20, Jn 13:3–17, Mt
// 26:21–39, Lk 22:43–45, Mt 26:40–27:2); «Вечери Твоея тайныя» instead of
// the Cherubic hymn, of the communion verse and of «Да исполнятся уста
// наша»; the irmos «Странствия Владычня» instead of «Достойно есть».
func greatThursdaySlot(sel SlotSelector, f Facts, service string) ([]SlotItem, error) {
	if f.TriodionDay != "great_thu" || len(f.Triodion) == 0 {
		return nil, fmt.Errorf("not Great Thursday (%q)", f.TriodionDay)
	}
	tp := func(k string) string { return f.Triodion[k] }
	need := func(ks ...string) error {
		for _, k := range ks {
			if tp(k) == "" {
				return fmt.Errorf("Triodion great_thu: no %s in the corpus", k)
			}
		}
		return nil
	}
	if err := need("troparion", "kontakion"); err != nil {
		return nil, err
	}
	troparion, kontakion := tp("troparion"), tp("kontakion")
	cherubic := tp("lit.cherubic") // «Вечери Твоея тайныя»
	switch sel.From {
	// --- Matins ---
	case "gt_alleluia":
		items := []SlotItem{litanist("lit.alleluia.tone.8")}
		for v := 1; v <= 4; v++ {
			items = append(items, litanist(fmt.Sprintf("ch.matins.alleluia.verse.%d", v)), choir("common.alleluia.thrice"))
		}
		return items, nil
	case "gt_troparia":
		return []SlotItem{{Ref: troparion, Repeat: 3, Performer: Choir}}, nil
	case "gt_gospel":
		g := "lect.great_thu.matins.gospel"
		return []SlotItem{litanist(g + ".announce"), choir("sl.lit.glory_to_thee_o_lord"), litanist("lit.let_us_attend"),
			priest(g), choir("sl.lit.glory_to_thee_o_lord")}, nil
	case "gt_canon":
		return palmCanon(f, sel.Section)
	case "gt_sedalen":
		if err := need("matins.sedalen", "matins.sedalen.glory", "matins.sedalen.now"); err != nil {
			return nil, err
		}
		return []SlotItem{choir(tp("matins.sedalen")), reader("common.glory"), choir(tp("matins.sedalen.glory")),
			reader("common.and_now"), choir(tp("matins.sedalen.now"))}, nil
	case "gt_kontakion":
		if err := need("ikos"); err != nil {
			return nil, err
		}
		return []SlotItem{reader(kontakion), reader(tp("ikos"))}, nil
	case "gt_exapostilaria":
		if err := need("matins.exapostilarion"); err != nil {
			return nil, err
		}
		return []SlotItem{{Ref: tp("matins.exapostilarion"), Repeat: 3, Performer: Choir}}, nil
	case "gt_praises":
		st := numbered(f.Triodion, "matins.praises.sticheron.")
		if len(st) != 4 {
			return nil, fmt.Errorf("Triodion great_thu: %d praises stichera, want 4", len(st))
		}
		if err := need("matins.praises.glory_now"); err != nil {
			return nil, err
		}
		// The praises read: Ps 149 to «Сотворити в них суд», «Хвалите Бога во
		// святых Его»; the stichera on the last four verses.
		start := len(praisesVerses) - len(st)
		var items []SlotItem
		for i := 2; i < start; i++ {
			items = append(items, reader(praisesVerses[i]))
		}
		for i, v := range praisesVerses[start:] {
			items = append(items, reader(v), choir(st[i]))
		}
		return append(items, reader("common.glory_now"), choir(tp("matins.praises.glory_now"))), nil
	case "gt_aposticha":
		st := numbered(f.Triodion, "matins.aposticha.sticheron.")
		if len(st) != 4 {
			return nil, fmt.Errorf("Triodion great_thu: %d aposticha stichera, want 4", len(st))
		}
		if err := need("matins.aposticha.glory", "matins.aposticha.now"); err != nil {
			return nil, err
		}
		var items []SlotItem
		for i, s := range st {
			if i > 0 {
				v := tp(fmt.Sprintf("matins.aposticha.verse.%d", i+1))
				if v == "" {
					return nil, fmt.Errorf("Triodion great_thu: no verse before the aposticha sticheron %d", i+1)
				}
				items = append(items, reader(v))
			}
			items = append(items, choir(s))
		}
		return append(items, reader("common.glory"), choir(tp("matins.aposticha.glory")),
			reader("common.and_now"), choir(tp("matins.aposticha.now"))), nil
	case "gt_end_troparia":
		return []SlotItem{choir(troparion)}, nil

	// --- The hours, the typika ---
	case "gt_hour_troparion":
		return []SlotItem{reader(troparion)}, nil
	case "gt_hour_kontakion":
		return []SlotItem{reader(kontakion)}, nil
	case "gt_prophecy":
		if HourPosition(service) != 1 {
			return nil, nil
		}
		return hourProphecy(f, "hour1")

	// --- Vespers with the liturgy ---
	case "gt_lic":
		st := numbered(f.Triodion, "vespers.lic.sticheron.")
		if len(st) != 5 {
			return nil, fmt.Errorf("Triodion great_thu: %d stichera at «Господи, воззвах», want 5", len(st))
		}
		if err := need("vespers.lic.glory_now"); err != nil {
			return nil, err
		}
		var items []SlotItem
		for i, s := range st { // «повторяюще сия», on 10
			items = append(items, reader(fmt.Sprintf("ch.vespers.lic.verse.%d", 21+2*i)), choir(s),
				reader(fmt.Sprintf("ch.vespers.lic.verse.%d", 22+2*i)), choir(s))
		}
		return append(items, choir("common.glory_now"), choir(tp("vespers.lic.glory_now"))), nil
	case "gt_vespers_prokeimenon":
		return gtProkeimenon(f, "vespers.prokeimenon.1", 1)
	case "gt_vespers_readings":
		var items []SlotItem
		for n := 1; n <= 3; n++ {
			k := fmt.Sprintf("vespers.paremia.%d", n)
			if err := need(k, k+".title"); err != nil {
				return nil, err
			}
			items = append(items, litanist("lit.wisdom"), reader(tp(k+".title")), litanist("lit.let_us_attend"), reader(tp(k)))
			if n == 1 { // the second prokeimenon between Exodus and Job
				p, err := gtProkeimenon(f, "vespers.prokeimenon.2", 7)
				if err != nil {
					return nil, err
				}
				items = append(items, litanist("lit.let_us_attend"))
				items = append(items, p...)
			}
		}
		return items, nil
	case "gt_lit_prokeimenon":
		return gtProkeimenon(f, "lit.prokeimenon", 7)
	case "gt_lit_apostle":
		a := "lect.great_thu.lit.apostle"
		return []SlotItem{litanist("lit.wisdom"), reader(a + ".announce"), litanist("lit.let_us_attend"), reader(a)}, nil
	case "gt_lit_alleluia":
		var items []SlotItem
		for n := 1; ; n++ {
			v := tp(fmt.Sprintf("lit.alleluia.verse.%d", n))
			if v == "" {
				break
			}
			if n == 1 {
				tone := f.Tones[v]
				if tone == 0 {
					tone = 6
				}
				items = append(items, reader(fmt.Sprintf("lit.alleluia.tone.%d", tone)), choir("common.alleluia.thrice"))
			}
			items = append(items, reader(v), choir("common.alleluia.thrice"))
		}
		if len(items) == 0 {
			return nil, fmt.Errorf("Triodion great_thu: no alleluia verses")
		}
		return items, nil
	case "gt_lit_gospel":
		g := "lect.great_thu.lit.gospel"
		return []SlotItem{litanist(g + ".announce"), choir("sl.lit.glory_to_thee_o_lord"), priest("lit.let_us_attend"), litanist(g)}, nil
	case "gt_cherubic":
		if err := need("lit.cherubic"); err != nil {
			return nil, err
		}
		// «Трижды, лики премѣняющеся: на конечномъ же аллилуиа, трижды»: twice
		// before the great entrance, the third time after it.
		if sel.Part == "after_entrance" {
			return []SlotItem{choir(cherubic), choir("common.alleluia.thrice")}, nil
		}
		return []SlotItem{{Ref: cherubic, Repeat: 2, Performer: Choir}}, nil
	case "gt_truly_meet":
		if err := need("canon.ode.9.irmos"); err != nil {
			return nil, err
		}
		return []SlotItem{choir(tp("canon.ode.9.irmos"))}, nil
	case "gt_kinonik", "gt_let_our_mouths":
		// «Въ причастна же мѣсто поемъ тойже тропарь… и потомъ аллилуиа,
		// трижды. И вмѣсто, да исполнятся, поемъ тойже тропарь: и аллилуиа.»
		if err := need("lit.cherubic"); err != nil {
			return nil, err
		}
		return []SlotItem{choir(cherubic), choir("common.alleluia.thrice")}, nil
	}
	return nil, fmt.Errorf("unknown Great Thursday selector %q", sel.From)
}

// gtProkeimenon: a prokeimenon of Great Thursday with its verse; tone when
// the corpus has none.
func gtProkeimenon(f Facts, key string, tone int) ([]SlotItem, error) {
	p := f.Triodion[key]
	if p == "" {
		return nil, fmt.Errorf("Triodion great_thu: no %s in the corpus", key)
	}
	if t := f.Tones[p]; t > 0 {
		tone = t
	}
	return prokeimenonBlock(tone, p, f.Triodion[key+".verse"]), nil
}
