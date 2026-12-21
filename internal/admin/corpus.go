package admin

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	biblepkg "github.com/n0where3an/orthodoxy-liturgical-service/internal/bible"
	civilpkg "github.com/n0where3an/orthodoxy-liturgical-service/internal/civil"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/cli"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/db"
	englishpkg "github.com/n0where3an/orthodoxy-liturgical-service/internal/english"
	germanpkg "github.com/n0where3an/orthodoxy-liturgical-service/internal/german"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/orthlib"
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
	textsDir := fs.String("texts", cli.DataPath("data/texts"), "texts typed in for the project (HIP)")
	englishMD := fs.String("english-md", os.Getenv("ENGLISH_MD_DIR"), "english-md checkout (Lambertsen Menaion); empty to skip")
	coverdale := fs.String("coverdale", "var/english/coverdale.txt", "Coverdale Psalter as text (scripts/extract-english.sh); missing file is skipped")
	stSergius := fs.String("st-sergius", "var/st-sergius", "st-sergius.org books as text (scripts/extract-st-sergius.sh): civil-script editions; missing directory is skipped")
	germanDir := fs.String("german", "var/german", "German service books as XML (scripts/extract-german.sh); missing directory is skipped")
	luther := fs.String("luther", "var/bible/deu1912_usfm.zip", "Lutherbibel 1912, USFM zip from eBible.org (deu1912_usfm.zip): the German readings; missing file is skipped")
	lutherFixes := fs.String("luther-corrections", cli.DataPath("data/german/luther.yaml"), "where Luther is brought to the Orthodox reading of the New Testament")
	lutherIncipits := fs.String("german-incipits", cli.DataPath("data/german/incipits.yaml"), "the German beginnings of the readings written by hand")
	maltzew := fs.String("maltzew", cli.DataPath("data/german/maltzew.yaml"), "the variable parts of the Liturgy in Maltzew's German (1911), where the OBKD books have none")
	germanUnits := fs.String("german-units", cli.DataPath("data/german/units.yaml"), "where the German texts stand in the books")
	ponomar := fs.String("ponomar", os.Getenv("PONOMAR_DIR"), "Ponomar checkout (lectionary table); empty to skip the readings")
	verbose := fs.Bool("v", false, "print batch progress and warnings")
	fs.Parse(args)

	var progress io.Writer
	if *verbose {
		progress = os.Stderr
		fmt.Fprintln(progress, "Preparing corpus...")
	}

	m, err := orthlib.LoadManifest(*manifest)
	if err != nil {
		return err
	}
	fixed, err := m.Extract(*root)
	if err != nil {
		return err
	}
	men, warnings, err := orthlib.ImportMenaion(*root)
	if err != nil {
		return err
	}
	oct, w := orthlib.ImportOctoechosVespers(*root)
	warnings = append(warnings, w...)
	bogor, err := orthlib.ImportResurrectionalTheotokia(*root)
	if err != nil {
		warnings = append(warnings, err.Error())
	}
	men = append(men, bogor...)
	gc, w := orthlib.ImportFeastCompline(*root)
	warnings = append(warnings, w...)
	men = append(men, gc...)
	eve, w := orthlib.ImportEveVespers(*root)
	warnings = append(warnings, w...)
	men = append(men, eve...)
	royal, w := orthlib.ImportRoyalHours(*root)
	warnings = append(warnings, w...)
	men = append(men, royal...)
	special, w := orthlib.ImportSpecialDays(*root)
	warnings = append(warnings, w...)
	men = append(men, special...)
	om, w := orthlib.ImportGeneralMenaion(*root)
	warnings = append(warnings, w...)
	men = append(men, om...)
	octMatins, w := orthlib.ImportOctoechosMatins(*root)
	warnings = append(warnings, w...)
	oct = append(oct, octMatins...)
	octSatMatins, w := orthlib.ImportOctoechosSaturdayMatins(*root)
	warnings = append(warnings, w...)
	oct = append(oct, octSatMatins...)
	satBeatitudes, w := orthlib.ImportSaturdayBeatitudes(*root)
	warnings = append(warnings, w...)
	oct = append(oct, satBeatitudes...)
	octCompline, w := orthlib.ImportOctoechosCompline(*root)
	warnings = append(warnings, w...)
	oct = append(oct, octCompline...)
	octMidnight, w := orthlib.ImportOctoechosMidnight(*root)
	warnings = append(warnings, w...)
	oct = append(oct, octMidnight...)
	octSun, w := orthlib.ImportOctoechosSundayVespers(*root)
	warnings = append(warnings, w...)
	oct = append(oct, octSun...)
	octSunLit, w := orthlib.ImportOctoechosSundayLiturgy(*root)
	warnings = append(warnings, w...)
	oct = append(oct, octSunLit...)
	octSunMatins, w := orthlib.ImportOctoechosSundayMatins(*root)
	warnings = append(warnings, w...)
	oct = append(oct, octSunMatins...)
	if signs, err := orthlib.ImportTypikonSigns(*root); err == nil {
		oct = append(oct, signs...)
	} else {
		warnings = append(warnings, err.Error())
	}
	irmologion, w := orthlib.ImportIrmologionOdes(*root)
	warnings = append(warnings, w...)
	oct = append(oct, irmologion...)
	if refrains, err := orthlib.ImportOdeNineRefrains(*root); err == nil {
		oct = append(oct, refrains...)
	} else {
		warnings = append(warnings, err.Error())
	}
	irmoi, w := orthlib.ImportIrmoi(*root)
	warnings = append(warnings, w...)
	oct = append(oct, irmoi...)
	greatCanon, err := orthlib.ImportGreatCanon(*root)
	if err != nil {
		return err
	}
	oct = append(oct, greatCanon...)
	triodion, w := orthlib.ImportTriodionPrep(*root)
	warnings = append(warnings, w...)
	oct = append(oct, triodion...)
	parental, w := orthlib.ImportParentalMatins(*root)
	warnings = append(warnings, w...)
	oct = append(oct, parental...)
	akathist, w := orthlib.ImportAkathistMatins(*root)
	warnings = append(warnings, w...)
	oct = append(oct, akathist...)
	sixth, w := orthlib.ImportLentenSixthHour(*root)
	warnings = append(warnings, w...)
	oct = append(oct, sixth...)
	holyHours, w := orthlib.ImportHolyWeekHours(*root)
	warnings = append(warnings, w...)
	oct = append(oct, holyHours...)
	holyVespers, w := orthlib.ImportHolyWeekVespers(*root)
	warnings = append(warnings, w...)
	oct = append(oct, holyVespers...)
	bridegroom, w := orthlib.ImportBridegroomMatins(*root)
	warnings = append(warnings, w...)
	oct = append(oct, bridegroom...)
	lent, w := orthlib.ImportTriodionLent(*root)
	warnings = append(warnings, w...)
	oct = append(oct, lent...)
	palm, w := orthlib.ImportTriodionPalm(*root)
	warnings = append(warnings, w...)
	oct = append(oct, palm...)
	greatThu, w := orthlib.ImportGreatThursday(*root)
	warnings = append(warnings, w...)
	oct = append(oct, greatThu...)
	greatFri, w := orthlib.ImportGreatFriday(*root)
	warnings = append(warnings, w...)
	oct = append(oct, greatFri...)
	greatSat, w := orthlib.ImportGreatSaturday(*root)
	warnings = append(warnings, w...)
	oct = append(oct, greatSat...)
	pascha, w := orthlib.ImportPascha(*root)
	warnings = append(warnings, w...)
	oct = append(oct, pascha...)
	lentVespers, w := orthlib.ImportTriodionLentVespers(*root)
	warnings = append(warnings, w...)
	oct = append(oct, lentVespers...)
	ann, w := orthlib.ImportAnnunciation(*root)
	warnings = append(warnings, w...)
	oct = append(oct, ann...)
	if ol, err := orthlib.ImportOctoechosLent(*root); err == nil {
		oct = append(oct, ol...)
	} else {
		warnings = append(warnings, err.Error())
	}
	if mag, err := orthlib.ImportMagnifications(*root); err == nil {
		oct = append(oct, mag...)
	} else {
		warnings = append(warnings, err.Error())
	}
	if app, err := orthlib.ImportOctoechosSundayAppendix(*root); err == nil {
		oct = append(oct, app...)
	} else {
		warnings = append(warnings, err.Error())
	}
	psalter, w := orthlib.ImportPsalter(*root)
	warnings = append(warnings, w...)
	theot, w := orthlib.ImportDismissalTheotokia(*root)
	warnings = append(warnings, w...)
	if ps, err := orthlib.ImportPsalms(*root, 134, 135, 144); err == nil {
		psalter = append(psalter, ps...)
	} else {
		warnings = append(warnings, err.Error())
	}
	if th, err := orthlib.ImportResurrectionalDismissalTheotokia(*root); err == nil {
		theot = append(theot, th...)
	} else {
		warnings = append(warnings, err.Error())
	}
	manualSrc, manual, manualTr, err := orthlib.ImportManual(*textsDir)
	if err != nil {
		return err
	}
	var readings []corpus.Unit
	if *ponomar != "" {
		readings, w, err = orthlib.ImportReadings(*root, filepath.Join(*ponomar, "scripts/Perl/data/lectionary.tsv"))
		if err != nil {
			return err
		}
		warnings = append(warnings, w...)
		manualSrc = append(manualSrc, orthlib.LectionarySource)
	}

	pool, err := db.Open(ctx)
	if err != nil {
		return err
	}
	defer pool.Close()
	if _, err := db.Migrate(ctx, pool); err != nil {
		return err
	}
	st := &corpus.Store{Pool: pool}
	for _, s := range append(m.SourceRecords(), manualSrc...) {
		if err := st.UpsertSource(ctx, s); err != nil {
			return err
		}
	}
	zach, w, err := orthlib.ImportZachala(*root)
	if err != nil {
		return err
	}
	warnings = append(warnings, w...)
	all := append(append(append(append(append(append(append(fixed, men...), oct...), psalter...), theot...), manual...), readings...), zach...)
	// The Menaion's liturgy rubrics and cited texts.
	all, w = orthlib.ResolveLiturgy(*root, all)
	warnings = append(warnings, w...)
	// The common parts of the General Menaion for the days that lack them.
	all, w = orthlib.SupplementFromGeneralMenaion(all)
	warnings = append(warnings, w...)
	// The magnifications and selected psalms of the Irmologion.
	all = orthlib.SupplementMagnifications(all)
	// The irmoi given by their first words: the Irmologion's.
	all, w = orthlib.SupplementIrmoi(all)
	warnings = append(warnings, w...)
	if dup := duplicateIDs(all); len(dup) > 0 {
		return fmt.Errorf("duplicate unit keys: %v", dup)
	}
	// Re-import replaces whole books so that renamed or vanished keys go away.
	books := map[string]bool{}
	for _, u := range all {
		books[u.Book] = true
	}
	for b := range books {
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
	if _, err := os.Stat(*coverdale); err == nil {
		cov, w, err := englishpkg.ImportCoverdale(*coverdale)
		if err != nil {
			return err
		}
		warnings = append(warnings, w...)
		english = append(english, cov...)
		enSources = append(enSources, englishpkg.CoverdaleSource)
	}
	if *englishMD != "" {
		services, err := englishpkg.LoadServices(*englishMD)
		if err != nil {
			return err
		}
		men, stats := englishpkg.Align(services, all)
		english = append(english, men...)
		enSources = append(enSources, englishpkg.LambertsenSource)
		fmt.Printf("English Menaion aligned: troparia %d/%d, kontakia %d/%d, stichera at «Lord, I have cried» %d/%d\n",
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
		fmt.Printf("imported %d English and typed-in translations %v (%d skipped: no such unit)\n", len(english)-len(skipped), byLang, len(skipped))
	}

	// Church Slavonic in the civil script: the st-sergius.org editions where
	// they have the text, converted otherwise.
	var editions *civilpkg.Editions
	if _, err := os.Stat(*stSergius); err == nil {
		if editions, err = civilpkg.LoadEditions(*stSergius); err != nil {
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
	fmt.Printf("imported %d civil-script texts (%d from the st-sergius.org editions)\n", len(civilUnits), fromEditions)

	// German translations, cut out of the local service books.
	if _, err := os.Stat(*germanDir); err == nil {
		de, w, err := germanpkg.Import(*germanDir, *germanUnits)
		if err != nil {
			return err
		}
		warnings = append(warnings, w...)
		if err := st.UpsertSource(ctx, germanpkg.Source); err != nil {
			return err
		}
		skipped, err := st.UpsertTranslations(ctx, de)
		if err != nil {
			return err
		}
		fmt.Printf("imported %d German translations (%d skipped: no such unit; %d not found in the books)\n", len(de)-len(skipped), len(skipped), len(w))
	}

	// The variable parts of the Liturgy in Maltzew's translation, where the
	// OBKD books have none.
	if mt, err := germanpkg.LoadMaltzew(*maltzew); err == nil {
		obkd, err := st.SourceIDs(ctx, "de", germanpkg.Source.ID)
		if err != nil {
			return err
		}
		de, w := germanpkg.MaltzewUnits(mt, all, obkd)
		warnings = append(warnings, w...)
		if err := st.UpsertSource(ctx, germanpkg.MaltzewSource); err != nil {
			return err
		}
		if _, err := st.UpsertTranslations(ctx, de); err != nil {
			return err
		}
		fmt.Printf("imported %d German texts from Maltzew 1911 (%d in the file, %d not in the corpus)\n", len(de), len(mt), len(w))
	} else if !os.IsNotExist(err) {
		return err
	}

	// The German readings of the Apostle and the Gospel (Luther 1912).
	if _, err := os.Stat(*luther); err == nil {
		b, err := biblepkg.LoadZip(*luther)
		if err != nil {
			return err
		}
		corr, err := germanpkg.LoadLutherCorrections(*lutherFixes)
		if err != nil {
			return err
		}
		warnings = append(warnings, corr.Apply(b)...)
		inc, err := germanpkg.LoadIncipits(*lutherIncipits)
		if err != nil {
			return err
		}
		de, w, todo := germanpkg.LutherReadings(b, all, inc)
		warnings = append(warnings, w...)
		todoPath := filepath.Join(filepath.Dir(*luther), "incipits-todo.yaml")
		if err := germanpkg.WriteIncipitTodo(todoPath, todo); err != nil {
			return err
		}
		fmt.Printf("German incipits: %d first verses to be written by hand (%s)\n", len(todo), todoPath)
		if err := st.UpsertSource(ctx, germanpkg.LutherSource); err != nil {
			return err
		}
		if err := importBatches(progress, "German readings", de, writeTranslations); err != nil {
			return err
		}
		fmt.Printf("imported %d German readings and announcements (Luther 1912; %d warnings)\n", len(de), len(w))

		// The verses of the psalms (antiphons, prokeimena, alleluias,
		// koinonika, aposticha): the German of a unit with the same
		// Slavonic (OBKD, Maltzew: the refrains), else Luther's verse.
		psalms, err := orthlib.PsalmVerses(*root)
		if err != nil {
			return err
		}
		have := map[string]bool{}
		sourceOf := map[string]string{}
		for _, src := range []string{germanpkg.Source.ID, germanpkg.MaltzewSource.ID} {
			ids, err := st.SourceIDs(ctx, "de", src)
			if err != nil {
				return err
			}
			for id := range ids {
				have[id], sourceOf[id] = true, src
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
		same := germanpkg.SameSlavonicUnits(all, known, sourceOf)
		for _, u := range same {
			have[u.ID] = true
		}
		verses := append(same, germanpkg.PsalmUnits(psalms, b, all, have)...)
		if err := importBatches(progress, "German psalm verses", verses, writeTranslations); err != nil {
			return err
		}
		fmt.Printf("imported %d German verses of the psalms (%d as their liturgical translation, %d from Luther)\n", len(verses), len(same), len(verses)-len(same))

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
		fmt.Printf("removed %d stale German texts of Luther\n", stale)
	}

	kinds := map[string]int{}
	for _, u := range men {
		kinds[u.Kind]++
	}
	fmt.Printf("imported %d fixed units, %d Menaion units (%d troparia, %d kontakia), %d Octoechos, %d Psalter, %d theotokia, %d typed-in, %d readings; %d warnings\n",
		len(fixed), len(men), kinds["troparion"], kinds["kontakion"], len(oct), len(psalter), len(theot), len(manual), len(readings)/2, len(warnings))
	if *verbose {
		for _, w := range warnings {
			fmt.Println("warning:", w)
		}
	}
	return nil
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

func importBatches(out io.Writer, label string, units []corpus.Unit, write func([]corpus.Unit) error) error {
	const batch = 500
	total := len(units)
	last := -1
	report := func(done int) {
		if out == nil || total == 0 {
			return
		}
		percent := done * 100 / total
		if percent != last {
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
