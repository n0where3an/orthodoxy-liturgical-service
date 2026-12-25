package liturgy

import (
	"context"
	"fmt"
	"strings"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
)

// localService: the service of a saint venerated locally (me.MM.DDm, from
// data/menaion/services.yaml), sung for the Menaion of the date md in a
// church dedicated to the saint (-temple me.MM.DDm); nil on other days, in
// other churches, or when it is not in the corpus.
func localService(ctx context.Context, l MenaionLister, t *Temple, md calendar.MonthDay) (units map[string][]string, prefix string, err error) {
	if t == nil || !strings.HasSuffix(t.ID, "m") || !reMenaionTemple.MatchString(t.ID) || !t.IsFeastDay(int(md.Month), md.Day) {
		return nil, "", nil
	}
	prefix = t.ID + "."
	units, err = menaionFacts(ctx, l, prefix, func(string) bool { return true })
	if err != nil {
		return nil, "", err
	}
	if len(units["troparion"]) == 0 {
		return nil, "", fmt.Errorf("no service %s in the corpus: set LOCAL_MENAION_DIR and import again", t.ID)
	}
	return units, prefix, nil
}

// localSign: the rank by what the service itself has, the Typikon having no
// sign for it.
func localSign(units map[string][]string) string {
	switch {
	case len(units["gvespers.litiya.sticheron"]) > 0:
		return "saint_vigil"
	case len(units["matins.magnification"]) > 0 || len(units["gvespers.lic.sticheron"]) > 0:
		return "polyeleos"
	case len(units["matins.great_doxology"]) > 0:
		return "doxology"
	}
	return "none"
}
