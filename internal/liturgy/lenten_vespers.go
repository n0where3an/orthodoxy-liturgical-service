package liturgy

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

// The vespers of the weekdays of Great Lent from the Triodion («в
// понедельник… вечера», tp.w<N>_<day>.vespers.*, Facts.LentVespers): the
// daily vespers of Monday, Tuesday and Thursday evenings and the vespers of
// the liturgy of the Presanctified Gifts (Wednesday, Friday; Thursday of
// the 5th week). From the Triodion and the Typikon (гл. 49):
//
//   - the kathisma: the 18th («ко гдсу внегда скорбети ми»); in the 5th
//     week the 10th (Monday evening), the 19th (Tuesday), the 7th
//     (Wednesday: the Great Canon follows);
//   - «Господи, воззвах» on 6: the Triodion's prosomoia (3) and the
//     Menaion's to fill them (the Menaion's left out when the Triodion has
//     six, the 4th week's Tuesday); «Слава, и ныне» the Triodion's own, else
//     the Menaion's «Слава» and theotokion;
//   - on 10 (the Presanctified): the idiomelon of the day twice (two
//     different, each once), the martyricon, the Triodion's prosomoia and
//     the next day's Menaion on 4, repeating its first stichera; on Friday
//     the Octoechos's four martyrica instead of the martyricon and the
//     prosomoia, «Слава» the Menaion's saint's, else «мертвен» (покоин) of
//     the tone, «И ныне» the dogmatikon of the tone; a Friday's feast
//     (St Theodore, the Akathist, Lazarus) has its own stichera to fill the
//     ten and its own «Слава» («И ныне»);
//   - the two prokeimena and readings (Genesis, Proverbs);
//   - the aposticha: the idiomelon of the day twice (two of them in the 5th
//     week), the martyricon, «Слава, и ныне» the Triodion's theotokion
//     («Слава» of the Menaion's saint before it).
func lentenVespersSlot(sel SlotSelector, f Facts) ([]SlotItem, error) {
	if f.LentVespersDay == "" {
		return nil, fmt.Errorf("no vespers of a weekday of Great Lent on %v", f.Day.Date)
	}
	lu := func(k string) string { return f.LentVespers[k] }
	list := func(kind string) []string {
		var out []string
		for n := 1; lu(fmt.Sprintf("%s.%d", kind, n)) != ""; n++ {
			out = append(out, lu(fmt.Sprintf("%s.%d", kind, n)))
		}
		return out
	}
	switch sel.Part {
	case "kathisma":
		n := map[string]int{"w5_mon": 10, "w5_tue": 19, "w5_wed": 7}[f.LentVespersDay]
		if n == 0 {
			n = 18
		}
		var items []SlotItem
		for s := 1; s <= 3; s++ {
			items = append(items, SlotItem{Ref: fmt.Sprintf("ps.kathisma.%d.%d", n, s)})
		}
		return items, nil
	case "lord_i_call":
		refs := list("lic.prosomoion")
		if len(refs) == 0 {
			return nil, fmt.Errorf("Triodion %s: no prosomoia at «Господи, воззвах»", f.LentVespersDay)
		}
		if len(refs) < licCount {
			men := f.Menaion["vespers.lic.sticheron"]
			if len(men) == 0 {
				return nil, fmt.Errorf("no Menaion stichera for %02d.%02d in the corpus", int(f.Day.Menaion.Month), f.Day.Menaion.Day)
			}
			refs = append(refs, fill(men, licCount-len(refs))...)
		}
		items := licWithVerses(f, refs[:licCount])
		gn, err := lentLicGloryNow(f, f.Menaion, f.Octoechos)
		if err != nil {
			return nil, err
		}
		return append(items, gn...), nil
	case "holy_week_lic":
		st := list("lic.sticheron")
		want := 6
		if f.LentVespersDay == "great_wed" {
			want = 10
		}
		glory := lu("lic.glory_now")
		if len(st) != want || glory == "" {
			return nil, fmt.Errorf("Triodion %s: incomplete stichera at «Господи, воззвах»", f.LentVespersDay)
		}
		// Monday and Tuesday: the first four twice. Wednesday: ten distinct hymns.
		return append(licWithVerses(f, fill(st, 10)), choir("common.glory_now"), choir(glory)), nil
	case "holy_week_gospel":
		return holyWeekGospel("lect." + f.LentVespersDay + ".vespers.gospel"), nil
	case "presanctified_lic":
		return presanctifiedLIC(f, list)
	case "andrew_lic":
		return andrewLIC(f, list)
	case "prokeimenon_1", "prokeimenon_2":
		n := 1
		if sel.Part == "prokeimenon_2" {
			n = 2
		}
		p := lu(fmt.Sprintf("prokeimenon.%d", n))
		if p == "" || f.Tones[p] == 0 {
			return nil, fmt.Errorf("Triodion %s: no vespers prokeimenon %d", f.LentVespersDay, n)
		}
		return prokeimenonBlock(f.Tones[p], p, lu(fmt.Sprintf("prokeimenon.%d.verse", n))), nil
	case "reading_1", "reading_2":
		// «Премудрость» before the first; before the second the rubric of the
		// Presanctified (the template: «Повелите», «Свет Христов»).
		n := 1
		if sel.Part == "reading_2" {
			n = 2
		}
		r := lu(fmt.Sprintf("reading.%d", n))
		if r == "" {
			return nil, fmt.Errorf("Triodion %s: no vespers reading %d", f.LentVespersDay, n)
		}
		var items []SlotItem
		if n == 1 {
			items = append(items, litanist("lit.wisdom"))
		}
		if t := lu(fmt.Sprintf("reading.%d.title", n)); t != "" {
			items = append(items, reader(t))
		}
		return append(items, litanist("lit.let_us_attend"), reader(r)), nil
	case "readings":
		// The daily vespers: the 1st reading, the 2nd prokeimenon, «Премудрость», the 2nd.
		var items []SlotItem
		for _, part := range []string{"reading_1", "prokeimenon_2", "reading_2"} {
			switch part {
			case "prokeimenon_2":
				items = append(items, litanist("lit.let_us_attend"))
			case "reading_2":
				items = append(items, litanist("lit.wisdom"))
			}
			got, err := lentenVespersSlot(SlotSelector{From: sel.From, Part: part}, f)
			if err != nil {
				return nil, err
			}
			items = append(items, got...)
		}
		return items, nil
	case "aposticha":
		var idiom []string
		for _, k := range []string{"aposticha.idiomelon", "aposticha.idiomelon.2"} {
			if a := lu(k); a != "" {
				idiom = append(idiom, a)
			}
		}
		mart, gn := lu("aposticha.martyricon"), lu("aposticha.glory_now")
		if len(idiom) == 0 || mart == "" || gn == "" {
			return nil, fmt.Errorf("Triodion %s: the aposticha incomplete (%d idiomela, martyricon %q, «Слава, и ныне» %q)",
				f.LentVespersDay, len(idiom), mart, gn)
		}
		second := idiom[0] // «и повторяем тойже»
		if len(idiom) > 1 {
			second = idiom[1]
		}
		items := []SlotItem{{Ref: idiom[0]}, reader("ch.vespers.aposticha.verse.2"), {Ref: second},
			reader("ch.vespers.aposticha.verse.3"), {Ref: mart}}
		if g := first(f.Menaion, "vespers.aposticha.glory"); g != "" {
			return append(items, reader("common.glory"), SlotItem{Ref: g}, reader("common.and_now"), SlotItem{Ref: gn}), nil
		}
		return append(items, reader("common.glory_now"), SlotItem{Ref: gn}), nil
	}
	return nil, fmt.Errorf("unknown Lenten vespers part %q", sel.Part)
}

