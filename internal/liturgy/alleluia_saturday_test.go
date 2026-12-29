package liturgy

import (
	"testing"
	"time"
)

// A Saturday with «Аллилуиа» (Типикон, гл. 13): the vespers, the hours and
// the liturgy for the departed, not the Saturday's of the saint.
func TestAlleluiaSaturday(t *testing.T) {
	p := prepPlanner(t)
	const tropar = "ch.troparion.day.sat,common.glory,ch.troparion.day.sat.2,common.and_now,tp.sat_lent2.matins.troparion.theotokion"
	for _, d := range []struct{ year, month, day int }{{2010, 5, 30}, {2010, 10, 17}} {
		checkPlans(t, p, Params{Priest: true}, []planCase{
			{d.year, time.Month(d.month), d.day, "matins", "matins.saturday.alleluia", nil},
			{d.year, time.Month(d.month), d.day, "vespers", "vespers.alleluia_saturday", map[string]string{
				"lord_i_call":           "~vespers.lic.sticheron.3,ch.vespers.lic.verse.28,oc.",
				"lord_i_call_glory_now": "~.sun.gvespers.lic.dogmatikon",
				"troparia":              tropar}},
			{d.year, time.Month(d.month), d.day, "sixth_hour", "hours.alleluia_saturday", map[string]string{
				"troparion_first": "ch.troparion.day.sat", "troparion": "ch.troparion.day.sat.2", "kontakion": "ch.kontakion.with_the_saints"}},
			{d.year, time.Month(d.month), d.day, "liturgy", "liturgy.alleluia_saturday", map[string]string{
				"troparia":   "ch.troparion.day.sat,ch.troparion.day.sat.2,common.glory,ch.kontakion.with_the_saints,common.and_now,tp.sat_meatfare.theotokion",
				"prokeimena": "~sl.prokeimenon.sat.dead",
				"apostles":   "~lect.zach.ap.270",
				"gospels":    "~lect.zach.jn.16",
				"kinonik":    "sl.kinonik.sat,sl.kinonik.sat.dead,common.alleluia.thrice"}},
		})
	}
}

// The Sunday of the Publican in the afterfeast of the Theophany (11
// January): the Sunday's, the feast's and the Triodion's, the saint left
// out.
func TestPublicanTheophany(t *testing.T) {
	p := prepPlanner(t)
	const tp, feast = "tp.publican.", "me.01.06."
	checkPlans(t, p, Params{Priest: true}, []planCase{
		{2010, 1, 11, "vespers", "vespers.prep_sunday", map[string]string{
			"lord_i_call": "~ev.theophany.lic.3,ch.vespers.lic.verse.28," + tp + "gvespers.lic.sticheron.1",
			"aposticha":   "~common.glory," + feast + "vespers.aposticha.glory_now,common.and_now," + tp + "gvespers.aposticha.glory"}},
		{2010, 1, 11, "compline", "compline.prep_sunday", map[string]string{
			"troparia": feast + "kontakion.1,common.glory_now," + tp + "kontakion"}},
		{2010, 1, 11, "matins", "matins.prep_sunday", map[string]string{
			"canon_1_3":     "!oc.8.sun.matins.canon.3.",
			"sedalen":       feast + "kontakion.1," + feast + "matins.ikos.1," + feast + "matins.sedalen.1,common.glory_now," + tp + "matins.sedalen.1",
			"exapostilaria": "~common.glory," + feast + "matins.exapostilarion.1,common.and_now," + tp + "matins.exapostilarion.1",
			"praises":       "~" + feast + "matins.praises.sticheron.3," + tp + "matins.praises.verse.3," + tp + "matins.praises.sticheron.3"}},
		{2010, 1, 11, "first_hour", "hours.triodion", map[string]string{"troparion": feast + "troparion.3", "kontakion": feast + "kontakion.1"}},
		{2010, 1, 11, "third_hour", "hours.triodion", map[string]string{"kontakion": tp + "kontakion"}},
		{2010, 1, 11, "liturgy", "liturgy.triodion.sunday", map[string]string{
			"troparia":   "~" + feast + "troparion.3,common.glory," + feast + "kontakion.1,common.and_now," + tp + "kontakion",
			"antiphon_3": "~me.01.11.lit.beatitudes.1",
			"prokeimena": "~" + feast + "lit.prokeimenon",
			"apostles":   "~ms.after_theophany.lit.apostle,lect.ap.33.0",
			"kinonik":    "sl.kinonik.sun," + feast + "lit.kinonik,common.alleluia.thrice"}},
	})
}
