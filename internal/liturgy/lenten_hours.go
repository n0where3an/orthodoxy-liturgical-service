package liturgy

// The hours of the Lenten weekdays (Monday..Friday of the six weeks), of
// Wednesday and Friday of the cheesefare week and of Monday to Wednesday of
// Holy Week: the order is the rules hours.lenten.* (data/rules/hours.yaml),
// the kathismata a table there. Go keeps which days they are.

// cheesefareHourDays: Wednesday and Friday of the cheesefare week, whose
// hours are the Lenten ones (their units tp.<id>.hour6.*).
var cheesefareHourDays = map[int]string{-53: "cheesefare_wed", -51: "cheesefare_fri"}

// earlyHolyWeek: Monday to Wednesday of Holy Week, their Triodion day (the
// kathismata of their hours: hours.yaml, lent_kathisma).
var earlyHolyWeek = map[int]struct{ id string }{
	-6: {"great_mon"}, -5: {"great_tue"}, -4: {"great_wed"},
}

// holyWeekGospel: the Gospel of a Holy Week service read by the priest
// (the Lenten vespers, the polyeleos saint's; the hours have it in
// hours.yaml, lent_gospel).
func holyWeekGospel(g string) []SlotItem {
	return []SlotItem{priest("sl.lit.wisdom_aright_gospel"), priest("lit.peace_be_unto_all"), choir("lit.response.and_with_thy_spirit"), priest(g + ".announce"), choir("sl.lit.glory_to_thee_o_lord"), litanist("lit.let_us_attend"), priest(g), choir("sl.lit.glory_to_thee_o_lord")}
}
