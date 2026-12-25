package orthlib

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The first words of the next pericope, printed after the rubric that leads
// to it, are no part of the verse before.
func TestCatchwords(t *testing.T) {
	root := os.Getenv("ORTHLIB_EXTRACTED")
	if root == "" {
		t.Skip("set ORTHLIB_EXTRACTED")
	}
	b, err := ParseBook(filepath.Join(root, bookFiles["I Cor"]))
	if err != nil {
		t.Fatal(err)
	}
	if s := b.Chapters[5][8].Text; !strings.HasSuffix(s, "чистоты̀ и҆ и҆́стины.") {
		t.Errorf("1 Cor 5:8: %q", s)
	}
}
