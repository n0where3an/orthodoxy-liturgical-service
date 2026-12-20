// Command liturgy manages the corpus and generates services.
//
//	liturgy migrate
//	liturgy import [-orthlib var/orthlib] [-ponomar $PONOMAR_DIR] [-german var/german]
//	liturgy plan   -date 2026-11-12 [-service liturgy|matins|vespers|compline|midnight_office|first_hour|third_hour|sixth_hour|ninth_hour|typika|mark_chapters|mark_chapters_all] [-deacon] [-reader] [-standalone] [-typikon] [-temple nicholas]
//	liturgy render -date 2026-11-12 [-mode laity|kliros] [-lang cu] [-o out.html]
//	liturgy serve  [-addr 127.0.0.1:8080]
//	liturgy temples                       # dedications for -temple
//	liturgy german dump DIR | check       # maintain data/german/units.yaml
//
// Dates are civil (Gregorian) unless -julian is given. Configuration comes
// from the environment, then .env in the current directory, then
// conf/liturgy.env of the installation (<prefix>/bin/liturgy reads
// <prefix>/conf). The data directory is ./data, or conf/data when the current
// directory has none.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/db"
)

func main() {
	if err := db.LoadDotEnv(".env"); err != nil {
		fmt.Fprintln(os.Stderr, "warning: .env:", err)
	}
	if d := confDir(); d != "" {
		if err := db.LoadDotEnv(filepath.Join(d, "liturgy.env")); err != nil {
			fmt.Fprintln(os.Stderr, "warning: liturgy.env:", err)
		}
	}
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	cmds := map[string]func(context.Context, []string) error{
		"migrate": cmdMigrate,
		"import":  cmdImport,
		"plan":    cmdPlan,
		"render":  cmdRender,
		"serve":   cmdServe,
		"temples": cmdTemples,
		"german":  cmdGerman,
	}
	f, ok := cmds[os.Args[1]]
	if !ok {
		usage()
		os.Exit(2)
	}
	if err := f(ctx, os.Args[2:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: liturgy migrate | import | plan | render | serve | temples | german [flags]")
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

// dataPath is rel when it exists in the current directory (a checkout),
// otherwise its copy under the installation's conf directory.
func dataPath(rel string) string {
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
