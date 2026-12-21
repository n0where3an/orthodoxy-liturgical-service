package admin

import (
	"context"
	"flag"
	"fmt"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/cli"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/db"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/liturgy"
)

// Temples lists the dedications -temple accepts and checks that their
// troparia and kontakia are in the corpus.
func Temples(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("temples", flag.ExitOnError)
	data := fs.String("data", cli.DataPath("data"), "data directory")
	fs.Parse(args)
	temples, err := liturgy.LoadTemples(*data)
	if err != nil {
		return err
	}
	pool, err := db.Open(ctx)
	if err != nil {
		return err
	}
	defer pool.Close()
	st := &corpus.Store{Pool: pool}
	var ids []string
	for _, t := range temples.List {
		ids = append(ids, t.Troparion, t.Kontakion)
	}
	texts, err := st.Load(ctx, "cu", ids)
	if err != nil {
		return err
	}
	missing := 0
	for _, t := range temples.List {
		note := ""
		for _, id := range []string{t.Troparion, t.Kontakion} {
			if _, ok := texts[id]; !ok {
				note += " MISSING " + id
				missing++
			}
		}
		fmt.Printf("%-24s %-9s %s  %s%s\n", t.ID, t.Kind, t.Date, t.Title, note)
	}
	fmt.Println("\nor me.MM.DD (me.MM.DDp): a saint of that Menaion day, its first troparion and kontakion")
	if missing > 0 {
		return fmt.Errorf("%d texts missing in the corpus", missing)
	}
	return nil
}
