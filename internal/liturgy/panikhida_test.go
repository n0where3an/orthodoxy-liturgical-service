package liturgy

import "testing"

// The panikhida after the vespers of the Meatfare Saturday (Типикон, гл.
// 49): the Octoechos's canon for the departed of the tone of the week,
// the irmos as katavasia after the 3rd, 6th and 9th odes. The same canon
// at the compline of the Cheesefare Saturday.
func TestMeatfarePanikhida(t *testing.T) {
	p := prepPlanner(t)
	const c = "oc.2.sat.matins.canon.2.ode."
	checkPlans(t, p, Params{Priest: true}, []planCase{
		{2026, 2, 1, "vespers", "vespers.departed_saturday", map[string]string{
			"panikhida_1":         "~ch.canon.ode.1," + c + "1.irmos,ch.canon.refrain.departed," + c + "1.troparion.1,",
			"panikhida_2":         "~" + c + "6.theotokion,ch.canon.katavasia," + c + "6.irmos",
			"panikhida_3":         "~ir.ode.8.weekday.glory," + c + "8.glory",
			"panikhida_katavasia": "ch.canon.katavasia," + c + "9.irmos"}},
		// The Cheesefare Saturday: the Saturday's canon for the departed of
		// the tone at compline («рядовый канон мертвен гласа»), not the
		// Octoechos's canon to the Theotokos.
		{2026, 2, 8, "compline", "compline.cheesefare_saturday", map[string]string{
			"canon": "~ch.canon.ode.1,oc.3.sat.matins.canon.2.ode.1.irmos,ch.canon.refrain.departed,oc.3.sat.matins.canon.2.ode.1.troparion.1,"}},
	})
}
