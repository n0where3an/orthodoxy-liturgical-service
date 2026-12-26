package admin

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/liturgy"
)

// unitLister serves the units of a recordingStore to the planner.
type unitLister struct{ units map[string]corpus.Unit }

func (l unitLister) ListIDs(_ context.Context, prefix string) ([]string, error) {
	var out []string
	for id := range l.units {
		if strings.HasPrefix(id, prefix) {
			out = append(out, id)
		}
	}
	slices.Sort(out)
	return out, nil
}

func (l unitLister) UnitTones(_ context.Context, ids []string) (map[string]int, error) {
	out := map[string]int{}
	for _, id := range ids {
		if u, ok := l.units[id]; ok {
			out[id] = u.Tone
		}
	}
	return out, nil
}

func (l unitLister) UnitMeta(_ context.Context, ids []string, key string) (map[string]string, error) {
	out := map[string]string{}
	for _, id := range ids {
		if v, ok := l.units[id].Meta[key]; ok {
			out[id] = fmt.Sprint(v)
		}
	}
	return out, nil
}

// The local services (data/menaion/services.yaml) are sung on their days in
// a church dedicated to the saint, every text being in the corpus, and
// leave the ordinary day as it is (LITURGY_IMPORT_TEST=1 and
// LOCAL_MENAION_DIR: imports the Slavonic corpus, about a minute).
func TestLocalServices(t *testing.T) {
	local := os.Getenv("LOCAL_MENAION_DIR")
	if os.Getenv("LITURGY_IMPORT_TEST") == "" || local == "" {
		t.Skip("set LITURGY_IMPORT_TEST=1 and LOCAL_MENAION_DIR")
	}
	repo, _ := filepath.Abs("../..")
	v := func(p string) string { return filepath.Join(repo, p) }
	if _, err := os.Stat(v("var/orthlib")); err != nil {
		t.Skip("no extracted orthlib tree")
	}
	o := importOptions{root: v("var/orthlib"), manifest: v("data/orthlib/units.yaml"), textsDir: v("data/texts"),
		localMenaion: local, localManifest: v("data/menaion/services.yaml"), ponomar: os.Getenv("PONOMAR_DIR"),
		kjvFixes: v("data/english/kjv.yaml"), kjvIncipits: v("data/english/incipits.yaml"),
		paremias: v("data/english/paremias.yaml"), coverdaleVerses: v("data/english/coverdale-verses.yaml"),
		coverdale: "none", stSergius: "none", kjv: "none", germanDir: "none", luther: "none", out: io.Discard}
	st := newRecordingStore()
	if err := importCorpus(t.Context(), o, func() (corpusStore, func(), error) { return st, func() {}, nil }); err != nil {
		t.Fatal(err)
	}
	l := unitLister{map[string]corpus.Unit{}}
	for _, u := range st.translations {
		if u.Lang == "cu" {
			l.units[u.ID] = u
		}
	}
	data := v("data")
	rules, err := liturgy.LoadRules(data)
	if err != nil {
		t.Fatal(err)
	}
	feasts, err := liturgy.LoadFeasts(data)
	if err != nil {
		t.Fatal(err)
	}
	temples, err := liturgy.LoadTemples(data)
	if err != nil {
		t.Fatal(err)
	}
	katavasia, err := liturgy.LoadKatavasia(data)
	if err != nil {
		t.Fatal(err)
	}
	p := &liturgy.Planner{Rules: rules, Feasts: feasts, Temples: temples, Katavasia: katavasia, Menaion: l}
	for _, c := range []struct {
		temple string
		month  time.Month
		day    int
	}{{"me.09.16m", time.September, 16}, {"me.09.20m", time.September, 20}, {"me.12.29m", time.December, 29}} {
		for year := 2026; year < 2033; year++ { // every weekday
			d := calendar.MustJDate(year, c.month, c.day)
			for _, service := range []string{"vespers", "matins", "liturgy", "first_hour"} {
				for _, temple := range []string{"", c.temple} {
					name := fmt.Sprintf("%s %v %s temple=%q", d.CivilString(), d.Weekday(), service, temple)
					plan, err := p.Plan(t.Context(), d, service, liturgy.Params{Priest: true, Temple: temple})
					if err != nil {
						t.Errorf("%s: %v", name, err)
						continue
					}
					own := 0
					for slot, items := range plan.Slots {
						for _, it := range items {
							if strings.HasPrefix(it.Ref, c.temple+".") {
								own++
							}
							if _, ok := l.units[it.Ref]; !ok && strings.HasPrefix(it.Ref, "me.") {
								t.Errorf("%s: %s: no text %s", name, slot, it.Ref)
							}
						}
					}
					// The Sunday after the Nativity has a liturgy of its own.
					sung := temple != "" && service != "first_hour" && !(service == "liturgy" && d.Weekday() == time.Sunday)
					if temple == "" && own > 0 || sung && own == 0 {
						t.Errorf("%s: %d texts of the local service", name, own)
					}
					if testing.Verbose() && year == 2026 && temple != "" {
						t.Logf("%s: rule %s, %d of the local service", name, plan.Rule, own)
						for slot, items := range plan.Slots {
							var refs []string
							for _, it := range items {
								refs = append(refs, it.Ref)
							}
							t.Logf("   %s: %s", slot, strings.Join(refs, " "))
						}
					}
				}
			}
		}
	}
}
