package liturgy

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// The weekday matins of Great Lent, with «Аллилуиа» (Типикон, гл. 49, the
// Monday of the 1st week, «сице да бывает утреня … во всю святую
// четыредесятницу»; the Chasoslov):
//
//   - instead of «Бог Господь» Alleluia in the tone of the week with the
//     verses of Isaiah 26, then the Trinity hymns of the tone (the first with
//     the day's ending: «предстательствы безплотных Твоих…»);
//   - three kathismata (the Lenten Psalter: rules matins.kathisma_*.lent);
//     after the 1st the Octoechos's sessional hymns, after the 2nd and 3rd
//     the Triodion's, each «Слава, тойже», «И ныне» its theotokion;
//   - «осмогласник не поется»: the canon of the Menaion with its irmos and
//     the triodes of the Triodion in their odes, the biblical odes read
//     (-typikon) on 14; after an ode with a triode its irmos (the katavasia),
//     after the 3rd and 6th without one the Menaion's irmos; after the 3rd ode
//     the Menaion's sessional hymn once, after the 6th its kontakion;
//   - after the 9th «Достойно есть», the photagogikon of the tone thrice;
//   - the praises read, the doxology read; the aposticha: the Triodion's
//     idiomelon twice («Исполнихомся заутра», «И буди светлость»), the
//     martyricon, «Слава, и ныне» the theotokion;
//   - «Благо есть», the Trisagion, «В храме стояще славы Твоея», «Господи,
//     помилуй» 40, «Честнейшую», «Сый благословен», «Царю Небесный», the
//     prayer of St Ephrem; the first hour.

// reLentWeekday: the Lenten weekdays' Triodion ids (w<week>_<day>).
var reLentWeekday = regexp.MustCompile(`^w[1-6]_(mon|tue|wed|thu|fri)$`)

// lentWeekday: the id of a weekday of the six weeks of Great Lent (Clean
// Monday is Pascha − 48), "" otherwise.
func lentWeekday(offset int) string {
	d := offset + 48
	if d < 0 || d >= 42 || d%7 > 4 {
		return ""
	}
	return fmt.Sprintf("w%d_%s", d/7+1, []string{"mon", "tue", "wed", "thu", "fri"}[d%7])
}

var weekdayIDs = map[time.Weekday]string{time.Monday: "mon", time.Tuesday: "tue", time.Wednesday: "wed",
	time.Thursday: "thu", time.Friday: "fri"}

