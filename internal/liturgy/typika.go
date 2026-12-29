package liturgy

import (
	"fmt"
	"time"
)

// The typika (изобразительны) without a liturgy, by the Horologion:
//
//   - a weekday (the preparatory weeks of the Triodion, an ordinary weekday
//     without a feast): Psalms 102 and 145, «Единородный Сыне», the
//     beatitudes, … the kontakia, «Господи, помилуй» 12, «Всесвятая Троице»,
//     «Буди имя Господне», Psalm 33, the dismissal (weekday_typika.yaml);
//   - the Lenten weekdays and Wednesday and Friday of the cheesefare week
//     («в великую м-цу не глаголем изобразительныя псалмы»): the beatitudes
//     with «Помяни нас, Господи» to every verse (in the cheesefare week
//     «скоро, без пения»), «Помяни нас» thrice with a prostration each, …
//     the kontakia, «Господи, помилуй» 40, «Честнейшую», «Боже, ущедри
//     ны», the prayer of St Ephrem; vespers follows (lenten_typika.yaml).
//
// The kontakia («аще же аллилуиа пето, или несть владычний праздник,
// ниже стаго празднуемаго, глаголи первее преображения, таже дне и храма:
// аще же есть храм гдсский, глаголи первее храма, таже дне и стаго
// рядоваго»): the Transfiguration's, the day's (Monday the bodiless powers',
// Tuesday the Forerunner's, Wednesday and Friday the Cross's, Thursday the
// apostles' and St Nicholas's), the temple's; «Слава» «Со святыми упокой»,
// «И ныне» «Предстательство» — a church of the Theotokos its kontakion,
// Saturday the martyrs' «Яко начатки».

const transfigurationKontakion = "me.08.06.kontakion.1"

var dayKontakia = map[time.Weekday][]string{
	time.Monday: {"ch.kontakion.day.mon"}, time.Tuesday: {"ch.kontakion.day.tue"},
	time.Wednesday: {"ch.kontakion.day.wed"}, time.Thursday: {"ch.kontakion.day.thu", "ch.kontakion.day.thu.2"},
	time.Friday: {"ch.kontakion.day.wed"},
}

func typikaSlot(sel SlotSelector, f Facts) ([]SlotItem, error) {
	switch sel.From {
	case "ty_kontakia":
		return typikaKontakia(f), nil
	case "ty_beatitudes":
		// «Помяни нас, Господи» to every verse; the cheesefare week reads them.
		const refrain = "ch.typika.remember_us.1"
		items := []SlotItem{choir("ch.typika.beatitudes.0")}
		if f.LentSaint {
			for v := 1; v <= 10; v++ {
				items = append(items, reader(fmt.Sprintf("ch.typika.beatitudes.%d", v)))
			}
			return append(items, reader("common.glory_now")), nil
		}
		if cheesefareHourDays[f.Day.PaschaOffset] != "" {
			for v := 1; v <= 10; v++ {
				items = append(items, reader(fmt.Sprintf("ch.typika.beatitudes.%d", v)))
			}
			return append(items, reader("common.glory_now"), choir(refrain)), nil
		}
		for v := 1; v <= 10; v++ {
			items = append(items, choir(fmt.Sprintf("ch.typika.beatitudes.%d", v)), choir(refrain))
		}
		return append(items, reader("common.glory"), choir(refrain), reader("common.and_now"), choir(refrain)), nil
	}
	return nil, fmt.Errorf("unknown typika selector %q", sel.From)
}

func typikaKontakia(f Facts) []SlotItem {
	var items []SlotItem
	temple := litTemple(f, nil)
	day := dayKontakia[f.Day.Weekday]
	if k := f.Triodion["cross.kontakion"]; k != "" {
		// Wednesday and Friday of the Cross week: «на изобразительных –
		// кондак Триоди (Креста), глас 7-й: Не ктому пламенное оружие» in
		// place of the Octoechos' «Вознесыйся на Крест».
		day = []string{k}
	}
	switch {
	case f.LentSaint:
		now := "ch.kontakion.protection"
		if temple != nil && temple.Kind == TempleTheotokos {
			now = temple.Kontakion
		} else if temple != nil && temple.Kontakion != "" {
			items = append(items, reader(temple.Kontakion))
		}
		return append(items, reader("common.glory"), reader(firstMain(f, "kontakion")), reader("common.and_now"), reader(now))
	case earlyHolyWeek[f.Day.PaschaOffset].id != "":
		// Triodion, Great Wednesday: «кондак Великия среды, и храма
		// святаго… И ныне, храма Богородицы».
		items = append(items, reader("tp."+f.TriodionDay+".kontakion"))
		if f.Temple != nil && f.Temple.Kind == TempleSaint {
			items = append(items, reader(f.Temple.Kontakion))
		}
		temple = f.Temple
	case temple != nil && temple.Kind == TempleLord:
		items = append(items, reader(temple.Kontakion))
		for _, k := range day {
			items = append(items, reader(k))
		}
		if k := firstMain(f, "kontakion"); k != "" { // «и стаго рядоваго»
			items = append(items, reader(k))
		}
	default:
		items = append(items, reader(transfigurationKontakion))
		for _, k := range day {
			items = append(items, reader(k))
		}
		if temple != nil && temple.Kind == TempleSaint {
			items = append(items, reader(temple.Kontakion))
		}
	}
	now := "ch.kontakion.protection"
	switch {
	case f.Day.Weekday == time.Saturday:
		now = "ch.kontakion.day.sat"
	case temple != nil && temple.Kind == TempleTheotokos:
		now = temple.Kontakion
	}
	return append(items, reader("common.glory"), reader("ch.kontakion.with_the_saints"), reader("common.and_now"), reader(now))
}
