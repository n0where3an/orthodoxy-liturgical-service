package admin

import (
	"context"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	biblepkg "github.com/n0where3an/orthodoxy-liturgical-service/internal/bible"
	civilpkg "github.com/n0where3an/orthodoxy-liturgical-service/internal/civil"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/cli"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/db"
	englishpkg "github.com/n0where3an/orthodoxy-liturgical-service/internal/english"
	germanpkg "github.com/n0where3an/orthodoxy-liturgical-service/internal/german"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/lection"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/orthlib"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/psalmverse"
)

func Migrate(ctx context.Context, args []string) error {
	pool, err := db.Open(ctx)
	if err != nil {
		return err
	}
	defer pool.Close()
	applied, err := db.Migrate(ctx, pool)
	for _, a := range applied {
		fmt.Println("applied", a)
	}
	if err == nil && len(applied) == 0 {
		fmt.Println("schema is up to date")
	}
	return err
}

func Import(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("import", flag.ExitOnError)
	root := fs.String("orthlib", "var/orthlib", "extracted orthlib tree (scripts/extract-orthlib.sh)")
	manifest := fs.String("manifest", cli.DataPath("data/orthlib/units.yaml"), "manifest of fixed units")
	localMenaion := fs.String("local-menaion", os.Getenv("LOCAL_MENAION_DIR"), "directory with the HIP files of data/menaion/services.yaml (saints the orthlib Menaion lacks); empty to skip")
	localManifest := fs.String("local-menaion-manifest", cli.DataPath("data/menaion/services.yaml"), "the services of -local-menaion and their sources")
	foma := fs.String("foma", os.Getenv("FOMA_DIR"), "directory with the HIP files of data/foma/units.yaml (the panikhida of foma.ru); empty to skip")
	fomaManifest := fs.String("foma-manifest", cli.DataPath("data/foma/units.yaml"), "the texts cut out of -foma and their sources")
	bu := fs.String("bu", os.Getenv("BU_DIR"), "directory with the HIP files of data/bu/units.yaml (orders printed in the Богослужебные указания); empty to skip")
	buManifest := fs.String("bu-manifest", cli.DataPath("data/bu/units.yaml"), "the texts cut out of -bu and their sources")
	textsDir := fs.String("texts", cli.DataPath("data/texts"), "texts typed in for the project (HIP)")
	englishMD := fs.String("english-md", os.Getenv("ENGLISH_MD_DIR"), "english-md checkout (Lambertsen Menaion); empty to skip")
	coverdale := fs.String("coverdale", "var/english/coverdale.txt", "Coverdale Psalter as text (scripts/extract-english.sh); missing file is skipped")
	stSergius := fs.String("st-sergius", "var/st-sergius", "st-sergius.org books as text (scripts/extract-st-sergius.sh): civil-script editions; missing directory is skipped")
	germanDir := fs.String("german", "var/german", "German service books as XML (scripts/extract-german.sh); missing directory is skipped")
	kjv := fs.String("kjv", "", "the King James Version of Ponomar: the English readings (default: languages/en/bible/kjv of -ponomar); missing directory is skipped")
	kjvFixes := fs.String("kjv-corrections", cli.DataPath("data/english/kjv.yaml"), "corrections of the King James Version")
	kjvIncipits := fs.String("english-incipits", cli.DataPath("data/english/incipits.yaml"), "the English beginnings of the readings written by hand")
	brenton := fs.String("brenton", "", "Brenton's Septuagint of Ponomar: the English paremias (default: languages/en/bible/brenton of -ponomar); missing directory is skipped")
	paremias := fs.String("english-paremias", cli.DataPath("data/english/paremias.yaml"), "what the English paremias and the readings of the Royal Hours are")
	coverdaleVerses := fs.String("coverdale-verses", cli.DataPath("data/english/coverdale-verses.yaml"), "where the verses of the Coverdale Psalter begin")
	luther := fs.String("luther", "var/bible/deu1912_usfm.zip", "Lutherbibel 1912, USFM zip from eBible.org (deu1912_usfm.zip): the German readings; missing file is skipped")
	lutherFixes := fs.String("luther-corrections", cli.DataPath("data/german/luther.yaml"), "where Luther is brought to the Orthodox reading of the New Testament")
	lutherIncipits := fs.String("german-incipits", cli.DataPath("data/german/incipits.yaml"), "the German beginnings of the readings written by hand")
	maltzew := fs.String("maltzew", cli.DataPath("data/german/maltzew.yaml"), "the variable parts of the Liturgy in Maltzew's German (1911), where the OBKD books have none")
	germanUnits := fs.String("german-units", cli.DataPath("data/german/units.yaml"), "where the German texts stand in the books")
	ponomar := fs.String("ponomar", os.Getenv("PONOMAR_DIR"), "Ponomar checkout (lectionary table); empty to skip the readings")
	verbose := fs.Bool("v", false, "print preparation stages, batch progress and warnings")
	fs.Parse(args)
	o := importOptions{localMenaion: *localMenaion, localManifest: *localManifest, foma: *foma, fomaManifest: *fomaManifest, bu: *bu, buManifest: *buManifest, root: *root, manifest: *manifest, textsDir: *textsDir, englishMD: *englishMD, coverdale: *coverdale,
		stSergius: *stSergius, kjv: *kjv, kjvFixes: *kjvFixes, kjvIncipits: *kjvIncipits,
		brenton: *brenton, paremias: *paremias, coverdaleVerses: *coverdaleVerses, germanDir: *germanDir, luther: *luther, lutherFixes: *lutherFixes, lutherIncipits: *lutherIncipits,
		maltzew: *maltzew, germanUnits: *germanUnits, ponomar: *ponomar, verbose: *verbose, out: os.Stdout, color: cli.IsColorTerminal(os.Stdout)}
	if *verbose {
		o.progress = os.Stderr
		if info, err := os.Stderr.Stat(); err == nil && info.Mode()&os.ModeCharDevice != 0 && os.Getenv("TERM") != "dumb" {
			o.progress = terminalProgress{Writer: os.Stderr, color: cli.IsColorTerminal(os.Stderr)}
		}
	}
	if *verbose {
		cli.Echo(os.Stderr, cli.Msg, "Checking the database...")
	}
	if err := checkDatabase(ctx); err != nil {
		return err
	}
	return importCorpus(ctx, o, func() (corpusStore, func(), error) {
		pool, err := db.Open(ctx)
		if err != nil {
			return nil, nil, err
		}
		if _, err := db.Migrate(ctx, pool); err != nil {
			pool.Close()
			return nil, nil, err
		}
		return &corpus.Store{Pool: pool}, pool.Close, nil
	})
}

