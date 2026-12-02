package orthlib

import (
	"os"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

func TestTriodionLentVespers(t *testing.T) {
	root := os.Getenv("ORTHLIB_EXTRACTED")
	if root == "" {
		t.Skip("ORTHLIB_EXTRACTED not set")
	}
	units, warnings := ImportTriodionLentVespers(root)
	for _, w := range warnings {
		t.Error(w)
	}
	for _, u := range units {
		t.Logf("%s [%d] %.90s", u.ID, u.Tone, strings.ToLower(hip.PlainString(u.Body)))
	}
}
