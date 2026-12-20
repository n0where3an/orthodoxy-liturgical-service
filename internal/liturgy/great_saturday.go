package liturgy

import (
	"fmt"
	"strconv"
	"strings"
)

// Great Saturday (Триодь постная, sub_vel.hip; Типикон, гл. 49, «во святую и
// великую субботу»; tp.great_sat.*, lect.great_sat.*, orthlib.ImportGreatSaturday).
//
// Compline of Friday evening («повечерие же поем в келлиах»; tp.great_fri.
// compline.*): the canon «on the Lament of the Most Holy Theotokos» of
// Symeon the Logothete in the 6th tone — the irmos twice, the troparia with
// «Слава Тебе, Боже наш, слава Тебе», «Слава» and «И ныне» their own, the
// irmos «оба лика вкупе»; after the 6th ode the kontakion «Нас ради
// распятаго» and the ikos; instead of «Достойно есть» the 9th ode's irmos
// «Бога человеком невозможно видети»; after the Trisagion the kontakion.
//
// Matins («в седмый час нощи»): «Бог Господь», the troparion «Благообразный
// Иосиф», «Слава» «Егда снизшел еси», «И ныне» «Мироносицам женам»; the
// Lamentations — Psalm 118 in three stases, a stanza on each verse, each
// stasis begun and ended by its first stanza, with a small litany after the
// 1st and the 2nd; the Sunday evlogitaria; the small litany, the sessional
// hymn «Плащаницею чистою»; Psalm 50; the canon «Волною морскою» (6th tone;
// the irmos twice, the katavasia the irmos «оба лика»; after the 3rd ode the
// sessional hymn «Гроб Твой, Спасе», after the 6th the kontakion «Бездну
// заключивый» and the ikos; no «Честнейшую»); «Свят Господь Бог наш» thrice;
// the praises on 4, «Слава» «Днешний день тайно», «И ныне» «Преблагословенна
// еси»; the great doxology sung, the procession with the shroud during the
// Trisagion; the troparion «Благообразный» once; the prophecy's troparion
// «Содержай концы», the prokeimenon, Ezekiel 37:1–14, the prokeimenon, the
// Apostle (1 Cor 5:6–8, Gal 3:13–14), the alleluia «Да воскреснет Бог», the
// Gospel Mt 27:62–66; the litanies, the dismissal; «Приидите, ублажим
// Иосифа» at the veneration.
//
// The hours: the 1st after matins, the 3rd, the 6th and the 9th together,
// «просто», with the troparion and the kontakion of the day; the typika
// after them (the beatitudes read, the kontakion «Бездну заключивый»,
// «Господи, помилуй» 12, «Всесвятая Троице», «Достойно есть»).
//
// Vespers with St Basil's liturgy: «Господи, воззвах» on 8 — four of the
// Octoechos (1st tone) and three of the Triodion (the first twice); «Слава»
// «Днешний день», «И ныне» the dogmatic theotokion «Всемирную славу»; the
// entrance with the Gospel, «Свете тихий», no prokeimenon; fifteen readings,
// the 6th ended by Moses's song («Поим Господеви: славно бо прославися»), the
// 15th by the song of the three youths («Господа пойте и превозносите во
// вся веки»); «Елицы во Христа крестистеся» instead of the Trisagion; the
// prokeimenon «Вся земля», Rom 6:3–11; «Воскресни, Боже» with its verses
// instead of the alleluia; the Gospel Mt 28:1–20; «Да молчит всякая плоть»
// instead of the Cherubic hymn; «Не рыдай Мене, Мати» instead of «Достойно
// есть»; the communion verse «Воста, яко спя, Господь».
func greatSaturdaySlot(sel SlotSelector, f Facts, service string) ([]SlotItem, error) {
	day := "great_sat"
	if strings.HasPrefix(sel.From, "gs_compline") {
		day = "great_fri" // Friday's compline
	}
	if f.TriodionDay != day || len(f.Triodion) == 0 {
		return nil, fmt.Errorf("not %s (%q)", day, f.TriodionDay)
	}
	tp := func(k string) string { return f.Triodion[k] }
	need := func(ks ...string) error {
		for _, k := range ks {
			if tp(k) == "" {
				return fmt.Errorf("Triodion %s: no %s in the corpus", day, k)
			}
		}
		return nil
	}
	prok := func(key string, tone int) ([]SlotItem, error) {
		if err := need(key); err != nil {
			return nil, err
		}
		if t := f.Tones[tp(key)]; t > 0 {
			tone = t
		}
		return prokeimenonBlock(tone, tp(key), tp(key+".verse")), nil
	}
	refrain := reader("common.glory_to_thee_our_god")
	switch sel.From {
	// --- Friday's compline ---
	case "gs_compline_canon":
		var items []SlotItem
		for _, o := range odeOrder {
			b := fmt.Sprintf("compline.canon.ode.%d.", o)
			if err := need(b+"irmos", b+"glory", b+"now"); err != nil {
				return nil, err
			}
			items = append(items, reader(fmt.Sprintf("ch.canon.ode.%d", o)), SlotItem{Ref: tp(b + "irmos"), Repeat: 2, Performer: Choir})
			for _, t := range numbered(f.Triodion, b+"troparion.") {
				items = append(items, refrain, choir(t))
			}
			items = append(items, reader("common.glory"), choir(tp(b+"glory")), reader("common.and_now"), choir(tp(b+"now")),
				reader("ch.canon.katavasia"), choir(tp(b+"irmos"))) // «ирмос оба лика вкупе»
			if o == 6 {
				if err := need("compline.kontakion", "compline.ikos"); err != nil {
					return nil, err
				}
				items = append(items, reader(tp("compline.kontakion")), reader(tp("compline.ikos")))
			}
		}
		return items, nil
	case "gs_compline_irmos":
		if err := need("compline.canon.ode.9.irmos"); err != nil {
			return nil, err
		}
		return []SlotItem{choir(tp("compline.canon.ode.9.irmos"))}, nil
	case "gs_compline_kontakion":
		if err := need("compline.kontakion"); err != nil {
			return nil, err
		}
		return []SlotItem{reader(tp("compline.kontakion"))}, nil
	}

	if err := need("troparion", "kontakion"); err != nil {
		return nil, err
	}
	switch sel.From {
	// --- Matins ---
	case "gs_troparia":
		if err := need("troparion.glory", "troparion.now"); err != nil {
			return nil, err
		}
		return []SlotItem{choir(tp("troparion")), reader("common.glory"), choir(tp("troparion.glory")),
			reader("common.and_now"), choir(tp("troparion.now"))}, nil
	case "gs_stasis":
		s := "matins.stasis." + sel.Section + "."
		if err := need(s+"opener", s+"glory", s+"now"); err != nil {
			return nil, err
		}
		items := []SlotItem{choir(tp(s + "opener"))}
		verses := numbered(f.Triodion, s+"verse.")
		if len(verses) == 0 {
			return nil, fmt.Errorf("Triodion great_sat: no verses in stasis %s", sel.Section)
		}
		for i, v := range verses {
			st := tp(fmt.Sprintf("%sstanza.%d", s, i+1))
			if st == "" {
				return nil, fmt.Errorf("Triodion great_sat: no stanza on verse %d of stasis %s", i+1, sel.Section)
			}
			items = append(items, reader(v), choir(st))
		}
		return append(items, reader("common.glory"), choir(tp(s+"glory")), reader("common.and_now"), choir(tp(s+"now")),
			choir(tp(s+"opener"))), nil
	case "gs_evlogitaria":
		var items []SlotItem
		for n := 1; n <= 4; n++ {
			items = append(items, choir("oc.sun.evlogitaria.verse"), choir(fmt.Sprintf("oc.sun.evlogitaria.%d", n)))
		}
		return append(items, reader("common.glory"), choir("oc.sun.evlogitaria.glory"), reader("common.and_now"),
			choir("oc.sun.evlogitaria.now"), SlotItem{Ref: "common.alleluia_glory_to_thee", Repeat: 3, Performer: Choir}), nil
	case "gs_sedalen":
		if err := need("matins.sedalen", "matins.sedalen.now"); err != nil {
			return nil, err
		}
		// «Слава, конец. И ныне, другий»: the end of the hymn — the whole here.
		return []SlotItem{choir(tp("matins.sedalen")), reader("common.glory"), choir(tp("matins.sedalen")),
			reader("common.and_now"), choir(tp("matins.sedalen.now"))}, nil
	case "gs_canon":
		var items []SlotItem
		for _, o := range strings.Split(sel.Section, ",") {
			b := "canon.ode." + o + "."
			if err := need(b + "irmos"); err != nil {
				return nil, err
			}
			items = append(items, reader("ch.canon.ode."+o))
			ann := service == "midnight_office" && feastID(f.Feast) == "annunciation" && f.Feast.IsFeastDay(f.Day)
			if ann {
				key := "matins.canon.1.ode." + o
				ir := firstMain(f, key+".irmos")
				trops := mainMenaion(f, key+".troparion")
				if ir == "" || len(trops) == 0 {
					return nil, fmt.Errorf("Annunciation: no midnight ode %s", o)
				}
				items = append(items, SlotItem{Ref: ir, Repeat: 2, Performer: Choir})
				for _, id := range fill(trops, 4) {
					items = append(items, choir("sl.vespers.most_holy_theotokos_save_us"), choir(id))
				}
			}
			items = append(items, SlotItem{Ref: tp(b + "irmos"), Repeat: 2, Performer: Choir})
			tr := numbered(f.Triodion, b+"troparion.")
			ode, _ := strconv.Atoi(o)
			if ann {
				for _, t := range fill(tr, 6) {
					items = append(items, refrain, choir(t))
				}
			} else if service == "midnight_office" && len(f.OdeVerses[ode]) > 0 {
				var hymns []SlotItem
				for _, t := range fill(tr, 12) {
					hymns = append(hymns, choir(t))
				}
				items = append(items, versesBefore(f.OdeVerses[ode], hymns, "")...)
			} else {
				for _, t := range tr {
					items = append(items, refrain, choir(t))
				}
			}
			items = append(items, reader("ch.canon.katavasia"), choir(tp(b+"irmos"))) // «ирмос оба лика вкупе»
		}
		return items, nil
	case "gs_canon_sedalen":
		if err := need("canon.sedalen"); err != nil {
			return nil, err
		}
		return []SlotItem{choir(tp("canon.sedalen")), reader("common.glory_now"), choir(tp("canon.sedalen"))}, nil
	case "gs_kontakion":
		if err := need("ikos"); err != nil {
			return nil, err
		}
		return []SlotItem{reader(tp("kontakion")), reader(tp("ikos"))}, nil
	case "gs_exapostilarion":
		// «Вместо светильна… Свят Господь Бог наш, со стихами (трижды)»
		// (Богослужебные указания): Ps 98:5 and 98:9.
		h := "ch.matins.holy_is_the_lord"
		return []SlotItem{choir(h), reader(h + ".verse.1"), choir(h), reader(h + ".verse.2"), choir(h)}, nil
	case "gs_praises":
		st := numbered(f.Triodion, "matins.praises.sticheron.")
		if len(st) != 4 {
			return nil, fmt.Errorf("Triodion great_sat: %d praises stichera, want 4", len(st))
		}
		if err := need("matins.praises.glory"); err != nil {
			return nil, err
		}
		start := len(praisesVerses) - len(st)
		var items []SlotItem
		for i := 2; i < start; i++ {
			items = append(items, reader(praisesVerses[i]))
		}
		for i, v := range praisesVerses[start:] {
			items = append(items, reader(v), choir(st[i]))
		}
		return append(items, reader("common.glory"), choir(tp("matins.praises.glory")), reader("common.and_now"),
			choir("oc.sun.praises.now")), nil
	case "gs_end_troparion": // «и чтец абие тропарь: Благообразный Иосиф: единожды»
		return []SlotItem{reader(tp("troparion"))}, nil
	case "gs_prophecy":
		if err := need("matins.prophecy.troparion"); err != nil {
			return nil, err
		}
		t := tp("matins.prophecy.troparion")
		// «Слава, и ныне – тот же тропарь» (Богослужебные указания).
		return []SlotItem{choir(t), reader("common.glory_now"), choir(t)}, nil
	case "gs_prokeimenon_1":
		return prok("matins.prokeimenon.1", 4)
	case "gs_paremia":
		if err := need("matins.paremia", "matins.paremia.title"); err != nil {
			return nil, err
		}
		return []SlotItem{litanist("lit.wisdom"), reader(tp("matins.paremia.title")), litanist("lit.let_us_attend"),
			reader(tp("matins.paremia"))}, nil
	case "gs_prokeimenon_2":
		return prok("matins.prokeimenon.2", 7)
	case "gs_apostle", "gs_lit_apostle":
		a := map[string]string{"gs_apostle": "lect.great_sat.matins.apostle", "gs_lit_apostle": "lect.great_sat.lit.apostle"}[sel.From]
		return []SlotItem{litanist("lit.wisdom"), reader(a + ".announce"), litanist("lit.let_us_attend"), reader(a)}, nil
	case "gs_alleluia":
		var items []SlotItem
		for n := 1; ; n++ {
			v := tp(fmt.Sprintf("matins.alleluia.verse.%d", n))
			if v == "" {
				break
			}
			if n == 1 {
				tone := f.Tones[v]
				if tone == 0 {
					tone = 5
				}
				items = append(items, reader(fmt.Sprintf("lit.alleluia.tone.%d", tone)), choir("common.alleluia.thrice"))
			}
			items = append(items, reader(v), choir("common.alleluia.thrice"))
		}
		if len(items) == 0 {
			return nil, fmt.Errorf("Triodion great_sat: no alleluia verses")
		}
		return items, nil
	case "gs_gospel":
		g := "lect.great_sat.matins.gospel"
		return []SlotItem{litanist(g + ".announce"), choir("sl.lit.glory_to_thee_o_lord"), litanist("lit.let_us_attend"),
			priest(g), choir("sl.lit.glory_to_thee_o_lord")}, nil
	case "gs_veneration":
		if err := need("matins.veneration"); err != nil {
			return nil, err
		}
		return []SlotItem{choir(tp("matins.veneration"))}, nil

	// --- The hours, the typika ---
	case "gs_hour_troparion":
		return []SlotItem{reader(tp("troparion"))}, nil
	case "gs_hour_kontakion":
		return []SlotItem{reader(tp("kontakion"))}, nil

	// --- Vespers with the liturgy ---
	case "gs_lic":
		st := numbered(f.Triodion, "vespers.lic.sticheron.")
		if len(st) != 8 {
			return nil, fmt.Errorf("Triodion great_sat: %d stichera at «Господи, воззвах», want 8", len(st))
		}
		if err := need("vespers.lic.glory", "vespers.lic.now"); err != nil {
			return nil, err
		}
		var items []SlotItem
		for i, s := range st { // on 8: the verses 23–30
			items = append(items, reader(fmt.Sprintf("ch.vespers.lic.verse.%d", 23+i)), choir(s))
		}
		return append(items, choir("common.glory"), choir(tp("vespers.lic.glory")), choir("common.and_now"),
			choir(tp("vespers.lic.now"))), nil
	case "gs_vespers_readings":
		var items []SlotItem
		for n := 1; n <= 15; n++ {
			k := fmt.Sprintf("vespers.paremia.%d", n)
			if err := need(k, k+".title"); err != nil {
				return nil, err
			}
			items = append(items, litanist("lit.wisdom"), reader(tp(k+".title")), litanist("lit.let_us_attend"), reader(tp(k)))
			if c := tp(k + ".cont"); c != "" { // Jonah's prayer
				items = append(items, reader(c))
			}
			switch n {
			case 6:
				// «Чтец глаголет: Поим Господеви. И поют…: Славно бо прославися»;
				// the reader alone sings the refrain at the end.
				cue, r := tp("vespers.song.6.cue"), tp("vespers.song.6.refrain")
				verses := numbered(f.Triodion, "vespers.song.6.verse.")
				if cue == "" || r == "" || len(verses) == 0 {
					return nil, fmt.Errorf("Triodion great_sat: no song of Moses")
				}
				items = append(items, reader(cue), choir(r))
				for _, v := range verses {
					items = append(items, reader(v), choir(r))
				}
				items = append(items, reader("common.glory"), choir(r), reader("common.and_now"), choir(r), reader(r))
			case 15: // «Господа пойте и превозносите во вся веки»
				verses := numbered(f.Triodion, "vespers.song.15.verse.")
				if err := need("vespers.song.15.refrain.0", "vespers.song.15.end"); err != nil {
					return nil, err
				}
				items = append(items, choir(tp("vespers.song.15.refrain.0")))
				for i, v := range verses {
					r := tp(fmt.Sprintf("vespers.song.15.refrain.%d", i+1))
					if r == "" {
						return nil, fmt.Errorf("Triodion great_sat: no refrain on the verse %d of the three youths' song", i+1)
					}
					items = append(items, reader(v), choir(r))
				}
				items = append(items, reader(tp("vespers.song.15.end"))) // the reader sings the last verse
			}
		}
		return items, nil
	case "gs_trisagion":
		return []SlotItem{{Ref: "lit.trisagion.baptized", Repeat: 3, Performer: Choir}, choir("common.glory_now"),
			choir("lit.trisagion.baptized")}, nil
	case "gs_lit_prokeimenon":
		return prok("lit.prokeimenon", 8)
	case "gs_lit_arise":
		// «Аллилуиа не поется… чтец глаголет вместо аллилуиа: Воскресни, Боже…
		// и певцы поют тожде», with the verses.
		r := tp("lit.arise.refrain")
		verses := numbered(f.Triodion, "lit.arise.verse.")
		if r == "" || len(verses) == 0 {
			return nil, fmt.Errorf("Triodion great_sat: no «Воскресни, Боже»")
		}
		items := []SlotItem{reader(r), choir(r)}
		for _, v := range verses {
			items = append(items, reader(v), choir(r))
		}
		return items, nil
	case "gs_lit_gospel":
		g := "lect.great_sat.lit.gospel"
		return []SlotItem{litanist(g + ".announce"), choir("sl.lit.glory_to_thee_o_lord"), priest("lit.let_us_attend"), litanist(g)}, nil
	case "gs_cherubic":
		// «Да молчит» up to «в снедь верным» before the great entrance, from
		// «Предходят же Сему» after it.
		if err := need("lit.cherubic.1", "lit.cherubic.2"); err != nil {
			return nil, err
		}
		if sel.Part == "after_entrance" {
			return []SlotItem{choir(tp("lit.cherubic.2"))}, nil
		}
		return []SlotItem{choir(tp("lit.cherubic.1"))}, nil
	case "gs_truly_meet": // «за Достойно, Не рыдай Мене, Мати»
		if err := need("canon.ode.9.irmos"); err != nil {
			return nil, err
		}
		return []SlotItem{choir(tp("canon.ode.9.irmos"))}, nil
	case "gs_kinonik":
		if err := need("lit.kinonik"); err != nil {
			return nil, err
		}
		return []SlotItem{choir(tp("lit.kinonik")), choir("common.alleluia.thrice")}, nil
	}
	return nil, fmt.Errorf("unknown Great Saturday selector %q", sel.From)
}