func lentenMatinsSlot(sel SlotSelector, f Facts) ([]SlotItem, error) {
	if !reLentWeekday.MatchString(f.TriodionDay) || len(f.Triodion) == 0 {
		return nil, fmt.Errorf("no Lenten Triodion for %q", f.TriodionDay)
	}
	dow, tone := weekdayIDs[f.Day.Weekday], f.Day.Tone
	tp := func(k string) string { return f.Triodion[k] }
	switch sel.From {
	case "lm_alleluia":
		return matinsAlleluia(tone), nil
	case "lm_troparia":
		return []SlotItem{choir(fmt.Sprintf("oc.%d.trinity.1.%s", tone, dow)),
			reader("common.glory"), choir(fmt.Sprintf("oc.%d.trinity.glory", tone)),
			reader("common.and_now"), choir(fmt.Sprintf("oc.%d.trinity.now", tone))}, nil
	case "lm_sedalny":
		if sel.Section == "1" {
			return matinsSedalny(f, 1)
		}
		if f.TriodionDay == "w5_thu" && tp("great.sedalen.1") != "" {
			return w5ThuSedalny(f, sel.Section)
		}
		k := "matins.sedalen.k" + sel.Section
		var items []SlotItem
		for n := 1; tp(fmt.Sprintf("%s.%d", k, n)) != ""; n++ {
			items = append(items, choir(tp(fmt.Sprintf("%s.%d", k, n))))
		}
		if len(items) == 0 {
			return nil, fmt.Errorf("%s: no sessional hymn after the kathisma %s", f.TriodionDay, sel.Section)
		}
		if g := tp(k + ".glory"); g != "" {
			items = append(items, reader("common.glory"), choir(g))
			if th := tp(k + ".theotokion"); th != "" {
				items = append(items, reader("common.and_now"), choir(th))
			}
		} else if th := tp(k + ".theotokion"); th != "" {
			items = append(items, reader("common.glory_now"), choir(th))
		}
		return items, nil
	case "lm_canon":
		return lentenCanon(f, sel.Section)
	case "lm_kontakion":
		if crossCanon(f) { // the Cross's
			return []SlotItem{reader(tp("cross.kontakion")), reader(tp("cross.ikos"))}, nil
		}
		// «Аще же имать святый кондак, глаголем его зде».
		k := firstMain(f, "kontakion")
		if k == "" {
			return nil, nil
		}
		items := []SlotItem{reader(k)}
		if ik := firstMain(f, "matins.ikos"); ik != "" {
			items = append(items, reader(ik))
		}
		return items, nil
	case "lm_exapostilaria":
		items := []SlotItem{{Ref: fmt.Sprintf("oc.%d.photagogikon.%s", tone, dow), Performer: Choir, Repeat: 3}}
		// The Annunciation's leave-taking: «свети́лен тро́ичен» alone.
		if ex := tp("matins.exapostilarion"); ex != "" && crossCanon(f) && !annLeaveCross(f) {
			// «Светилен гласа, и настоящий ексапостиларий» (the Cross week's
			// Wednesday): «Преполовением постов», «Слава, и ныне» its
			// theotokion.
			items = append(items, choir(ex))
			if th := tp("matins.exapostilarion.theotokion"); th != "" {
				items = append(items, reader("common.glory_now"), choir(th))
			}
		}
		return items, nil
	case "lm_sedalen":
		// After the 3rd ode the Triodion's sessional hymn (the Cross week).
		s := tp("matins.sedalen.ode3.1")
		if s == "" {
			return nil, fmt.Errorf("%s: no sessional hymn after the 3rd ode in the Triodion", f.TriodionDay)
		}
		items := []SlotItem{choir(s)}
		if g := tp("matins.sedalen.ode3.glory"); g != "" {
			items = append(items, reader("common.glory"), choir(g), reader("common.and_now"))
		} else {
			items = append(items, reader("common.glory_now"))
		}
		if n := tp("matins.sedalen.ode3.now"); n != "" {
			return append(items, choir(n)), nil
		}
		return items[:1], nil
	case "lm_leave_sedalen":
		// The Annunciation's leave-taking on the Cross week's Wednesday or
		// Friday: «По 3-й песни, кондак и икос праздника, и седален Триоди.
		// Слава, и ныне, праздника».
		s := tp("matins.sedalen.ode3.1")
		if s == "" || f.Feast == nil {
			return nil, fmt.Errorf("%s: no sessional hymn after the 3rd ode in the Triodion", f.TriodionDay)
		}
		return []SlotItem{reader(f.Feast.Kontakion), reader(annFeast + "matins.ikos.1"), choir(s),
			reader("common.glory_now"), choir(annFeast + "matins.sedalen.1")}, nil
	case "lm_leave_praises":
		// «На хвалитех стихиры Креста, на 4: писаны во вторник вечера на
		// Господи воззвах: Слава, и ныне, праздника». Tuesday evening's first
		// three were sung at the feast's vespers, the remaining three here;
		// on Friday Thursday evening's three (the Typikon gives no chapter
		// for it: as on Wednesday).
		var st []string
		switch f.TriodionDay {
		case "w4_wed":
			st = []string{"tp.w4_tue.vespers.lic.prosomoion.4", "tp.w4_tue.vespers.lic.prosomoion.5", "tp.w4_tue.vespers.lic.prosomoion.6"}
		case "w4_fri":
			st = []string{"tp.w4_thu.vespers.lic.prosomoion.1", "tp.w4_thu.vespers.lic.prosomoion.2", "tp.w4_thu.vespers.lic.prosomoion.3"}
		default:
			return nil, fmt.Errorf("%s: no stichera of the Cross for the praises", f.TriodionDay)
		}
		now := firstMain(f, "matins.praises.now")
		if now == "" {
			return nil, fmt.Errorf("Menaion 03.26: no «Слава, и ныне» at the praises")
		}
		return praisesOnFourGloryNow(st, now), nil
	case "lm_aposticha":
		id, mart, th := tp("matins.aposticha.idiomelon"), tp("matins.aposticha.martyricon"), tp("matins.aposticha.theotokion")
		if id == "" || mart == "" || th == "" {
			return nil, fmt.Errorf("%s: incomplete aposticha in the Triodion", f.TriodionDay)
		}
		items := []SlotItem{choir(id), reader("ch.matins.aposticha.verse.2"), choir(id),
			reader("ch.matins.aposticha.verse.3"), choir(mart)}
		if g := tp("matins.aposticha.glory"); g != "" { // «Слава» an idiomelon, «И ныне» the same
			return append(items, reader("common.glory"), choir(g), reader("common.and_now"), choir(th)), nil
		}
		return append(items, reader("common.glory_now"), choir(th)), nil
	case "lm_end_troparia":
		return []SlotItem{choir("ch.matins.in_the_temple")}, nil
	}
	return nil, fmt.Errorf("unknown Lenten matins selector %q", sel.From)
}