// fill: n places from stichera, the first ones repeated («повторяюще
// един»; 3 on 4: the first twice; 3 on 7: the first one thrice…).
func fill(stichera []string, n int) []string {
	if len(stichera) > n {
		stichera = stichera[:n]
	}
	var out []string
	extra := n - len(stichera)
	for i, id := range stichera {
		times := 1 + extra/len(stichera)
		if i < extra%len(stichera) {
			times++
		}
		for k := 0; k < times; k++ {
			out = append(out, id)
		}
	}
	return out
}

// lentLicGloryNow: «Слава, и ныне» at «Господи, воззвах»: the Triodion's
// own, else the Menaion's (men, oct: the Menaion and the Octoechos of the
// day the vespers belong to).
func lentLicGloryNow(f Facts, men, oct map[string][]string) ([]SlotItem, error) {
	lu := func(k string) string { return f.LentVespers[k] }
	if gn := lu("lic.glory_now"); gn != "" {
		return []SlotItem{reader("common.glory_now"), {Ref: gn}}, nil
	}
	if g, n := lu("lic.glory"), lu("lic.now"); g != "" && n != "" {
		return []SlotItem{reader("common.glory"), {Ref: g}, reader("common.and_now"), {Ref: n}}, nil
	}
	// Not the appendix's (me.02.05p, the icon «Взыскание погибших») or a
	// local service's: they are sung in their churches only.
	own := map[string][]string{}
	for k, ids := range men {
		for _, id := range ids {
			if parts := strings.Split(id, "."); len(parts) >= 3 && (strings.HasSuffix(parts[2], "p") || strings.HasSuffix(parts[2], "m")) {
				continue
			}
			// The afterfeast's «Слава, и ныне» (4 February): «аще есть пост,
			// Слава, и ныне, бгородичен».
			if k == "vespers.lic.glory_now" && strings.Contains(strings.ToLower(hip.PlainString(f.Headings[id])), "праздника") {
				continue
			}
			own[k] = append(own[k], id)
		}
	}
	men = own
	// The vespers of Wednesday and Friday (Tuesday and Thursday evenings):
	// «И ныне» the Menaion's cross-theotokion («аще ли среда или пяток,
	// крстобгородичен»: 4 February; Богослужебные указания, 26 февраля
	// 2026: «"И ныне" – Крестобогородичен Минеи… "Агница Агнца"»).
	cross := strings.HasSuffix(f.LentVespersDay, "_tue") || strings.HasSuffix(f.LentVespersDay, "_thu")
	ct := first(men, "vespers.lic.cross_theotokion")
	if t := first(men, "vespers.lic.theotokion"); ct == "" && t != "" &&
		strings.Contains(strings.ToLower(hip.PlainString(f.Headings[t])), "крстобгородичен") {
		ct = t // «И ныне, бгородичен, или крстобгородичен» (14 February)
	}
	if cross && ct != "" && first(men, "vespers.lic.glory_now") == "" {
		if g := first(men, "vespers.lic.glory"); g != "" {
			return []SlotItem{reader("common.glory"), {Ref: g}, reader("common.and_now"), {Ref: ct}}, nil
		}
		return []SlotItem{reader("common.glory_now"), {Ref: ct}}, nil
	}
	// «Слава» of the saint, a samoglasen, and «и ныне» a prosomoion of the
	// Menaion («бгородичен, или крстобгородичен. подобен: …», for the day
	// without a «Слава»): «"И ныне" – Богородичен по гласу "Славы", от
	// меньших» (the minor theotokia: the Octoechos's Thursday at the
	// aposticha).
	// So also for a «Слава» without a theotokion (5 February: St Agatha).
	if g, t := first(men, "vespers.lic.glory"), first(men, "vespers.lic.theotokion"); g != "" && f.Tones[g] > 0 &&
		(t == "" && first(men, "vespers.lic.glory_now") == "" || t != "" && rePodoben.MatchString(f.Headings[t])) {
		return []SlotItem{reader("common.glory"), {Ref: g}, reader("common.and_now"),
			{Ref: fmt.Sprintf("oc.%d.thu.vespers.aposticha.theotokion", f.Tones[g])}}, nil
	}
	// Neither «Слава» nor a theotokion in the Menaion («аще есть пост, Слава,
	// и ныне, бгородичен»: 4 February): the minor theotokion in the tone of
	// the last sticheron. Not on Wednesday and Friday (the vespers of Tuesday
	// and Thursday evenings), which take a cross-theotokion.
	if st := men["vespers.lic.sticheron"]; len(st) > 0 && !cross && first(men, "vespers.lic.glory") == "" &&
		first(men, "vespers.lic.glory_now") == "" && first(men, "vespers.lic.theotokion") == "" {
		if tone := f.Tones[st[len(st)-1]]; tone > 0 {
			return []SlotItem{reader("common.glory_now"), {Ref: fmt.Sprintf("oc.%d.thu.vespers.aposticha.theotokion", tone)}}, nil
		}
	}
	return vespersGloryNowCross("lic", Facts{Day: f.Day, Menaion: men, Octoechos: oct, Tones: f.Tones}, cross)
}

