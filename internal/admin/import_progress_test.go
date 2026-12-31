package admin

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
)

func TestImportBatchProgress(t *testing.T) {
	for _, fail := range []bool{false, true} {
		var out bytes.Buffer
		failure := errors.New("write failed")
		err := importBatches(&out, "units", make([]corpus.Unit, 750), func(batch []corpus.Unit) error {
			if fail && len(batch) == 250 {
				return failure
			}
			return nil
		})
		want := "units: 0% (0/750)\nunits: 66% (500/750)\n"
		var wantErr error
		if fail {
			wantErr = failure
		} else {
			want += "units: 100% (750/750)\n"
		}
		if err != wantErr || out.String() != want {
			t.Errorf("fail=%v: got %q, %v", fail, out.String(), err)
		}
	}
}

func TestTerminalImportProgress(t *testing.T) {
	for _, fail := range []bool{false, true} {
		var out bytes.Buffer
		failure := errors.New("write failed")
		err := importBatches(terminalProgress{Writer: &out}, "units", make([]corpus.Unit, 1000), func([]corpus.Unit) error {
			if fail {
				return failure
			}
			return nil
		})
		want := "\runits: [----------------------------]   0% (0/1000)"
		var wantErr error
		if fail {
			wantErr = failure
		} else {
			want += "\runits: [==============--------------]  50% (500/1000)\runits: [============================] 100% (1000/1000)"
		}
		if err != wantErr || out.String() != want+"\n" {
			t.Errorf("fail=%v: got %q, %v", fail, out.String(), err)
		}
	}
}

func TestOrthlibTerminalProgress(t *testing.T) {
	var out bytes.Buffer
	var units []corpus.Unit
	run := func(string) ([]corpus.Unit, []string, error) {
		return []corpus.Unit{{ID: "test"}}, nil, nil
	}
	list := []orthlibImporter{{"first", &units, run}, {"next", &units, run}}
	_, err := runImporters("", list, terminalProgress{Writer: &out})
	// The importers run in parallel: each finished one is named, in the
	// order they finish.
	got := out.String()
	if err != nil || !strings.HasPrefix(got, "\rOrthlib: [----------------------------]   0% (0/2)") ||
		!strings.Contains(got, "\rOrthlib: [==============--------------]  50% (1/2)\x1b[K ") ||
		!strings.Contains(got, "\x1b[K first") || !strings.Contains(got, "\x1b[K next") ||
		!strings.HasSuffix(got, "\rOrthlib: [============================] 100% (2/2)\x1b[K\n") {
		t.Fatalf("progress %q, err %v", got, err)
	}
	if len(units) != 2 {
		t.Fatalf("%d units", len(units))
	}
}

// A colour terminal: the bar cyan while running, green when done.
func TestColorProgress(t *testing.T) {
	var out bytes.Buffer
	term := terminalProgress{Writer: &out, color: true}
	term.bar("units", 1, 2, "")
	term.bar("units", 2, 2, " x")
	got := out.String()
	if !strings.Contains(got, "\r\x1b[0;36munits: [") || !strings.Contains(got, "\r\x1b[0;32munits: [") || !strings.HasSuffix(got, "\x1b[0m x") {
		t.Errorf("%q", got)
	}
}
