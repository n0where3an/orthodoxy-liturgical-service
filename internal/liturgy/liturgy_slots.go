package liturgy

import (
	"fmt"
	"strings"
	"time"
)

// Selectors of the Liturgy. Part says whose service it is:
//
//   - "" — a weekday: the hymns and readings of the day; a Menaion saint's
//     own prokeimenon, alleluia, readings and communion verse are added after
//     the day's (Typikon: «дне и святаго»);
//   - "saint" — a saint with a sign (polyeleos, vigil) on a weekday: the
//     same, with the saint's troparion and kontakion after the entrance and
//     the beatitudes from the canon;
//   - "feast" — a twelve feast: everything of the feast, the festal
//     antiphons (feasts of the Lord) or the beatitudes from the canon, the
//     entrance verse, the zadostoinik.

// The twelve feasts whose zadostoinik refrain is in the corpus
// (lit.zadostoinik.refrain.<feast>).
var zadostoinikRefrain = map[string]bool{"nativity_of_theotokos": true, "exaltation": true, "entry_of_theotokos": true,
	"meeting": true, "annunciation": true, "transfiguration": true, "dormition": true}

// zadostoinikIrmos: the irmos sung as the zadostoinik where the rubric of
// the day does not name it — the 9th ode of the first canon, but of the
// second on the Nativity of the Theotokos («Чуждо матерем девство»).
func zadostoinikIrmos(feast string) string {
	if feast == "nativity_of_theotokos" {
		return "matins.canon.2.ode.9.irmos"
	}
	return "matins.canon.1.ode.9.irmos"
}

type dayLiturgy struct {
	troparia, kontakia []string
	prokTone, alTone   int
}

// Troparia, kontakia and the tones of the prokeimenon and alleluia of the
// day (Часослов, «Указ о тропарех»; Служебник, «Прокимны и аллилуиа дневнии»).
var weekdayLiturgy = map[time.Weekday]dayLiturgy{
	time.Monday:    {[]string{"ch.troparion.day.mon"}, []string{"ch.kontakion.day.mon"}, 4, 5},
	time.Tuesday:   {[]string{"ch.troparion.day.tue"}, []string{"ch.kontakion.day.tue"}, 7, 4},
	time.Wednesday: {[]string{"ch.troparion.day.wed"}, []string{"ch.kontakion.day.wed"}, 3, 8},
	time.Thursday:  {[]string{"ch.troparion.day.thu", "ch.troparion.day.thu.2"}, []string{"ch.kontakion.day.thu", "ch.kontakion.day.thu.2"}, 8, 1},
	time.Friday:    {[]string{"ch.troparion.day.wed"}, []string{"ch.kontakion.day.wed"}, 7, 1},
	time.Saturday:  {[]string{"ch.troparion.day.sat"}, []string{"ch.kontakion.day.sat"}, 8, 4},
}

// saintFirst: on Saturday the saint's prokeimenon, Apostle, alleluia, Gospel
// and communion verse come before the day's (Типикон, гл. 12: «прежде стаго,
// таже дне: предваряет бо всегда рядоваго апостола и еиглиа, кроме гдсских
// праздников»); on the other weekdays, and on Saturday in an afterfeast
// («апостол и еиглие чтется прежде субботе…, потом прдтечи», 7 January), after
// them.
func saintFirst(f Facts) bool { return f.Day.Weekday == time.Saturday && f.Feast == nil }

// departed: a parental Saturday (Dimitrievskaya; the Triodion's are not yet
// sung), or a Saturday with «Аллилуиа» (alleluiaSaturday). After the day's, «и другий за упокой» (Типикон, гл. 13): the
// prokeimenon «Души их во благих водворятся» (once), the Apostle (1 Thess,
// зач. 270) and the Gospel (John, зач. 16), the alleluia verse and the
// communion verse «Блажени, яже избрал».
func departed(f Facts) bool {
	return f.Day.Weekday == time.Saturday && (f.Day.Departed != "" || alleluiaSaturday(f.vars()))
}

const departedApostle, departedGospel = "lect.zach.ap.270", "lect.zach.jn.16"

func choir(ref string) SlotItem    { return SlotItem{Ref: ref, Performer: Choir} }
func litanist(ref string) SlotItem { return SlotItem{Ref: ref, Performer: Litanist} }
func priest(ref string) SlotItem   { return SlotItem{Ref: ref, Performer: Priest} }