// checkDatabase connects and hangs up, so that a server that is down is
// reported before the sources are read. It changes nothing: the migrations
// wait until the corpus is ready to be written.
func checkDatabase(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	pool, err := db.Open(ctx)
	if err != nil {
		return fmt.Errorf("database is not available, nothing imported: %w", err)
	}
	pool.Close()
	return nil
}

// importOptions are the sources of the corpus (the flags of Import).
type importOptions struct {
	root, manifest, textsDir, englishMD, coverdale, stSergius, germanDir string
	localMenaion, localManifest                                          string
	foma, fomaManifest                                                   string
	bu, buManifest                                                       string
	kjv, kjvFixes, kjvIncipits                                           string
	brenton, paremias, coverdaleVerses                                   string
	luther, lutherFixes, lutherIncipits, maltzew, germanUnits, ponomar   string
	incipitTodo                                                          string // default: incipits-todo.yaml beside luther
	verbose                                                              bool
	progress, out                                                        io.Writer
	color                                                                bool // out is a colour terminal
}

// Shells do not expand ~ in paths read from .env or quoted flags.
func (o *importOptions) expandHome() error {
	for _, path := range []*string{
		&o.root, &o.localMenaion, &o.localManifest, &o.foma, &o.fomaManifest, &o.bu, &o.buManifest, &o.manifest, &o.textsDir, &o.englishMD, &o.coverdale, &o.stSergius,
		&o.kjv, &o.kjvFixes, &o.kjvIncipits, &o.brenton, &o.paremias, &o.coverdaleVerses,
		&o.germanDir, &o.luther, &o.lutherFixes, &o.lutherIncipits, &o.maltzew,
		&o.germanUnits, &o.ponomar, &o.incipitTodo,
	} {
		if *path != "~" && !strings.HasPrefix(*path, "~/") {
			continue
		}
		home, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("expand %q: %w", *path, err)
		}
		*path = filepath.Join(home, (*path)[1:])
	}
	return nil
}

