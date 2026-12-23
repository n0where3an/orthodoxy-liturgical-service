package liturgy

import (
	"time"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

// royalHours: the feast whose Royal Hours are sung on the day — on its eve
// (24 December, 5 January) when that is a weekday; when the feast falls on
// Sunday or Monday «часы поем прежде в пяток» (the Menaion): the Friday
// before. And Great Friday's («сказание часов святаго и великаго пятка»,
// the Triodion). Their order is the rule hours.royal (data/rules/hours.yaml,
// book: royal).
func royalHours(day calendar.DayContext) string {
	if day.PaschaOffset == -2 {
		return "great_fri"
	}
	m, d, wd := day.Menaion.Month, day.Menaion.Day, day.Weekday
	weekday := wd >= time.Monday && wd <= time.Friday
	switch {
	case m == time.December && (d == 24 && weekday || (d == 22 || d == 23) && wd == time.Friday):
		return "nativity"
	case m == time.January && (d == 5 && weekday || (d == 3 || d == 4) && wd == time.Friday):
		return "theophany"
	}
	return ""
}
