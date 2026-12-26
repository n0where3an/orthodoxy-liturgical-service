package liturgy

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

// The matins of the parental Saturdays: the meatfare Saturday and the 2nd,
// 3rd and 4th Saturdays of Great Lent (Триодь постная; Типикон, гл. 49 —
// «сице убо бывает служба за упокой, в три субботы стаго и великаго
// поста»). Matins with «Аллилуиа» for the departed:
//
//   - instead of «Бог Господь» Alleluia (the meatfare Saturday in the 8th
//     tone, the Lenten ones in the 2nd) with the verses «Блажени, яже
//     избрал», «И память их», «Души их во благих водворятся»; the troparia:
//     «Глубиною мудрости» twice, «Слава, и ныне» «Тебе и стену» (meatfare);
//     «Апостоли, мученицы» twice, «Слава» «Помяни, Господи», «И ныне» «Мати
//     святая» (Lent);
//   - kathisma 16, the martyrs' sessional hymns of the Octoechos with the
//     departed one and the theotokion; «Непорочны» (kathisma 17) in two
//     stases with the refrain «Благословен еси, Господи», the litany for the
//     departed after the first; then «Благословен еси, Господи» with «Святых
//     лик» («тропари мертвых», the meatfare Saturday's), «Аллилуиа» thrice,
//     the litany for the departed with «Боже духов», the sessional hymn
//     «Покой, Спасе наш», «Слава, и ныне» «От Девы возсиявый»;
//   - Psalm 50 and the canon: the meatfare Saturday the church's (the
//     Theotokos's) on 6 and the Triodion's on 8, its 2nd ode sung too, its
//     katavasia; the Lenten Saturdays the Menaion's with its irmos on 6 and
//     the church's on 4, from the 6th ode with the Triodion's four-ode canon
//     (as the Lenten weekdays' triodes); after the 3rd ode the Triodion's
//     sessional hymn (meatfare) or the Menaion's, after the 6th «Со святыми
//     упокой» and «Сам един еси»;
//   - the exapostilaria: «Живыми и мертвыми», «Слава» «Упокой рабы Твоя», «И
//     ныне» «Марие Богоневесто» (meatfare); «Небо звездами», «Слава» «Живыми
//     и мертвыми», «И ныне» «Сладость ангелов» (Lent, «писаны в субботу
//     вторую»);
//   - the praises on 4: the Triodion's (meatfare) or the Octoechos's
//     martyrs' (Lent), «Слава» the departed idiomelon, «И ныне» the
//     theotokion; the doxology read; the aposticha: the Octoechos's
//     Theophanes's for the departed, «Слава» the Triodion's (meatfare) and
//     its theotokion, else «Слава, и ныне» the Octoechos's theotokion;
//   - «Благо есть», the Trisagion, the troparia of «Аллилуиа» once; the
//     augmented litany, the dismissal (the first hour).
//
// The 3rd and 4th Saturdays refer to the 2nd («о сих всех указася в
// мимошедшую субботу»), the Lenten evlogitaria and ikos to the meatfare
// Saturday's: their units are taken from there.

// The same order is sung on a Saturday of the ordinary year with «Аллилуиа»
// (Типикон, гл. 13: «аще прилучится, и изволит настоятель в субботу пети
// Аллилуиа»): a saint without a troparion of their own and without a sign,
// and the Saturday of St Demetrius. Its differences: the troparia of the
// Lenten Saturdays; after kathisma 16 the small litany and alleluiaSedalny;
// the canon the Menaion's with its irmos and the Octoechos's first
// (matinsCanon); after the 3rd ode the saint's kontakion (their own) and
// sessional hymn; after the 6th the litany for the departed; the
// exapostilarion of the Octoechos.

// parentalSaturdays: the Triodion days whose matins is the parental order.
var parentalSaturdays = map[string]bool{"sat_meatfare": true, "sat_lent2": true, "sat_lent3": true, "sat_lent4": true}

