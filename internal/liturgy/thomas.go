package liturgy

import (
	"fmt"
	"strconv"
	"strings"
)

// Thomas Sunday (Антипасха): the order is data/rules/thomas.yaml; Go keeps
// the Gospel and the canon.
const thomas = paschal + "thomas."

// thomasGospel: the eleven-week cycle has not started yet; the
// Pentecostarion explicitly appoints the first resurrection Gospel.
func thomasGospel(f Facts) ([]SlotItem, error) {
	f.Eothinon = 1
	return sundayMatinsSlot(SlotSelector{From: "sm_gospel"}, f)
}

// thomasCanon: the odes of section ("1,3"): the irmos twice, the troparia
// (four in odes 4 and 7, else three) with «Слава Тебе, Боже наш», the last
// two at «Слава» and «И ныне»; in the full order on 12 with the verses of
// the biblical odes (Facts.OdeVerses). The katavasia the Paschal irmos.
func thomasCanon(f Facts, section string) ([]SlotItem, error) {
	var out []SlotItem
	for _, s := range strings.Split(section, ",") {
		o, err := strconv.Atoi(s)
		if err != nil {
			return nil, fmt.Errorf("Thomas Sunday: ode %q", s)
		}
		b := fmt.Sprintf("ode.%d.", o)
		out = append(out, reader(fmt.Sprintf("ch.canon.ode.%d", o)), SlotItem{Ref: thomas + b + "irmos", Performer: Choir, Repeat: 2})
		var hymns []string
		n := 3
		if o == 4 || o == 7 {
			n = 4
		}
		for j := 1; j <= n; j++ {
			hymns = append(hymns, fmt.Sprintf("%s%stroparion.%d", thomas, b, j))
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
