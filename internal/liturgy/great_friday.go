package liturgy

import (
	"fmt"
	"strconv"
	"strings"
)

// Great Friday (Триодь постная, pt_vel.hip; Типикон, гл. 49, «во святый и
// великий пяток»; tp.great_fri.*, rh.great_fri.*, lect.great_fri.*,
// orthlib.ImportGreatFriday).
//
// Matins of the Holy Passion (the Twelve Gospels, sung on Thursday
// evening): the beginning as on Thursday of the 5th week, the hexapsalm, the
// great litany; «Аллилуиа» in the 8th tone, the troparion «Егда славнии
// ученицы» thrice; the small litany; the Gospels (each with «И о
// сподобитися» and «Слава долготерпению Твоему, Господи»), the 15 antiphons,
// after every third the small litany (before the 8th Gospel only), the
// sessional hymn and a Gospel; the beatitudes with troparia (tone 4), the
// prokeimenon, the 7th Gospel, Psalm 50, the 8th; St Cosmas's three-ode
// canon (odes 5, 8, 9; the irmos twice, the katavasia the irmos), after the
// 5th the litany, the kontakion and the ikos; the exapostilarion thrice, the
// 9th Gospel; the praises with stichera on 4, the 10th Gospel; the doxology
// read, the litany, the 11th Gospel; the aposticha, the 12th Gospel; «Благо
// есть», the Trisagion, the troparion «Искупил ны еси», the augmented
// litany, the dismissal «Иже оплевания, и биения…». The 1st hour apart.
//
// The Royal Hours: the rules of the Nativity's and the Theophany's
// (royalHoursSlot, rh.great_fri), the typika after the 9th hour.
//
// Vespers (the 10th hour of the day): Psalm 103, the great litany, no
// kathisma; «Господи, воззвах» on 6, the entrance with the Gospel, the
// prokeimenon; Ex 33:11–23, the prokeimenon, Job 42:12–17, Is 52:13–54:1;
// the prokeimenon, 1 Cor 1:18–2:2, the alleluia, the composite Gospel (Mt
// 27:1–38, Lk 23:39–43, Mt 27:39–54, Jn 19:31–37, Mt 27:55–61); the
// litanies, «Сподоби, Господи»; the aposticha; «Ныне отпущаеши», the
// Trisagion, the troparia «Благообразный Иосиф», «Мироносицам женам»; the
// dismissal «Иже нас ради человеков… вольное погребение».
func greatFridaySlot(sel SlotSelector, f Facts, service string) ([]SlotItem, error) {
	if f.TriodionDay != "great_fri" || len(f.Triodion) == 0 {
		return nil, fmt.Errorf("not Great Friday (%q)", f.TriodionDay)
	}
	tp := func(k string) string { return f.Triodion[k] }
	need := func(ks ...string) error {
		for _, k := range ks {
			if tp(k) == "" {
				return fmt.Errorf("Triodion great_fri: no %s in the corpus", k)
			}
		}
		return nil
	}
	// glory: «Слава» X, «И ныне» Y (or «Слава, и ныне» when there is no Y).
	glory := func(items []SlotItem, g, n string) ([]SlotItem, error) {
		if n == "" {
			if err := need(g); err != nil {
				return nil, err
			}
			return append(items, reader("common.glory_now"), choir(tp(g))), nil
		}
		if err := need(g, n); err != nil {
			return nil, err
		}
		return append(items, reader("common.glory"), choir(tp(g)), reader("common.and_now"), choir(tp(n))), nil
	}
	switch sel.From {
	// --- Matins ---
	case "gf_alleluia":
		items := []SlotItem{litanist("lit.alleluia.tone.8")}
		for v := 1; v <= 4; v++ {
			items = append(items, litanist(fmt.Sprintf("ch.matins.alleluia.verse.%d", v)), choir("common.alleluia.thrice"))
		}
		return items, nil
	case "gf_gospel":
		n, err := strconv.Atoi(sel.Part)
		if err != nil || n < 1 || n > 12 {
			return nil, fmt.Errorf("Great Friday: the Gospel %q", sel.Part)
		}
		g := fmt.Sprintf("lect.great_fri.matins.gospel.%d", n)
		// «Слава страстем Твоим, Господи» before the Gospel: the custom
		// (Богослужебные указания; not in the Typikon); after it «Слава
		// долготерпению Твоему, Господи» (the Typikon).
		return []SlotItem{litanist(g + ".announce"), choir("common.glory_to_thy_passion"), litanist("lit.let_us_attend"),
			priest(g), choir("common.glory_to_thy_longsuffering")}, nil
	case "gf_antiphons":
		var a, b int
		if _, err := fmt.Sscanf(sel.Section, "%d-%d", &a, &b); err != nil {
			return nil, fmt.Errorf("Great Friday: the antiphons %q", sel.Section)
		}
		var items []SlotItem
		for n := a; n <= b; n++ {
			tr := numbered(f.Triodion, fmt.Sprintf("antiphon.%d.troparion.", n))
			th := tp(fmt.Sprintf("antiphon.%d.theotokion", n))
			if len(tr) == 0 || th == "" {
				return nil, fmt.Errorf("Triodion great_fri: incomplete antiphon %d", n)
			}
			for _, t := range tr { // «повторяюще вся тропари»
				items = append(items, SlotItem{Ref: t, Repeat: 2, Performer: Choir})
			}
			items = append(items, reader("common.glory"), choir(th), reader("common.and_now"), choir(th))
		}
		return items, nil
	case "gf_sedalen":
		s := tp("matins.sedalen." + sel.Part)
		if s == "" {
			return nil, fmt.Errorf("Triodion great_fri: no sessional hymn %s", sel.Part)
		}
		// «Слава: конец, И ныне: паки весь» (the Typikon; the Богослужебные
		// указания: after every sessional hymn). The end is not a unit of its
		// own: the whole at «Слава» too.
		return []SlotItem{choir(s), reader("common.glory"), choir(s), reader("common.and_now"), choir(s)}, nil
	case "gf_beatitudes":
		tr := numbered(f.Triodion, "beatitudes.troparion.")
		if len(tr) != 7 {
			return nil, fmt.Errorf("Triodion great_fri: %d troparia on the beatitudes, want 7", len(tr))
		}
		var items []SlotItem
		for v := 0; v <= 3; v++ {
			items = append(items, choir(fmt.Sprintf("ch.typika.beatitudes.%d", v)))
		}
		for i, t := range tr { // on 8: the troparia after the verses 4–10
			items = append(items, choir(fmt.Sprintf("ch.typika.beatitudes.%d", 4+i)), choir(t))
		}
		return glory(items, "beatitudes.glory", "beatitudes.now")
	case "gf_prokeimenon":
		return gtProkeimenon(f, "matins.prokeimenon", 4)
	case "gf_canon":
		// «Ирмосы по дважды, тропари на 12» with the refrain «Слава Тебе, Боже
		// наш, слава Тебе» (the biblical odes are not said); the katavasia the
		// irmos.
		o := sel.Section
		b := "canon.ode." + o + "."
		ir, tr := tp(b+"irmos"), numbered(f.Triodion, b+"troparion.")
		if ir == "" || len(tr) == 0 {
			return nil, fmt.Errorf("Triodion great_fri: incomplete ode %s", o)
		}
		items := []SlotItem{reader("ch.canon.ode." + o), {Ref: ir, Repeat: 2, Performer: Choir}}
		for _, t := range tr {
			items = append(items, reader("common.glory_to_thee_our_god"), choir(t))
		}
		return append(items, reader("ch.canon.katavasia"), choir(ir)), nil
	case "gf_kontakion":
		if err := need("kontakion", "ikos"); err != nil {
			return nil, err
		}
		return []SlotItem{reader(tp("kontakion")), reader(tp("ikos"))}, nil
	case "gf_exapostilaria":
		if err := need("matins.exapostilarion"); err != nil {
			return nil, err
		}
		e := tp("matins.exapostilarion") // «Слава» and «И ныне» the same
		return []SlotItem{choir(e), reader("common.glory"), choir(e), reader("common.and_now"), choir(e)}, nil
	case "gf_praises":
		st := numbered(f.Triodion, "matins.praises.sticheron.")
		if len(st) != 3 {
			return nil, fmt.Errorf("Triodion great_fri: %d praises stichera, want 3", len(st))
		}
		st = append([]string{st[0]}, st...) // «три, повторяюще первый»: on 4
		start := len(praisesVerses) - len(st)
		var items []SlotItem
		for i := 2; i < start; i++ {
			items = append(items, reader(praisesVerses[i]))
		}
		for i, v := range praisesVerses[start:] {
			items = append(items, reader(v), choir(st[i]))
		}
		return glory(items, "matins.praises.glory", "matins.praises.now")
	case "gf_aposticha", "gf_vespers_aposticha":
		pfx := map[string]string{"gf_aposticha": "matins.aposticha.", "gf_vespers_aposticha": "vespers.aposticha."}[sel.From]
		st := numbered(f.Triodion, pfx+"sticheron.")
		if len(st) != 4 {
			return nil, fmt.Errorf("Triodion great_fri: %d stichera %s, want 4", len(st), strings.TrimSuffix(pfx, "."))
		}
		var items []SlotItem
		for i, s := range st {
			if i > 0 {
				v := tp(fmt.Sprintf("%sverse.%d", pfx, i+1))
				if v == "" {
					return nil, fmt.Errorf("Triodion great_fri: no verse before %ssticheron.%d", pfx, i+1)
				}
				items = append(items, reader(v))
			}
			items = append(items, choir(s))
		}
		if sel.From == "gf_vespers_aposticha" {
			return glory(items, "vespers.aposticha.glory_now", "")
		}
		return glory(items, "matins.aposticha.glory", "matins.aposticha.now")
	case "gf_end_troparion":
		if err := need("matins.troparion"); err != nil {
			return nil, err
		}
		return []SlotItem{choir(tp("matins.troparion"))}, nil

	// --- Vespers ---
	case "gf_lic":
		st := numbered(f.Triodion, "vespers.lic.sticheron.")
		if len(st) != 6 {
			return nil, fmt.Errorf("Triodion great_fri: %d stichera at «Господи, воззвах», want 6", len(st))
		}
		var items []SlotItem
		for i, s := range st { // on 6
			items = append(items, reader(fmt.Sprintf("ch.vespers.lic.verse.%d", 25+i)), choir(s))
		}
		return glory(items, "vespers.lic.glory", "vespers.lic.now")
	case "gf_vespers_prokeimenon":
		return gtProkeimenon(f, "vespers.prokeimenon.1", 4)
	case "gf_vespers_readings":
		var items []SlotItem
		for n := 1; n <= 3; n++ {
			k := fmt.Sprintf("vespers.paremia.%d", n)
			if err := need(k, k+".title"); err != nil {
				return nil, err
			}
			items = append(items, litanist("lit.wisdom"), reader(tp(k+".title")), litanist("lit.let_us_attend"), reader(tp(k)))
			if n == 1 { // the second prokeimenon between Exodus and Job
				p, err := gtProkeimenon(f, "vespers.prokeimenon.2", 4)
				if err != nil {
					return nil, err
				}
				items = append(items, litanist("lit.let_us_attend"))
				items = append(items, p...)
			}
		}
		return items, nil
	case "gf_apostle_prokeimenon":
		return gtProkeimenon(f, "vespers.apostle.prokeimenon", 6)
	case "gf_apostle":
		a := "lect.great_fri.vespers.apostle"
		return []SlotItem{litanist("lit.wisdom"), reader(a + ".announce"), litanist("lit.let_us_attend"), reader(a)}, nil
	case "gf_alleluia_vespers":
		var items []SlotItem
		for n := 1; ; n++ {
			v := tp(fmt.Sprintf("vespers.alleluia.verse.%d", n))
			if v == "" {
				break
			}
			if n == 1 {
				tone := f.Tones[v]
				if tone == 0 {
					tone = 1
				}
				items = append(items, reader(fmt.Sprintf("lit.alleluia.tone.%d", tone)), choir("common.alleluia.thrice"))
			}
			items = append(items, reader(v), choir("common.alleluia.thrice"))
		}
		if len(items) == 0 {
			return nil, fmt.Errorf("Triodion great_fri: no alleluia verses")
		}
		return items, nil
	case "gf_vespers_gospel":
		g := "lect.great_fri.vespers.gospel"
		return []SlotItem{litanist(g + ".announce"), choir("sl.lit.glory_to_thee_o_lord"), litanist("lit.let_us_attend"),
			priest(g), choir("sl.lit.glory_to_thee_o_lord")}, nil
	case "gf_vespers_troparia":
		if err := need("vespers.troparion.1", "vespers.troparion.2"); err != nil {
			return nil, err
		}
		return []SlotItem{choir(tp("vespers.troparion.1")), reader("common.glory_now"), choir(tp("vespers.troparion.2"))}, nil
	}
	return nil, fmt.Errorf("unknown Great Friday selector %q", sel.From)
}
