package liturgy

import (
	"time"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

// The Menaion's services moved by the last weeks before Great Lent
// (Типикон, гл. 48, 30 January, 1, 2 and 24 February):
//
//   - the Meeting on the Meatfare Saturday: «служба о умерших поется… в
//     субботу мимошедшую, или в четверток мясопустный. В субботу же служба вся
//     праздника единаго»: the departed are commemorated a week earlier;
//   - its forefeast (1 February) on that Saturday is sung on Friday with
//     Ss. Cyrus and John and St Tryphon (joinedForefeast), the Saturday keeps
//     the departed alone;
//   - a saint of the polyeleos or a vigil on that Saturday is sung on Friday,
//     and on Wednesday and Friday of the cheesefare week («аще случится в
//     среду… поется во вторник, в пяток… в четверток»: 30 January) a day
//     before. The Typikon says so of the Three Hierarchs and of 24 February;
//     the other such saints are moved in the same way, and the saint of the
//     day that receives them is sung on the day they leave. Where the day before
//     is taken the next free one is.

const (
	prodigalSaturday    = -64 // before the Sunday of the Prodigal Son
	cheesefareWednesday = -53
	cheesefareFriday    = -51
)

// movedSaints: the polyeleos and vigils of the Menaion that may fall on
// the Meatfare Saturday or on Wednesday and Friday of the cheesefare week.
var movedSaints = map[calendar.MonthDay]bool{
	{Month: time.January, Day: 27}: true, {Month: time.January, Day: 30}: true,
	{Month: time.February, Day: 4}: true, {Month: time.February, Day: 11}: true,
	{Month: time.February, Day: 12}: true, {Month: time.February, Day: 24}: true,
}

// movedTo: where a saint goes from a day, in order of preference.
var movedTo = map[int][]int{
	meatfareSaturday:    {-58, -59},
	cheesefareWednesday: {-54, -52},
	cheesefareFriday:    {-52, -54},
}

// liturgicalDay: the calendar's day with the transfers above.
func liturgicalDay(d calendar.JDate) calendar.DayContext {
	day := calendar.NewDayContext(d)
	o := day.PaschaOffset
	if o < prodigalSaturday || o > cheesefareFriday {
		return day
	}
	at := func(offset int) calendar.MonthDay {
		_, m, dd := d.AddDays(offset - o).Date()
		return calendar.MonthDay{Month: m, Day: dd}
	}
	meeting, forefeast := calendar.MonthDay{Month: time.February, Day: 2}, calendar.MonthDay{Month: time.February, Day: 1}
	switch at(meatfareSaturday) {
	case meeting:
		switch o {
		case prodigalSaturday:
			day.Departed = calendar.DepartedMeatfare
		case meatfareSaturday:
			day.Departed = ""
		}
	case forefeast:
		if o == meatfareSaturday-1 {
			day.Menaion = forefeast
		}
	}
	for from, targets := range movedTo {
		saint := at(from)
		if !movedSaints[saint] {
			continue
		}
		for _, to := range targets {
			if t := at(to); movedSaints[t] || t == meeting || t == forefeast {
				continue
			}
			switch o {
			case from:
				day.Menaion = at(to)
			case to:
				day.Menaion = saint
			}
			break
		}
	}
	return day
}

// joinedForefeast: Friday of the meatfare week with the forefeast of the
// Meeting moved from the Meatfare Saturday: Ss. Cyrus and John (31 January)
// are sung with it.
func joinedForefeast(day calendar.DayContext) bool {
	_, m, dd := day.Date.Date()
	return day.PaschaOffset == meatfareSaturday-1 && m == time.January && dd == 31
}
