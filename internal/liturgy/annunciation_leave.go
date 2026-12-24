package liturgy

import (
	"fmt"
	"strings"
	"time"
)

// 26 March, the leave-taking of the Annunciation and the synaxis of the
// Archangel Gabriel, on a Sunday of Great Lent: the troparia and kontakia of
// «Указ о отдании Благовещения» (the Menaion, end of 25 March). On a weekday
// «Аллилуиа» is sung, with no troparion of the Archangel.
//
//   - the 4th and the 5th Sundays: at «Бог Господь» the resurrectional
//     twice, «Слава» the Archangel's, «И ныне» the feast's; at the hours
//     «Слава» the feast's and its kontakion; at the liturgy the
//     resurrectional, the feast's and the Archangel's, the resurrectional
//     kontakion, «Слава» the Archangel's, «И ныне» the feast's;
//   - the Sunday of the Cross: the Archangel is sung on Monday; the Cross's
//     at «Слава», the feast's at «И ныне».
//
// The stichera and the canon of the leave-taking are not there yet, nor the
// Saturdays; on Lazarus Saturday, Palm Sunday and later there is no
// leave-taking.
const (
	archangelTroparion = "me.03.26.troparion.1"
	archangelKontakion = "me.03.26.kontakion.1"
	annKontakion       = annFeast + "kontakion.1"
)

func annunciationLeave(f Facts) bool {
	switch f.TriodionDay {
	case "lent3", "lent4", "lent5":
	default:
		return false
	}
	return f.Day.Menaion.Month == time.March && f.Day.Menaion.Day == 26 &&
		containsID(f.Menaion, "troparion", archangelTroparion) && containsID(f.Menaion, "kontakion", archangelKontakion)
}

func annunciationLeaveMatins(f Facts, day string) ([]SlotItem, error) {
	res := first(f.Octoechos, "troparion")
	glory := archangelTroparion
	if f.TriodionDay == "lent3" {
		glory = day
	}
	if res == "" || glory == "" {
		return nil, fmt.Errorf("Triodion %s: no troparia at «God is the Lord»", f.TriodionDay)
	}
	return append([]SlotItem{{Ref: res, Repeat: 2, Performer: Choir}}, annEnding(glory, annTroparion)...), nil
}

// annunciationLeaveHours: hour 1..4. The Sunday of the Cross: the 1st hour
// the Cross's, then the feast's troparion, the kontakia alternating.
func annunciationLeaveHours(f Facts, pr triodionProfile, part string, hour int) ([]SlotItem, error) {
	cross := f.TriodionDay == "lent3"
	id := ""
	switch part {
	case "troparion_first":
		id = first(f.Octoechos, "troparion")
	case "troparion":
		id = annTroparion
		if cross && hour <= 1 {
			id = pr.unit(f, pr.troparion)
		}
	case "kontakion":
		id = annKontakion
		if cross && hour%2 == 1 {
			id = pr.unit(f, pr.kontakion)
		}
	}
	if id == "" {
		return nil, fmt.Errorf("Triodion %s: no %s of the hours", f.TriodionDay, strings.TrimSuffix(part, "_first"))
	}
	return []SlotItem{reader(id)}, nil
}

func annunciationLeaveLiturgy(f Facts, pr triodionProfile) ([]SlotItem, error) {
	res, resK := first(f.Octoechos, "troparion"), first(f.Octoechos, "kontakion")
	if res == "" || resK == "" {
		return nil, fmt.Errorf("Octoechos tone %d: no resurrectional troparion or kontakion", f.Day.Tone)
	}
	end := func(k string) []SlotItem {
		return []SlotItem{choir("common.glory"), choir(k), choir("common.and_now"), choir(annKontakion)}
	}
	if f.TriodionDay == "lent3" {
		t, k := pr.unit(f, pr.troparion), pr.unit(f, pr.kontakion)
		if t == "" || k == "" {
			return nil, fmt.Errorf("Triodion lent3: no troparion or kontakion of the Cross")
		}
		return append([]SlotItem{choir(res), choir(t), choir(annTroparion)}, end(k)...), nil
	}
	return append([]SlotItem{choir(res), choir(annTroparion), choir(archangelTroparion), choir(resK)}, end(archangelKontakion)...), nil
}
