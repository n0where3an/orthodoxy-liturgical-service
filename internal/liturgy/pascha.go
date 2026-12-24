package liturgy

import "fmt"

// The services of Bright Week are written out in data/rules/pascha.yaml
// (declarative slots, seq.go).

const paschal = "tc.pascha."
const risenTroparion = paschal + "troparion"

var pentecostarionSundays = map[int]struct {
	name   string
	gospel int
}{
	14: {"myrrh", 3},
	21: {"paralytic", 4},
	28: {"samaritan", 7},
	35: {"blind", 8},
	42: {"fathers", 10},
	56: {"all_saints", 0}, // The regular Eothinon cycle starts here.
}

// paschalWeekdayBooks returns the day's own section and the feast whose
// hymns the Pentecostarion repeats. Pentecost uses the festal book even on Sunday.
func paschalWeekdayBooks(offset int, weekday string) (string, string) {
	if offset >= 49 && offset <= 55 {
		switch offset {
		case 49, 55:
			return "pentecost", "pentecost"
		case 50:
			return "spirit", "pentecost"
		default:
			return "w8." + weekday, "pentecost"
		}
	}
	if offset >= 39 && offset <= 47 {
		switch offset {
		case 39, 47:
			return "ascension", "ascension"
		case 42:
			return "", "ascension"
		default:
			return fmt.Sprintf("w%d.%s", offset/7+1, weekday), "ascension"
		}
	}
	if offset < 8 || offset > 38 || offset%7 == 0 {
		return "", ""
	}
	if offset == 38 {
		return "leave", "blind"
	}
	if offset == 24 || offset == 31 {
		return "midfeast", "midfeast"
	}
	feast := []string{"", "thomas", "myrrh", "paralytic", "samaritan", "blind"}[offset/7]
	if offset > 24 && offset < 31 {
		feast = "midfeast"
	}
	return fmt.Sprintf("w%d.%s", offset/7+1, weekday), feast
}
