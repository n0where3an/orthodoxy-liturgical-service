package liturgy

import (
	"context"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

// A local service (me.MM.DDm) is no part of the ordinary day; it is sung on
// its day in the church dedicated to the saint.
func TestLocalService(t *testing.T) {
	c := mapCorpus{ids: []string{"me.09.16.troparion.1", "me.09.16p.troparion.1", "me.09.16m.troparion.1",
		"me.09.16m.gvespers.lic.sticheron.1", "me.09.16m.vespers.great"}}
	md := calendar.MonthDay{Month: 9, Day: 16}
	day, err := MenaionFacts(context.Background(), c, md)
	if err != nil {
		t.Fatal(err)
	}
	if len(day["troparion"]) != 2 || len(day["vespers.great"]) != 0 {
		t.Errorf("the ordinary day: %v", day)
	}
	ts, err := LoadTemples(dataDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range []struct {
		temple string
		md     calendar.MonthDay
		sung   bool
	}{
		{"me.09.16m", md, true}, {"me.09.16m", calendar.MonthDay{Month: 9, Day: 17}, false},
		{"me.09.16p", md, false}, {"nicholas", md, false}, {"", md, false},
	} {
		temple, err := ts.Find(x.temple)
		if err != nil {
			t.Fatal(err)
		}
		units, prefix, err := localService(context.Background(), c, temple, x.md)
		if err != nil {
			t.Fatal(err)
		}
		if (units != nil) != x.sung || x.sung && (prefix != "me.09.16m." || len(units["troparion"]) != 1) {
			t.Errorf("%q on %v: %v %q", x.temple, x.md, units, prefix)
		}
	}
	temple, _ := ts.Find("me.09.20m") // not imported
	if _, _, err := localService(context.Background(), c, temple, calendar.MonthDay{Month: 9, Day: 20}); err == nil {
		t.Error("a missing service is not reported")
	}
}

func TestLocalSign(t *testing.T) {
	one := []string{"x"}
	for want, units := range map[string]map[string][]string{
		"saint_vigil": {"gvespers.litiya.sticheron": one, "gvespers.lic.sticheron": one},
		"polyeleos":   {"gvespers.lic.sticheron": one},
		"doxology":    {"matins.great_doxology": one},
		"none":        {"troparion": one},
	} {
		if got := localSign(units); got != want {
			t.Errorf("%v: %s, want %s", units, got, want)
		}
	}
}