// rePodoben: the heading of a prosomoion.
var rePodoben = regexp.MustCompile(`(?i)подо́бенъ|поⷣ:`)

// andrewLIC: «Господи, воззвах» of Wednesday of the 5th week (the vespers
// of the Thursday of the Great Canon; Триодь; Богослужебные указания, 25
// March 2026): from «Падут во мрежу» the idiomelon twice, the martyricon
// and three prosomoia; from «Погибе бегство» the 24 alphabetical stichera
// of St Andrew of Crete, each with its own verse (the 24th, «Ѡ», is the
// «Слава»); «И ныне» the Triodion's theotokion.
func andrewLIC(f Facts, list func(string) []string) ([]SlotItem, error) {
	lu := func(k string) string { return f.LentVespers[k] }
	idiom, mart, pros := list("lic.idiomelon"), lu("lic.martyricon"), list("lic.prosomoion")
	if len(idiom) == 0 || mart == "" || len(pros) != 3 {
		return nil, fmt.Errorf("Triodion %s: the stichera at «Господи, воззвах» incomplete (%d idiomela, martyricon %q, %d prosomoia)",
			f.LentVespersDay, len(idiom), mart, len(pros))
	}
	refs := append([]string{idiom[0], idiom[len(idiom)-1], mart}, pros...)
	var items []SlotItem
	for i, st := range refs {
		items = append(items, reader(fmt.Sprintf("ch.vespers.lic.verse.%d", 12+i)), SlotItem{Ref: st})
	}
	n := 0
	for ; lu(fmt.Sprintf("lic.andrew.%d", n+1)) != ""; n++ {
		st, v := lu(fmt.Sprintf("lic.andrew.%d", n+1)), lu(fmt.Sprintf("lic.andrew.%d.verse", n+1))
		if v == "" {
			return nil, fmt.Errorf("Triodion %s: no verse of St Andrew's sticheron %d", f.LentVespersDay, n+1)
		}
		items = append(items, reader(v), SlotItem{Ref: st})
	}
	g, now := lu("lic.glory"), lu("lic.now")
	if n != 23 || g == "" || now == "" {
		return nil, fmt.Errorf("Triodion %s: %d stichera of St Andrew (want 23, «Слава» %q, «И ныне» %q)", f.LentVespersDay, n, g, now)
	}
	return append(items, reader("common.glory"), SlotItem{Ref: g}, reader("common.and_now"), SlotItem{Ref: now}), nil
}

