package liturgy

import (
	"fmt"
	"slices"
	"strings"
)

// The vigils of the four preparatory Sundays (the Publican and the Pharisee,
// the Prodigal Son, Meatfare, Cheesefare) and the services of the Cheesefare
// Saturday (prep_saturdays.go), by the Triodion, the Typikon (гл. 49) and the
// Menaion's chapters for what may meet them: 14 and 30 January, 1, 2 and 24
// February.
//
// An ordinary saint is not sung on them («последование прилучившагося святаго
// … поем в пяток на повечерии»). What is sung with the Triodion (prepKind):
//
//	saint       a polyeleos or a vigil (the Three Hierarchs, 24 February, the New Martyrs)
//	forefeast   1 February (Tryphon left out)
//	feast       the Meeting
//	afterfeast  of the Theophany or the Meeting
//	apodosis    of the Theophany (14 January) or the Meeting
//	plain       none of them
//
// The Typikon gives the order for the Three Hierarchs and 24 February; the
// other great saints are sung by it too. What the Menaion does not name
// (the litiya on a parish's vigil without its own) follows Params.Typikon.
//
//   - «Господи, воззвах» on 10, the praises and the canon: prepOrders;
//   - «Слава» the Triodion's, «И ныне» the dogmatikon, the theotokion in the
//     tone of «Слава» or the feast's; at the aposticha with a saint «Слава» his
//     and «И ныне» the Triodion's;
//   - matins: the polyeleos with a third psalm, «На реках вавилонских», from the
//     Prodigal Son on; on the Sunday of the Publican «Непорочны», if there is no
//     saint or feast with a polyeleos; «Покаяния отверзи ми двери»;
//   - the katavasia (Типикон, гл. 19) «Отверзу уста моя» on the Publican, the
//     Triodion's on the others; with a feast, its days or a saint the feast's or
//     the season's (always the Triodion's on Meatfare, with a saint on Cheesefare).

const (
	prepPlain      = "plain"
	prepSaint      = "saint"
	prepForefeast  = "forefeast"
	prepFeast      = "feast"
	prepAfterfeast = "afterfeast"
	prepApodosis   = "apodosis"
)

var prepSundayIDs = map[string]bool{"publican": true, "prodigal": true, "meatfare": true, "cheesefare": true}

// prepKind: what is sung with the Triodion on a preparatory Sunday or the
// Cheesefare Saturday; "" on other days.
func (f Facts) prepKind() string {
	if !prepSundayIDs[f.TriodionDay] && f.TriodionDay != "sat_cheesefare" {
		return ""
	}
	switch {
	case f.Feast != nil && f.Feast.IsFeastDay(f.Day):
		return prepFeast
	case f.Feast != nil && f.Feast.IsApodosis(f.Day):
		return prepApodosis
	case f.Feast != nil:
		return prepAfterfeast
	case menaionKey(f) == "02.01" && f.MainPrefix == "":
		return prepForefeast
	}
	v := greatFromDaily(f)
	if len(mainMenaion(v, "gvespers.paremia")) > 0 && len(mainMenaion(v, "gvespers.lic.sticheron")) > 0 {
		return prepSaint
	}
	return prepPlain
}

// prepOrder: how many hymns of the Octoechos, the Triodion and of what is
// sung with it.
type prepOrder struct {
	lic   [3]int // on 10: the Octoechos, the Triodion, the other
	canon [5]int // the resurrectional, of the Cross, of the Theotokos, the Triodion's, the other
}

func prepOrderOf(day, kind string) prepOrder {
	meatfare := day == "meatfare"
	switch kind {
	case prepSaint:
		switch day {
		case "meatfare":
			return prepOrder{[3]int{3, 4, 3}, [5]int{4, 0, 0, 6, 4}}
		case "cheesefare":
			return prepOrder{[3]int{4, 3, 3}, [5]int{4, 0, 2, 4, 4}}
		}
		return prepOrder{[3]int{3, 3, 4}, [5]int{4, 0, 2, 4, 4}}
	case prepForefeast, prepAfterfeast:
		if meatfare {
			return prepOrder{[3]int{3, 4, 3}, [5]int{4, 0, 0, 6, 4}}
		}
		return prepOrder{[3]int{4, 3, 3}, [5]int{4, 0, 2, 4, 4}}
	case prepFeast:
		if meatfare {
			return prepOrder{[3]int{3, 4, 3}, [5]int{4, 0, 0, 6, 4}}
		}
		return prepOrder{[3]int{3, 3, 4}, [5]int{4, 0, 0, 4, 6}}
	case prepApodosis:
		return prepOrder{[3]int{3, 3, 4}, [5]int{4, 0, 0, 4, 6}}
	}
	switch day {
	case "publican":
		return prepOrder{[3]int{7, 3, 0}, [5]int{4, 2, 2, 6, 0}}
	case "meatfare":
		return prepOrder{[3]int{6, 4, 0}, [5]int{4, 0, 2, 8, 0}}
	}
	return prepOrder{[3]int{6, 4, 0}, [5]int{4, 2, 2, 6, 0}}
}