// corpusStore is what the import writes to (corpus.Store).
type corpusStore interface {
	UpsertSource(ctx context.Context, src corpus.Source) error
	UpsertUnits(ctx context.Context, units []corpus.Unit) error
	DeleteBook(ctx context.Context, book string) (int64, error)
	UpsertTranslations(ctx context.Context, units []corpus.Unit) ([]string, error)
	SourceIDs(ctx context.Context, lang, source string) (map[string]bool, error)
	Load(ctx context.Context, lang string, ids []string) (map[string]corpus.Text, error)
	DeleteTranslationsExcept(ctx context.Context, lang, source string, keep []string) (int64, error)
}

// importCorpus prepares the corpus from the sources, then opens the store and
// writes it: the store is opened only once the sources have been read.
func importCorpus(ctx context.Context, o importOptions, open func() (corpusStore, func(), error)) error {
	if err := o.expandHome(); err != nil {
		return err
	}

	// Each stage is stamped with the time since the import began, and the
	// summary ends with the whole import's.
	start := time.Now()
	progress := o.progress
	stage := func(format string, args ...any) {
		if progress != nil {
			msg := "[" + elapsed(time.Since(start)) + "] " + fmt.Sprintf(format, args...)
			fmt.Fprintln(progress, paintProgress(progress, cli.Msg, msg))
		}
	}
	stage("Preparing corpus...")

	m, err := orthlib.LoadManifest(o.manifest)
	if err != nil {
		return err
	}
	stage("Extracting fixed texts...")
	fixed, err := m.Extract(o.root)
	if err != nil {
		return err
	}
	// The months are read in parallel: done counts the months read.
	if term, ok := progress.(terminalProgress); ok {
		term.bar("Menaion", 0, 12, "")
	}
	men, warnings, err := orthlib.ImportMenaionWithProgress(o.root, func(done int) {
		if term, ok := progress.(terminalProgress); ok {
			term.bar("Menaion", done, 12, "")
		} else {
			stage("Menaion: %d/12 months", done)
		}
	})
	if term, ok := progress.(terminalProgress); ok {
		fmt.Fprintln(term)
	}
	if err != nil {
		return err
	}
	var localSrc []corpus.Source
	if o.localMenaion != "" {
		stage("Reading local services...")
		src, local, w, err := orthlib.ImportLocalMenaion(o.localManifest, o.localMenaion)
		if err != nil {
			return err
		}
		localSrc, men, warnings = src, append(men, local...), append(warnings, w...)
	}
	var oct, psalter, theot []corpus.Unit
	w, err := runImporters(o.root, orthlibImporters(&men, &oct, &psalter, &theot), progress)
	warnings = append(warnings, w...)
	if err != nil {
		return err
	}
	stage("Reading manual texts...")
	manualSrc, manual, manualTr, err := orthlib.ImportManual(o.textsDir)
	if err != nil {
		return err
	}
	// The panikhida (foma.ru, put into HIP): without it the panikhida after
	// the vespers of the Meatfare Saturday cannot be printed.
	if o.foma == "" {
		warnings = append(warnings, "FOMA_DIR is not set: the texts of the panikhida (data/foma/units.yaml) are not imported")
	} else {
		stage("Reading the panikhida...")
		fm, err := orthlib.LoadManifest(o.fomaManifest)
		if err != nil {
			return err
		}
		fu, err := fm.Extract(o.foma)
		if err != nil {
			return fmt.Errorf("%s: %w", o.fomaManifest, err)
		}
		manualSrc, manual = append(manualSrc, fm.SourceRecords()...), append(manual, fu...)
	}
	// Orders printed in the Богослужебные указания (put into HIP): without
	// them the lesser blessing of water on Bright Friday cannot be printed.
	if o.bu == "" {
		warnings = append(warnings, "BU_DIR is not set: the texts of data/bu/units.yaml (the blessing of water on Bright Friday) are not imported")
	} else {
		stage("Reading the orders of the Богослужебные указания...")
		bm, err := orthlib.LoadManifest(o.buManifest)
		if err != nil {
			return err
		}
		bu, err := bm.Extract(o.bu)
		if err != nil {
			return fmt.Errorf("%s: %w", o.buManifest, err)
		}
		manualSrc, manual = append(manualSrc, bm.SourceRecords()...), append(manual, bu...)
	}
	var readings []corpus.Unit
	if o.ponomar != "" {
		stage("Reading lectionary...")
		readings, w, err = orthlib.ImportReadings(o.root, filepath.Join(o.ponomar, "scripts/Perl/data/lectionary.tsv"))
		if err != nil {
			return err
		}
		warnings = append(warnings, w...)
		manualSrc = append(manualSrc, orthlib.LectionarySource)
	}

	stage("Opening database and registering sources...")
	st, closeStore, err := open()
	if err != nil {
		return err
	}
	defer closeStore()
	for _, s := range slices.Concat(m.SourceRecords(), localSrc, manualSrc) {
		if err := st.UpsertSource(ctx, s); err != nil {
			return err
		}
	}
	stage("Reading pericopes...")
	zach, w, err := orthlib.ImportZachala(o.root)
	if err != nil {
		return err
	}
	warnings = append(warnings, w...)
	all := append(append(append(append(append(append(append(fixed, men...), oct...), psalter...), theot...), manual...), readings...), zach...)
	// The Menaion's liturgy rubrics and cited texts.
	stage("Resolving liturgy references...")
	all, w, err = orthlib.ResolveLiturgy(o.root, all)
	if err != nil {
		return err
	}
	warnings = append(warnings, w...)
	// The common parts of the General Menaion for the days that lack them.
	stage("Applying General Menaion...")
	all, w = orthlib.SupplementFromGeneralMenaion(all)
	warnings = append(warnings, w...)
	// The magnifications and selected psalms of the Irmologion.
	stage("Resolving magnifications...")
	all = orthlib.SupplementMagnifications(all)
	// The irmoi given by their first words: the Irmologion's.
	stage("Resolving irmoi...")
	all, w = orthlib.SupplementIrmoi(all)
	warnings = append(warnings, w...)
	stage("Checking unit keys...")
	if dup := duplicateIDs(all); len(dup) > 0 {
		return fmt.Errorf("duplicate unit keys: %v", dup)
	}
	// Re-import replaces whole books so that renamed or vanished keys go away.
	books := map[string]bool{}
	for _, u := range all {
		books[u.Book] = true
	}
	stage("Replacing books in database...")
	for _, b := range slices.Sorted(maps.Keys(books)) {
		if _, err := st.DeleteBook(ctx, b); err != nil {
			return err
		}
	}
	if err := importBatches(progress, "Slavonic units", all, func(units []corpus.Unit) error {
		return st.UpsertUnits(ctx, units)
	}); err != nil {
		return err
	}
	writeTranslations := func(units []corpus.Unit) error {
		_, err := st.UpsertTranslations(ctx, units)
		return err
	}
	// Translations of the units above: English, and the typed-in texts of
	// every language (data/texts/<lang>.yaml).
	english := manualTr
	var enSources []corpus.Source
	if _, err := os.Stat(o.coverdale); err == nil {
		cov, w, err := englishpkg.ImportCoverdale(o.coverdale)
		if err != nil {
			return err
		}
		warnings = append(warnings, w...)
		english = append(english, cov...)
		enSources = append(enSources, englishpkg.CoverdaleSource)
	}
	if o.englishMD != "" {
		services, err := englishpkg.LoadServices(o.englishMD)
		if err != nil {
			return err
		}
		men, stats := englishpkg.Align(services, all)
		english = append(english, men...)
		enSources = append(enSources, englishpkg.LambertsenSource)
		o.say(cli.MSG, "English Menaion aligned: troparia %d/%d, kontakia %d/%d, stichera at «Lord, I have cried» %d/%d",
			stats["troparion.en"], stats["troparion.cu"], stats["kontakion.en"], stats["kontakion.cu"],
			stats["vespers.lic.sticheron.en"], stats["vespers.lic.sticheron.cu"])
	}
	for _, s := range enSources {
		if err := st.UpsertSource(ctx, s); err != nil {
			return err
		}
	}
	if len(english) > 0 {
		skipped, err := st.UpsertTranslations(ctx, english)
		if err != nil {
			return err
		}
		byLang := map[string]int{}
		for _, u := range english {
			byLang[u.Lang]++
		}
		o.say(cli.OK, "imported %d English and typed-in translations %v (%d skipped: no such unit)", len(english)-len(skipped), byLang, len(skipped))
	}

	// Church Slavonic in the civil script: the st-sergius.org editions where
	// they have the text, converted otherwise.
	var editions *civilpkg.Editions
	if _, err := os.Stat(o.stSergius); err == nil {
		if editions, err = civilpkg.LoadEditions(o.stSergius); err != nil {
			warnings = append(warnings, err.Error())
		}
	}
	civilUnits, fromEditions := civilpkg.Units(all, editions)
	for _, src := range []corpus.Source{civilpkg.EditionSource, civilpkg.ConvertedSource} {
		if err := st.UpsertSource(ctx, src); err != nil {
			return err
		}
	}
	if err := importBatches(progress, "Civil-script texts", civilUnits, writeTranslations); err != nil {
		return err
	}
	o.say(cli.OK, "imported %d civil-script texts (%d from the st-sergius.org editions)", len(civilUnits), fromEditions)

	// Collect only translations from this run, in write order.
	var germanTexts []corpus.Unit
	for _, t := range manualTr {
		if t.Lang == "de" {
			germanTexts = append(germanTexts, t)
		}
	}

	// German translations, cut out of the local service books.
	if _, err := os.Stat(o.germanDir); err == nil {
		de, w, err := germanpkg.Import(o.germanDir, o.germanUnits)
		if err != nil {
			return err
		}
		warnings = append(warnings, w...)
		for _, src := range germanpkg.Sources {
			if err := st.UpsertSource(ctx, src); err != nil {
				return err
			}
		}
		skipped, err := st.UpsertTranslations(ctx, de)
		if err != nil {
			return err
		}
		germanTexts = append(germanTexts, de...)
		o.say(cli.OK, "imported %d German translations (%d skipped: no such unit; %d not found in the books)", len(de)-len(skipped), len(skipped), len(w))
	}

	// The variable parts of the Liturgy in Maltzew's translation, where the
	// OBKD books have none.
	if mt, err := germanpkg.LoadMaltzew(o.maltzew); err == nil {
		books := map[string]bool{}
		for _, src := range germanpkg.Sources {
			ids, err := st.SourceIDs(ctx, "de", src.ID)
			if err != nil {
				return err
			}
			maps.Copy(books, ids)
		}
		de, w := germanpkg.MaltzewUnits(mt, all, books)
		warnings = append(warnings, w...)
		if err := st.UpsertSource(ctx, germanpkg.MaltzewSource); err != nil {
			return err
		}
		if _, err := st.UpsertTranslations(ctx, de); err != nil {
			return err
		}
		germanTexts = append(germanTexts, de...)
		o.say(cli.OK, "imported %d German texts from Maltzew 1911 (%d in the file, %d not in the corpus)", len(de), len(mt), len(w))
	} else if !os.IsNotExist(err) {
		return err
	}

	// The English readings, paremias and verses of the psalms.
	w, err = importEnglishBible(ctx, st, o, all, english)
	if err != nil {
		return err
	}
	warnings = append(warnings, w...)

	// The German readings of the Apostle and the Gospel (Luther 1912).
	if _, err := os.Stat(o.luther); err == nil {
		b, err := biblepkg.LoadZip(o.luther)
		if err != nil {
			return err
		}
		corr, err := germanpkg.LoadLutherCorrections(o.lutherFixes)
		if err != nil {
			return err
		}
		warnings = append(warnings, corr.Apply(b)...)
		inc, err := lection.LoadIncipits(o.lutherIncipits)
		if err != nil {
			return err
		}
		de, w, todo := germanpkg.LutherReadings(b, all, inc)
		warnings = append(warnings, w...)
		todoPath := o.incipitTodo
		if todoPath == "" {
			todoPath = filepath.Join(filepath.Dir(o.luther), "incipits-todo.yaml")
		}
		if err := lection.WriteIncipitTodo(todoPath, "Lutherbibel 1912", "data/german/incipits.yaml", todo); err != nil {
			return err
		}
		o.say(cli.MSG, "German incipits: %d first verses to be written by hand (%s)", len(todo), todoPath)
		if err := st.UpsertSource(ctx, germanpkg.LutherSource); err != nil {
			return err
		}
		if err := importBatches(progress, "German readings", de, writeTranslations); err != nil {
			return err
		}
		germanTexts = append(germanTexts, de...)
		o.say(cli.OK, "imported %d German readings and announcements (Luther 1912; %d warnings)", len(de), len(w))

		// The verses of the psalms (antiphons, prokeimena, alleluias,
		// koinonika, aposticha): the German of a unit with the same
		// Slavonic (OBKD, Maltzew: the refrains), else Luther's verse.
		psalms, err := orthlib.PsalmVerses(o.root)
		if err != nil {
			return err
		}
		have := map[string]bool{}
		sourceOf := map[string]string{}
		for _, src := range append(slices.Clone(germanpkg.Sources), germanpkg.MaltzewSource) {
			ids, err := st.SourceIDs(ctx, "de", src.ID)
			if err != nil {
				return err
			}
			for id := range ids {
				have[id], sourceOf[id] = true, src.ID
			}
		}
		ids := make([]string, 0, len(have))
		for id := range have {
			ids = append(ids, id)
		}
		texts, err := st.Load(ctx, "de", ids)
		if err != nil {
			return err
		}
		known := map[string]string{}
		for id, t := range texts {
			known[id] = t.Body
		}
		same := psalmverse.SameSlavonic(all, "de", known, sourceOf)
		for _, u := range same {
			have[u.ID] = true
		}
		verses := append(same, germanpkg.PsalmUnits(psalms, b, all, have)...)
		if err := importBatches(progress, "German psalm verses", verses, writeTranslations); err != nil {
			return err
		}
		germanTexts = append(germanTexts, verses...)
		o.say(cli.OK, "imported %d German verses of the psalms (%d as their liturgical translation, %d from Luther)", len(verses), len(same), len(verses)-len(same))

		// What Luther gave in an earlier import and gives no more (a verse
		// found otherwise now, a unit gone).
		var keep []string
		for _, u := range append(de, verses...) {
			if u.SourceID == germanpkg.LutherSource.ID {
				keep = append(keep, u.ID)
			}
		}
		stale, err := st.DeleteTranslationsExcept(ctx, "de", germanpkg.LutherSource.ID, keep)
		if err != nil {
			return err
		}
		o.say(cli.OK, "removed %d stale German texts of Luther", stale)
	}

	if len(germanTexts) > 0 {
		repeated := germanpkg.RepeatedUnits(all, germanTexts)
		if err := importBatches(progress, "Repeated German texts", repeated, writeTranslations); err != nil {
			return err
		}
		o.say(cli.OK, "imported %d repeated German texts", len(repeated))
	}

	// Last, when every supplement has filled what it could.
	warnings = orthlib.ServiceWarnings(all, warnings)
	kinds := map[string]int{}
	for _, u := range men {
		kinds[u.Kind]++
	}
	o.say(cli.OK, "imported %d fixed units, %d Menaion units (%d troparia, %d kontakia), %d Octoechos, %d Psalter, %d theotokia, %d typed-in, %d readings; %d warnings",
		len(fixed), len(men), kinds["troparion"], kinds["kontakion"], len(oct), len(psalter), len(theot), len(manual), len(readings)/2, len(warnings))
	if o.verbose {
		for _, w := range warnings {
			o.say(cli.Debug, "warning: %s", w)
		}
	}
	o.say(cli.OK, "import took %s", elapsed(time.Since(start)))
	return nil
}

