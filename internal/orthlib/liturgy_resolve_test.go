package orthlib

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
)

// Without the Sluzhebnik's verse pool no liturgy rubric of the Menaion can be
// resolved: an error, not a warning, so that the import stops.
func TestResolveLiturgyNeedsVersePool(t *testing.T) {
	units := []corpus.Unit{{ID: "me.01.01.troparion.1", Body: "x"}}
	if _, _, err := ResolveLiturgy(t.TempDir(), units); err == nil {
		t.Fatal("no error without the Sluzhebnik")
	}
	// A file without a single prokeimenon is as good as missing.
	root := t.TempDir()
	dir := filepath.Join(root, "sluzhebnik", "sl")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"17prok_dnevn.hip", "18prok_obsch.hip"} {
		if err := os.WriteFile(filepath.Join(dir, f), []byte("text\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := ResolveLiturgy(root, units); err == nil {
		t.Fatal("no error with an empty verse pool")
	}
}
