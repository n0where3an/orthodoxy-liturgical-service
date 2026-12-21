package liturgy

import (
	"fmt"
	"strconv"
	"strings"
)

const paschal = "tc.pascha."
const risenTroparion = paschal + "troparion"

// Days of Bright Week by their offset from Pascha.
const (
	paschaDay        = 0
	lifeGivingSpring = 5 // Bright Friday: the Life-giving Spring adds its own hymns
	thomasSunday     = 7
)

func paschalSlot(name, service string, f Facts) ([]SlotItem, error) {
	day := f.Day.PaschaOffset
	if day < 0 || day > 6 {
		return nil, fmt.Errorf("outside Bright Week")
	}
	lit := fmt.Sprintf("%slit.%d.", paschal, day)
	var out []SlotItem
	switch name {
	case "title":
		t := map[string]string{"first_hour": "prime", "third_hour": "terce", "sixth_hour": "sext", "ninth_hour": "none", "compline": "compline", "midnight_office": "midnight"}[service]
		return []SlotItem{{Ref: "ch." + t + ".title"}}, nil
	case "source_light":
		if day == lifeGivingSpring {
			return []SlotItem{choir(paschal + "spring.light")}, nil
		}
		return nil, nil
	// The procession, the homily and the Gospel of the eve: Pascha only.
	case "procession":
		if day != paschaDay {
			return nil, nil
		}
		return []SlotItem{{Ref: paschal + "procession", Performer: Choir, Repeat: 3}}, nil
	case "homily":
		if day != paschaDay {
			return nil, nil
		}
		return []SlotItem{priest(paschal + "homily"), choir(paschal + "chrysostom")}, nil
	case "gospel":
		if day != paschaDay {
			return nil, nil
		}
		return []SlotItem{priest(paschal + "eve.gospel.announce"), choir("sl.lit.glory_to_thee_o_lord"), litanist("lit.let_us_attend"), priest(paschal + "eve.gospel")}, nil
	case "after_3":
		if day == lifeGivingSpring {
			return []SlotItem{choir(paschal + "kontakion"), choir(paschal + "spring.sedalen")}, nil
		}
		return []SlotItem{choir(paschal + "hypakoe")}, nil
	case "after_6":
		b := paschal
		if day == lifeGivingSpring {
			b += "spring."
		}
		return []SlotItem{choir(b + "kontakion"), reader(b + "ikos")}, nil
	case "praises":
		n := 4
		if day == lifeGivingSpring {
			n = 8
		}
		for j, v := range praisesVerses[len(praisesVerses)-n:] {
			out = append(out, reader(v), choir(fmt.Sprintf("%spraise.%d.%d", paschal, day, j+1)))
		}
		return out, nil
	case "apostles", "gospels":
		which, key, extra := "apostle", "ap", "lect.zach.ap.240"
		if name == "gospels" {
			which, key, extra = "gospel", "gos", "lect.zach.lk.54"
		}
		lectionOfDay, err := lection(f, which)
		if err != nil {
			return nil, err
		}
		list := []string{fmt.Sprintf("lect.%s.%d.%d", key, lectionOfDay.Week, lectionOfDay.Weekday)}
		if day == lifeGivingSpring {
			list = append(list, extra)
		}
		return announcedReadings(which, list)
	case "prokeimena":
		// The tone of each day's liturgy prokeimenon, Pascha to Saturday.
		out = prokeimenonBlock([]int{8, 8, 3, 6, 3, 8, 3}[day], lit+"prok", lit+"verse")
		if day == lifeGivingSpring {
			out = append(out, once(prokeimenonBlock(3, paschal+"lit.2.prok", paschal+"lit.2.verse"))...)
		}
		return out, nil
	case "alleluia":
		// The tone of each day's alleluia, Pascha to Saturday.
		out = append(out, reader(fmt.Sprintf("lit.alleluia.tone.%d", []int{4, 1, 8, 2, 4, 1, 5}[day])), choir("common.alleluia.thrice"))
		n := 2
		if day == lifeGivingSpring {
			n++
		}
		for i := 1; i <= n; i++ {
			out = append(out, reader(lit+"alleluia."+strconv.Itoa(i)), choir("common.alleluia.thrice"))
		}
		return out, nil
	case "kinonik":
		out = append(out, choir(paschal+"kinonik"))
		if day == lifeGivingSpring {
			out = append(out, choir("sl.kinonik.wed"))
		}
		return append(out, choir("common.alleluia.thrice")), nil
	case "antiphon_1", "antiphon_2", "antiphon_3":
		b := paschal + "antiphon." + name[len(name)-1:] + "."
		r := b + "refrain"
		if name == "antiphon_3" {
			r = risenTroparion
		}
		for i := 1; i <= 4; i++ {
			out = append(out, choir(b+strconv.Itoa(i)), choir(r))
		}
		if name == "antiphon_2" {
			r = "ch.typika.only_begotten"
		}
		if name != "antiphon_3" {
			out = append(out, choir("common.glory_now"), choir(r))
		}
		return out, nil
	case "beatitudes":
		for i := 0; i <= 10; i++ {
			out = append(out, choir("ch.typika.beatitudes."+strconv.Itoa(i)))
			if i >= 5 {
				out = append(out, choir(paschal+[]string{"ode.3.troparion.1", "ode.3.troparion.2", "ode.3.glory", "ode.3.now", "ode.6.troparion.1", "ode.6.troparion.2"}[i-5]))
			}
		}
		return append(out, choir("common.glory"), choir(paschal+"ode.6.glory"), choir("common.and_now"), choir(paschal+"ode.6.now")), nil
	case "lord_i_call", "lord_i_call_glory_now", "prokeimenon", "aposticha":
		return brightVespers(name, f), nil
	}
	if strings.HasPrefix(name, "ode_") {
		o, e := strconv.Atoi(strings.TrimPrefix(name, "ode_"))
		if e != nil {
			return nil, e
		}
		return paschalOde(day, o), nil
	}
	return nil, fmt.Errorf("unknown paschal slot %q", name)
}

