package admin

import (
	"bytes"
	"errors"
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
		err := importBatches(terminalProgress{&out}, "units", make([]corpus.Unit, 1000), func([]corpus.Unit) error {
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