// prepLitiyaPraises: the Triodion's stichera of the praises that give way to
// others there and are sung at the litiya («за еже не оставити триоднаго
// стиха ни единаго, еже ему не петися»; Menaion, 2 February).
var prepLitiyaPraises = map[string][]string{
	"publican":   {"matins.praises.sticheron.4", "matins.praises.glory"},
	"prodigal":   {"matins.praises.sticheron.1", "matins.praises.sticheron.3", "matins.praises.glory"},
	"meatfare":   {"matins.praises.sticheron.1", "matins.praises.sticheron.2"},
	"cheesefare": {"matins.praises.sticheron.1", "matins.praises.sticheron.2"},
}

// The verses before the Triodion's own praises.
const (
	verseArise   = "tp.publican.matins.praises.verse.3"   // «Воскресни, Господи Боже мой»
	verseConfess = "tp.publican.matins.praises.verse.4"   // «Исповемся Тебе, Господи»
	verseRejoice = "tp.prep.matins.praises.verse.rejoice" // «Возвеселюся и возрадуюся о Тебе»
	fathersVerse = "tp.sat_cheesefare.canon.refrain"      // «Преподобнии отцы, молите Бога о нас»
)

// versed: a sticheron with its own verse ("" the psalm's in order).
type versed struct{ verse, ref string }

// prepPraises: the Triodion's stichera of the praises and its «Слава».
func (f Facts) prepPraises() ([]versed, string) {
	tp := func(k string) string { return f.Triodion[k] }
	st := func(n int) string { return tp(fmt.Sprintf("matins.praises.sticheron.%d", n)) }
	switch f.TriodionDay {
	case "publican":
		return []versed{{"", tp("gvespers.lic.sticheron.1")}, {"", tp("gvespers.lic.sticheron.2")},
			{verseArise, st(3)}, {verseConfess, st(4)}}, tp("matins.praises.glory")
	case "prodigal":
		return []versed{{"", st(1)}, {verseArise, st(2)}, {verseConfess, st(3)}}, tp("matins.praises.glory")
	}
	return []versed{{"", st(1)}, {verseConfess, st(2)}, {verseRejoice, st(3)}, {verseArise, st(4)}}, st(4)
}

// prepHymns: the hymns of the companion of the Triodion (prepKind).
type prepHymns struct {
	lic              []string
	licGlory, licNow string

	litiya                 []string
	litiyaGlory, litiyaNow string
	apoGlory, apoNow       string
	apoVerses              []string

	troparion, kontakion, ikos string
	sedalen                    []string
	sedalenGlory               string
	exapostilarion             string
	praises                    []string
	praisesVerses              []string // before the last stichera
	praisesGlory, praisesNow   string

	canons []string // matins.canon.N of view
	view   Facts
}

// writtenTwice: the services whose first sticheron of the praises is written
// out twice.
var writtenTwice = map[string]bool{"01.30": true, "02.02": true, "02.11": true, "02.12": true, "02.24": true}

// onceEach: the companion's stichera of the praises, each once.
func onceEach(h prepHymns) []string {
	if writtenTwice[menaionKey(h.view)] && len(h.praises) > 1 {
		return h.praises[1:]
	}
	return h.praises
}

func menaionCanons(f Facts) []string {
	var out []string
	for c := 1; c <= 3; c++ {
		if b := fmt.Sprintf("matins.canon.%d", c); firstMain(f, b+".ode.1.troparion") != "" {
			out = append(out, b)
		}
	}
	return out
}

