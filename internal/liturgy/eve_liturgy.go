package liturgy

import (
	"time"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

// eveOf: the feast whose eve the day is (24 December, 5 January). The order
// of its vespers, liturgy and great compline: the rules
// vespers.nativity_theophany.weekend, liturgy.nativity_theophany.eve,
// compline.great.feast (book: eve).
func eveOf(day calendar.DayContext) string {
	switch {
	case day.Menaion.Month == time.December && day.Menaion.Day == 24:
		return "nativity"
	case day.Menaion.Month == time.January && day.Menaion.Day == 5:
		return "theophany"
	}
	return ""
}
