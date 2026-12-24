package orthlib

import (
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

// The services of the fathers of the councils, printed after those of the
// saints of 16 July and 11 October.
func TestCouncilSundayUnits(t *testing.T) {
	root := extractedRoot(t)
	for _, c := range []struct {
		file, service string
		month         int
		prefix        string
		canons        int
		kontakion     int
	}{
		{"jul/jul/Июль/16.hip", "16", 7, "me.07.16pn.", 2, 8},
		{"oct/oct/Октябрь/11.hip", "11", 10, "me.10.11pn.", 1, 6},
	} {
		units, err := ParseMenaionDay(filepath.Join(root, "mineya", c.file), c.month, c.service)
		if err != nil {
			t.Fatal(err)
		}
		by := unitsByID(units)
		for k, tone := range map[string]int{
			"title": 0, "troparion.1": 8, "kontakion.1": c.kontakion, "matins.ikos.1": 0,
			"gvespers.lic.sticheron.6": -1, "gvespers.lic.glory": 6, "gvespers.litiya.glory": 3, "gvespers.aposticha.glory": 4,
			"gvespers.paremia.1": 0, "gvespers.paremia.2": 0, "gvespers.paremia.3": 0,
			"matins.sedalen.1": 4, "matins.sedalen.theotokion": 4, "matins.exapostilarion.1": -1,
			"matins.praises.sticheron.4": 6, "matins.praises.verse.3": 0, "matins.praises.verse.4": 0, "matins.praises.glory": 8,
		} {
			u := by[c.prefix+k]
			if u.Body == "" {
				t.Errorf("no %s%s", c.prefix, k)
			} else if tone >= 0 && u.Tone != tone {
				t.Errorf("%s: tone %d, want %d", u.ID, u.Tone, tone)
			}
		}
		for cn := 1; cn <= c.canons; cn++ {
			for _, ode := range []int{1, 3, 4, 5, 6, 7, 8, 9} {
				if id := c.prefix + "matins.canon." + strconv.Itoa(cn) + ".ode." + strconv.Itoa(ode) + ".troparion.1"; by[id].Body == "" {
					t.Errorf("no %s", id)
				}
			}
		}
		for id := range by { // cues, not hymns
			for _, k := range []string{"vespers.aposticha.theotokion", "matins.praises.now", "gvespers.litiya.sticheron.1"} {
				if id == c.prefix+k {
					t.Errorf("%s: a cue", id)
				}
			}
		}
		m := by[c.prefix+"lit.rubric"].Meta
		if m["apostle"] != 334 || m["gospel"] != 56 || m["prok_tone"] != 4 || m["alleluia_tone"] != 1 {
			t.Errorf("rubric: %v", m)
		}
		for k, want := range map[string]string{"prok": "блгословен еси", "alleluia": "бг богов", "alleluia_verse": "соберите ему"} {
			s, _ := m[k].(string)
			if !strings.HasPrefix(strings.ToLower(hip.PlainString(s)), want) || strings.Contains(hip.PlainString(s), "стих") {
				t.Errorf("%s: %q", k, s)
			}
		}
	}
}

// Paremias whose headings name the chapter, or which begin in red.
func TestPrintedParemias(t *testing.T) {
	root := extractedRoot(t)
	for _, c := range []struct {
		file, service string
		month         int
	}{
		{"jan/jan/Январь/14p.hip", "14p", 1}, {"jan/jan/Январь/25p.hip", "25p", 1},
		{"jul/jul/Июль/12p.hip", "12p", 7}, {"jul/jul/Июль/23p.hip", "23p", 7}, {"jul/jul/Июль/30p.hip", "30p", 7},
	} {
		units, err := ParseMenaionDay(filepath.Join(root, "mineya", c.file), c.month, c.service)
		if err != nil {
			t.Fatal(err)
		}
		by := unitsByID(units)
		for _, n := range []string{"1", "2", "3"} {
			id := "me." + pad2(c.month) + "." + c.service + ".gvespers.paremia." + n
			title := hip.PlainString(by[id+".title"].Body)
			if len(by[id].Body) < 500 || title == "" || strings.Contains(strings.ToLower(title), "глав") {
				t.Errorf("%s: title %q, %d bytes", id, title, len(by[id].Body))
			}
		}
	}
}

func pad2(n int) string { return ("0" + strconv.Itoa(n))[len(strconv.Itoa(n))-1:] }
