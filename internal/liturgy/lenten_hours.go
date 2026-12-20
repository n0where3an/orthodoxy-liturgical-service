package liturgy

import (
	"fmt"
	"time"
)

// The hours of the Lenten weekdays (Monday..Friday of the six weeks) and of
// Wednesday and Friday of the cheesefare week, with «Аллилуиа» (the
// Horologion, «аще же аллилуиа…»; Триодь, Monday of the 1st week: «сей
// образ и чин должен быти во всю святую четыредесятницу»):
//
//   - the hour's psalms, «Слава, и ныне», «Аллилуиа» thrice, «Господи,
//     помилуй» thrice; the kathisma of the day (the Typikon, гл. 17, «устав
//     о псалтири… во святый великий пост»; none in the cheesefare week);
//   - the hour's troparion thrice with its two verses («Заутра услыши»,
//     «Господи, иже Пресвятаго Твоего Духа», «Иже в шестый день», «Иже в
//     девятый час»), «Слава, и ныне» the hour's theotokion;
//   - at the 6th hour the Triodion's troparion of the prophecy, the
//     prokeimenon, the reading (Isaiah; Joel in the cheesefare week), the
//     second prokeimenon;
//   - instead of the kontakion the Lenten troparia: the 1st hour «Преславную
//     Божию Матерь» (Mon, Tue, Thu) or «Скоро предвари» (Wed, Fri); the 3rd
//     «Благословен еси, Христе», «Скорое и известное», «Надежда и
//     предстательство»; the 6th «Спасение соделал еси», «Пречистому образу»,
//     «Милосердия сущи» (Wed, Fri: «Препрославлена еси»); the 9th «Видя
//     разбойник», «Посреде двою разбойнику», «Агнца и Пастыря»;
//   - «Господи, помилуй» 40, «Иже на всякое время», «Честнейшую», the
//     priest's exclamation, the prayer of St Ephrem (the 9th hour: the three
//     great prostrations only), the hour's prayer.

// cheesefareHourDays: Wednesday and Friday of the cheesefare week, whose
// hours are the Lenten ones (their units tp.<id>.hour6.*).
var cheesefareHourDays = map[int]string{-53: "cheesefare_wed", -51: "cheesefare_fri"}

// lentHourKathisma: the kathisma of each hour (1st, 3rd, 6th, 9th; 0 =
// none) by weekday; the 5th week's where it differs (Типикон, гл. 17).
var lentHourKathisma = map[time.Weekday][4]int{
	time.Monday: {0, 7, 8, 9}, time.Tuesday: {13, 14, 15, 16}, time.Wednesday: {2, 3, 4, 5},
	time.Thursday: {9, 10, 11, 12}, time.Friday: {0, 19, 20, 0},
}
var lentHourKathisma5 = map[time.Weekday][4]int{
	time.Tuesday: {14, 15, 16, 17}, time.Wednesday: {3, 4, 5, 6}, time.Thursday: {0, 9, 10, 11},
}

// Holy Week (Typikon, ch. 17): only Terce and Sext have a kathisma.
var earlyHolyWeek = map[int]struct {
	id       string
	kathisma [4]int
}{
	-6: {"great_mon", [4]int{0, 7, 8, 0}},
	-5: {"great_tue", [4]int{0, 12, 13, 0}},
	-4: {"great_wed", [4]int{0, 19, 20, 0}},
}

// hourPrefix: the Horologion's prefix of the hour's units.
var hourPrefix = map[int]string{1: "ch.prime", 2: "ch.terce", 3: "ch.sext", 4: "ch.none"}