func liturgySlot(sel SlotSelector, f Facts) ([]SlotItem, error) {
	if sel.Part == "circumcision" {
		return circumcisionSlot(sel, f)
	}
	if f.Special == "sat_before_exaltation" && f.Feast == nil && (sel.From == "lit_prokeimena" || sel.From == "lit_alleluia") {
		if items, ok, err := specialSundayLiturgySlot(sel, f); ok || err != nil {
			return items, err
		}
	}
	if sel.Part == "afterfeast" {
		return afterfeastLiturgySlot(sel, f)
	}
	if sel.Part == "triodion" {
		return triodionLiturgySlot(sel, f)
	}
	if sel.Part == "annunciation" {
		return annunciationLiturgySlot(sel, f)
	}
	if sel.Part == "meeting_triodion" {
		return meetingTriodionLiturgySlot(sel, f)
	}
	if sel.Part == "meeting_afterfeast" {
		return meetingAfterfeastSlot(sel, f)
	}
	if strings.HasPrefix(sel.Part, "sunday") {
		if items, ok, err := sundayLiturgySlot(sel, f); ok || err != nil {
			return items, err
		}
	}
	feast := sel.Part == "feast"
	switch sel.From {
	case "lit_antiphon":
		return litAntiphon(f, sel.Section, sel.Part)
	case "lit_entrance":
		if e := firstMain(f, "lit.entrance"); e != "" && feast {
			return []SlotItem{litanist(e)}, nil // proclaimed; the choir goes on with the troparion
		}
		return []SlotItem{choir("ch.lit.come_let_us_worship.weekday")}, nil
	case "lit_troparia":
		return litTroparia(f, sel.Part)
	case "lit_trisagion":
		if t := firstMain(f, "lit.trisagion"); t != "" && feast {
			return []SlotItem{{Ref: t, Repeat: 3, Performer: Choir}, choir("common.glory_now"), choir(t)}, nil
		}
		return []SlotItem{{Ref: "common.trisagion", Repeat: 3, Performer: Choir}, choir("common.glory_now"),
			choir("common.trisagion.immortal"), choir("common.trisagion")}, nil
	case "lit_prokeimena":
		return litProkeimena(f, feast)
	case "lit_apostles":
		return litReadings(f, feast, "apostle")
	case "lit_alleluia":
		return litAlleluia(f, feast)
	case "lit_gospels":
		return litReadings(f, feast, "gospel")
	case "lit_kinonik":
		return litKinonik(f, feast)
	case "lit_truly_meet":
		if feast && f.Feast != nil {
			if z, ok := nativityTheophanyZadostoinik[f.Feast.ID]; ok {
				return []SlotItem{choir("ir.pripev." + f.Feast.ID + ".1.irmos"), choir(z)}, nil
			}
		}
		z := firstMain(f, "lit.zadostoinik")
		if z == "" && feast && f.Feast != nil && zadostoinikRefrain[f.Feast.ID] {
			// Not named in the rubric: the irmos of the 9th ode.
			z = firstMain(f, zadostoinikIrmos(f.Feast.ID))
		}
		if z != "" && feast {
			// The zadostoinik: the refrain of the feast, then the irmos.
			if f.Feast != nil && zadostoinikRefrain[f.Feast.ID] {
				return []SlotItem{choir("lit.zadostoinik.refrain." + f.Feast.ID), choir(z)}, nil
			}
			return []SlotItem{choir(z)}, nil
		}
		return []SlotItem{choir("ch.lit.it_is_truly_meet")}, nil
	}
	return nil, fmt.Errorf("unknown liturgy selector %q", sel.From)
}

func dayOf(f Facts) (dayLiturgy, error) {
	d, ok := weekdayLiturgy[f.Day.Weekday]
	if !ok {
		return d, fmt.Errorf("no weekday hymns of the Liturgy on %v", f.Day.Weekday)
	}
	return d, nil
}

// litAntiphon: the typical antiphons (Psalms 102, 145, the beatitudes) or
// the festal antiphons of the Menaion.
func litAntiphon(f Facts, n, part string) ([]SlotItem, error) {
	if part == "feast" {
		if festal := mainMenaion(f, "lit.antiphon."+n); len(festal) > 0 {
			var items []SlotItem
			for _, id := range festal {
				items = append(items, choir(id))
			}
			return items, nil
		}
	}
	switch n {
	case "1":
		return []SlotItem{choir("ch.typika.psalm_102"), choir("common.glory_now"), choir("ch.typika.psalm_102.refrain")}, nil
	case "2":
		return []SlotItem{choir("common.glory"), choir("ch.typika.psalm_145"), choir("common.and_now"), choir("ch.typika.only_begotten")}, nil
	}
	return litBeatitudes(f, part)
}