func (f Facts) prepCompanion() (prepHymns, error) {
	kind := f.prepKind()
	var h prepHymns
	switch kind {
	case prepSaint:
		v := greatFromDaily(f)
		h.view = v
		h.lic, h.licGlory = mainMenaion(v, "gvespers.lic.sticheron"), firstMain(v, "gvespers.lic.glory")
		h.litiya, h.litiyaGlory = mainMenaion(v, "gvespers.litiya.sticheron"), firstMain(v, "gvespers.litiya.glory")
		h.apoGlory = firstMain(v, "gvespers.aposticha.glory")
		h.apoVerses = mainMenaion(v, "gvespers.aposticha.verse")
		h.troparion, h.kontakion, h.ikos = saintHymn(v, "troparion"), saintHymn(v, "kontakion"), firstMain(v, "matins.ikos")
		h.sedalen, h.sedalenGlory = mainMenaion(v, "matins.sedalen"), firstMain(v, "matins.sedalen.glory")
		h.exapostilarion = firstMain(v, "matins.exapostilarion")
		h.praises, h.praisesGlory = mainMenaion(v, "matins.praises.sticheron"), firstMain(v, "matins.praises.glory")
		h.praisesVerses = mainMenaion(v, "matins.praises.verse")
		h.canons = firstN(menaionCanons(v), 1)
		if len(h.canons) == 0 || h.troparion == "" {
			return h, fmt.Errorf("Menaion %s: no canon or troparion of the saint", menaionKey(f))
		}
	case prepForefeast:
		me := func(k string) string { return firstMain(f, k) }
		h.view = f
		h.lic = firstN(mainMenaion(f, "vespers.lic.sticheron"), 3)
		h.litiya, h.litiyaNow = mainMenaion(f, "vespers.aposticha.sticheron"), me("matins.aposticha.glory_now")
		h.apoNow = me("vespers.aposticha.glory_now")
		h.troparion = forefeastDays["02.01"].troparion
		h.kontakion, h.ikos = "me.02.01.kontakion.2", me("matins.ikos")
		h.sedalen = []string{me("matins.sedalen.glory")}
		h.exapostilarion = "me.02.01.matins.exapostilarion.2"
		h.canons = []string{"matins.canon.1"}
	case prepFeast, prepAfterfeast, prepApodosis:
		fv := f
		if kind != prepFeast {
			if f.FeastMenaion == nil {
				return h, fmt.Errorf("no Menaion of the feast %s", f.Feast.ID)
			}
			fv = feastView(f)
		} else {
			f.FeastMenaion = f.Menaion
		}
		h.view = fv
		var err error
		if h.lic, err = feastStichera(f, 0); err != nil {
			return h, err
		}
		h.troparion, h.kontakion, h.ikos = f.Feast.Troparion, f.Feast.Kontakion, firstMain(fv, "matins.ikos")
		if eveFeast(f) {
			id := f.Feast.ID
			h.licNow = "ev." + id + ".lic.glory_now"
			for i := 1; i <= 5; i++ {
				h.litiya = append(h.litiya, fmt.Sprintf("gc.%s.litiya.%d", id, i))
			}
			h.litiyaNow = "gc." + id + ".litiya.now"
		} else {
			h.licNow = firstMain(fv, "gvespers.lic.now")
			h.litiya = firstN(mainMenaion(fv, "gvespers.litiya.sticheron"), 3)
			h.litiyaNow = firstMain(fv, "gvespers.litiya.now")
		}
		ap := festalAposticha(fv)
		h.apoNow = firstMain(ap, "vespers.aposticha.glory_now")
		h.praisesVerses = mainMenaion(ap, "vespers.aposticha.verse")
		h.sedalen = mainMenaion(fv, "matins.sedalen")
		h.exapostilarion = firstMain(fv, "matins.exapostilarion")
		h.praises, h.praisesGlory = mainMenaion(fv, "matins.praises.sticheron"), firstMain(fv, "matins.praises.glory")
		h.praisesNow = firstMain(fv, "matins.praises.now")
		if h.praisesGlory == "" {
			h.praisesGlory = h.praisesNow // «Слава, и ныне»
		}
		h.canons = menaionCanons(fv)
		if len(h.canons) == 0 || h.licNow == "" || h.apoNow == "" {
			return h, fmt.Errorf("%s: incomplete service of the feast", f.Feast.ID)
		}
	}
	return h, nil
}

// prepLitiya: the litiya is sung: always at the Meeting and with a saint
// whose Menaion has it, else by the Typikon (with the temple's sticheron, so
// where the temple is given; in the days of a feast its own suffice).
func (f Facts) prepLitiya(kind string, h prepHymns) bool {
	switch kind {
	case prepFeast:
		return true
	case prepAfterfeast, prepApodosis:
		return f.Typikon
	case prepSaint:
		if len(h.litiya) > 0 {
			return true
		}
	}
	return f.Typikon && f.Temple != nil
}