// w5ThuSedalny: the sessional hymns after the 2nd and 3rd kathismata on the
// 5th week's Thursday when the Great Canon has been moved to Tuesday (the
// Annunciation's leave-taking, Типикон, гл. 48, 25 марта: «отдание поем
// благовещения в четверток, на утрени с трипеснцем апостольским, якоже
// явленно есть в понедельник»: «по 2-й кафисме и по 3-й седален Триоди»).
// The Triodion has only the apostles' sessional hymns, printed after the
// Great Canon's 3rd ode: the first after the 2nd kathisma, the second after
// the 3rd, each with their theotokion.
func w5ThuSedalny(f Facts, section string) ([]SlotItem, error) {
	n := map[string]string{"2": "1", "3": "2"}[section]
	s, th := f.Triodion["great.sedalen."+n], f.Triodion["great.sedalen.3"]
	if n == "" || s == "" || th == "" {
		return nil, fmt.Errorf("w5_thu: no sessional hymn after the kathisma %s", section)
	}
	return []SlotItem{choir(s), reader("common.glory_now"), choir(th)}, nil
}

// annLeaveCross: the Annunciation's leave-taking (26 March) on the Cross
// week's Wednesday or Friday (Типикон, гл. 48, 25 марта: «Во вторник вечера…
// На утрени, канон праздника, со ирмосом на 6: и Креста на 4. А идеже
// трипеснец… праздника, со ирмосом на 4, и Креста на два. Трипеснец же поем
// по чину их на 8. Последи ирмос трипеснца»).
func annLeaveCross(f Facts) bool {
	return crossCanon(f) && f.Day.Menaion.Month == 3 && f.Day.Menaion.Day == 26
}

// praisesOnFourGloryNow: stichera on 4 at the praises (the first repeated),
// the verses of Psalms 149 and 150 read up to them, «Слава, и ныне» now.
func praisesOnFourGloryNow(st []string, now string) []SlotItem {
	seq := fill(st, 4)
	start := len(praisesVerses) - 4
	var items []SlotItem
	for i := 2; i < start; i++ {
		items = append(items, reader(praisesVerses[i]))
	}
	for i, v := range praisesVerses[start:] {
		items = append(items, reader(v), choir(seq[i]))
	}
	return append(items, reader("common.glory_now"), choir(now))
}

// crossCanon: the day has the Cross's canon (the Cross week's Wednesday and
// Friday, orthlib.ImportCrossWeekMatins).
func crossCanon(f Facts) bool { return f.Triodion["cross.ode.1.irmos"] != "" }

// lentPlace: a place of a triode in the book's order.
type lentPlace struct {
	n    int
	kind string // troparion | triadikon | theotokion | refrain
	id   string
}

// triode: the places of the Triodion's canon c in ode o
// (canon.<c>.ode.<o>.<n>.<kind>).
func triode(f Facts, c, o int) []lentPlace {
	prefix := fmt.Sprintf("canon.%d.ode.%d.", c, o)
	var out []lentPlace
	for k, id := range f.Triodion {
		ns, kind, ok := strings.Cut(strings.TrimPrefix(k, prefix), ".")
		if !strings.HasPrefix(k, prefix) || !ok {
			continue
		}
		n, err := strconv.Atoi(ns)
		if err != nil {
			continue
		}
		out = append(out, lentPlace{n, kind, id})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].n < out[j].n })
	return out
}

