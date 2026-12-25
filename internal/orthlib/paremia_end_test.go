package orthlib

import (
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

// A reading ends at the next rubric: neither the troparia after the readings
// of the Nativity nor the stichera of an optional litiya are a part of it.
func TestMenaionReadingEndsAtRubric(t *testing.T) {
	units, _, err := ImportMenaion(extractedRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	body := map[string]string{}
	for _, u := range units {
		body[u.ID] = u.Body
		if strings.Contains(u.ID, ".gvespers.paremia.") && strings.Contains(u.Body, "\n") {
			t.Errorf("%s: more than the reading: %q", u.ID, u.Body)
		}
	}
	for id, end := range map[string]string{
		"me.12.25.gvespers.paremia.3":                    "до конец земли.",
		"me.12.25.gvespers.paremia.6":                    "верно сказание его.",
		"me.12.25.gvespers.paremia.8":                    "яко с нами бг.",
		"me.11.09p.gvespers.paremia.3":                   "лета живота.",
		"me.10.06.gvespers.paremia.3":                    "во вся веки. аминь.",
		"me.10.18.gvespers.paremia.3":                    "во вся веки. аминь.",
		"me.10.06.gvespers.litiya_optional.sticheron.3":  "яко ученик истины.",
		"me.11.09p.gvespers.litiya_optional.sticheron.3": "во спсение душ наших.",
	} {
		if got := hip.PlainString(body[id]); !strings.HasSuffix(got, end) {
			t.Errorf("%s: %q, want the end %q", id, got, end)
		}
	}
	// The optional litiya does not make a vigil. The days referred to the
	// Apostles Thomas and Philip have it with their own name.
	for day, name := range litiyaApostles {
		if day == "me.11.14" {
			continue // a litiya without a condition
		}
		if body[day+".gvespers.litiya.sticheron.1"] != "" {
			t.Errorf("%s: an optional litiya imported as the litiya of a vigil", day)
		}
		for _, part := range []string{"sticheron.1", "glory"} {
			b := body[day+".gvespers.litiya_optional."+part]
			if !strings.Contains(b, name) {
				t.Errorf("%s: litiya %s without %s: %q", day, part, name, b)
			}
			for other, n := range litiyaApostles {
				if other != day && strings.Contains(b, n) {
					t.Errorf("%s: litiya %s names %s", day, part, n)
				}
			}
		}
	}
}