// presanctifiedLIC: «Господи, воззвах» on 10 at the Presanctified, with
// «Слава, и ныне».
func presanctifiedLIC(f Facts, list func(string) []string) ([]SlotItem, error) {
	const places = 10
	lu := func(k string) string { return f.LentVespers[k] }
	friday := strings.HasSuffix(f.LentVespersDay, "_fri")
	idiom := list("lic.idiomelon")
	if len(idiom) == 0 {
		return nil, fmt.Errorf("Triodion %s: no idiomelon at «Господи, воззвах»", f.LentVespersDay)
	}
	refs := idiom
	if len(idiom) == 1 {
		refs = []string{idiom[0], idiom[0]} // «дважды»
	}
	if m := lu("lic.martyricon"); m != "" {
		refs = append(refs, m)
	} else if friday { // «и д мчнчны октоиха»
		oct := f.NextOctoechos["vespers.lic.sticheron"]
		if len(oct) < 4 {
			return nil, fmt.Errorf("Octoechos tone %d: %d stichera at Saturday's «Господи, воззвах»", f.Day.Tone, len(oct))
		}
		refs = append(refs, oct[:4]...)
	} else {
		return nil, fmt.Errorf("Triodion %s: no martyricon at «Господи, воззвах»", f.LentVespersDay)
	}
	if own := list("lic.own"); len(own) > 0 {
		refs = append(refs, fill(own, places-len(refs))...)
	} else {
		refs = append(refs, list("lic.prosomoion")...)
		men := f.NextMenaion["vespers.lic.sticheron"]
		if len(men) == 0 {
			return nil, fmt.Errorf("no Menaion stichera of the next day in the corpus")
		}
		refs = append(refs, fill(men, places-len(refs))...)
	}
	if len(refs) != places {
		return nil, fmt.Errorf("Triodion %s: %d stichera at «Господи, воззвах», want %d", f.LentVespersDay, len(refs), places)
	}
	items := licWithVerses(f, refs)
	if !friday || lu("lic.glory_now") != "" || lu("lic.glory") != "" && lu("lic.now") != "" {
		gn, err := lentLicGloryNow(f, f.NextMenaion, f.NextOctoechos)
		if err != nil {
			return nil, err
		}
		return append(items, gn...), nil
	}
	// Friday: «слава, стаго, аще есть: аще ли ни; слава, мертвен
	// дамаскинов… и ныне, бгородичен а-й гласа» (St Theodore: his own «Слава»).
	g := lu("lic.glory")
	if g == "" {
		g = first(f.NextMenaion, "vespers.lic.glory")
	}
	if ap := f.NextOctoechos["vespers.aposticha.sticheron"]; g == "" && len(ap) > 1 {
		g = ap[1] // the first «покоин»
	}
	if g == "" {
		return nil, fmt.Errorf("Octoechos tone %d: no «покоин» of Saturday's vespers", f.Day.Tone)
	}
	dog := first(f.NextOctoechos, "vespers.lic.theotokion")
	if dog == "" {
		return nil, fmt.Errorf("Octoechos tone %d: no dogmatikon of Saturday's vespers", f.Day.Tone)
	}
	return append(items, reader("common.glory"), SlotItem{Ref: g}, reader("common.and_now"), SlotItem{Ref: dog}), nil
}