// lentenCanon: the odes of section ("1-3", "4-6", "7-8", "9"), the 2nd
// among them when the Triodion has it (Tuesday).
func lentenCanon(f Facts, section string) ([]SlotItem, error) {
	var odes []int
	for _, part := range strings.Split(section, ",") {
		a, b, rng := strings.Cut(strings.TrimSpace(part), "-")
		from, err := strconv.Atoi(a)
		if err != nil {
			return nil, fmt.Errorf("odes %q", section)
		}
		to := from
		if rng {
			if to, err = strconv.Atoi(b); err != nil {
				return nil, fmt.Errorf("odes %q", section)
			}
		}
		for o := from; o <= to; o++ {
			odes = append(odes, o)
		}
	}
	// The Cross week's Wednesday and Friday: the Cross's canon in the
	// Menaion's place («канон Креста со ирмосом на 6 и трипеснец по обычаю»;
	// the Menaion's at compline).
	cross := crossCanon(f)
	menCanons := 0
	for c := 1; c <= 3 && !cross; c++ {
		if firstMain(f, fmt.Sprintf("matins.canon.%d.ode.1.troparion", c)) != "" {
			menCanons = c
		}
	}
	if cross {
		menCanons = 1
	}
	if menCanons == 0 {
		return nil, fmt.Errorf("no Menaion canon for %02d.%02d in the corpus", int(f.Day.Menaion.Month), f.Day.Menaion.Day)
	}
	var items []SlotItem
	for _, o := range odes {
		var tri []int
		for c := 1; c <= 3; c++ {
			if len(triode(f, c, o)) > 0 {
				tri = append(tri, c)
			}
		}
		if annunciationDay(f) && len(tri) == 0 && o != 2 {
			ode, err := festalCanon(f, fmt.Sprint(o), true)
			if err != nil {
				return nil, err
			}
			items = append(items, ode...)
			continue
		}
		var men []SlotItem
		menIrmos := ""
		if o != 2 && cross {
			k := fmt.Sprintf("cross.ode.%d.", o)
			menIrmos = f.Triodion[k+"irmos"]
			leave := annLeaveCross(f)
			if leave {
				// The leave-taking: the feast's canon (the Theotokos's, 26
				// March) with its irmos first, then the Cross's troparia.
				base := fmt.Sprintf("matins.canon.1.ode.%d", o)
				menIrmos = firstMain(f, base+".irmos")
				if menIrmos == "" {
					return nil, fmt.Errorf("Menaion 03.26: no irmos of the feast's canon, ode %d", o)
				}
			}
			if menIrmos != "" && !((o == 3 || o == 6) && len(triode(f, 1, o)) == 0) {
				men = append(men, SlotItem{Ref: menIrmos})
			}
			if leave {
				for _, t := range mainMenaion(f, fmt.Sprintf("matins.canon.1.ode.%d.troparion", o)) {
					men = append(men, SlotItem{Ref: t})
				}
			}
			for _, t := range numbered(f.Triodion, k+"troparion.") {
				men = append(men, SlotItem{Ref: t})
			}
			for _, x := range []string{"triadikon", "theotokion"} {
				if t := f.Triodion[k+x]; t != "" {
					men = append(men, SlotItem{Ref: t})
				}
			}
			if kat := f.Triodion[k+"katavasia"]; kat != "" && !leave {
				menIrmos = kat
			}
		} else if o != 2 {
			for c := 1; c <= menCanons; c++ {
				base := fmt.Sprintf("matins.canon.%d.ode.%d", c, o)
				if c == 1 {
					// «Поются же ирмосы минеи по каноне, токмо по третией и
					// шестой песнех, занеже у тех песней первее ирмос не поется».
					menIrmos = firstMain(f, base+".irmos")
					// The third or sixth ode where the Triodion has no triode.
					odeWithoutTriode := (o == 3 || o == 6) && len(triode(f, 1, o)) == 0
					if menIrmos != "" && (f.LentSaint || !odeWithoutTriode) {
						men = append(men, SlotItem{Ref: menIrmos})
					}
				}
				for _, t := range mainMenaion(f, base+".troparion") {
					men = append(men, SlotItem{Ref: t})
				}
				if c == menCanons { // «бгородичен же оставляется» but of the last
					if th := theotokionFor(f, base); th != "" {
						men = append(men, SlotItem{Ref: th})
					}
				}
			}
		}
		if len(men) == 0 && len(tri) == 0 {
			continue
		}
		items = append(items, reader(fmt.Sprintf("ch.canon.ode.%d", o)))
		if len(tri) == 0 { // the Menaion's canon alone
			if len(f.OdeVerses) > 0 {
				men = withOdeVerses(f, "lent", o, men)
			} else if len(men) >= 3 {
				n := len(men)
				men = append(men[:n-2:n-2], reader("common.glory"), men[n-2], reader("common.and_now"), men[n-1])
			}
			items = append(items, men...)
			if f.LentSaint && f.Katavasia[o] != "" {
				items = append(items, reader("ch.canon.katavasia"), choir(f.Katavasia[o]))
			} else if (o == 3 || o == 6) && menIrmos != "" {
				items = append(items, reader("ch.canon.katavasia"), SlotItem{Ref: menIrmos})
			}
			continue
		}
		items = append(items, triodeOde(f, o, men, tri)...)
	}
	return items, nil
}

