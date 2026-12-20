package liturgy

import (
	"fmt"
	"sort"
	"strings"
)

// greatCanonSlot serves both the four evenings and the full canon on
// Thursday. The numbered places preserve the Triodion's order within an ode.
func greatCanonSlot(sel SlotSelector, f Facts) ([]SlotItem, error) {
	var items []SlotItem
	switch sel.Section {
	case "sedalen":
		for i := 1; i <= 3; i++ {
			id := f.Triodion[fmt.Sprintf("great.sedalen.%d", i)]
			if id == "" {
				return nil, fmt.Errorf("Great Canon: missing sedalen %d", i)
			}
			if i == 2 {
				items = append(items, reader("common.glory"))
			}
			if i == 3 {
				items = append(items, reader("common.and_now"))
			}
			items = append(items, choir(id))
		}
		return items, nil
	case "beatitudes":
		for i := 1; i <= 30; i++ {
			switch i {
			case 29:
				items = append(items, reader("common.glory"))
			case 30:
				items = append(items, reader("common.and_now"))
			}
			id := f.Triodion[fmt.Sprintf("great.beatitudes.%d", i)]
			if id == "" {
				return nil, fmt.Errorf("Great Canon: missing beatitude %d", i)
			}
			if i%2 == 1 && i < 29 {
				items = append(items, choir(id))
			} else {
				items = append(items, reader(id))
			}
		}
		return items, nil
	}
	bounds, ok := map[string][2]int{"compline": {1, 9}, "1-3": {1, 3}, "4-6": {4, 6}, "7-8": {7, 8}, "9": {9, 9}}[sel.Section]
	if !ok {
		return nil, fmt.Errorf("unknown Great Canon section %q", sel.Section)
	}
	evening := sel.Section == "compline"
	for ode := bounds[0]; ode <= bounds[1]; ode++ {
		prefix := fmt.Sprintf("great.ode.%d.", ode)
		var keys []string
		for k := range f.Triodion {
			if strings.HasPrefix(k, prefix) {
				keys = append(keys, k)
			}
		}
		sort.Strings(keys)
		items = append(items, reader(fmt.Sprintf("ch.canon.ode.%d", ode)))
		irmos := ""
		for _, k := range keys {
			id := f.Triodion[k]
			role := k[strings.LastIndexByte(k, '.')+1:]
			switch role {
			case "irmos":
				irmos = id
				items = append(items, SlotItem{Ref: id, Performer: Choir, Repeat: 2})
				continue
			case "glory":
				items = append(items, reader("common.glory"))
			case "now":
				items = append(items, reader("common.and_now"))
			case "bare": // «Благословим Отца…», троичен, «Хвалим…»
			case "penitential", "mary", "andrew", "apostles":
				if role == "penitential" {
					role = "mercy"
				}
				items = append(items, choir("tp.w5_thu.great.refrain."+role))
			default:
				return nil, fmt.Errorf("unknown Great Canon place %s", k)
			}
			items = append(items, reader(id))
		}
		if irmos == "" {
			return nil, fmt.Errorf("Great Canon %s: missing irmos for ode %d", f.TriodionDay, ode)
		}
		if ode == 9 || !evening && (ode == 3 || ode == 6 || ode == 8) {
			items = append(items, choir(irmos))
		}
		if evening && ode == 6 {
			k := f.Triodion["great.kontakion"]
			if k == "" {
				return nil, fmt.Errorf("Great Canon %s: missing kontakion", f.TriodionDay)
			}
			items = append(items, choir(k))
		}
	}
	return items, nil
}