// prepTempleLitiya: the litiya of a preparatory Sunday begins with the
// temple's sticheron (plan.go).
func (f Facts) prepTempleLitiya() bool {
	if !prepSundayIDs[f.TriodionDay] {
		return false
	}
	k := f.prepKind()
	return k == prepPlain || k == prepSaint || k == prepForefeast
}

func prepSundaySlot(sel SlotSelector, f Facts) ([]SlotItem, error) {
	if !prepSundayIDs[f.TriodionDay] {
		return nil, fmt.Errorf("no preparatory Sunday on %v", f.Day.Date)
	}
	h, err := f.prepCompanion()
	if err != nil {
		return nil, err
	}
	items, err := prepSundayItems(sel, f, f.prepKind(), h)
	if err != nil {
		return nil, err
	}
	if items, err = present(items); err != nil {
		return nil, fmt.Errorf("%s (%s), %s: %w", f.TriodionDay, f.prepKind(), sel.Section, err)
	}
	return items, nil
}

func prepSundayItems(sel SlotSelector, f Facts, kind string, h prepHymns) ([]SlotItem, error) {
	tp := func(k string) string { return f.Triodion[k] }
	day := f.TriodionDay
	order := prepOrderOf(day, kind)
	dogmatikon := first(f.Octoechos, "gvespers.lic.dogmatikon")
	theotokion := func(glory string) string { return bogorTheotokion(f.Tones[glory], "aposticha") }
	switch sel.Section {
	case "lic":
		oct := f.Octoechos["gvespers.lic.sticheron"]
		own := numbered(f.Triodion, "gvespers.lic.sticheron.")
		if len(oct) != 7 || len(own) == 0 {
			return nil, fmt.Errorf("%s: no stichera of the Octoechos or the Triodion at «Господи, воззвах»", day)
		}
		st := append([]string{}, oct[:order.lic[0]]...)
		if f.publicanTheophany() { // the feast's before the Triodion's
			if len(h.lic) == 0 {
				return nil, fmt.Errorf("%s: no stichera of the Menaion", day)
			}
			return licWithVerses(f, append(append(st, fill(h.lic, order.lic[2])...), fill(own, order.lic[1])...)), nil
		}
		if kind == prepApodosis { // «триоди 3 со славным», the feast's too
			st = append(st, append(fill(own, order.lic[1]-1), tp("gvespers.lic.glory"))...)
		} else {
			st = append(st, fill(own, order.lic[1])...)
		}
		if n := order.lic[2]; n > 0 {
			if len(h.lic) == 0 {
				return nil, fmt.Errorf("%s: no stichera of the Menaion", day)
			}
			st = append(st, fill(h.lic, n)...)
		}
		return licWithVerses(f, st), nil
	case "lic_glory_now":
		switch kind {
		case prepFeast:
			return gloryAndNow(tp("gvespers.lic.glory"), h.licNow), nil
		case prepApodosis:
			return gloryAndNow(h.licNow, dogmatikon), nil
		}
		return gloryAndNow(tp("gvespers.lic.glory"), dogmatikon), nil
	case "paremias":
		if kind == prepFeast || kind == prepSaint {
			return gvParemias(h.view)
		}
		return nil, nil
	case "litiya":
		if !f.prepLitiya(kind, h) {
			return nil, nil
		}
		glory := tp("gvespers.litiya.glory")
		if kind == prepPlain {
			now := tp("gvespers.litiya.now")
			if now == "" {
				now = theotokion(glory)
			}
			return gloryAndNow(glory, now), nil
		}
		var items []SlotItem
		if kind != prepSaint {
			for _, id := range h.litiya {
				items = append(items, choir(id))
			}
		}
		if kind != prepForefeast {
			for _, k := range prepLitiyaPraises[day] {
				items = append(items, choir(tp(k)))
			}
		}
		if kind == prepSaint {
			g := h.litiyaGlory
			if g == "" {
				g = h.licGlory // its place at «Господи, воззвах» is the Triodion's
			}
			if g == "" {
				return nil, fmt.Errorf("%s: no «Слава» of the saint for the litiya", day)
			}
			return append(items, gloryAndNow(g, glory)...), nil
		}
		return append(items, gloryAndNow(glory, h.litiyaNow)...), nil
	case "loaves":
		if !f.prepLitiya(kind, h) {
			return nil, nil
		}
		return []SlotItem{{Ref: "sl.vespers.loaves_prayer"}}, nil
	case "aposticha":
		items, err := svOctoechosAposticha(f)
		if err != nil {
			return nil, err
		}
		glory := tp("gvespers.aposticha.glory")
		now := theotokion(glory)
		if kind == prepSaint && h.apoGlory != "" {
			glory, now = h.apoGlory, glory
		} else if f.publicanTheophany() && h.apoNow != "" { // «слава, праздника: и ныне, триоди»
			glory, now = h.apoNow, glory
		} else if h.apoNow != "" {
			now = h.apoNow
		}
		return append(items, gloryAndNow(glory, now)...), nil
	case "vespers_troparia":
		switch {
		case kind == prepFeast:
			return []SlotItem{{Ref: h.troparion, Repeat: 3}}, nil
		case kind == prepPlain, !f.prepLitiya(kind, h), kind == prepSaint && len(h.litiya) == 0:
			return []SlotItem{{Ref: "ch.theotokos_rejoice", Repeat: 3}}, nil
		}
		return []SlotItem{{Ref: "ch.theotokos_rejoice", Repeat: 2}, {Ref: h.troparion}}, nil

	// --- Matins ---
	case "troparia":
		res := first(f.Octoechos, "troparion")
		items := []SlotItem{{Ref: res, Repeat: 2, Performer: Choir}}
		switch kind {
		case prepPlain:
			return append(items, reader("common.glory_now"), choir(fmt.Sprintf("ch.theotokion.dismissal.%d.sun", f.Day.Tone))), nil
		case prepSaint:
			th, err := resurrectionalTheotokion(f, h.troparion)
			return append(items, gloryAndNow(h.troparion, th)...), err
		}
		return append(items, reader("common.glory_now"), choir(h.troparion)), nil
	case "sedalny_1":
		items, err := smSedalny(f, "1", "")
		if err != nil || kind != prepFeast && kind != prepAfterfeast && kind != prepApodosis || len(items) < 2 {
			return items, err
		}
		// The feast's troparion takes «Слава, и ныне» at «Бог Господь» (the
		// feast, its afterfeast and apodosis): the dismissal theotokion of
		// the tone after the 1st kathisma (Богослужебные указания, 2 February
		// 2026: «Тя, ходатайствовавшую»).
		items[len(items)-1] = choir(fmt.Sprintf("ch.theotokion.dismissal.%d.sun", f.Day.Tone))
		return items, nil
	case "kathisma_17":
		if !f.prepPolyeleos(kind) {
			return []SlotItem{{Ref: "ps.kathisma.17.1"}, {Ref: "ps.kathisma.17.2"}, {Ref: "ps.kathisma.17.3"}}, nil
		}
		return nil, nil
	case "polyeleos_third":
		if day != "publican" {
			return []SlotItem{{Ref: "ps.psalm.136"}}, nil
		}
		return nil, nil
	case "magnification", "sedalny_p":
		if kind != prepFeast && kind != prepSaint {
			return nil, nil
		}
		if sel.Section == "magnification" {
			return greatMatinsSlot(SlotSelector{From: "gm_magnification"}, h.view)
		}
		if kind == prepFeast {
			return meetingPolyeleosSedalny(h.view)
		}
		return gmSedalny(h.view, "p")
	case "hypakoe":
		// The Meeting too: «Ипакои гласа» (Богослужебные указания, 2
		// February 2026), before the feast's sessional hymns.
		return sundayMatinsSlot(SlotSelector{From: "sm_hypakoe"}, f)
	case "prokeimenon", "gospel":
		if kind == prepFeast {
			return greatMatinsSlot(SlotSelector{From: "gm_" + sel.Section}, h.view)
		}
		return sundayMatinsSlot(SlotSelector{From: "sm_" + sel.Section}, f)
	case "ps50":
		if kind == prepFeast {
			return greatMatinsSlot(SlotSelector{From: "gm_ps50"}, h.view)
		}
		return []SlotItem{reader("ch.psalm.50"), choir("common.glory"), choir("tp.ps50.glory"),
			choir("common.and_now"), choir("tp.ps50.now"), choir("ch.matins.ps50.verse"), choir("tp.ps50.sticheron")}, nil
	case "canon":
		if f.publicanTheophany() {
			order.canon = [5]int{4, 0, 0, 6, 4}
		}
		return prepCanon(f, sel.Part, kind, order.canon, h)
	case "sedalen":
		return prepAfterThird(f, kind, h), nil
	case "kontakion":
		if kind == prepFeast || kind == prepApodosis {
			return readers(h.kontakion, h.ikos), nil
		}
		if kind == prepPlain {
			return readers(tp("kontakion"), tp("kontakion.2"), tp("ikos")), nil
		}
		return readers(tp("kontakion"), tp("ikos")), nil
	case "exapostilaria":
		if f.Eothinon < 1 {
			return nil, fmt.Errorf("no eothinon on %v", f.Day.Date)
		}
		items := []SlotItem{choir(fmt.Sprintf("oc.eothinon.%d.exapostilarion", f.Eothinon))}
		own := numbered(f.Triodion, "matins.exapostilarion.")
		if len(own) == 0 {
			return nil, fmt.Errorf("%s: no exapostilarion in the Triodion", day)
		}
		switch {
		case kind == prepPlain:
			for _, id := range own[:len(own)-1] {
				items = append(items, choir(id))
			}
			return append(items, gloryAndNow(own[len(own)-1], tp("matins.exapostilarion.theotokion"))...), nil
		case kind == prepSaint && h.exapostilarion == "":
			return append(items, gloryAndNow(own[0], tp("matins.exapostilarion.theotokion"))...), nil
		case kind == prepSaint, f.publicanTheophany():
			return append(items, gloryAndNow(h.exapostilarion, own[0])...), nil
		}
		return append(items, gloryAndNow(own[0], h.exapostilarion)...), nil
	case "praises":
		return prepPraisesItems(f, kind, h)
	}
	return nil, fmt.Errorf("unknown section %q of a preparatory Sunday", sel.Section)
}

