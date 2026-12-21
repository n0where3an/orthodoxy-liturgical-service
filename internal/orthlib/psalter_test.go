package orthlib

import (
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

func TestLastKathismaEndsAtPsalm150(t *testing.T) {
	units, w, err := ImportPsalter(extractedRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(w) > 0 || len(units) != 60 {
		t.Fatalf("%d stases: %v", len(units), w)
	}
	if !strings.HasSuffix(hip.PlainString(units[59].Body), "всякое дыхание да хвалит гдса.") {
		t.Error("expected the last verse of Psalm 150")
	}
}