// litBeatitudes: «Во Царствии Твоем» and the beatitudes; with a canon of the
// Menaion — on 8: troparia after «Блажени милостивии»… and at «Слава»,
// the theotokion at «И ныне».
func litBeatitudes(f Facts, part string) ([]SlotItem, error) {
	var items []SlotItem
	verse := func(i int) SlotItem { return choir(fmt.Sprintf("ch.typika.beatitudes.%d", i)) }
	troparia := mainMenaion(f, "lit.beatitudes")
	// Typikon ch. 12: the saint on four before the tone on four,
	// otherwise the tone alone on six.
	if part == "" && f.Day.Weekday == time.Saturday && f.Feast == nil {
		if len(f.Octoechos["lit.beatitudes"]) > 0 {
			return saturdayBeatitudes(f, troparia)
		}
	}
	if part == "" || len(troparia) == 0 {
		for i := 0; i <= 10; i++ {
			items = append(items, verse(i))
		}
		return append(items, choir("common.glory_now")), nil
	}
	for i := 0; i <= 4; i++ {
		items = append(items, verse(i))
	}
	k := 0
	next := func() SlotItem { t := troparia[k%len(troparia)]; k++; return choir(t) }
	for i := 5; i <= 10; i++ {
		items = append(items, verse(i), next())
	}
	items = append(items, choir("common.glory"), next())
	th := firstMain(f, "lit.beatitudes.theotokion")
	if th == "" {
		return append(items, choir("common.and_now"), next()), nil
	}
	return append(items, choir("common.and_now"), choir(th)), nil
}

// templeOfDay: the dedications whose hymns are those of the weekday itself
// (Monday: the bodiless powers; Wednesday, Friday: the Cross; Thursday:
// St Nicholas) — not sung twice.
var templeOfDay = map[time.Weekday][]string{
	time.Monday: {"archangel_michael"}, time.Wednesday: {"exaltation"}, time.Thursday: {"nicholas"},
	time.Friday: {"exaltation"},
}

// litTemple: the temple whose troparion and kontakion are added after the
// entrance, nil when none is given or its hymns are already the day's.
func litTemple(f Facts, troparia []string) *Temple {
	t := f.Temple
	if t == nil {
		return nil
	}
	for _, id := range troparia {
		if id == t.Troparion {
			return nil // the patronal feast itself
		}
	}
	for _, id := range templeOfDay[f.Day.Weekday] {
		if id == t.ID {
			return nil
		}
	}
	return t
}

