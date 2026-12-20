package liturgy

import "fmt"

const thomas = paschal + "thomas."

func thomasSlot(name string, f Facts) ([]SlotItem, error) {
	const t = thomas
	var out []SlotItem
	switch name {
	case "gospel":
		// The eleven-week cycle has not started yet. The Pentecostarion
		// explicitly appoints the first resurrection Gospel.
		f.Eothinon = 1
		return sundayMatinsSlot(SlotSelector{From: "sm_gospel"}, f)
	case "prokeimenon":
		p := t + "matins.prok"
		return []SlotItem{litanist("lit.prokeimenon.tone.4"), litanist(p), choir(p), litanist(t + "matins.verse"), choir(p), litanist(p), choir(p)}, nil
	case "canon_1_3", "canon_4_6", "canon_7_8", "canon_9":
		sections := map[string][]int{"canon_1_3": {1, 3}, "canon_4_6": {4, 5, 6}, "canon_7_8": {7, 8}, "canon_9": {9}}
		for _, o := range sections[name] {
			b := fmt.Sprintf("ode.%d.", o)
			out = append(out, reader(fmt.Sprintf("ch.canon.ode.%d", o)), SlotItem{Ref: t + b + "irmos", Performer: Choir, Repeat: 2})
			var hymns []string
			n := 3
			if o == 4 || o == 7 {
				n = 4
			}
			for j := 1; j <= n; j++ {
				hymns = append(hymns, fmt.Sprintf("%s%stroparion.%d", t, b, j))
			}
			if verses := f.OdeVerses[o]; len(verses) > 0 {
				var places []SlotItem
				for _, h := range fill(hymns, 12) {
					places = append(places, choir(h))
				}
				out = append(out, versesBefore(verses, places, "")...)
			} else {
				for i, h := range hymns {
					r := "common.glory_to_thee_our_god"
					switch i {
					case n - 2:
						r = "common.glory"
					case n - 1:
						r = "common.and_now"
					}
					out = append(out, reader(r), choir(h))
				}
			}
			out = append(out, reader("ch.canon.katavasia"), choir(paschal+b+"irmos"))
		}
	case "praises":
		h := fill([]string{t + "praise.1", t + "praise.2", t + "praise.3"}, 4)
		for i, v := range praisesVerses[len(praisesVerses)-4:] {
			out = append(out, reader(v), choir(h[i]))
		}
		out = append(out, reader("common.glory"), choir(t+"praise.glory"), reader("common.and_now"), choir("oc.sun.praises.now"))
	case "antiphon_3", "beatitudes":
		var hymns []string
		for _, o := range []int{3, 6} {
			b := fmt.Sprintf("%sode.%d.", t, o)
			hymns = append(hymns, b+"irmos", b+"troparion.1", b+"troparion.2", b+"troparion.3")
		}
		for i := 0; i <= 10; i++ {
			out = append(out, choir(fmt.Sprintf("ch.typika.beatitudes.%d", i)))
			if i >= 5 {
				out = append(out, choir(hymns[i-5]))
			}
		}
		out = append(out, choir("common.glory"), choir(hymns[6]), choir("common.and_now"), choir(hymns[7]))
	case "apostles", "gospels":
		which, key := "apostle", "ap"
		if name == "gospels" {
			which, key = "gospel", "gos"
		}
		l, err := lection(f, which)
		if err != nil {
			return nil, err
		}
		return announcedReadings(which, []string{fmt.Sprintf("lect.%s.%d.%d", key, l.Week, l.Weekday)})
	case "prokeimena":
		return prokeimenonBlock(3, t+"prok", t+"verse"), nil
	case "alleluia":
		out = append(out, reader("lit.alleluia.tone.8"), choir("common.alleluia.thrice"), reader(t+"alleluia.1"), choir("common.alleluia.thrice"), reader(t+"alleluia.2"), choir("common.alleluia.thrice"))
	case "lord_i_call":
		h := []string{t + "praise.1", t + "praise.2", t + "praise.3"}
		if saints := f.NextMenaion["vespers.lic.sticheron"]; len(saints) > 0 {
			h = append(h, fill(saints, 3)...)
		} else {
			h = fill(h, 6)
		}
		return licWithVerses(f, h), nil
	case "lord_i_call_glory_now":
		if g := first(f.NextMenaion, "vespers.lic.glory"); g != "" {
			return []SlotItem{reader("common.glory"), choir(g), reader("common.and_now"), choir(t + "eve.now")}, nil
		}
		return []SlotItem{reader("common.glory_now"), choir(t + "eve.now")}, nil
	case "troparia":
		if h := first(f.NextMenaion, "troparion"); h != "" {
			out = append(out, choir(h), reader("common.glory_now"))
		}
		out = append(out, choir(t+"17"))
	case "prokeimenon_verse":
		const p = paschal + "eve.0.prok."
		out = append(out, reader(p+"2"), choir(p+"1"), reader(p+"3"), choir(p+"1"), reader(p+"4"))
	default:
		return nil, fmt.Errorf("unknown Thomas Sunday slot %q", name)
	}
	return out, nil
}

// Joseph's three odes replace the corresponding odes of the Theotokos.
func thomasComplineOde(o int) []SlotItem {
	b := fmt.Sprintf("%scompline.ode.%d.", thomas, o)
	out := []SlotItem{reader(b + "irmos")}
	n := 2
	if o == 9 {
		n = 3
	}
	for i := 1; i <= n; i++ {
		out = append(out, reader("common.glory_to_thee_our_god"), reader(fmt.Sprintf("%stroparion.%d", b, i)))
	}
	return append(out, reader("common.glory"), reader(b+"glory"), reader("common.and_now"), reader(b+"theotokion"))
}
