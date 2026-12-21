package admin

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/cli"
	germanpkg "github.com/n0where3an/orthodoxy-liturgical-service/internal/german"
)

// German helps to maintain data/german/units.yaml:
//
//	liturgy-admin german dump  [-books var/german] DIR   reading text of each book, DIR/<book>.txt
//	liturgy-admin german check [-books var/german] [-units …]   every anchored text, or what is not found
//
// The anchors' from/to are copied from the dumped reading text.
func German(_ context.Context, args []string) error {
	fs := flag.NewFlagSet("german", flag.ExitOnError)
	books := fs.String("books", "var/german", "German service books as XML (scripts/extract-german.sh)")
	units := fs.String("units", cli.DataPath("data/german/units.yaml"), "where the German texts stand in the books")
	if len(args) == 0 {
		return fmt.Errorf("usage: liturgy-admin german dump DIR | check")
	}
	sub := args[0]
	fs.Parse(args[1:])
	bs, err := germanpkg.LoadBooks(*books)
	if err != nil {
		return err
	}
	switch sub {
	case "dump":
		if fs.NArg() != 1 {
			return fmt.Errorf("usage: liturgy-admin german dump DIR")
		}
		dir := fs.Arg(0)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		names := make([]string, 0, len(bs))
		for n := range bs {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			if err := os.WriteFile(filepath.Join(dir, n+".txt"), []byte(bs[n].Text+"\n"), 0o644); err != nil {
				return err
			}
			fmt.Println(filepath.Join(dir, n+".txt"))
		}
	case "check":
		f, err := germanpkg.LoadAnchors(*units)
		if err != nil {
			return err
		}
		bad := 0
		for _, a := range f.Units {
			b, ok := bs[a.Book]
			if !ok {
				fmt.Printf("ERROR %s: no book %q\n", a.Key, a.Book)
				bad++
				continue
			}
			body, err := germanpkg.Extract(b, a)
			if err != nil {
				fmt.Println("ERROR", err)
				bad++
				continue
			}
			fmt.Printf("== %s\n%s\n", a.Key, body)
		}
		fmt.Printf("%d anchors, %d errors\n", len(f.Units), bad)
		if bad > 0 {
			return fmt.Errorf("%d anchors not found", bad)
		}
	default:
		return fmt.Errorf("usage: liturgy-admin german dump DIR | check")
	}
	return nil
}