// prepPolyeleos: the polyeleos is sung (and not «Непорочны»).
func (f Facts) prepPolyeleos(kind string) bool {
	return f.TriodionDay != "publican" || kind == prepSaint || kind == prepFeast
}

// readers: the hymns read, those that are not there left out after the first.
func readers(ids ...string) []SlotItem {
	var items []SlotItem
	for i, id := range ids {
		if id != "" || i == 0 {
			items = append(items, reader(id))
		}
	}
	return items
}

// prepAfterThird: the kontakion, the ikos and the sessional hymn after the
// 3rd ode.
func prepAfterThird(f Facts, kind string, h prepHymns) []SlotItem {
	tp := func(k string) string { return f.Triodion[k] }
	s, th := tp("matins.sedalen.1"), tp("matins.sedalen.theotokion")
	theirs := ""
	if len(h.sedalen) > 0 {
		theirs = h.sedalen[0]
	}
	switch kind {
	case prepSaint:
		items := readers(h.kontakion, h.ikos)
		if theirs == "" {
			return append(append(items, choir(s)), gloryAndNow(s, th)...)
		}
		for _, id := range h.sedalen {
			items = append(items, choir(id))
		}
		return append(items, gloryAndNow(h.sedalenGlory, s)...)
	case prepForefeast:
		items := append(readers(h.kontakion, h.ikos), SlotItem{Ref: s, Repeat: 2, Performer: Choir})
		return append(items, gloryAndNow("", theirs)...)
	case prepFeast, prepApodosis:
		return append(append(readers(tp("kontakion"), tp("ikos")), choir(s)), gloryAndNow("", theirs)...)
	case prepAfterfeast:
		if f.publicanTheophany() { // «и седален: слава, и ныне, триоди»
			return append(append(readers(h.kontakion, h.ikos), choir(theirs)), gloryAndNow("", s)...)
		}
		return append(readers(h.kontakion, h.ikos), gloryAndNow(s, theirs)...)
	}
	g := tp("matins.sedalen.glory")
	if g == "" {
		g = s // «Слава, тойже»
	}
	return append([]SlotItem{choir(s)}, gloryAndNow(g, th)...)
}