func parentalMatinsSlot(sel SlotSelector, f Facts) ([]SlotItem, error) {
	// A Saturday with «Аллилуиа» of the ordinary year.
	ordinary := f.TriodionDay == "" && f.Day.Weekday == time.Saturday
	if !ordinary && (!parentalSaturdays[f.TriodionDay] || len(f.Triodion) == 0) {
		return nil, fmt.Errorf("no parental Saturday of the Triodion (%q)", f.TriodionDay)
	}
	meat := f.TriodionDay == "sat_meatfare"
	tp := func(k string) string { return f.Triodion[k] }
	// The units the Lenten Saturdays share: the 2nd's and the meatfare's.
	lent2 := func(k string) string { return "tp.sat_lent2." + k }
	meatfare := func(k string) string { return "tp.sat_meatfare." + k }
	own := func(k string, shared func(string) string) string {
		if id := tp(k); id != "" {
			return id
		}
		return shared(k)
	}
	switch sel.From {
	case "pm_alleluia":
		tone := 2
		if meat {
			tone = 8
		}
		items := []SlotItem{litanist(fmt.Sprintf("lit.alleluia.tone.%d", tone))}
		for _, v := range []string{"lit.alleluia.verse.1", "lit.alleluia.verse.2", "lit.prokeimenon"} {
			items = append(items, litanist(meatfare(v)), choir("common.alleluia.thrice"))
		}
		return items, nil
	case "pm_troparia", "pm_end_troparia":
		repeat := 2
		if sel.From == "pm_end_troparia" {
			repeat = 0
		}
		if meat {
			return []SlotItem{{Ref: tp("troparion"), Repeat: repeat, Performer: Choir},
				reader("common.glory_now"), choir(tp("theotokion"))}, nil
		}
		return []SlotItem{{Ref: lent2("matins.troparion"), Repeat: repeat, Performer: Choir},
			reader("common.glory"), choir(lent2("matins.troparion.glory")),
			reader("common.and_now"), choir(lent2("matins.troparion.theotokion"))}, nil
	case "pm_sedalny":
		// «Седальны мученичны октоиха три, и мертвен, и богородичен».
		if ordinary {
			return alleluiaSedalny(f)
		}
		return octoechosSedalny(f, "matins.sedalen.1")
	case "pm_evlogitaria":
		refrain := meatfare("matins.evlogitaria.refrain")
		var items []SlotItem
		for n := 1; n <= 6; n++ {
			items = append(items, choir(refrain), choir(meatfare(fmt.Sprintf("matins.evlogitaria.%d", n))))
		}
		return append(items,
			reader("common.glory"), choir(meatfare("matins.evlogitaria.glory")),
			reader("common.and_now"), choir(meatfare("matins.evlogitaria.theotokion")),
			SlotItem{Ref: "common.alleluia_glory_to_thee", Repeat: 3, Performer: Choir}), nil
	case "pm_departed_sedalen":
		return []SlotItem{choir(own("matins.departed.sedalen", lent2)),
			reader("common.glory_now"), choir(own("matins.departed.sedalen.theotokion", lent2))}, nil
	case "pm_canon":
		if ordinary {
			return matinsCanonOrder(f, sel.Section, true)
		}
		if meat {
			return meatfareCanon(f, sel.Section)
		}
		return lentParentalCanon(f, sel.Section)
	case "pm_sedalen":
		if meat { // the Triodion's after the 3rd ode, and its theotokion
			s, th := tp("matins.sedalen.1"), tp("matins.sedalen.2")
			if s == "" || th == "" {
				return nil, fmt.Errorf("%s: no sessional hymn after the 3rd ode", f.TriodionDay)
			}
			return []SlotItem{choir(s), reader("common.glory_now"), choir(th)}, nil
		}
		var items []SlotItem
		if ordinary {
			// «По г-й песни… кондак, и седален минеи»: the saint's own.
			if k := firstMain(f, "kontakion"); k != "" && !f.fromGeneralMenaion(k) {
				items = append(items, reader(k))
				if ikos := firstMain(f, "matins.ikos"); ikos != "" {
					items = append(items, reader(ikos))
				}
			}
		}
		if len(mainMenaion(f, "matins.sedalen")) == 0 {
			return items, nil
		}
		sed, err := matinsMenaionSedalen(f)
		return append(items, sed...), err
	case "pm_kontakion":
		// «Кондак: Со святыми упокой: икос: Сам един еси безсмертный» — the
		// Lenten Saturdays cite them; the meatfare Saturday prints them.
		return []SlotItem{reader(meatfare("kontakion")), reader(meatfare("ikos"))}, nil
	case "pm_exapostilaria":
		if meat {
			return []SlotItem{choir(tp("matins.exapostilarion.1")),
				reader("common.glory"), choir(tp("matins.exapostilarion.3")),
				reader("common.and_now"), choir(tp("matins.exapostilarion.theotokion"))}, nil
		}
		if ordinary { // «по ф-й песни светилен октоиха»
			return []SlotItem{choir("oc.exapostilarion.sat"), reader("common.glory_now"), choir("oc.exapostilarion.sat.theotokion")}, nil
		}
		return []SlotItem{choir(lent2("matins.exapostilarion.1")),
			reader("common.glory"), choir(lent2("matins.exapostilarion.2")),
			reader("common.and_now"), choir(lent2("matins.exapostilarion.theotokion"))}, nil
	case "pm_praises":
		var st []string
		var glory, now string
		if meat {
			for n := 1; tp(fmt.Sprintf("matins.praises.sticheron.%d", n)) != ""; n++ {
				st = append(st, tp(fmt.Sprintf("matins.praises.sticheron.%d", n)))
			}
			glory, now = tp("matins.praises.glory"), tp("matins.praises.theotokion")
		} else {
			// «На хвалитех мученичны гласа. Слава, самогласен за упокой. И
			// ныне, богородичен».
			st = f.Octoechos["matins.praises.sticheron"]
			glory, now = first(f.Octoechos, "matins.praises.departed"), first(f.Octoechos, "matins.praises.theotokion")
		}
		if len(st) == 0 || glory == "" || now == "" {
			return nil, fmt.Errorf("%s: incomplete praises (tone %d)", f.TriodionDay, f.Day.Tone)
		}
		return praisesOnFour(f, st, glory, now), nil
	case "pm_aposticha":
		st := f.Octoechos["matins.aposticha.sticheron"]
		if len(st) < 3 {
			return nil, fmt.Errorf("Octoechos tone %d: %d stichera of the departed at the aposticha", f.Day.Tone, len(st))
		}
		verses := map[string]string{}
		for _, v := range f.Octoechos["matins.aposticha.verse"] {
			verses[v[strings.LastIndex(v, ".")+1:]] = v
		}
		items := []SlotItem{choir(st[0])}
		for i, s := range st[1:] {
			if v := verses[strconv.Itoa(i+2)]; v != "" {
				items = append(items, reader(v))
			}
			items = append(items, choir(s))
		}
		if meat {
			g, th := tp("matins.aposticha.glory"), tp("matins.aposticha.theotokion")
			if g == "" || th == "" {
				return nil, fmt.Errorf("%s: no «Слава» of the aposticha", f.TriodionDay)
			}
			return append(items, reader("common.glory"), choir(g), reader("common.and_now"), choir(th)), nil
		}
		th := first(f.Octoechos, "matins.aposticha.theotokion")
		if th == "" {
			return nil, fmt.Errorf("Octoechos tone %d: no theotokion of the aposticha", f.Day.Tone)
		}
		return append(items, reader("common.glory_now"), choir(th)), nil
	}
	return nil, fmt.Errorf("unknown parental matins selector %q", sel.From)
}