// elapsed: a duration as m:ss (h:mm:ss from an hour).
func elapsed(d time.Duration) string {
	d = d.Round(time.Second)
	h, m, sec := int(d.Hours()), int(d.Minutes())%60, int(d.Seconds())%60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, sec)
	}
	return fmt.Sprintf("%d:%02d", m, sec)
}

func duplicateIDs(us []corpus.Unit) []string {
	seen := map[string]bool{}
	var dup []string
	for _, u := range us {
		if seen[u.ID] {
			dup = append(dup, u.ID)
		}
		seen[u.ID] = true
	}
	return dup
}

// say writes a line of the summary in the colour of kind (cli.OK, …).
func (o importOptions) say(kind, format string, args ...any) {
	fmt.Fprintln(o.out, cli.Paint(o.color, kind, fmt.Sprintf(format, args...)))
}

// terminalProgress: progress on a terminal, redrawn in place; color: it
// shows colours.
type terminalProgress struct {
	io.Writer
	color bool
}

// paintProgress is s in the colour of kind when out is a colour terminal.
func paintProgress(out io.Writer, kind, s string) string {
	t, ok := out.(terminalProgress)
	return cli.Paint(ok && t.color, kind, s)
}

// bar redraws the current line, cyan while running and green when done.
// Only completed items count toward the total.
func (t terminalProgress) bar(label string, done, total int, detail string) {
	const width = 28
	filled := done * width / total
	kind := cli.Msg
	if done == total {
		kind = cli.OK
	}
	fmt.Fprint(t, "\r"+cli.Paint(t.color, kind, fmt.Sprintf("%s: [%s%s] %3d%% (%d/%d)", label,
		strings.Repeat("=", filled), strings.Repeat("-", width-filled), done*100/total, done, total))+detail)
}

func importBatches(out io.Writer, label string, units []corpus.Unit, write func([]corpus.Unit) error) error {
	const batch = 500
	total := len(units)
	term, interactive := out.(terminalProgress)
	if interactive && total > 0 {
		defer fmt.Fprintln(out)
	}
	last := -1
	report := func(done int) {
		if out == nil || total == 0 {
			return
		}
		percent := done * 100 / total
		if interactive {
			term.bar(label, done, total, "")
		} else if percent != last {
			fmt.Fprintf(out, "%s: %d%% (%d/%d)\n", label, percent, done, total)
			last = percent
		}
	}
	report(0)
	for i := 0; i < total; i += batch {
		end := min(i+batch, total)
		if err := write(units[i:end]); err != nil {
			return err
		}
		report(end)
	}
	return nil
}