// reLentSundayEve: the vespers of a Sunday evening of Great Lent, dated by
// the Monday they begin (Forgiveness Sunday: w1_mon; the 5th Sunday: w6_mon).
var reLentSundayEve = regexp.MustCompile(`^w[1-6]_mon$`)

// lentSundayEveSlot: the vespers of a Sunday evening of Great Lent («в
// неделю вечера», tp.w<N>_mon.eve.*). From the Triodion, the Typikon (гл.
// 49) and the Богослужебные указания (Образец… накануне понедельника
// Четыредесятницы, 2026):
//
//   - «Господи, воззвах» on 10: the Octoechos's penitential stichera of the
//     tone on 4 («Из каждого цикла стихир берутся первые две – покаянные»:
//     the Sunday evening's aposticha and Monday matins'), the Triodion's
//     prosomoia on 3, the Menaion's on 3; «Слава, и ныне» the Menaion's
//     theotokion, or its «Слава» and the theotokion of that tone;
//   - the aposticha: the idiomelon twice (two of them on the 4th Sunday),
//     the martyricon, «Слава, и ныне» the Triodion's theotokion (with the
//     Menaion's samoglasen: «Слава» it, «И ныне» the Menaion's theotokion,
//     else the minor one of its tone).
//
// The Annunciation (Типикон, гл. 48, 24 and 26 марта, the Mark chapters):
//
//   - the forefeast on Monday: «стихиры на 10, октоиха покаянныя 4, и
//     Триоди 3, и предпразднства 3. Слава, и ныне, предпразднства… стиховну
//     в Триоди с припевы обычными: Слава, и ныне, предпразднства, писан на
//     утрени на стиховне, глас 4: Языка егоже не ведяше»;
//   - the leave-taking on Monday: «стихиры Триоди 3: и праздника 4: и
//     архангела 3. Слава, и ныне, праздника… На стиховне стихиры Триоди,
//     самогласен дне, дважды, и мученичен: Слава, и ныне, праздника».
func lentSundayEveSlot(sel SlotSelector, f Facts) ([]SlotItem, error) {
	tp := func(k string) string { return f.Triodion["eve."+k] }
	m, d := f.Day.Menaion.Month, f.Day.Menaion.Day
	forefeast, leave := m == 3 && d == 24, m == 3 && d == 26
	switch sel.Part {
	case "lord_i_call":
		if leave {
			own := numbered(f.Triodion, "eve.lic.")
			if len(own) != 3 {
				return nil, fmt.Errorf("Triodion %s: %d prosomoia at «Господи, воззвах», want 3", f.TriodionDay, len(own))
			}
			feast := []string{annFeast + "lent.lic.1", annFeast + "lent.lic.2", annFeast + "lent.lic.3"}
			refs := append(append(own, fill(feast, 4)...),
				annFeast+"lent.lic.archangel.1", annFeast+"lent.lic.archangel.2", annFeast+"lent.lic.archangel.3")
			return append(licWithVerses(f, refs), reader("common.glory_now"), SlotItem{Ref: annFeast + "vespers.lic.glory_now"}), nil
		}
		var oct []string
		for _, k := range []string{"vespers.aposticha.sticheron", "matins.aposticha.sticheron"} {
			st := f.Octoechos[k]
			if len(st) < 2 {
				return nil, fmt.Errorf("Octoechos tone %d: no penitential stichera (%s)", f.Day.Tone, k)
			}
			oct = append(oct, st[:2]...)
		}
		own := numbered(f.Triodion, "eve.lic.")
		if len(own) != 3 {
			return nil, fmt.Errorf("Triodion %s: %d prosomoia at «Господи, воззвах», want 3", f.TriodionDay, len(own))
		}
		men := f.Menaion["vespers.lic.sticheron"]
		if len(men) == 0 {
			return nil, fmt.Errorf("no Menaion stichera for %02d.%02d in the corpus", int(f.Day.Menaion.Month), f.Day.Menaion.Day)
		}
		refs := append(append(oct, own...), fill(men, 3)...)
		gn, err := lentLicGloryNow(f, f.Menaion, f.Octoechos)
		if err != nil {
			return nil, err
		}
		return append(licWithVerses(f, refs), gn...), nil
	case "aposticha":
		idiom, second, mart, theot := tp("idiomelon"), tp("second"), tp("martyr"), tp("theotokion")
		if idiom == "" || second == "" || mart == "" || theot == "" {
			return nil, fmt.Errorf("Triodion %s: the Sunday evening's aposticha incomplete", f.TriodionDay)
		}
		items := []SlotItem{{Ref: idiom}, reader("ch.vespers.aposticha.verse.2"), {Ref: second},
			reader("ch.vespers.aposticha.verse.3"), {Ref: mart}}
		switch {
		case forefeast:
			gn := first(f.Menaion, "matins.aposticha.glory_now")
			if gn == "" {
				return nil, fmt.Errorf("Menaion 03.24: no «Слава, и ныне» at the matins aposticha")
			}
			return append(items, reader("common.glory_now"), SlotItem{Ref: gn}), nil
		case leave:
			return append(items, reader("common.glory_now"), SlotItem{Ref: annFeast + "vespers.aposticha.glory_now"}), nil
		}
		// «Слава, самогласен в минеи, аще имать: и ныне, бгородичен по
		// гласу минеи» (ned_syrn).
		if g := first(f.Menaion, "vespers.aposticha.glory"); g != "" {
			if n := first(f.Menaion, "vespers.aposticha.theotokion"); n != "" {
				theot = n
			} else if t := f.Tones[g]; t >= 1 && t <= 8 { // «от меньших»
				theot = fmt.Sprintf("oc.%d.thu.vespers.aposticha.theotokion", t)
			}
			return append(items, reader("common.glory"), SlotItem{Ref: g}, reader("common.and_now"), SlotItem{Ref: theot}), nil
		}
		return append(items, reader("common.glory_now"), SlotItem{Ref: theot}), nil
	}
	return nil, fmt.Errorf("unknown Sunday evening vespers part %q", sel.Part)
}
