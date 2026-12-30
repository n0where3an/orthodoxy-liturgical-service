package liturgy

import (
	"context"
	"fmt"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

// The compline of Friday evenings in Great Lent (dated Saturday;
// compline.lent.* in data/rules/compline.yaml): «последование минеи,
// прилучающихся святых в субботы и недели святыя четыредесятницы, поется в
// повечериях, или егда изволит екклисиарх. Тако творим во всех пятках в вечер
// святыя и великия четыредесятницы» (Типикон, гл. 49; «в пяток сей на
// повечерии поем службу минеи, имущаго святаго прилучитися в неделю третию
// поста»). The Saturday's saint is sung at Saturday matins with the
// Triodion; the coming Sunday's ordinary saint, without a sign and outside a
// feast's days, is read here after the canon, as the saints moved to compline
// (moved_saint).
func (p *Planner) lentFridayCompline(ctx context.Context, f Facts, slots map[string][]SlotItem) error {
	v, ok, err := p.movedSaint(ctx, f, liturgicalDay(f.Day.Date.AddDays(1)))
	if err != nil || !ok {
		return err
	}
	setComplineSaints(f, slots, []Facts{v})
	return nil
}

// movedSaint: the view of the day's ordinary saint whose service is read at
// compline (complineSaintCanon): none in a feast's days or with a sign
// (doxology and higher — sung on the day itself, by the Mark chapters).
func (p *Planner) movedSaint(ctx context.Context, f Facts, day calendar.DayContext) (Facts, bool, error) {
	if p.Feasts != nil && p.Feasts.At(day) != nil {
		return Facts{}, false, nil
	}
	men, err := MenaionFacts(ctx, p.Menaion, day.Menaion)
	if err != nil {
		return Facts{}, false, err
	}
	v := f
	v.Day, v.Menaion, v.MainPrefix, v.Feast = day, men, "", nil
	// The sign of the Menaion's (first) commemoration: 2 March, St Theodotus
	// without a sign, is moved, though a second commemoration of the day has
	// the doxology.
	v.Sign = ""
	if ml, ok := p.Menaion.(metaLister); ok {
		signs, err := ml.UnitMeta(ctx, []string{fmt.Sprintf("ty.%02d.%02d.sign.1", int(day.Menaion.Month), day.Menaion.Day)}, "sign")
		if err != nil {
			return Facts{}, false, err
		}
		for _, sg := range signs {
			v.Sign = sg
		}
	}
	if forefeastDays[menaionKey(v)].troparion != "" || v.redSign() {
		return Facts{}, false, nil
	}
	if len(readSaintCanon(v, false)) == 0 {
		if firstMain(v, "troparion") != "" {
			return Facts{}, false, fmt.Errorf("Menaion %v: no canon of the saint for compline", day.Menaion)
		}
		return Facts{}, false, nil
	}
	return v, true, nil
}

// lentFridayComplines: the rules of Friday evenings that take the Sunday's
// saint.
var lentFridayComplines = map[string]bool{
	"compline.lent.friday": true, "compline.lent.theodore_eve": true,
}
