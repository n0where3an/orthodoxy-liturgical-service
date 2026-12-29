package admin

import (
	"context"
	"os"
	"path/filepath"

	biblepkg "github.com/n0where3an/orthodoxy-liturgical-service/internal/bible"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/cli"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	englishpkg "github.com/n0where3an/orthodoxy-liturgical-service/internal/english"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/lection"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/psalmverse"
)

// importEnglishBible writes what the services quote of the Scriptures in
// English: the readings of the Apostle and the Gospel (King James Version),
// the paremias and the readings of the Royal Hours (Lambertsen's Menaion,
// Brenton's Septuagint, the King James Version), and the verses of the psalms
// (Coverdale). english are the English texts written before, in write order.
func importEnglishBible(ctx context.Context, st corpusStore, o importOptions, all, english []corpus.Unit) ([]string, error) {
	var warnings []string
	var written []corpus.Unit
	write := func(label string, src []corpus.Source, units []corpus.Unit) error {
		for _, s := range src {
			if err := st.UpsertSource(ctx, s); err != nil {
				return err
			}
		}
		written = append(written, units...)
		return importBatches(o.progress, label, units, func(b []corpus.Unit) error {
			_, err := st.UpsertTranslations(ctx, b)
			return err
		})
	}
	// A Bible of Ponomar's: its directory, "" when it is not there.
	dir := func(path, name string) (string, error) {
		if path == "" {
			if o.ponomar == "" {
				return "", nil
			}
			path = filepath.Join(o.ponomar, "languages", name)
		}
		if _, err := os.Stat(path); os.IsNotExist(err) {
			return "", nil
		} else if err != nil {
			return "", err
		}
		return path, nil
	}

	var kjv, brenton biblepkg.Bible
	var inc *lection.Incipits
	kjvDir, err := dir(o.kjv, "en/bible/kjv")
	if err != nil {
		return nil, err
	}
	if kjvDir != "" {
		if kjv, err = englishpkg.LoadKJV(kjvDir); err != nil {
			return nil, err
		}
		corr, err := englishpkg.LoadKJVCorrections(o.kjvFixes)
		if err != nil {
			return nil, err
		}
		warnings = append(warnings, corr.Apply(kjv, "KJV")...)
		if inc, err = lection.LoadIncipits(o.kjvIncipits); err != nil {
			return nil, err
		}
		en, w, todo := englishpkg.KJVReadings(kjv, all, inc)
		warnings = append(warnings, w...)
		todoPath := filepath.Join(filepath.Dir(o.luther), "incipits-todo-en.yaml")
		if o.incipitTodo != "" {
			todoPath = o.incipitTodo + ".en"
		}
		if err := os.MkdirAll(filepath.Dir(todoPath), 0o755); err != nil {
			return nil, err
		}
		if err := lection.WriteIncipitTodo(todoPath, "King James Version", "data/english/incipits.yaml", todo); err != nil {
			return nil, err
		}
		o.say(cli.MSG, "English incipits: %d first verses to be written by hand (%s)", len(todo), todoPath)
		if err := write("English readings", []corpus.Source{englishpkg.KJVSource}, en); err != nil {
			return nil, err
		}
		o.say(cli.OK, "imported %d English readings and announcements (King James Version; %d warnings)", len(en), len(w))
	}

	brentonDir, err := dir(o.brenton, "en/bible/brenton")
	if err != nil {
		return nil, err
	}
	if brentonDir != "" {
		if brenton, err = englishpkg.LoadBrenton(brentonDir); err != nil {
			return nil, err
		}
	}
	if kjv != nil || brenton != nil || o.englishMD != "" {
		f, err := englishpkg.LoadParemias(o.paremias)
		if err != nil {
			return nil, err
		}
		en, w := f.Units(all, englishpkg.ParemiaTexts{Lambertsen: o.englishMD, Brenton: brenton, KJV: kjv, Incipits: inc})
		warnings = append(warnings, w...)
		if err := write("English paremias", []corpus.Source{englishpkg.LambertsenSource, englishpkg.BrentonSource, englishpkg.KJVSource}, en); err != nil {
			return nil, err
		}
		by := map[string]int{}
		for _, u := range en {
			by[u.SourceID]++
		}
		o.say(cli.OK, "imported %d English paremias, readings of the Royal Hours and their titles %v (%d warnings)", len(en), by, len(w))
	}

	// The verses of the psalms (antiphons, prokeimena, alleluias, koinonika,
	// aposticha): the English of a unit with the same Slavonic, else
	// Coverdale's verse.
	slavonic, err := dir("", "cu/bible/elis/Psalm.text")
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(o.coverdale); err == nil && slavonic != "" {
		ps, w, err := englishpkg.LoadPsalmVerses(o.coverdale, o.coverdaleVerses, slavonic)
		if err != nil {
			return nil, err
		}
		warnings = append(warnings, w...)
		have, known, sourceOf := map[string]bool{}, map[string]string{}, map[string]string{}
		for _, u := range append(append([]corpus.Unit{}, english...), written...) {
			if u.Lang == "en" {
				have[u.ID], known[u.ID], sourceOf[u.ID] = true, u.Body, u.SourceID
			}
		}
		same := psalmverse.SameSlavonic(all, "en", known, sourceOf)
		for _, u := range same {
			have[u.ID] = true
		}
		cov, w := ps.Units(all, have, kjv, brenton)
		warnings = append(warnings, w...)
		verses := append(same, cov...)
		if err := write("English psalm verses", nil, verses); err != nil {
			return nil, err
		}
		o.say(cli.OK, "imported %d English verses of the psalms (%d as their liturgical translation, %d from the Psalter)", len(verses), len(same), len(verses)-len(same))
	}

	// What these sources gave in an earlier import and give no more. The
	// Psalter's and the Menaion's other texts are among those written before.
	var stale int64
	for _, src := range []struct {
		id     string
		loaded bool
	}{
		{englishpkg.KJVSource.ID, kjv != nil}, {englishpkg.BrentonSource.ID, brenton != nil},
	} {
		if !src.loaded {
			continue
		}
		var keep []string
		for _, u := range written {
			if u.SourceID == src.id {
				keep = append(keep, u.ID)
			}
		}
		n, err := st.DeleteTranslationsExcept(ctx, "en", src.id, keep)
		if err != nil {
			return nil, err
		}
		stale += n
	}
	o.say(cli.OK, "removed %d stale English texts of the Scriptures", stale)
	return warnings, nil
}