// litTroparia: the troparia and kontakia after the entrance. With a temple
// (Типикон; «Богослужебные указания»):
//
//   - weekday, a church of the Lord: the temple's troparion, the day's, the
//     saint's; the temple's kontakion, the day's, the saint's; «Слава» «Со
//     святыми упокой», «И ныне» «Предстательство»;
//   - of the Theotokos: the day's troparion, the temple's, the saint's; the
//     day's kontakion, the saint's; «Слава» «Со святыми упокой», «И ныне»
//     the temple's kontakion;
//   - of a saint: the day's troparion, the temple's, the saint's; the day's
//     kontakion, the temple's, the saint's; «Слава» «Со святыми упокой»,
//     «И ныне» «Предстательство»;
//   - a saint with a sign: the Lord's temple's troparion first, else after
//     the saint's; «Слава» the saint's kontakion, «И ныне» the kontakion of
//     a church of the Theotokos, else «Предстательство» (the temple's
//     kontakion before «Слава» in a church of the Lord or of a saint);
//   - at a twelve feast only the feast's.
func litTroparia(f Facts, part string) ([]SlotItem, error) {
	troparia, kontakia := mainMenaion(f, "troparion"), mainMenaion(f, "kontakion")
	switch part {
	case "feast":
		if f.Feast != nil && f.Feast.Troparion != "" && f.Feast.Kontakion != "" {
			// The feast's own (the Theophany's is not the Menaion's first:
			// those of the Royal Hours come before it).
			return []SlotItem{choir(f.Feast.Troparion), choir("common.glory_now"), choir(f.Feast.Kontakion)}, nil
		}
		if len(troparia) == 0 || len(kontakia) == 0 {
			return nil, fmt.Errorf("no troparion or kontakion of the feast")
		}
		return []SlotItem{choir(troparia[0]), choir("common.glory_now"), choir(kontakia[0])}, nil
	case "saint":
		if len(troparia) == 0 || len(kontakia) == 0 {
			return nil, fmt.Errorf("no troparion or kontakion of the saint")
		}
		t := litTemple(f, troparia)
		var items []SlotItem
		if t != nil && t.Kind == TempleLord {
			items = append(items, choir(t.Troparion))
		}
		for _, tr := range troparia {
			items = append(items, choir(tr))
		}
		now := "ch.kontakion.protection"
		if t != nil {
			switch t.Kind {
			case TempleTheotokos:
				items = append(items, choir(t.Troparion))
				now = t.Kontakion
			case TempleSaint:
				items = append(items, choir(t.Troparion), choir(t.Kontakion))
			case TempleLord:
				items = append(items, choir(t.Kontakion))
			}
		}
		return append(items, choir("common.glory"), choir(kontakia[0]), choir("common.and_now"), choir(now)), nil
	}
	// A forefeast (Типикон, гл. 52): «тропарь и кондак предпразднства, и
	// стаго рядоваго… дне же не глаголется, зане октоих не поется» — the
	// forefeast's troparion and the saint's; «Слава» the saint's kontakion,
	// «И ныне» the forefeast's.
	if fT, fK := feastHymns(f); f.Feast == nil && fK != "" {
		// On the eve the day's hymns are all the forefeast's.
		if eveOf(f.Day) != "" && fT != "" {
			return []SlotItem{choir(fT), choir("common.glory_now"), choir(fK)}, nil
		}
		var items []SlotItem
		if fT != "" {
			items = append(items, choir(fT))
		}
		if s := saintHymns(f, "troparion", fT); len(s) > 0 {
			items = append(items, choir(s[0]))
		}
		if s := saintHymns(f, "kontakion", fK); len(s) > 0 {
			return append(items, choir("common.glory"), choir(s[0]), choir("common.and_now"), choir(fK)), nil
		}
		return append(items, choir("common.glory_now"), choir(fK)), nil
	}
	if f.Day.Weekday == time.Saturday {
		return saturdayTroparia(f, troparia, kontakia), nil
	}
	d, err := dayOf(f)
	if err != nil {
		return nil, err
	}
	if len(troparia) == 0 || len(kontakia) == 0 {
		return nil, fmt.Errorf("no Menaion troparion or kontakion for %02d.%02d", int(f.Day.Menaion.Month), f.Day.Menaion.Day)
	}
	t := litTemple(f, troparia)
	doxology := f.greatDoxology()
	var items []SlotItem
	if t != nil && t.Kind == TempleLord {
		items = append(items, choir(t.Troparion))
	}
	for _, tr := range d.troparia {
		items = append(items, choir(tr))
	}
	if t != nil && t.Kind != TempleLord {
		items = append(items, choir(t.Troparion))
	}
	items = append(items, choir(troparia[0]))
	if t != nil && t.Kind == TempleLord && !doxology {
		items = append(items, choir(t.Kontakion))
	}
	for _, k := range d.kontakia {
		items = append(items, choir(k))
	}
	if t != nil && t.Kind == TempleSaint {
		items = append(items, choir(t.Kontakion))
	}
	now := "ch.kontakion.protection"
	if t != nil && (t.Kind == TempleTheotokos || t.Kind == TempleLord && doxology) {
		now = t.Kontakion
	}
	if doxology {
		// A saint whose great doxology is sung: not «Со святыми упокой»,
		// «Слава» the saint's kontakion (Типикон, гл. 52).
		return append(items, choir("common.glory"), choir(kontakia[0]), choir("common.and_now"), choir(now)), nil
	}
	return append(items, choir(kontakia[0]), choir("common.glory"), choir("ch.kontakion.with_the_saints"),
		choir("common.and_now"), choir(now)), nil
}