func lentenHoursSlot(sel SlotSelector, f Facts, service string) ([]SlotItem, error) {
	pos := HourPosition(service)
	ch := hourPrefix[pos]
	if ch == "" {
		return nil, fmt.Errorf("%s: not an hour", service)
	}
	holy, isHoly := earlyHolyWeek[f.Day.PaschaOffset]
	wd := f.Day.Weekday
	crossDay := wd == time.Wednesday || wd == time.Friday
	switch sel.From {
	case "lh_kathisma":
		if cheesefareHourDays[f.Day.PaschaOffset] != "" {
			return nil, nil // «поем часы… с поклоны»: no kathisma
		}
		k := lentHourKathisma[wd][pos-1]
		if isHoly {
			k = holy.kathisma[pos-1]
		} else if f.TriodionDay != "" && f.TriodionDay[:2] == "w5" {
			if k5, ok := lentHourKathisma5[wd]; ok {
				k = k5[pos-1]
			}
		}
		if k == 0 {
			return nil, nil
		}
		return []SlotItem{reader(fmt.Sprintf("ps.kathisma.%d.1", k)), reader(fmt.Sprintf("ps.kathisma.%d.2", k)),
			reader(fmt.Sprintf("ps.kathisma.%d.3", k))}, nil
	case "lh_troparion":
		// «Весь до конца» after each verse: thrice in all.
		t := ch + ".troparion.lenten"
		v1, v2 := t+".verse.1", t+".verse.2"
		if pos == 4 {
			v1, v2 = "ch.none.verse.1", "ch.none.verse.2"
		}
		return []SlotItem{choir(t), reader(v1), choir(t), reader(v2), choir(t)}, nil
	case "lh_prophecy":
		if pos != 3 {
			return nil, nil
		}
		return sixthHourProphecy(f)
	case "lh_gospel":
		if !isHoly || pos == 1 {
			return nil, nil
		}
		g := fmt.Sprintf("lect.%s.hour%d.gospel", holy.id, 3*(pos-1))
		return holyWeekGospel(g), nil
	case "lh_kontakion":
		if isHoly {
			return []SlotItem{choir("tp." + holy.id + ".kontakion")}, nil
		}
		switch pos {
		case 1:
			if crossDay {
				return []SlotItem{choir("ch.prime.kontakion.lenten.2")}, nil
			}
			return []SlotItem{choir("ch.prime.kontakion.lenten.1")}, nil
		default:
			now := ch + ".kontakion.lenten.3"
			if pos == 3 && crossDay { // «в среду и пяток… крестобогородичен»
				now = ch + ".kontakion.lenten.cross"
			}
			return []SlotItem{choir(ch + ".kontakion.lenten.1"), reader("common.glory"), choir(ch + ".kontakion.lenten.2"),
				reader("common.and_now"), choir(now)}, nil
		}
	}
	return nil, fmt.Errorf("unknown Lenten hours selector %q", sel.From)
}

// sixthHourProphecy: the Triodion's troparion of the prophecy («слава, и
// ныне, тойже»), the prokeimenon, the reading, the second prokeimenon.
func sixthHourProphecy(f Facts) ([]SlotItem, error) { return hourProphecy(f, "hour6") }

// hourProphecy: the prophecy of an hour (tp.<day>.<hour>.*).
func hourProphecy(f Facts, hour string) ([]SlotItem, error) {
	tp := func(k string) string { return f.Triodion[hour+"."+k] }
	for _, k := range []string{"troparion", "prokeimenon.1", "reading.title", "reading", "prokeimenon.2"} {
		if tp(k) == "" {
			return nil, fmt.Errorf("no prophecy of the Triodion (%s.%s) for %v", hour, k, f.Day.Date)
		}
	}
	items := []SlotItem{choir(tp("troparion")), reader("common.glory_now"), choir(tp("troparion"))}
	prok := func(n string) {
		p := tp("prokeimenon." + n)
		items = append(items, litanist("lit.let_us_attend"))
		if t := f.Tones[p]; t > 0 {
			items = append(items, reader(fmt.Sprintf("lit.prokeimenon.tone.%d", t)))
		}
		items = append(items, reader(p))
		if v := tp("prokeimenon." + n + ".verse"); v != "" {
			items = append(items, reader(v), reader(p))
		}
	}
	prok("1")
	items = append(items, litanist("lit.wisdom"), reader(tp("reading.title")), litanist("lit.let_us_attend"), reader(tp("reading")))
	prok("2")
	return items, nil
}

func holyWeekGospel(g string) []SlotItem {
	return []SlotItem{priest("sl.lit.wisdom_aright_gospel"), priest("lit.peace_be_unto_all"), choir("lit.response.and_with_thy_spirit"), priest(g + ".announce"), choir("sl.lit.glory_to_thee_o_lord"), litanist("lit.let_us_attend"), priest(g), choir("sl.lit.glory_to_thee_o_lord")}
}