func paschalOde(day, o int) []SlotItem {
	b := fmt.Sprintf("%sode.%d.", paschal, o)
	out := []SlotItem{reader("ch.canon.ode." + strconv.Itoa(o))}
	if o == 9 {
		// Two choirs repeat the first four refrains. The remaining eight are sung once.
		for i := 1; i <= 12; i++ {
			t := "irmos"
			if i >= 3 && i <= 6 {
				t = "troparion.1"
			} else if i >= 7 {
				t = "troparion.2"
			}
			if day != paschaDay && day != lifeGivingSpring && i >= 11 {
				t = []string{"glory", "now"}[i-11]
			}
			n := 1
			if i <= 4 {
				n = 2
			}
			for j := 0; j < n; j++ {
				out = append(out, choir(paschal+"magnify."+strconv.Itoa(i)), choir(b+t))
			}
		}
	} else {
		times, n := 2, 8
		switch day {
		case paschaDay:
			times, n = 4, 12
		case lifeGivingSpring:
			n = 6
		}
		out = append(out, SlotItem{Ref: b + "irmos", Performer: Choir, Repeat: times})
		tr := []string{b + "troparion.1", b + "troparion.2"}
		if o == 4 || o == 7 || o == 8 {
			tr = append(tr, b+"troparion.3")
		}
		for _, id := range fill(tr, n) {
			out = append(out, choir(paschal+"refrain"), choir(id))
		}
		if day != paschaDay && day != lifeGivingSpring {
			out = append(out, choir("common.glory"), choir(b+"glory"), choir("common.and_now"), choir(b+"now"))
		}
	}
	if day == lifeGivingSpring {
		tr := []string{b + "spring.1", b + "spring.2", b + "spring.3", b + "spring.4"}
		if o == 9 {
			tr = append(tr, b+"spring.5")
		}
		for _, id := range fill(tr, 6) {
			out = append(out, choir("sl.vespers.most_holy_theotokos_save_us"), choir(id))
		}
	}
	if o == 9 {
		out = append(out, choir(paschal+"magnify.1"), choir(b+"irmos"))
	}
	out = append(out, reader("ch.canon.katavasia"))
	return append(out, choir(b+"irmos"), SlotItem{Ref: risenTroparion, Performer: Choir, Repeat: 3})
}

// brightVespers: the vespers of Bright Week day d, sung for the day after it.
func brightVespers(name string, f Facts) []SlotItem {
	d := f.Day.PaschaOffset
	b := fmt.Sprintf("%seve.%d.", paschal, d)
	springEve := d+1 == lifeGivingSpring
	if d+1 == thomasSunday {
		t := paschal + "thomas."
		switch name {
		case "lord_i_call":
			return licWithVerses(f, fill([]string{t + "1", t + "2", t + "3", t + "4", t + "5", t + "6"}, 8))
		case "lord_i_call_glory_now":
			return []SlotItem{reader("common.glory_now"), choir(t + "7")}
		case "aposticha":
			return []SlotItem{choir(t + "11"), reader(t + "12"), choir(t + "13"), reader(t + "14"), choir(t + "15"), reader("common.glory_now"), choir(t + "16")}
		}
	}
	switch name {
	case "lord_i_call":
		var st []string
		for i := 1; i <= 6; i++ {
			st = append(st, b+"lic."+strconv.Itoa(i))
		}
		// The heading specifies eight verses, but prints six resurrectional
		// hymns and three for the Spring with the first repeated. Take 4+4.
		if springEve {
			st = append(st[:4], b+"lic.7", b+"lic.7", b+"lic.8", b+"lic.9")
		}
		return licWithVerses(f, st)
	case "lord_i_call_glory_now":
		return []SlotItem{reader("common.glory"), choir(b + "glory"), reader("common.and_now"), choir(b + "now")}
	case "prokeimenon":
		p := b + "prok."
		return []SlotItem{reader(p + "1"), choir(p + "1"), reader(p + "2"), choir(p + "1"), reader(p + "3"), choir(p + "1"), reader(p + "4"), choir(p + "1")}
	default:
		out := []SlotItem{choir(b + "aposticha")}
		if springEve {
			for i := 1; i <= 6; i++ {
				if i == 2 || i == 4 {
					out = append(out, reader(b+"spring."+strconv.Itoa(i)))
					continue
				}
				if i == 6 {
					out = append(out, reader("common.glory"))
				}
				out = append(out, choir(b+"spring."+strconv.Itoa(i)))
			}
			out = append(out, reader("common.and_now"))
		} else {
			for i := 1; i <= 4; i++ {
				out = append(out, reader(paschal+"verse."+strconv.Itoa(i)), choir(paschal+"sticheron."+strconv.Itoa(i)))
			}
			out = append(out, reader("common.glory_now"))
		}
		return append(out, choir(paschal+"sticheron.glory_now"), SlotItem{Ref: risenTroparion, Performer: Choir, Repeat: 3})
	}
}
