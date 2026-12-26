package liturgy

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// The canon of the church's patron at Saturday matins (-temple), by the
// Typikon:
//
//   - гл. 12, a saint without a sign: the Menaion's canon with its irmos on
//     6, «и по нем храма святаго, на 4», the Octoechos's of the martyrs on 4;
//     «аще ли два святых… храма же канон оставляется» (гл. 11);
//   - гл. 11, a church of the Lord or of the Theotokos: «поем прежде храма
//     канон, со ирмосом на 6», the saint's on 4, the martyrs' on 4; the
//     six-fold saint, any church: «храма со ирмосом на 4, и святаго на 6»;
//   - гл. 11, the great doxology (and higher): the canon of a church of the
//     Lord or of the Theotokos with its irmos on 6 instead of that of the
//     Theotokos of the past Sunday; «аще же храм святаго… храма же канон
//     оставляется»;
//   - гл. 13, «Аллилуиа»: the Menaion's with its irmos on 6, the church's on
//     4, the Octoechos's first on 4;
//   - гл. 49, the Saturdays of the Triodion (Meatfare, Cheesefare, St
//     Theodore, the 2nd to the 5th of the Fast): «канон святаго обители, со
//     ирмосом на 6» before the Triodion's.
//
// Without -temple the canon of the Theotokos of the past Sunday stands for
// the church's on the Saturdays of the Triodion, and nothing on the others.
// The troparia are given once each, as in matinsCanon. The Saturdays of the
// Pentecostarion have rules of their own (temple.* of f.Triodion).

// templeCanonPrefix: the ids of the church's canon («me.12.06.matins.canon.2.»):
// that given in temples.yaml, else the first of the service of the troparion
// that is not the vigil's canon of the Theotokos; "" when there is none.
func templeCanonPrefix(ctx context.Context, l MenaionLister, t *Temple) (string, error) {
	if t.Canon != "" {
		return t.Canon + ".", nil
	}
	book, _, ok := strings.Cut(t.Troparion, ".troparion.")
	if !ok {
		return "", nil
	}
	first := book + ".matins.canon.1."
	ids, err := l.ListIDs(ctx, first+"theotokos")
	if err != nil {
		return "", err
	}
	if len(ids) > 0 {
		return book + ".matins.canon.2.", nil
	}
	return first, nil
}

// loadTempleCanon: the canon of the church by its keys «ode.<O>.<kind>»; nil
// when the church is not given, on its patronal feast, or when its service
// has no canon in the corpus.
func loadTempleCanon(ctx context.Context, l MenaionLister, f Facts) (map[string][]string, error) {
	t := f.Temple
	if t == nil || t.IsFeastDay(int(f.Day.Menaion.Month), f.Day.Menaion.Day) {
		return nil, nil
	}
	prefix, err := templeCanonPrefix(ctx, l, t)
	if err != nil || prefix == "" {
		return nil, err
	}
	facts, err := menaionFacts(ctx, l, prefix, func(string) bool { return true })
	if err != nil {
		return nil, err
	}
	// menaionFacts leaves «matins.canon.<C>.» in the keys.
	section := strings.SplitN(prefix, ".", 4)[3]
	canon := map[string][]string{}
	for k, ids := range facts {
		if rest, ok := strings.CutPrefix(k, section); ok {
			canon[rest] = ids
		}
	}
	return canon, nil
}

// lordOrTheotokos: a church of the Lord or of the Theotokos, whose canon goes
// before the day's.
func (t *Temple) lordOrTheotokos() bool {
	return t != nil && (t.Kind == TempleLord || t.Kind == TempleTheotokos)
}

// templeOde: the church's canon has the ode.
func (f Facts) templeOde(o int) bool {
	return len(f.TempleCanon[fmt.Sprintf("ode.%d.troparion", o)]) > 0
}

// templeForTheotokos: the church's canon takes the place of the canon of the
// Theotokos of the past Sunday.
func (f Facts) templeForTheotokos() bool {
	if len(f.TempleCanon) == 0 || f.Day.Weekday != time.Saturday {
		return false
	}
	return f.TriodionDay != "" || f.Temple.lordOrTheotokos() && f.redSign()
}

// churchOde: an ode of the canon sung first on 6: the church's
// (templeForTheotokos) or that of the Theotokos of the past Sunday's matins,
// whose irmos is the resurrectional canon's where it is «тойже».
func (f Facts) churchOde(o int) (irmos string, troparia []string, theotokion string, err error) {
	if f.templeForTheotokos() && f.templeOde(o) {
		b := fmt.Sprintf("ode.%d.", o)
		return first(f.TempleCanon, b+"irmos"), f.TempleCanon[b+"troparion"], first(f.TempleCanon, b+"theotokion"), nil
	}
	b := fmt.Sprintf("matins.canon.3.ode.%d.", o)
	troparia = f.SundayOctoechos[b+"troparion"]
	if len(troparia) == 0 {
		return "", nil, "", fmt.Errorf("Octoechos tone %d: no canon of the Theotokos of Sunday matins, ode %d", f.Day.Tone, o)
	}
	if irmos = first(f.SundayOctoechos, b+"irmos"); irmos == "" {
		irmos = first(f.SundayOctoechos, fmt.Sprintf("matins.canon.1.ode.%d.irmos", o))
	}
	return irmos, troparia, first(f.SundayOctoechos, b+"theotokion"), nil
}
