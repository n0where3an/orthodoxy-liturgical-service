package cli

import (
	"bytes"
	"testing"
)

func TestPaint(t *testing.T) {
	for kind, want := range map[string]string{
		OK: "\x1b[0;32mx\x1b[0m", Err: "\x1b[0;31mx\x1b[0m", MSG: "\x1b[0;34mx\x1b[0m",
		Msg: "\x1b[0;36mx\x1b[0m", Debug: "\x1b[38;5;213mx\x1b[0m", "other": "\x1b[1;37mx\x1b[0m",
	} {
		if got := Paint(true, kind, "x"); got != want {
			t.Errorf("%s: %q, want %q", kind, got, want)
		}
	}
	if got := Paint(false, OK, "x"); got != "x" {
		t.Errorf("no colour: %q", got)
	}
}

// Not a terminal: no escape sequences.
func TestEchoPlain(t *testing.T) {
	var b bytes.Buffer
	Echo(&b, Err, "error: %d", 1)
	if b.String() != "error: 1\n" {
		t.Errorf("%q", b.String())
	}
}