// saturdayTroparia (Типикон, гл. 12; гл. 52): the troparion of a church of
// the Lord or of the Theotokos, «Апостоли, мученицы и пророцы», the saint's
// troparion and kontakion — without them «Помяни, Господи»; «Слава» «Со
// святыми упокой», «И ныне» «Яко начатки». The kontakia of the temple are
// not sung on Saturday, nor the hymns of a saint's church («вси стии
// именовани суть в дневном тропаре»). A saint whose great doxology is sung:
// «Слава» his kontakion, «И ныне» the kontakion of a church of the Lord or
// of the Theotokos, else «Предстательство».
func saturdayTroparia(f Facts, troparia, kontakia []string) []SlotItem {
	t := litTemple(f, troparia)
	if t != nil && t.Kind == TempleSaint {
		t = nil
	}
	var items []SlotItem
	if t != nil {
		items = append(items, choir(t.Troparion))
	}
	items = append(items, choir("ch.troparion.day.sat"))
	if len(troparia) == 0 {
		items = append(items, choir("ch.troparion.day.sat.2"))
	} else {
		items = append(items, choir(troparia[0]))
	}
	if f.greatDoxology() && len(kontakia) > 0 {
		now := "ch.kontakion.protection"
		if t != nil {
			now = t.Kontakion
		}
		return append(items, choir("common.glory"), choir(kontakia[0]), choir("common.and_now"), choir(now))
	}
	if len(kontakia) > 0 {
		items = append(items, choir(kontakia[0]))
	}
	return append(items, choir("common.glory"), choir("ch.kontakion.with_the_saints"),
		choir("common.and_now"), choir("ch.kontakion.day.sat"))
}

// prokeimenon sung with its verse: the reader announces the tone and says it,
// the choir sings it, the verse, the choir, the first half, the choir.
func prokeimenonBlock(tone int, prok, verse string) []SlotItem {
	items := []SlotItem{reader(fmt.Sprintf("lit.prokeimenon.tone.%d", tone)), reader(prok), choir(prok)}
	if verse != "" {
		items = append(items, reader(verse), choir(prok))
	}
	return append(items, reader(prok), choir(prok))
}

// prokeimenonOnce: a second prokeimenon, once, without its verse.
func prokeimenonOnce(tone int, prok string) []SlotItem {
	return []SlotItem{reader(fmt.Sprintf("lit.prokeimenon.tone.%d", tone)), reader(prok), choir(prok)}
}

func litProkeimena(f Facts, feast bool) ([]SlotItem, error) {
	men := firstMain(f, "lit.prokeimenon")
	menVerse := firstMain(f, "lit.prokeimenon.verse")
	if feast {
		if men == "" || f.Tones[men] == 0 {
			return nil, fmt.Errorf("no prokeimenon of the feast")
		}
		return prokeimenonBlock(f.Tones[men], men, menVerse), nil
	}
	d, err := dayOf(f)
	if err != nil {
		return nil, err
	}
	day := "sl.prokeimenon." + WeekdayKey(f.Day.Weekday)
	var items []SlotItem
	switch {
	case men == "" || f.Tones[men] == 0:
		items = prokeimenonBlock(d.prokTone, day, day+".verse")
	case saintFirst(f):
		items = append(prokeimenonBlock(f.Tones[men], men, menVerse), prokeimenonOnce(d.prokTone, day)...)
	default:
		// The saint's prokeimenon: once, without its verse.
		items = append(prokeimenonBlock(d.prokTone, day, day+".verse"), prokeimenonOnce(f.Tones[men], men)...)
	}
	if departed(f) {
		items = append(items, prokeimenonOnce(7, "sl.prokeimenon.sat.dead")...)
	}
	return items, nil
}