// prepPraisesItems: the stichera at the praises.
func prepPraisesItems(f Facts, kind string, h prepHymns) ([]SlotItem, error) {
	oct := f.Octoechos["matins.praises.sticheron"]
	if len(oct) < 8 {
		return nil, fmt.Errorf("Octoechos tone %d: %d praises stichera", f.Day.Tone, len(oct))
	}
	own, glory := f.prepPraises()
	late := f.TriodionDay == "meatfare" || f.TriodionDay == "cheesefare"
	if kind == prepSaint && len(h.praises) == 0 {
		kind = prepPlain
	}
	var st []versed
	octoechos := func(n int) {
		for _, id := range oct[:n] {
			st = append(st, versed{"", id})
		}
	}
	if f.publicanTheophany() {
		// The Sunday's 3, the feast's 3, the Triodion's two with their verses.
		if len(h.praises) == 0 {
			return nil, fmt.Errorf("publican: no stichera of the feast at the praises")
		}
		octoechos(3)
		for _, id := range fill(onceEach(h), 3) {
			st = append(st, versed{"", id})
		}
		st = append(st, own[2:]...)
		return append(versedPraises(f, st), gloryAndNow(glory, "oc.sun.praises.now")...), nil
	}
	switch kind {
	case prepPlain:
		if f.TriodionDay == "publican" {
			octoechos(4)
		} else {
			octoechos(5)
		}
		st = append(st, own...)
	case prepForefeast:
		if f.TriodionDay == "meatfare" {
			octoechos(4)
			st = append(st, own...)
			break
		}
		octoechos(5)
		if f.TriodionDay == "publican" {
			own = []versed{own[0], own[2], own[3]}
		}
		st = append(st, own[:3]...)
	default:
		octoechos(4)
		// Four of the feast or the saint, with «Слава» of theirs; the last two
		// with their own verses.
		four := h.praises
		if h.praisesGlory != "" && (kind != prepFeast || late) {
			four = append(fill(onceEach(h), 3), h.praisesGlory)
		} else {
			four = fill(four, 4)
		}
		verses := h.praisesVerses
		if len(verses) == 0 {
			verses = h.apoVerses
		}
		if len(verses) != 2 {
			verses = nil
		}
		for i, id := range four {
			v := ""
			if i >= 2 && verses != nil {
				v = verses[i-2]
			}
			st = append(st, versed{v, id})
		}
		if late {
			st = append(st, versed{verseArise, f.Triodion["matins.praises.sticheron.3"]})
		} else if kind == prepFeast {
			glory = h.praisesGlory
		}
	}
	return append(versedPraises(f, st), gloryAndNow(glory, "oc.sun.praises.now")...), nil
}

