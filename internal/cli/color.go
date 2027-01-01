package cli

import (
	"fmt"
	"io"
	"os"
)

// The kinds of a message and their colours (as the Jenkins echo_ex):
// anything else is bold white.
const (
	OK    = "ok"    // green: done
	Err   = "err"   // red: failed
	MSG   = "MSG"   // blue: worth reading
	Msg   = "msg"   // cyan: a stage
	Debug = "debug" // pink: a warning
)

const reset = "\x1b[0m"

// Color is the escape sequence of a kind.
func Color(kind string) string {
	switch kind {
	case OK:
		return "\x1b[0;32m"
	case Err:
		return "\x1b[0;31m"
	case MSG:
		return "\x1b[0;34m"
	case Msg:
		return "\x1b[0;36m"
	case Debug:
		return "\x1b[38;5;213m"
	}
	return "\x1b[1;37m"
}

// Paint is s in the colour of kind, or s itself when color is false.
func Paint(color bool, kind, s string) string {
	if !color || s == "" {
		return s
	}
	return Color(kind) + s + reset
}

// IsColorTerminal: w is a terminal that shows colours (not NO_COLOR, not
// TERM=dumb).
func IsColorTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok || os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
		return false
	}
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

// Echo writes the line format, args in the colour of kind when w is a
// colour terminal.
func Echo(w io.Writer, kind, format string, args ...any) {
	fmt.Fprintln(w, Paint(IsColorTerminal(w), kind, fmt.Sprintf(format, args...)))
}