// triodeOde: an ode with the triodes canons of the Triodion after head (the
// Menaion's hymns with their irmos).
func triodeOde(f Facts, o int, head []SlotItem, canons []int) []SlotItem {
	var items []SlotItem
	// The triodes: the last's «Слава» (its triadikon) and «И ныне» (its
	// theotokion) close the ode's places; its further troparia follow
	// with «Слава Тебе, Боже наш, слава Тебе»; then its irmos.
	lastC := len(canons) - 1
	last := triode(f, canons[lastC], o)
	cut := len(last) // the first of the closing places
	for i, p := range last {
		if p.kind == "triadikon" || p.kind == "theotokion" {
			cut = i
			if i > 0 && last[i-1].kind == "refrain" { // «Благословим Отца…» before the triadikon
				cut = i - 1
			}
			break
		}
	}
	if len(head) == 0 { // the 2nd ode: the triode's irmos first
		if irm := tpIrmos(f, canons[0], o); irm != "" {
			head = append(head, SlotItem{Ref: irm})
		}
	}
	for i, c := range canons {
		places := triode(f, c, o)
		end := len(places)
		if i == lastC {
			end = cut
		}
		for _, p := range places[:end] {
			it := SlotItem{Ref: p.id}
			if p.kind == "refrain" {
				it.Performer = Reader
			}
			head = append(head, it)
		}
	}
	if verses := f.OdeVerses[o]; len(verses) > 0 {
		// The verses before the last places, counted from the end
		// (versesBefore: the last two get «Слава», «И ныне»).
		n := min(len(head), len(verses))
		unversed := len(head) - n
		vs := verses[len(verses)-n:]
		var out []SlotItem
		for i, it := range head {
			if i >= unversed && it.Performer != Reader {
				out = append(out, reader(vs[i-unversed]))
			}
			out = append(out, it)
		}
		head = out
	}
	items = append(items, head...)
	for i := cut; i < len(last); i++ {
		p := last[i]
		switch {
		case p.kind == "triadikon" && (i == 0 || last[i-1].kind != "refrain"):
			items = append(items, reader("common.glory"))
		case p.kind == "theotokion":
			items = append(items, reader("common.and_now"))
		}
		it := SlotItem{Ref: p.id}
		if p.kind == "refrain" {
			it.Performer = Reader
		}
		items = append(items, it)
	}
	kat := f.Triodion[fmt.Sprintf("canon.%d.ode.%d.katavasia", canons[lastC], o)]
	if kat == "" {
		kat = tpIrmos(f, canons[lastC], o)
	}
	if kat != "" {
		items = append(items, reader("ch.canon.katavasia"), SlotItem{Ref: kat})
	}

	return items
}

// tpIrmos: the irmos of the triode c in ode o (the full text printed after
// the ode when the beginning gives its first words only).
func tpIrmos(f Facts, c, o int) string {
	if k := f.Triodion[fmt.Sprintf("canon.%d.ode.%d.katavasia", c, o)]; k != "" {
		return k
	}
	return f.Triodion[fmt.Sprintf("canon.%d.ode.%d.irmos", c, o)]
}

func matinsAlleluia(tone int) []SlotItem {
	items := []SlotItem{litanist(fmt.Sprintf("lit.alleluia.tone.%d", tone))}
	for v := 1; v <= 4; v++ {
		items = append(items, litanist(fmt.Sprintf("ch.matins.alleluia.verse.%d", v)), choir("common.alleluia.thrice"))
	}
	return items
}