// litReadings: the Apostle(s) or Gospel(s): the ordinary one and the
// saint's, or the feast's.
func litReadings(f Facts, feast bool, which string) ([]SlotItem, error) {
	type reading struct{ text, announce string }
	var list []reading
	men := firstMain(f, "lit."+which)
	// A Saturday before or after the Nativity, the Theophany, the Exaltation
	// (specialSaturday): its own reading, then the ordinary one (when the
	// lectionary appoints it), then the saint's.
	if own := f.SpecialUnits["lit."+which]; own != "" && (!feast || f.Special == "sat_before_exaltation") && f.Day.Weekday != time.Sunday {
		items, err := specialSundayReadings(f, which, false)
		return items, err
	}
	if !feast {
		l, err := lection(f, which)
		if err != nil {
			return nil, err
		}
		key := map[string]string{"apostle": "ap", "gospel": "gos"}[which]
		ref := fmt.Sprintf("lect.%s.%d.%d", key, l.Week, int(l.Weekday))
		list = append(list, reading{ref, ref + ".announce"})
	}
	if men != "" {
		if saintFirst(f) {
			list = append([]reading{{men, men + ".announce"}}, list...)
		} else {
			list = append(list, reading{men, men + ".announce"})
		}
	}
	if !feast && departed(f) {
		ref := map[string]string{"apostle": departedApostle, "gospel": departedGospel}[which]
		list = append(list, reading{ref, ref + ".announce"})
	}
	if len(list) == 0 {
		return nil, fmt.Errorf("no %s of the feast", which)
	}
	// Only the first reading is announced; the others follow it at once.
	var items []SlotItem
	first := list[0]
	if which == "apostle" {
		items = append(items, litanist("lit.wisdom"), reader(first.announce), litanist("lit.let_us_attend"), reader(first.text))
	} else {
		items = append(items, litanist(first.announce), choir("sl.lit.glory_to_thee_o_lord"), priest("lit.let_us_attend"), litanist(first.text))
	}
	for _, r := range list[1:] {
		if which == "apostle" {
			items = append(items, reader(r.text))
		} else {
			items = append(items, litanist(r.text))
		}
	}
	return items, nil
}

func litAlleluia(f Facts, feast bool) ([]SlotItem, error) {
	block := func(tone int, v1, v2 string) []SlotItem {
		items := []SlotItem{reader(fmt.Sprintf("lit.alleluia.tone.%d", tone)), choir("common.alleluia.thrice"),
			reader(v1), choir("common.alleluia.thrice")}
		if v2 != "" {
			items = append(items, reader(v2), choir("common.alleluia.thrice"))
		}
		return items
	}
	men := firstMain(f, "lit.alleluia.verse")
	menV2 := ""
	if l := mainMenaion(f, "lit.alleluia.verse"); len(l) > 1 {
		menV2 = l[1]
	}
	if feast {
		if men == "" || f.Tones[men] == 0 {
			return nil, fmt.Errorf("no alleluia of the feast")
		}
		return block(f.Tones[men], men, menV2), nil
	}
	d, err := dayOf(f)
	if err != nil {
		return nil, err
	}
	day := WeekdayKey(f.Day.Weekday)
	var items []SlotItem
	switch {
	case men != "" && f.Tones[men] > 0 && saintFirst(f):
		// The saint's alleluia, then the day's first verse.
		items = append(block(f.Tones[men], men, menV2), reader("sl.alleluia."+day+".verse.1"), choir("common.alleluia.thrice"))
	default:
		items = block(d.alTone, "sl.alleluia."+day+".verse.1", "sl.alleluia."+day+".verse.2")
		if men != "" {
			items = append(items, reader(men), choir("common.alleluia.thrice")) // the saint's verse
		}
	}
	if departed(f) {
		items = append(items, reader("sl.alleluia.sat.dead.verse"), choir("common.alleluia.thrice"))
	}
	return items, nil
}

func litKinonik(f Facts, feast bool) ([]SlotItem, error) {
	men := firstMain(f, "lit.kinonik")
	if feast {
		if men == "" {
			return nil, fmt.Errorf("no communion verse of the feast")
		}
		return []SlotItem{choir(men), choir("common.alleluia.thrice")}, nil
	}
	day := "sl.kinonik." + WeekdayKey(f.Day.Weekday)
	items := []SlotItem{choir(day)}
	if men != "" && men != day {
		if saintFirst(f) {
			items = []SlotItem{choir(men), choir(day)}
		} else {
			items = append(items, choir(men))
		}
	}
	if departed(f) {
		items = append(items, choir("sl.kinonik.sat.dead"))
	}
	return append(items, choir("common.alleluia.thrice")), nil
}

func saturdayBeatitudes(f Facts, troparia []string) ([]SlotItem, error) {
	oct := f.Octoechos["lit.beatitudes"]
	glory, now := first(f.Octoechos, "lit.beatitudes.glory"), first(f.Octoechos, "lit.beatitudes.now")
	if len(oct) == 4 && glory != "" && now != "" {
		hymns := fill(troparia, 4)
		if len(hymns) > 0 {
			oct = oct[2:]
		}
		hymns = append(hymns, oct...)
		return beatitudesWithTroparia(append(hymns, glory, now)), nil
	}
	return nil, fmt.Errorf("Octoechos tone %d: incomplete Saturday beatitudes", f.Day.Tone)
}