// versedPraises: the stichera of the praises, those without a verse of their
// own with the last verses of the psalms.
func versedPraises(f Facts, st []versed) []SlotItem {
	plain := 0
	for _, s := range st {
		if s.verse == "" {
			plain++
		}
	}
	start := max(0, len(praisesVerses)-plain)
	verses := praisesVerses[start:]
	var items []SlotItem
	for i := 2; i < start; i++ { // the verses the reading of Psalm 149 leaves out (gmPraises)
		if it, ok := f.psalmVerse(praisesVerses[i]); ok {
			items = append(items, it)
		}
	}
	i := 0
	for _, s := range st {
		v := s.verse
		if v == "" && i < len(verses) {
			v = verses[i]
			i++
		}
		if v != "" {
			items = append(items, reader(v))
		}
		items = append(items, choir(s.ref))
	}
	return items
}

// triodionOde: an ode of the Triodion's canon on n: its troparia (repeated
// when fewer), «Слава», the theotokion; more than n: all of them.
func triodionOde(f Facts, o, n int) []SlotItem {
	b := fmt.Sprintf("canon.ode.%d.", o)
	trop := numbered(f.Triodion, b+"troparion.")
	var end []string
	for _, k := range []string{"glory", "theotokion"} {
		if id := f.Triodion[b+k]; id != "" {
			end = append(end, id)
		}
	}
	if len(trop) == 0 {
		return nil
	}
	var items []SlotItem
	for _, id := range append(fill(trop, max(len(trop), n-len(end))), end...) {
		items = append(items, SlotItem{Ref: id})
	}
	return items
}

// triodionKatavasia: the katavasia of the Triodion's canon, else its irmos.
func triodionKatavasia(f Facts, o int) string {
	for _, k := range []string{"katavasia", "irmos"} {
		if id := f.Triodion[fmt.Sprintf("canon.ode.%d.%s", o, k)]; id != "" {
			return id
		}
	}
	return ""
}

func (f Facts) prepKatavasia(kind string, h prepHymns, o int) string {
	day := f.TriodionDay
	switch {
	case kind == prepFeast, kind == prepApodosis,
		day != "meatfare" && (kind == prepForefeast || kind == prepAfterfeast):
		if k := f.Katavasia[o]; f.KatavasiaSeasonal && k != "" {
			return k
		}
		return firstMain(h.view, fmt.Sprintf("matins.canon.1.ode.%d.irmos", o))
	case day == "publican" && kind == prepPlain && f.KatavasiaDefault[o] != "":
		return f.KatavasiaDefault[o]
	case day == "publican", day == "prodigal" && kind == prepSaint:
		return f.Katavasia[o]
	}
	return triodionKatavasia(f, o)
}

