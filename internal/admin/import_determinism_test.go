package admin

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
)

// recordingStore keeps the corpus in memory and records every write, in order.
type recordingStore struct {
	log          []string
	units        map[string]bool
	translations map[string]corpus.Unit // unit/lang/version
}

func newRecordingStore() *recordingStore {
	return &recordingStore{units: map[string]bool{}, translations: map[string]corpus.Unit{}}
}

func digest(v any) string {
	b, _ := json.Marshal(v)
	return fmt.Sprintf("%x", sha256.Sum256(b))[:16]
}

func trKey(u corpus.Unit) string {
	v := u.Version
	if v == "" {
		v = "default"
	}
	return u.ID + "/" + u.Lang + "/" + v
}

func (s *recordingStore) UpsertSource(_ context.Context, src corpus.Source) error {
	s.log = append(s.log, "source "+digest(src))
	return nil
}

func (s *recordingStore) UpsertUnits(_ context.Context, units []corpus.Unit) error {
	for _, u := range units {
		s.units[u.ID] = true
		s.translations[trKey(u)] = u
		s.log = append(s.log, "unit "+u.ID+" "+digest(u))
	}
	return nil
}

func (s *recordingStore) DeleteBook(_ context.Context, book string) (int64, error) {
	s.log = append(s.log, "delete book "+book)
	return 0, nil
}

func (s *recordingStore) UpsertTranslations(_ context.Context, units []corpus.Unit) ([]string, error) {
	var skipped []string
	for _, u := range units {
		if !s.units[u.ID] {
			skipped = append(skipped, u.ID)
			continue
		}
		s.translations[trKey(u)] = u
		s.log = append(s.log, "translation "+trKey(u)+" "+digest(u))
	}
	return skipped, nil
}

func (s *recordingStore) SourceIDs(_ context.Context, lang, source string) (map[string]bool, error) {
	out := map[string]bool{}
	for _, u := range s.translations {
		if u.Lang == lang && u.SourceID == source {
			out[u.ID] = true
		}
	}
	return out, nil
}

func (s *recordingStore) Load(_ context.Context, lang string, ids []string) (map[string]corpus.Text, error) {
	out := map[string]corpus.Text{}
	for _, id := range ids {
		for _, u := range s.translations {
			if u.ID == id && u.Lang == lang {
				out[id] = corpus.Text{UnitID: id, Lang: lang, Body: u.Body}
			}
		}
	}
	return out, nil
}

func (s *recordingStore) DeleteTranslationsExcept(_ context.Context, lang, source string, keep []string) (int64, error) {
	s.log = append(s.log, fmt.Sprintf("delete %s %s except %s", lang, source, digest(keep)))
	return 0, nil
}

// The same sources give the same writes in the same order (LITURGY_IMPORT_TEST=1,
// with ENGLISH_MD_DIR and PONOMAR_DIR from .env for the whole import). Go randomises
// the iteration of maps on every range, so two runs in one process differ
// wherever the order of a map leaks into the corpus.
func TestImportIsDeterministic(t *testing.T) {
	if os.Getenv("LITURGY_IMPORT_TEST") == "" {
		t.Skip("set LITURGY_IMPORT_TEST=1: imports the whole corpus twice (about 5 minutes)")
	}
	repo, _ := filepath.Abs("../..")
	if _, err := os.Stat(filepath.Join(repo, "var/orthlib")); err != nil {
		t.Skip("no extracted orthlib tree")
	}
	var runs [2][]string
	for i := range runs {
		dir := t.TempDir()
		v := func(p string) string { return filepath.Join(repo, p) }
		o := importOptions{root: v("var/orthlib"), manifest: v("data/orthlib/units.yaml"), textsDir: v("data/texts"),
			englishMD: os.Getenv("ENGLISH_MD_DIR"), coverdale: v("var/english/coverdale.txt"), stSergius: v("var/st-sergius"),
			kjvFixes: v("data/english/kjv.yaml"), kjvIncipits: v("data/english/incipits.yaml"), paremias: v("data/english/paremias.yaml"), coverdaleVerses: v("data/english/coverdale-verses.yaml"),
			germanDir: v("var/german"), luther: v("var/bible/deu1912_usfm.zip"), lutherFixes: v("data/german/luther.yaml"),
			lutherIncipits: v("data/german/incipits.yaml"), maltzew: v("data/german/maltzew.yaml"), germanUnits: v("data/german/units.yaml"),
			ponomar: os.Getenv("PONOMAR_DIR"), incipitTodo: filepath.Join(dir, "todo.yaml"), out: io.Discard}
		st := newRecordingStore()
		if err := importCorpus(t.Context(), o, func() (corpusStore, func(), error) { return st, func() {}, nil }); err != nil {
			t.Fatal(err)
		}
		todo, _ := os.ReadFile(o.incipitTodo)
		runs[i] = append(st.log, "incipit todo "+digest(string(todo)))
	}
	t.Logf("%d writes", len(runs[0]))
	if !slices.Equal(runs[0], runs[1]) {
		n := 0
		for i := 0; i < min(len(runs[0]), len(runs[1])) && n < 10; i++ {
			if runs[0][i] != runs[1][i] {
				t.Errorf("write %d: %s | %s", i, runs[0][i], runs[1][i])
				n++
			}
		}
		if len(runs[0]) != len(runs[1]) {
			t.Errorf("%d writes, then %d", len(runs[0]), len(runs[1]))
		}
	}
}
