package liturgy

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
)

// Services are the services a request may name (the `service` of data/rules).
var Services = []string{"liturgy", "matins", "vespers", "compline", "midnight_office", "first_hour", "third_hour",
	"sixth_hour", "ninth_hour", "typika", "mark_chapters", "mark_chapters_all"}

// Psalmodies are the accepted values of Params.Psalmody ("" is the default).
var Psalmodies = []string{"", "short", "sung", "read"}

// InputError reports a request that names something unknown: the fault of
// the caller, not of the data or the database.
type InputError struct{ Err error }

func (e *InputError) Error() string { return e.Err.Error() }
func (e *InputError) Unwrap() error { return e.Err }

// reDataName: a file name under data/ (i18n, templates), never a path.
var reDataName = regexp.MustCompile(`^[a-z_][a-z0-9_-]*$`)

func dataFile(dataDir, dir, name string) (string, error) {
	if !reDataName.MatchString(name) {
		return "", fmt.Errorf("invalid %s name %q", dir, name)
	}
	return filepath.Join(dataDir, dir, name+".yaml"), nil
}

// Validate checks the names in r before anything is loaded for it.
func (g *Generator) Validate(r Request) error {
	bad := func(format string, a ...any) error { return &InputError{fmt.Errorf(format, a...)} }
	if !slices.Contains(Services, r.Service) {
		return bad("unknown service %q", r.Service)
	}
	if _, err := ModeByName(r.Mode); err != nil {
		return &InputError{err}
	}
	if !slices.Contains(Psalmodies, r.Params.Psalmody) {
		return bad("unknown psalmody %q (short, sung, read)", r.Params.Psalmody)
	}
	langs := []string{r.Lang}
	if r.Lang2 != "" {
		langs = append(langs, r.Lang2)
	}
	for _, code := range langs {
		path, err := dataFile(g.DataDir, "i18n", code)
		if err != nil {
			return &InputError{err}
		}
		if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
			return bad("unknown language %q", code)
		} else if err != nil {
			return err
		}
	}
	var temples *Temples
	if g.Planner != nil {
		temples = g.Planner.Temples
	}
	if _, err := temples.Find(r.Params.Temple); err != nil {
		return &InputError{err}
	}
	return nil
}
