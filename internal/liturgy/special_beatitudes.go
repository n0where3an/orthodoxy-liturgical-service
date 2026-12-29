package liturgy

import "fmt"

// Four troparia of an ode, keeping its theotokion last when the ode is short.
func canonFour(f Facts, canon, ode int, feast bool) ([]string, error) {
	key := fmt.Sprintf("matins.canon.%d.ode.%d.", canon, ode)
	get := mainMenaion
	if feast {
		get = feastAll
	}
	ts := get(f, key+"troparion")
	if len(ts) == 0 {
		return nil, fmt.Errorf("no troparia for %s on %v", key, f.Day.Date)
	}
	var out []string
	for len(out) < 4 {
		out = append(out, ts[len(out)%len(ts)])
	}
	if th := get(f, key+"theotokion"); len(th) > 0 {
		out[3] = th[0]
	}
	return out, nil
}

// December 18, 20–24, 26 and 31. The Fathers' third ode and the
// sixth ode of David, Joseph and James belong to the Sunday appendix.
func nativityBeatitudes(f Facts) ([]SlotItem, error) {
	day := f.Day.Menaion.Day
	oct := f.Octoechos["lit.beatitudes"]
	n := 4
	if day < 20 {
		n = 6
	}
	if kinsmenMonday(f.Day) {
		// «блаженна от канона праздника песнь 3, на 4: и святых песнь 6-я,
		// на 4» (the Menaion, 26 December).
		n = 0
	}
	if len(oct) < n {
		return nil, fmt.Errorf("missing Sunday beatitudes for tone %d", f.Day.Tone)
	}
	hymns := append([]string{}, oct[:n]...)
	var own []string
	for i := 1; i <= 4; i++ {
		id := f.SpecialUnits[fmt.Sprintf("lit.beatitudes.%d", i)]
		if id == "" {
			return nil, fmt.Errorf("missing beatitudes of %s: reimport Menaion", f.Special)
		}
		own = append(own, id)
	}
	if f.Special == "fathers" {
		hymns = append(hymns, own...)
		if day >= 20 {
			ode, err := canonFour(f, 1, 6, false)
			if err != nil {
				return nil, err
			}
			hymns = append(hymns, ode...)
		}
	} else {
		// The successive odes of the Nativity, ending with the ninth on the apodosis.
		ode := map[int]int{26: 3, 27: 1, 28: 4, 29: 7, 30: 8, 31: 9}[day]
		feast, err := canonFour(f, 1, ode, true)
		if err != nil {
			return nil, err
		}
		hymns = append(hymns, feast...)
		hymns = append(hymns, own...)
	}
	return beatitudesWithTroparia(hymns), nil
}
