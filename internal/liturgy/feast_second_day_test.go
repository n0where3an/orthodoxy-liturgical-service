package liturgy

import "testing"

// The Nativity and the Theophany on Sunday: the feast's matins alone
// («воскресно ничтоже поем»).
func TestNativityTheophanySundayMatins(t *testing.T) {
	p := prepPlanner(t)
	checkPlans(t, p, Params{Priest: true}, []planCase{
		{2017, 12, 25, "matins", "matins.nativity_theophany", map[string]string{
			"troparia": "!oc.", "canon_1_3": "~me.12.25.matins.canon.1.ode.1.irmos"}},
		{2014, 1, 6, "matins", "matins.nativity_theophany", map[string]string{
			"troparia": "!oc.", "canon_1_3": "~me.01.06.matins.canon.1.ode.1.irmos"}},
	})
}

// The vespers of the second day of the Nativity, the Theophany, the
// Transfiguration and the Exaltation, on a weekday evening.
func TestFeastSecondDayVespers(t *testing.T) {
	p := prepPlanner(t)
	const who, ourGod = "ch.vespers.prokeimenon.great.who", "ch.vespers.prokeimenon.great.our_god"
	checkPlans(t, p, Params{Priest: true}, []planCase{
		{2018, 12, 26, "vespers", "vespers.feast_second_day", map[string]string{
			"kathisma":              "",
			"lord_i_call":           "~me.12.26.vespers.lic.sticheron.4",
			"lord_i_call_glory_now": "common.glory_now,me.12.26.vespers.lic.glory_now",
			"prokeimenon":           who,
			"prokeimenon_verse":     "~" + who + ".verse.3",
			"aposticha": "me.12.26.vespers.aposticha.sticheron.1,me.12.26.vespers.aposticha.verse.2,me.12.26.vespers.aposticha.sticheron.2," +
				"me.12.26.vespers.aposticha.verse.3,me.12.26.vespers.aposticha.sticheron.3,common.glory_now,me.12.26.vespers.aposticha.glory_now",
			"troparia": "me.12.26.troparion.1"}},
		// The Forerunner's three after the feast's.
		{2026, 1, 7, "vespers", "vespers.feast_second_day", map[string]string{
			"lord_i_call":           "~me.01.07.vespers.lic.sticheron.6",
			"lord_i_call_glory_now": "common.glory,me.01.07.vespers.lic.glory,common.and_now,me.01.07.vespers.lic.theotokion",
			"prokeimenon":           ourGod,
			"aposticha":             "!me.01.07.vespers.aposticha.verse.1",
			"troparia":              "me.01.07.troparion.1,common.glory_now,me.01.06.troparion.3"}},
		{2025, 8, 7, "vespers", "vespers.feast_second_day", map[string]string{
			"prokeimenon": ourGod, "troparia": "me.08.07.troparion.1,common.glory_now,me.08.06.troparion.1"}},
		{2026, 9, 15, "vespers", "vespers.feast_second_day", map[string]string{
			"prokeimenon": ourGod, "troparia": "me.09.15.troparion.1,common.glory_now,me.09.14.troparion.1"}},
	})
}

// The Nativity on Sunday: the kinsmen of the Lord on Monday 26 December.
func TestKinsmenMonday(t *testing.T) {
	p := prepPlanner(t)
	const kin = "ms.after_nativity."
	checkPlans(t, p, Params{Priest: true}, []planCase{
		{2017, 12, 26, "vespers", "vespers.kinsmen_monday", map[string]string{
			"lord_i_call":           "~" + kin + "vespers.lic.sticheron.3",
			"lord_i_call_glory_now": "common.glory," + kin + "vespers.lic.glory,common.and_now,me.12.26.vespers.lic.glory_now",
			"prokeimenon":           "ch.vespers.prokeimenon.great.who",
			"aposticha":             "~common.glory," + kin + "vespers.aposticha.glory,common.and_now,me.12.26.vespers.aposticha.glory_now",
			"troparia":              kin + "troparion,common.glory_now,me.12.25.troparion.1"}},
		{2017, 12, 26, "compline", "compline.kinsmen_monday", map[string]string{
			"troparia": kin + "kontakion,common.glory_now,me.12.26.kontakion.1"}},
		{2017, 12, 26, "matins", "matins.kinsmen_monday", map[string]string{
			"troparia":      "me.12.25.troparion.1x2,common.glory," + kin + "troparion,common.and_now,me.12.25.troparion.1",
			"canon_1_3":     "~ch.canon.katavasia,me.12.25.matins.canon.1.ode.1.irmos,me.12.25.matins.canon.2.ode.1.irmos",
			"canon_9":       "~" + kin + "matins.canon.1.ode.9.theotokion",
			"sedalen":       "me.12.26.kontakion.1,me.12.26.matins.ikos.1," + kin + "matins.sedalen.1,common.glory_now,me.12.25.matins.sedalen.1",
			"kontakion":     kin + "kontakion," + kin + "matins.ikos.1",
			"magnificat":    "",
			"exapostilaria": kin + "matins.exapostilarion.1x2,common.glory_now,me.12.25.matins.exapostilarion.1",
			"praises":       "~common.glory," + kin + "matins.praises.glory,common.and_now,me.12.26.matins.praises.now"}},
		{2017, 12, 26, "first_hour", "hours.kinsmen_monday", map[string]string{
			"troparion_first": "me.12.25.troparion.1", "troparion": kin + "troparion", "kontakion": "me.12.26.kontakion.1"}},
		{2017, 12, 26, "third_hour", "hours.kinsmen_monday", map[string]string{"kontakion": kin + "kontakion"}},
		{2017, 12, 26, "liturgy", "liturgy.kinsmen_monday", map[string]string{
			"antiphon_3": "~me.12.25.matins.canon.1.ode.3.troparion.1,ch.typika.beatitudes.6",
			"troparia":   "me.12.25.troparion.1," + kin + "troparion,common.glory," + kin + "kontakion,common.and_now,me.12.26.kontakion.1",
			"apostles":   "~me.12.26.lit.apostle," + kin + "lit.apostle",
			"gospels":    "!lect.",
			"kinonik":    "me.12.26.lit.kinonik," + kin + "lit.kinonik,common.alleluia.thrice"}},
		// The Sunday after it is the one before the Theophany.
		{2018, 1, 1, "matins", "matins.sunday.saint", map[string]string{"canon_1_3": "!ms.after_nativity."}},
	})
}
