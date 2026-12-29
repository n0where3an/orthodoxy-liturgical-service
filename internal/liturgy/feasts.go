package liturgy

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

// Feast is a twelve feast with its afterfeast period (feast day..apodosis).
type Feast struct {
	ID        string `yaml:"id"`
	Title     string `yaml:"title"`
	Date      string `yaml:"date"`     // fixed: "MM-DD" (Julian)
	Apodosis  string `yaml:"apodosis"` // fixed: "MM-DD"
	Offset    *int   `yaml:"pascha_offset"`
	ApoOffset *int   `yaml:"apodosis_offset"`
	Troparion string `yaml:"troparion"` // unit key
	Kontakion string `yaml:"kontakion"` // unit key

	from, to calendar.MonthDay
}

// Feasts is the list of twelve feasts.
type Feasts struct{ list []*Feast }

// LoadFeasts reads data/calendar/feasts.yaml.
func LoadFeasts(dataDir string) (*Feasts, error) {
	path := filepath.Join(dataDir, "calendar", "feasts.yaml")
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var doc struct {
		Feasts []*Feast `yaml:"feasts"`
	}
	if err := yaml.Unmarshal(b, &doc); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	for _, f := range doc.Feasts {
		switch {
		case f.Date != "":
			if f.from, err = parseMD(f.Date); err != nil {
				return nil, fmt.Errorf("%s: %s: %w", path, f.ID, err)
			}
			if f.to, err = parseMD(f.Apodosis); err != nil {
				return nil, fmt.Errorf("%s: %s: %w", path, f.ID, err)
			}
			if mdLess(f.to, f.from) {
				return nil, fmt.Errorf("%s: %s: apodosis before the feast", path, f.ID)
			}
		case f.Offset != nil && f.ApoOffset != nil:
		default:
			return nil, fmt.Errorf("%s: %s: needs date/apodosis or pascha_offset/apodosis_offset", path, f.ID)
		}
		if f.Kontakion == "" || f.Troparion == "" {
			return nil, fmt.Errorf("%s: %s: troparion and kontakion are required", path, f.ID)
		}
	}
	return &Feasts{list: doc.Feasts}, nil
}

func parseMD(s string) (calendar.MonthDay, error) {
	var m, d int
	if _, err := fmt.Sscanf(s, "%d-%d", &m, &d); err != nil || m < 1 || m > 12 || d < 1 || d > 31 {
		return calendar.MonthDay{}, fmt.Errorf("bad month-day %q", s)
	}
	return calendar.MonthDay{Month: time.Month(m), Day: d}, nil
}

func mdLess(a, b calendar.MonthDay) bool {
	return a.Month < b.Month || (a.Month == b.Month && a.Day < b.Day)
}

func (f *Feast) contains(day calendar.DayContext) bool {
	if f.Offset != nil {
		return day.PaschaOffset >= *f.Offset && day.PaschaOffset <= *f.ApoOffset
	}
	if mdLess(day.Menaion, f.from) || mdLess(f.to, day.Menaion) {
		return false
	}
	if end, ok := f.shortenedEnd(day); ok {
		return day.PaschaOffset <= end
	}
	return true
}

// shortenedEnd returns the Pascha offset of the moved apodosis of the
// Meeting when its afterfeast runs into the preparatory weeks of the
// Triodion (Типикон, 2 февраля): the apodosis is never kept on the meatfare
// Saturday and Sunday and the afterfeast ends by the Cheesefare Sunday.
//
//	Meeting on            apodosis on
//	Prodigal Sun–Tue      Friday of the meatfare week
//	Wed–Sat after         Tuesday of the cheesefare week
//	Meatfare Sun, Mon     Thursday of the cheesefare week
//	Tue, Wed              Cheesefare Saturday
//	Thu–Sat               Cheesefare Sunday
//	Cheesefare Sunday     the feast day itself (no afterfeast)
//	Clean Monday          moved to the Cheesefare Sunday (liturgicalDay)
//
// The Saturday before the Prodigal Sunday is not named by the Typikon (Feb 9
// would fall on the meatfare Saturday); the apodosis is moved to the Friday,
// as for the Prodigal Sunday.
func (f *Feast) shortenedEnd(day calendar.DayContext) (int, bool) {
	if f.ID != "meeting" || day.Menaion.Month != f.from.Month {
		return 0, false
	}
	// By the date, not by the Menaion's day, which a transfer may change.
	_, _, dd := day.Date.Date()
	m := day.PaschaOffset - (dd - f.from.Day)
	switch {
	case m >= -64 && m <= -61:
		return -58, true
	case m >= -60 && m <= -57:
		return -54, true
	case m >= -56 && m <= -55:
		return -52, true
	case m >= -54 && m <= -53:
		return -50, true
	case m >= -52 && m <= -50:
		return -49, true
	case m == -49:
		return m, true
	case m == -48: // on Clean Monday: on the Sunday before, no afterfeast
		return -49, true
	}
	return 0, false
}

// IsFeastDay reports whether day is the feast itself (not the afterfeast).
func (f *Feast) IsFeastDay(day calendar.DayContext) bool {
	if f.Offset != nil {
		return day.PaschaOffset == *f.Offset
	}
	return day.Menaion == f.from
}

// IsApodosis reports whether day is the apodosis of a fixed feast.
func (f *Feast) IsApodosis(day calendar.DayContext) bool {
	if f.Offset != nil || !f.contains(day) {
		return false
	}
	if end, ok := f.shortenedEnd(day); ok {
		return day.PaschaOffset == end && !f.IsFeastDay(day)
	}
	return day.Menaion == f.to
}

// IsShortened reports whether day falls in an afterfeast cut short by the
// Triodion (see shortenedEnd).
func (f *Feast) IsShortened(day calendar.DayContext) bool {
	_, ok := f.shortenedEnd(day)
	return ok && f.contains(day)
}

// refrainsAfter: the day after the Nativity and the Theophany (the synaxes
// of the Theotokos and of the Forerunner), when the Menaion has the 9th ode
// sung with the feast's refrains («на ф-й песни честнейшую не поем, но поем
// припевы, якоже на самый праздник», 12.26, 01.07).
func (f *Feast) refrainsAfter(day calendar.DayContext) bool {
	switch f.ID {
	case "nativity":
		return day.Menaion.Month == time.December && day.Menaion.Day == 26
	case "theophany":
		return day.Menaion.Month == time.January && day.Menaion.Day == 7
	}
	return false
}

// At returns the twelve feast whose period contains day, or nil.
func (fs *Feasts) At(day calendar.DayContext) *Feast {
	if fs == nil {
		return nil
	}
	for _, f := range fs.list {
		if f.contains(day) {
			return f
		}
	}
	return nil
}

// Part returns the unit key of a part of the feast's service.
func (f *Feast) Part(part string) (string, error) {
	switch part {
	case "troparion":
		return f.Troparion, nil
	case "kontakion":
		return f.Kontakion, nil
	}
	return "", fmt.Errorf("unknown feast part %q", part)
}

// annunciationDay: the day of the Annunciation itself, not its afterfeast.
func annunciationDay(f Facts) bool {
	return feastID(f.Feast) == "annunciation" && f.Feast.IsFeastDay(f.Day)
}

func feastID(f *Feast) string {
	if f == nil {
		return ""
	}
	return f.ID
}
