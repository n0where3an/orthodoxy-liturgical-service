package orthlib

import (
	"os"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

func TestPsalmVerses(t *testing.T) {
	root := os.Getenv("ORTHLIB_EXTRACTED")
	if root == "" {
		t.Skip("ORTHLIB_EXTRACTED not set")
	}
	ps, err := PsalmVerses(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		psalm, verse int
		want         string
	}{
		{1, 1, "блжен муж"},
		{3, 1, "псалом двду"}, // the superscription, without its number
		{50, 1, "в конец, псалом двду"},
		{50, 3, "помилуй мя, бже"},
		{92, 1, "гдсь воцрися"},
		{103, 1, "блгослови, душе моя, гдса"},
		{150, 1, "хвалите бга во стых его"},
	} {
		got := strings.ToLower(hip.PlainString(ps[c.psalm][c.verse]))
		if !strings.HasPrefix(got, c.want) {
			t.Errorf("Ps %d:%d = %q, want %q…", c.psalm, c.verse, got, c.want)
		}
	}
	if s := ps[3][1]; strings.HasSuffix(strings.TrimSpace(s), "в҃.") {
		t.Errorf("Ps 3:1 keeps its number: %q", s)
	}
}
