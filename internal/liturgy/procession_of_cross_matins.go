package liturgy

import (
	"fmt"
	"time"
)

// Matins of 1 August, the Procession of the precious Wood of the Cross and
// the seven Maccabees (Типикон, гл. 48; the Menaion): «на Бог Господь,
// тропарь Креста, дважды. Слава, мучеников: и ныне, Креста, и обычныя
// кафисмы, и седальны Октоиха… Канон Октоиха на 4: и Креста на 6, и
// мучеников на 4. Катавасия: Крест начертав: по 3-й песни кондак святых и
// икос, и седален святых. Слава, и ныне, Креста. По 6-й песни кондак
// Креста и икос… Славословие великое»; after the Trisagion «Спаси, Господи»
// thrice, the Cross brought out.
//
// The Menaion has one ikos, printed after the Cross's kontakion. The
// veneration of the Cross and the blessing of the waters are not in the
// template.

func processionOfCrossSlot(sel SlotSelector, f Facts) ([]SlotItem, error) {
	const (
		martyrs = "me.08.01.troparion.1"
		cross   = "me.08.01.troparion.2"
	)
	switch sel.From {
	case "pc_troparia":
		return []SlotItem{{Ref: cross, Repeat: 2, Performer: Choir}, reader("common.glory"), choir(martyrs),
			reader("common.and_now"), choir(cross)}, nil
	case "pc_end_troparia":
		return []SlotItem{{Ref: cross, Repeat: 3, Performer: Choir}}, nil
	case "pc_sedalny_1":
		if f.Day.Weekday == time.Saturday {
			return saturdaySedalny(f)
		}
		return matinsSedalny(f, 1)
	case "pc_canon":
		v := f
		v.Katavasia, v.KatavasiaFixed = canonIrmoi("me.09.14.matins.canon.1"), true
		return matinsCanon(v, sel.Section)
	case "pc_sedalen":
		sed, err := matinsMenaionSedalen(f)
		return append(kontakiaIkos("me.08.01.", []int{1}, 0), sed...), err
	case "pc_kontakion":
		return kontakiaIkos("me.08.01.", []int{2}, 1), nil
	}
	return nil, fmt.Errorf("unknown matins selector %q of 1 August", sel.From)
}