// alleluiaSedalny: the sessional hymns after kathisma 16 with «Аллилуиа»
// (Типикон, гл. 13): the martyrs' of the Octoechos, the 2nd and the 3rd
// («первый оставляется»), with «Дивен Бог» the 4th («а богородичен а-й
// оставляется»), with «Блажени, яже избрал» the departed one, «Слава, и
// ныне» the second theotokion.
func alleluiaSedalny(f Facts) ([]SlotItem, error) {
	hymns := f.Octoechos["matins.sedalen.1"]
	if len(hymns) < 2 {
		return nil, fmt.Errorf("Octoechos tone %d: %d martyrs' sessional hymns after kathisma 16", f.Day.Tone, len(hymns))
	}
	rest, err := octoechosSedalny(f, "matins.sedalen.2")
	return append([]SlotItem{choir(hymns[1])}, rest...), err
}

// octoechosSedalny: the Octoechos's sessional hymns of part p with their
// verses (p.verse.<N> before the N-th), «Слава, и ныне» the theotokion.
func octoechosSedalny(f Facts, p string) ([]SlotItem, error) {
	hymns := f.Octoechos[p]
	if len(hymns) == 0 {
		return nil, fmt.Errorf("Octoechos tone %d: no %s", f.Day.Tone, p)
	}
	verses := map[string]string{}
	for _, v := range f.Octoechos[p+".verse"] {
		verses[v[strings.LastIndex(v, ".")+1:]] = v
	}
	var items []SlotItem
	for i, h := range hymns {
		if v := verses[strconv.Itoa(i+1)]; v != "" && i > 0 {
			items = append(items, reader(v))
		}
		items = append(items, choir(h))
	}
	if th := first(f.Octoechos, p+".theotokion"); th != "" {
		items = append(items, reader("common.glory_now"), choir(th))
	}
	return items, nil
}

