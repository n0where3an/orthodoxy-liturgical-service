package admin

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
)

func TestRunImportersFailsOnEmptyPart(t *testing.T) {
	unit := []corpus.Unit{{ID: "x"}}
	ok := func(string) ([]corpus.Unit, []string, error) { return unit, []string{"minor"}, nil }
	for name, run := range map[string]func(string) ([]corpus.Unit, []string, error){
		"error": func(string) ([]corpus.Unit, []string, error) { return nil, nil, errors.New("missing file") },
		"no units": func(string) ([]corpus.Unit, []string, error) {
			return nil, []string{"paskha.hip: unexpected heading"}, nil
		},
	} {
		var got []corpus.Unit
		var progress strings.Builder
		w, err := runImporters("root", []orthlibImporter{{"first", &got, ok}, {"second", &got, run}}, &progress)
		if progress.String() != "Orthlib 1/2: first\nOrthlib 2/2: second\n" {
			t.Errorf("progress: %q", progress.String())
		}
		if err == nil || !strings.Contains(err.Error(), "second") || len(w) == 0 {
			t.Errorf("%s: err %v, warnings %v", name, err, w)
		}
	}
	var got []corpus.Unit
	if _, err := runImporters("root", []orthlibImporter{{"first", &got, ok}, {"again", &got, ok}}, nil); err != nil || len(got) != 2 {
		t.Fatalf("%v %v", got, err)
	}
}

// Every importer finds its part of an extracted tree (scripts/extract-orthlib.sh).
func TestOrthlibImporters(t *testing.T) {
	root := "../../var/orthlib"
	if _, err := os.Stat(root); err != nil {
		t.Skip("no extracted orthlib tree")
	}
	var men, oct, psalter, theot []corpus.Unit
	if _, err := runImporters(root, orthlibImporters(&men, &oct, &psalter, &theot), nil); err != nil {
		t.Fatal(err)
	}
	t.Logf("menaion %d, octoechos/triodion %d, psalter %d, theotokia %d", len(men), len(oct), len(psalter), len(theot))
}
