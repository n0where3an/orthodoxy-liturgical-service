package liturgy

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

// The New Martyrs and Confessors of Russia (Минея, январь, 25pn): the Sunday
// nearest to 25 January — «аще ке день прилучится в понедельник, вторник или
// среду, поем новомучеником в неделю, яже есть пред сим, аще ли в четверток,
// пяток или субботу, в неделю последующую»; on a Sunday that day itself.
//
// Their service stands for the Menaion of the date (its saint is sung on
// another day) and is a vigil: the order of a Sunday with a saint with a sign
// (vespers.sunday.saint, matins.sunday.saint, liturgy.sunday), with the
// differences its rubrics give (Facts.NewMartyrs):
//
//   - the aposticha: «И ныне» its own theotokion;
//   - the praises: the last two stichera with their own verses;
//   - the beatitudes: the tone's on 6 and the saints' on 4 (with «Слава» and
//     «И ныне»).
//
// On a Sunday of the Publican, the Prodigal or meatfare «зри маркову главу»
// (30 January, the Three Hierarchs): newMartyrsTriodionLiturgy and
// newMartyrsTriodionHours.
const newMartyrsPrefix = "me.01.25pn."

// newMartyrsSunday: the Sunday nearest to 25 January (22–28 January).
func newMartyrsSunday(day calendar.DayContext) bool {
	return day.Weekday == time.Sunday && day.Menaion.Month == time.January &&
		day.Menaion.Day >= 22 && day.Menaion.Day <= 28
}

// newMartyrsFacts: the units of the service; nil when it is not in the corpus.
func newMartyrsFacts(ctx context.Context, l MenaionLister) (map[string][]string, error) {
	m, err := menaionFacts(ctx, l, newMartyrsPrefix, func(string) bool { return true })
	if err != nil || len(m["troparion"]) == 0 || len(m["gvespers.lic.sticheron"]) == 0 {
		return nil, err
	}
	return m, nil
}

// newMartyrsBeatitudes: the saints' four, the last two at «Слава» and «И ныне».
func newMartyrsBeatitudes(f Facts) ([]string, error) {
	out := append([]string{}, mainMenaion(f, "lit.beatitudes")...)
	out = append(out, firstMain(f, "lit.beatitudes.glory"), firstMain(f, "lit.beatitudes.theotokion"))
	if len(out) != 4 || out[2] == "" || out[3] == "" {
		return nil, fmt.Errorf("no beatitudes of the New Martyrs: reimport the Menaion")
	}
	return out, nil
}

// newMartyrsTriodionLiturgy: the liturgy with the Triodion, by the Mark
// chapter: «блаженна гласа на д, и триоди песнь г-я на д, и святых на д. По
// входе тропарь воскресен, и святых. Таже кондак воскресен: Слава, святых: И
// ныне, триоди. Прокимен, апостол, аллилуиа, евангелие и причастен дне, и
// святых»; items is the Triodion's slot.
func newMartyrsTriodionLiturgy(sel SlotSelector, f Facts, pr triodionProfile, items []SlotItem) ([]SlotItem, error) {
	switch sel.From {
	case "lit_antiphon":
		if sel.Section != "3" {
			return items, nil
		}
		oct, own := f.Octoechos["lit.beatitudes"], []string(nil)
		for k := 1; ; k++ {
			id := f.Triodion[fmt.Sprintf("canon.ode.3.troparion.%d", k)]
			if id == "" {
				break
			}
			own = append(own, id)
		}
		if len(oct) < 4 || len(own) == 0 {
			return nil, fmt.Errorf("Triodion %s: no beatitudes of the tone or no 3rd ode", f.TriodionDay)
		}
		saints, err := newMartyrsBeatitudes(f)
		if err != nil {
			return nil, err
		}
		hymns := append([]string{}, oct[:4]...)
		for i := 0; i < 4; i++ {
			hymns = append(hymns, own[i%len(own)])
		}
		return beatitudesWithTroparia(append(hymns, saints...)), nil
	case "lit_troparia":
		res, resK := first(f.Octoechos, "troparion"), first(f.Octoechos, "kontakion")
		k := pr.unit(f, pr.kontakion)
		if res == "" || resK == "" || k == "" {
			return nil, fmt.Errorf("Triodion %s: no resurrectional troparion or kontakion", f.TriodionDay)
		}
		return []SlotItem{choir(res), choir(firstMain(f, "troparion")), choir(resK), choir("common.glory"),
			choir(firstMain(f, "kontakion")), choir("common.and_now"), choir(k)}, nil
	case "lit_prokeimena":
		if p := firstMain(f, "lit.prokeimenon"); p != "" && f.Tones[p] > 0 {
			items = append(items, prokeimenonOnce(f.Tones[p], p)...)
		}
	case "lit_alleluia":
		if v := firstMain(f, "lit.alleluia.verse"); v != "" {
			items = append(items, reader(v), choir("common.alleluia.thrice"))
		}
	case "lit_apostles":
		if r := firstMain(f, "lit.apostle"); r != "" {
			items = append(items, reader(r))
		}
	case "lit_gospels":
		if r := firstMain(f, "lit.gospel"); r != "" {
			items = append(items, litanist(r))
		}
	case "lit_kinonik": // before «Аллилуиа»
		if k := firstMain(f, "lit.kinonik"); k != "" {
			n := len(items) - 1
			items = append(append(append([]SlotItem{}, items[:n]...), choir(k)), items[n])
		}
	}
	return items, nil
}

// newMartyrsTriodionHours: «на часех тропарь воскресен: Слава, святых…
// кондаки, воскресен, триоди и святых, пременяюще глаголем» (hour 1..4).
func newMartyrsTriodionHours(f Facts, pr triodionProfile, part string, hour int) ([]SlotItem, error) {
	hymn := ""
	switch part {
	case "troparion_first":
		hymn = first(f.Octoechos, "troparion")
	case "troparion":
		hymn = firstMain(f, "troparion")
	case "kontakion":
		hymn = []string{first(f.Octoechos, "kontakion"), pr.unit(f, pr.kontakion), firstMain(f, "kontakion")}[(max(hour, 1)-1)%3]
	}
	if hymn == "" {
		return nil, fmt.Errorf("Triodion %s: no %s of the hours", f.TriodionDay, strings.TrimSuffix(part, "_first"))
	}
	return []SlotItem{reader(hymn)}, nil
}
