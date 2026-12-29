package liturgy

import (
	"context"
	"fmt"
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
	sunday := liturgicalDay(f.Day.Date.AddDays(1))
	if p.Feasts != nil && p.Feasts.At(sunday) != nil {
		return nil
	}
	men, err := MenaionFacts(ctx, p.Menaion, sunday.Menaion)
	if err != nil {
		return err
	}
	v := f
	v.Day, v.Menaion, v.MainPrefix, v.Feast = sunday, men, "", nil
	// The sign of the Menaion's (first) commemoration: 2 March, St Theodotus
	// without a sign, is moved, though a second commemoration of the day has
	// the doxology.
	if ml, ok := p.Menaion.(metaLister); ok {
		signs, err := ml.UnitMeta(ctx, []string{fmt.Sprintf("ty.%02d.%02d.sign.1", int(sunday.Menaion.Month), sunday.Menaion.Day)}, "sign")
		if err != nil {
			return err
		}
		for _, sg := range signs {
			v.Sign = sg
		}
	}
	if forefeastDays[menaionKey(v)].troparion != "" || v.redSign() {
		return nil // a saint with a sign: sung on the Sunday itself (the Mark chapters)
	}
	saint := readSaintCanon(v, false)
	if len(saint) == 0 {
		if firstMain(v, "troparion") != "" {
			return fmt.Errorf("Menaion %v: no canon of the Sunday's saint for compline", sunday.Menaion)
		}
		return nil
	}
	slots["moved_saint"] = saint
	return nil
}

// lentFridayComplines: the rules of Friday evenings that take the Sunday's
// saint.
var lentFridayComplines = map[string]bool{
	"compline.lent.friday": true, "compline.lent.theodore_eve": true, "compline.lent.akathist_eve": true,
}
