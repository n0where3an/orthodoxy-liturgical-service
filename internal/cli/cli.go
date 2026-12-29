// Package cli handles configuration and dispatch for the database commands.
package cli

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/db"
)

type Command func(context.Context, []string) error

func Run(cmds map[string]Command, usage string) {
	if err := db.LoadDotEnv(".env"); err != nil {
		Echo(os.Stderr, Debug, "warning: .env: %v", err)
	}
	if d := confDir(); d != "" {
		if err := db.LoadDotEnv(filepath.Join(d, "liturgy.env")); err != nil {
			Echo(os.Stderr, Debug, "warning: liturgy.env: %v", err)
		}
	}
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage:", filepath.Base(os.Args[0]), usage, "[flags]")
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	f, ok := cmds[os.Args[1]]
	if !ok {
		fmt.Fprintln(os.Stderr, "usage:", filepath.Base(os.Args[0]), usage, "[flags]")
		os.Exit(2)
	}
	if err := f(ctx, os.Args[2:]); err != nil {
		Echo(os.Stderr, Err, "error: %v", err)
		os.Exit(1)
	}
}

// confDir is the conf directory of the installation: <prefix>/conf for a
// binary at <prefix>/bin/liturgy.
func confDir() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	if r, err := filepath.EvalSymlinks(exe); err == nil {
		exe = r
	}
	return filepath.Join(filepath.Dir(filepath.Dir(exe)), "conf")
}

// DataPath is rel when it exists in the current directory (a checkout),
// otherwise its copy under the installation's conf directory.
func DataPath(rel string) string {
	if _, err := os.Stat(rel); err == nil {
		return rel
	}
	if d := confDir(); d != "" {
		p := filepath.Join(d, rel)
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return rel
}