// praisesOnFour: the praises with stichera on 4 — the verses of Psalms 149
// and 150 read up to them, the first sticheron twice where there are three.
func praisesOnFour(f Facts, st []string, glory, now string) []SlotItem {
	seq := st
	if len(st) < 4 {
		seq = append([]string{st[0]}, st...)
	}
	const places = 4
	start := len(praisesVerses) - places
	var items []SlotItem
	for i := 2; i < start; i++ {
		items = append(items, reader(praisesVerses[i]))
	}
	for i, v := range praisesVerses[start:] {
		items = append(items, reader(v), choir(seq[i%len(seq)]))
	}
	return append(items, reader("common.glory"), choir(glory), reader("common.and_now"), choir(now))
}

// meatfareCanon: the church's (the Theotokos's) canon on 6 and the
// Triodion's on 8 (the Triodion read as the day's Menaion), the 2nd ode the
// Triodion's alone; the katavasia the Triodion's.
func meatfareCanon(f Facts, section string) ([]SlotItem, error) {
	odes, err := parseOdes(section)
	if err != nil {
		return nil, err
	}
	// parseOdes leaves the 2nd ode out; here it is sung.
	if len(odes) > 0 && odes[0] == 1 && strings.Contains(section, "1-") {
		odes = append([]int{1, 2}, odes[1:]...)
	}
	v := triodionView(f)
	v.ForceTheotokosCanon = true
	v.Katavasia, v.KatavasiaFixed = map[int]string{}, true
	for o := 1; o <= 9; o++ {
		if k := f.Triodion[fmt.Sprintf("canon.ode.%d.katavasia", o)]; k != "" {
			v.Katavasia[o] = k
		}
	}
	var items []SlotItem
	for _, o := range odes {
		if o != 2 {
			it, err := theotokosCanon(v, []int{o})
			if err != nil {
				return nil, err
			}
			items = append(items, it...)
			continue
		}
		// «Поет же ся и вторая песнь» — the Triodion's.
		base := "canon.ode.2."
		if f.Triodion[base+"troparion.1"] == "" {
			continue
		}
		items = append(items, reader("ch.canon.ode.2"))
		if irm := f.Triodion[base+"irmos"]; irm != "" {
			items = append(items, choir(irm))
		}
		for _, id := range numbered(f.Triodion, base+"troparion.") {
			items = append(items, choir(id))
		}
		if g := f.Triodion[base+"glory"]; g != "" {
			items = append(items, reader("common.glory"), choir(g))
		}
		if th := f.Triodion[base+"theotokion"]; th != "" {
			items = append(items, reader("common.and_now"), choir(th))
		}
		if k := f.Triodion[base+"katavasia"]; k != "" {
			items = append(items, reader("ch.canon.katavasia"), choir(k))
		}
	}
	return items, nil
}