func prepCanon(f Facts, section, kind string, on [5]int, h prepHymns) ([]SlotItem, error) {
	odes, err := parseOdes(section)
	if err != nil {
		return nil, err
	}
	var items []SlotItem
	for _, o := range odes {
		items = append(items, reader(fmt.Sprintf("ch.canon.ode.%d", o)))
		start := len(items)
		for c := 1; c <= 3; c++ {
			b := fmt.Sprintf("matins.canon.%d.ode.%d.", c, o)
			if trop := f.Octoechos[b+"troparion"]; on[c-1] > 0 && len(trop) > 0 {
				irmos := ""
				if c == 1 {
					irmos = first(f.Octoechos, b+"irmos")
				}
				items = append(items, odeOn(irmos, trop, first(f.Octoechos, b+"theotokion"), on[c-1])...)
			}
		}
		if len(items) == start {
			return nil, fmt.Errorf("Octoechos tone %d: no Sunday canon at ode %d", f.Day.Tone, o)
		}
		tri := triodionOde(f, o, on[3])
		if len(tri) == 0 {
			return nil, fmt.Errorf("%s: no canon of the Triodion at ode %d", f.TriodionDay, o)
		}
		var other []SlotItem
		for i, c := range h.canons {
			n := on[4] / len(h.canons)
			if i < on[4]%len(h.canons) {
				n++
			}
			b := fmt.Sprintf("%s.ode.%d.", c, o)
			other = append(other, odeOn("", mainMenaion(h.view, b+"troparion"), firstMain(h.view, b+"theotokion"), n)...)
		}
		if kind == prepForefeast || f.publicanTheophany() {
			items = append(append(items, other...), tri...)
		} else {
			items = append(append(items, tri...), other...)
		}
		if len(f.OdeVerses) > 0 {
			items = append(items[:start], withOdeVerses(f, "sunday", o, slices.Clone(items[start:]))...)
		}
		k := f.prepKatavasia(kind, h, o)
		if k == "" {
			return nil, fmt.Errorf("%s: no katavasia of ode %d", f.TriodionDay, o)
		}
		items = append(items, reader("ch.canon.katavasia"), SlotItem{Ref: k})
	}
	return items, nil
}

// fathersOdes: the odes of a section with the 2nd, which only the canon of
// the Cheesefare Saturday has among those of matins.
func fathersOdes(section string) ([]int, error) {
	odes, err := parseOdes(section)
	if err == nil && strings.HasPrefix(section, "1-") {
		odes = slices.Insert(odes, 1, 2)
	}
	return odes, err
}

// prepComplineKontakion: «на повечерии, по Достойно и по Отче наш, кондак
// триоди един»; in the feast's days with «Слава, и ныне» the feast's, with a
// great saint his first. The Meatfare Saturday: «Со святыми упокой».
func prepComplineKontakion(sel SlotSelector, f Facts) ([]SlotItem, error) {
	k := f.Triodion["kontakion"]
	if f.TriodionDay == "sat_meatfare" {
		return []SlotItem{reader("ch.kontakion.with_the_saints")}, nil
	}
	h, err := f.prepCompanion()
	if err != nil || k == "" {
		return nil, fmt.Errorf("%s: no kontakion of the Triodion (%v)", f.TriodionDay, err)
	}
	switch f.prepKind() {
	case prepPlain:
		return []SlotItem{reader(k)}, nil
	case prepSaint:
		if f.TriodionDay == "sat_cheesefare" {
			return present([]SlotItem{reader(h.kontakion), reader("common.glory_now"), reader(k)})
		}
		return []SlotItem{reader(k)}, nil
	}
	if f.publicanTheophany() { // «кондак праздника. слава, и ныне, триоди»
		return present([]SlotItem{reader(h.kontakion), reader("common.glory_now"), reader(k)})
	}
	return present([]SlotItem{reader(k), reader("common.glory_now"), reader(h.kontakion)})
}

// meetingPolyeleosSedalny: the Meeting on a preparatory Sunday, after the
// polyeleos and the hypakoe: «седальны праздника, по единожды» (the
// Menaion, 2 February, the 2nd Mark chapter) — those of the 1st and the 2nd
// kathisma, «Слава, и ныне» the one after the polyeleos (Богослужебные
// указания, 2 February 2026: «Лик ангельский», «Сый со Отцем», «Слава, и
// ныне» «Младенствуеши»).
func meetingPolyeleosSedalny(v Facts) ([]SlotItem, error) {
	k1, k2 := firstMain(v, "matins.k_sedalen.1"), firstMain(v, "matins.k_sedalen.2")
	p := firstMain(v, "matins.k_sedalen.p")
	if k1 == "" || k2 == "" || p == "" {
		return nil, fmt.Errorf("Menaion %s: no sessional hymns of the feast", menaionKey(v))
	}
	return []SlotItem{choir(k1), choir(k2), reader("common.glory_now"), choir(p)}, nil
}
