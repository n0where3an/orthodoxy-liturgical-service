package liturgy

import (
	"time"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

// The weeks after the Sundays of the Publican and the Pharisee and of the
// Prodigal Son. The Triodion has hymns for their Sundays only (then from the
// Meatfare Saturday): the weekdays are sung from the Octoechos and the
// Menaion in the order of the ordinary period, with the Meeting and its
// forefeast and afterfeast.
//
// The week after the Prodigal Son is the meatfare week («седмица
// мясопустная»), lighter «малаго ради покоя братии» (Типикон, гл. 17; Триодь
// постная, ned_blud.hip): two kathismata at matins and the third at vespers,
// no biblical odes, no canon of the Theotokos at compline.

const (
	publicanSunday   = -70
	prodigalSunday   = -63
	meatfareSaturday = -57
)

// octoechosDay: a day of the Octoechos and the Menaion: the ordinary period and
// the weekdays before the Cheesefare Saturday (on those of the cheesefare
// week the Triodion is added to them: cheesefare.go), but not the Saturday
// of the departed.
func octoechosDay(day calendar.DayContext) bool {
	return day.Period == calendar.PeriodOrdinary ||
		day.Weekday != time.Sunday && day.PaschaOffset > publicanSunday && day.PaschaOffset <= cheesefareFriday &&
			day.Departed != calendar.DepartedMeatfare
}

// meatfareWeek: Monday to Friday after the Sunday of the Prodigal Son.
func meatfareWeek(day calendar.DayContext) bool {
	return day.PaschaOffset > prodigalSunday && day.PaschaOffset < meatfareSaturday
}