// numbered: the ids of keys prefix<N> in the order of N.
func numbered(m map[string]string, prefix string) []string {
	type kv struct {
		n  int
		id string
	}
	var out []kv
	for k, id := range m {
		if n, err := strconv.Atoi(strings.TrimPrefix(k, prefix)); err == nil && strings.HasPrefix(k, prefix) {
			out = append(out, kv{n, id})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].n < out[j].n })
	ids := make([]string, len(out))
	for i, x := range out {
		ids[i] = x.id
	}
	return ids
}

// lentParentalCanon: the odes 1–5: the Menaion's canon with its irmos, then
// the church's (the Theotokos's of the past Sunday) without its irmos — a
// church of the Lord or the Theotokos has its canon first, with its irmos
// (гл. 49) —, after the 3rd ode the irmos as katavasia; the odes 6–9: the Menaion's
// with the Triodion's four-ode canon, as the triodes of a Lenten weekday.
func lentParentalCanon(f Facts, section string) ([]SlotItem, error) {
	odes, err := parseOdes(section)
	if err != nil {
		return nil, err
	}
	// The four-ode canon (canon.ode.<O>.troparion.<K>) in the triodes' form
	// (canon.1.ode.<O>.<K>.troparion) for lentenCanon.
	tf := f
	tf.Triodion = map[string]string{}
	for k, id := range f.Triodion {
		parts := strings.Split(k, ".")
		if len(parts) < 4 || parts[0] != "canon" || parts[1] != "ode" {
			continue
		}
		base := "canon.1.ode." + parts[2] + "."
		switch parts[3] {
		case "irmos", "katavasia":
			tf.Triodion[base+parts[3]] = id
		case "troparion":
			if len(parts) == 5 {
				tf.Triodion[base+parts[4]+".troparion"] = id
			}
		case "glory":
			tf.Triodion[base+"98.triadikon"] = id
		case "theotokion":
			tf.Triodion[base+"99.theotokion"] = id
		}
	}
	var items []SlotItem
	for _, o := range odes {
		if o == 2 {
			continue
		}
		if o >= 6 {
			it, err := lentenCanon(tf, strconv.Itoa(o))
			if err != nil {
				return nil, err
			}
			items = append(items, it...)
			continue
		}
		base := fmt.Sprintf("matins.canon.1.ode.%d", o)
		irmos := firstMain(f, base+".irmos")
		trop := mainMenaion(f, base+".troparion")
		if len(trop) == 0 {
			return nil, fmt.Errorf("no Menaion canon for %02d.%02d in the corpus", int(f.Day.Menaion.Month), f.Day.Menaion.Day)
		}
		// The church's canon (else the Theotokos's of Sunday matins).
		chIrmos, church, chTheotokion, err := f.churchOde(o)
		if err != nil {
			return nil, err
		}
		if f.templeForTheotokos() && chTheotokion != "" {
			church = append(append([]string{}, church...), chTheotokion)
		}
		day := trop
		if f.templeForTheotokos() && f.templeOde(o) && f.Temple.lordOrTheotokos() {
			day = append(append([]string{}, church...), trop...)
			church, irmos = nil, chIrmos
		}
		var ode []SlotItem
		if irmos != "" {
			ode = append(ode, choir(irmos))
		}
		for _, t := range append(append([]string{}, day...), church...) {
			ode = append(ode, choir(t))
		}
		if len(f.OdeVerses) > 0 {
			ode = withOdeVerses(f, "lent", o, ode)
		}
		items = append(items, reader(fmt.Sprintf("ch.canon.ode.%d", o)))
		items = append(items, ode...)
		if o == 3 && irmos != "" {
			items = append(items, reader("ch.canon.katavasia"), choir(irmos))
		}
	}
	return items, nil
}
