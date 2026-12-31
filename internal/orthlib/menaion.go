package orthlib

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"unicode"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/par"
)

var monthDirs = [13][2]string{
	{}, {"jan", "Январь"}, {"feb", "Февраль"}, {"mar", "Март"}, {"apr", "Апрель"},
	{"may", "Май"}, {"jun", "Июнь"}, {"jul", "Июль"}, {"aug", "Август"},
	{"sep", "Сентябрь"}, {"oct", "Октябрь"}, {"nov", "Ноябрь"}, {"dec", "Декабрь"},
}

// MonthDir is the directory of the monthly Menaion in the extracted tree.
func MonthDir(month int) string {
	d := monthDirs[month]
	return filepath.Join("mineya", d[0], d[0], d[1])
}

// monthDirIn finds the month directory under root: archives name the inner
// folder either by the Russian month name or by the Latin abbreviation.
func monthDirIn(root string, month int) string {
	d := monthDirs[month]
	for _, cand := range []string{
		filepath.Join(root, MonthDir(month)),
		filepath.Join(root, "mineya", d[0], d[0], d[0]),
	} {
		if st, err := os.Stat(cand); err == nil && st.IsDir() {
			return cand
		}
	}
	return filepath.Join(root, MonthDir(month))
}

var dayFile = regexp.MustCompile(`^(\d\d)([a-zа-я]*)\.hip$`)

// ImportMenaion parses all monthly Menaion day files under root.
func ImportMenaion(root string) ([]corpus.Unit, []string, error) {
	return ImportMenaionWithProgress(root, nil)
}

// ImportMenaionWithProgress reads the twelve months in parallel and calls
// onMonth with the number of months read so far as each one is done. The
// units and warnings come in the order of the months and days.
func ImportMenaionWithProgress(root string, onMonth func(done int)) ([]corpus.Unit, []string, error) {
	type month struct {
		units    []corpus.Unit
		warnings []string
		err      error
	}
	var months [12]month
	var mu sync.Mutex
	done := 0
	par.For(12, func(i int) {
		months[i].units, months[i].warnings, months[i].err = importMonth(root, i+1)
		if onMonth != nil {
			mu.Lock()
			done++
			onMonth(done)
			mu.Unlock()
		}
	})
	var units []corpus.Unit
	var warnings []string
	for _, m := range months {
		warnings = append(warnings, m.warnings...)
		if m.err != nil {
			return nil, warnings, m.err
		}
		units = append(units, m.units...)
	}
	units = resolveGreatVespersRefs(units)
	rus, err := ImportRussianSaints(root)
	if err != nil {
		return nil, warnings, err
	}
	units = append(units, rus...)
	return units, warnings, nil
}

// importMonth parses the day files of one month (1–12). A day that fails to
// parse is a warning; a missing directory or file an error.
func importMonth(root string, m int) ([]corpus.Unit, []string, error) {
	var units []corpus.Unit
	var warnings []string
	dir := monthDirIn(root, m)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, warnings, fmt.Errorf("month %02d: %w", m, err)
	}
	for _, e := range entries {
		mm := dayFile.FindStringSubmatch(e.Name())
		if mm == nil {
			continue
		}
		path := filepath.Join(dir, e.Name())
		d, err := LoadDoc(path)
		if err != nil {
			return nil, warnings, err
		}
		service := mm[1] + mm[2]
		us, err := parseDayDoc(d, path, fmt.Sprintf("me.%02d.%s", m, service), service)
		if err != nil {
			warnings = append(warnings, err.Error())
			continue
		}
		// «Тропарь праздника» (the leave-taking of the Theophany, 14
		// January): the day has none of its own.
		if !hasUnit(us, fmt.Sprintf("me.%02d.%s.troparion.1", m, service)) && !hasUnit(us, fmt.Sprintf("me.%02d.%s.feast_troparion", m, service)) {
			warnings = append(warnings, fmt.Sprintf("me.%02d.%s: %s", m, service, warnNoTroparion))
		}
		units = append(units, us...)
	}
	return units, warnings, nil
}

// resolveGreatVespersRefs copies the readings (and the litiya) of another
// day of the month to services that refer to them («Чтения три. Писаны
// сего месяца в а҃ день»). A litiya left to the superior's choice, on either
// day, stays such (litiya_optional).
func resolveGreatVespersRefs(units []corpus.Unit) []corpus.Unit {
	byID := map[string]bool{}
	for _, u := range units {
		byID[u.ID] = true
	}
	var add []corpus.Unit
	for _, ref := range units {
		dst, optionalLitiya := strings.CutSuffix(ref.ID, ".gvespers.see_litiya")
		if !optionalLitiya {
			var ok bool
			if dst, ok = strings.CutSuffix(ref.ID, ".gvespers.see"); !ok {
				continue
			}
		}
		day, _ := ref.Meta["day"].(int)
		srcDay := fmt.Sprintf("me.%s.%02d", strings.SplitN(ref.ID, ".", 4)[1], day)
		if other := readingSources[dst]; other != "" {
			srcDay = other
		}
		src := srcDay + ".gvespers."
		withLitiya, _ := ref.Meta["litiya"].(bool)
		for _, u := range units {
			key, ok := strings.CutPrefix(u.ID, src)
			if !ok {
				continue
			}
			litiya, isLitiya := strings.CutPrefix(key, "litiya.")
			if !isLitiya {
				litiya, isLitiya = strings.CutPrefix(key, "litiya_optional.")
			}
			switch {
			case isLitiya && optionalLitiya:
				key = "litiya_optional." + litiya
			case isLitiya && withLitiya, strings.HasPrefix(key, "paremia.") && !optionalLitiya:
			default:
				continue
			}
			id := dst + ".gvespers." + key
			if byID[id] {
				continue
			}
			c := u
			c.ID = id
			c.Meta = map[string]any{"copied_from": u.ID}
			from, to := litiyaApostles[srcDay], litiyaApostles[dst]
			if isLitiya && from != "" && to != "" && strings.Contains(c.Body, from) {
				// Not a copy any more: a translation of u names another apostle.
				c.Body = strings.ReplaceAll(c.Body, from, to)
				c.Meta = map[string]any{"adapted_from": u.ID}
			}
			add = append(add, c)
			byID[c.ID] = true
		}
	}
	return append(units, add...)
}

// readingSources: a service whose reference is to one of the services of a
// day the corpus does not have: the Smolensk icon — the Kazan icon (8 July,
// after St Procopius), with the common three readings of the Theotokos, here
// taken from the Dormition.
var readingSources = map[string]string{"me.07.28m": "me.08.15"}

// litiyaApostles: the apostles (in the vocative) whose days share the
// stichera «Тростию благодати» at the litiya. The Menaion prints them for
// Thomas and for Philip, each with his name, and refers the others to them.
var litiyaApostles = map[string]string{
	"me.10.06": "ѳѡмо̀",
	"me.11.14": "фїлі́ппе",
	"me.10.09": "і҆а́кѡве",
	"me.10.18": "лꙋко̀",
	"me.11.16": "матѳе́е",
}

func hasKind(us []corpus.Unit, kind string) bool {
	for _, u := range us {
		if u.Kind == kind {
			return true
		}
	}
	return false
}

var (
	// «Слава, тропарь, глас д:» after the resurrectional troparion (the New
	// Martyrs of Russia); the royal hours have such headings too.
	reGloryTroparion = regexp.MustCompile(`^слава, тропарь([^:.]*?)глас`)

	reTroparion = regexp.MustCompile(`^(?:на [^.:]*?[.:]? |по тристом,? )?(?:и )?(?:ин )?тропарь([^:.]*?)глас`)
	reKontakion = regexp.MustCompile(`^(?:на [^.:]*?[.:]? )?(?:по [^ ]+ песни )?(?:и )?(?:ин |другий )?кондак([^:.]*?)(?:стаго \S+\. )?глас`)
	// The troparion of the forefeast after the saint's («Слава, и ныне,
	// предпразднства, глас тойже:»).
	reForefeastTroparion = regexp.MustCompile(`^слава,? и ныне,? (тропарь )?предпразднства,? глас`)
	reGlorySec           = regexp.MustCompile(`^слава,\s*([^,:]+?),\s*глас`)
	reRubric             = regexp.MustCompile(`^(слава|и ныне|ныне|на |по |стих|канон|песнь|ирмос|икос|седален|светилен|прокимен|подобен|тропар|кондак|ин |богородичен|крестобогородичен|величание|блажен|таже|аще|в той же день|месяца|на литургии|аллилуиа|причастен|задостойник|стихира|самогласен|глас|конец)`)
)

// ParseMenaionDay extracts troparia and kontakia from one day file. service
// is the file stem ("25", "23p").
func ParseMenaionDay(path string, month int, service string) ([]corpus.Unit, error) {
	d, err := LoadDoc(path)
	if err != nil {
		return nil, err
	}
	return parseDayDoc(d, path, fmt.Sprintf("me.%02d.%s", month, service), service)
}

// parseDayDoc parses a day of the Menaion: its service and that of the
// Sunday of the fathers of the councils printed after it.
func parseDayDoc(d *Doc, path, prefix, service string) ([]corpus.Unit, error) {
	if prefix == "me.08.01" {
		return parseProcessionOfCross(d, path, prefix, service)
	}
	d, err := fixHeadings(d, prefix)
	if err != nil {
		return nil, err
	}
	if heading, ok := secondServices[prefix]; ok {
		return parseSecondService(d, path, prefix, service, heading)
	}
	if heading, ok := leadingSecondServices[prefix]; ok {
		return parseLeadingSecondService(d, path, prefix, service, heading)
	}
	units, err := parseServiceDoc(d, path, prefix, service)
	if err != nil {
		return nil, err
	}
	fathers, err := councilSunday(d, path, prefix, service)
	return append(units, fathers...), err
}

// parseProcessionOfCross parses 1 August: the day's service (the Cross and the
// Maccabees, with the great doxology) and the vigil of a church of the
// All-merciful Saviour printed after it («Аще храм всемилостиваго Спаса»),
// kept apart as the local service me.08.01m (sung with -temple me.08.01m).
func parseProcessionOfCross(d *Doc, path, prefix, service string) ([]corpus.Unit, error) {
	n := 0
	for i, p := range d.Paras {
		if strings.HasPrefix(hip.PlainString(p.Text()), "аще храм всемилостиваго спса") {
			n = i
		}
	}
	if n == 0 {
		return nil, fmt.Errorf("%s: the service of the All-merciful Saviour not found", filepath.Base(path))
	}
	units, err := parseServiceDoc(d.head(n), path, prefix, service)
	if err != nil {
		return nil, err
	}
	temple, err := parseServiceDoc(newDoc(d.Path, d.Paras[n:]), path, prefix+"m", service+"m")
	if err != nil {
		return nil, err
	}
	// The readings and hymns of the Cross at the liturgy are printed only
	// there («На литургии, блаженна… Прокимен, глас ѕ: Спаси, Господи»); by the
	// Typikon the day sings them too, with the third ode of the canon of the
	// Cross and the sixth of the martyrs' at the Beatitudes (1 August).
	for _, u := range temple {
		if u.ID != prefix+"m.lit.rubric" {
			continue
		}
		meta := map[string]any{}
		for k, v := range u.Meta {
			meta[k] = v
		}
		meta["beatitudes"] = [][2]int{{1, 3}, {2, 6}}
		u.ID, u.Meta = prefix+".lit.rubric", meta
		units = append(units, u)
	}
	title := CleanText(d.Paras[n].Text())
	if w := strings.Fields(title); len(w) > 2 {
		title = strings.TrimRight(strings.Join(w[2:], " "), ".") // without «Аще храм»
	}
	for i, u := range temple {
		if _, ok := u.Meta["title"]; ok {
			temple[i].Meta["title"] = title
		}
	}
	temple = append(temple, corpus.Unit{ID: prefix + "m.title", Book: "menaion", Kind: "title", Lang: "cu",
		Body: title, SourceID: "orthlib.mineya", Meta: map[string]any{"title": title, "file": filepath.Base(path)}})
	return append(units, temple...), nil
}

// parseServiceFile parses a Menaion-like service (a day of the Menaion, a
// common service of the General Menaion) under prefix.
func parseServiceFile(path, prefix, service string) ([]corpus.Unit, error) {
	d, err := LoadDoc(path)
	if err != nil {
		return nil, err
	}
	return parseServiceDoc(d, path, prefix, service)
}

// parseServiceDoc parses the loaded file path (see parseServiceFile).
func parseServiceDoc(d *Doc, path, prefix, service string) ([]corpus.Unit, error) {
	whole := d
	if strings.HasPrefix(prefix, "me.") {
		// The services of a Saturday or Sunday printed after the day's
		// («неделя пред ржством хрстовым стых отец») are not the day's:
		// ImportSpecialDays.
		if n := specialDayStart(d); n > 0 {
			d = d.head(n)
		}
	}
	hasRed := false
	for _, p := range d.Paras {
		for _, s := range p {
			if s.Red {
				hasRed = true
			}
		}
	}
	isHeading := func(p hip.Paragraph) bool {
		if hasRed {
			return len([]rune(hip.PlainString(p.RedPrefix()))) > 3
		}
		return reRubric.MatchString(hip.PlainString(p.Text()))
	}

	title := dayTitle(d.Paras)
	gloryTroparion := false // accept reGloryTroparion headings
	// hymns: the troparia and kontakia of d under pfx.
	hymns := func(d *Doc, prefix string) []corpus.Unit {
		var units []corpus.Unit
		counts := map[string]int{}
		lastTone := 0
		prevKind := ""
		seen := map[string]bool{}

		for i := 0; i < len(d.Paras); i++ {
			p := d.Paras[i]
			text := pageRef.ReplaceAllString(p.Text(), "")
			plain := hip.PlainString(text)
			kind, of := "", ""
			// Long paragraphs are Typikon instructions that merely mention a
			// troparion ("на утрени … тропарь воскресен гласа, дважды …").
			const maxHeading = 160
			long := len([]rune(plain)) > maxHeading && !hasInlineHymn(p, text, hasRed)
			trailHeading := ""
			switch {
			case !reTroparion.MatchString(plain) && !reKontakion.MatchString(plain) && trailingHymn(text) != nil:
				// «…и ныне, праздника. тропарь, глас г:» — the heading ends a
				// paragraph of rubrics, the hymn is the next paragraph.
				t := trailingHymn(text)
				kind, of, trailHeading = t[0], t[1], t[2]
			case long:
				if isHeading(p) {
					prevKind = ""
				}
				continue
			case reTroparion.MatchString(plain):
				kind, of = "troparion", strings.TrimSpace(reTroparion.FindStringSubmatch(plain)[1])
			case gloryTroparion && reGloryTroparion.MatchString(plain):
				kind, of = "troparion", strings.TrimSpace(reGloryTroparion.FindStringSubmatch(plain)[1])
			case reKontakion.MatchString(plain) && !strings.Contains(reKontakion.FindStringSubmatch(plain)[1], "седал"):
				// («Кондак и икос праздника и седален, апостола, глас г» heads
				// the saint's sessional hymn, 10 May.)
				kind, of = "kontakion", strings.TrimSpace(reKontakion.FindStringSubmatch(plain)[1])
			case prevKind != "" && reGlorySec.MatchString(plain):
				// "Слава, преподобнаго, глас тойже:" right after a troparion or
				// kontakion introduces the one of the second saint.
				kind, of = prevKind, strings.TrimSpace(reGlorySec.FindStringSubmatch(plain)[1])
			default:
				if isHeading(p) {
					prevKind = ""
				}
				continue
			}
			heading, inline := splitHeading(p, text, hasRed)
			if trailHeading != "" {
				heading, inline = trailHeading, ""
			}
			// «…кондак, глас в.» | «подобен: вышних ищя:» | the hymn.
			if j := i + 1; inline == "" && j < len(d.Paras) && strings.HasPrefix(hip.PlainString(d.Paras[j].Text()), "подобен:") {
				ph, pin := splitHeading(d.Paras[j], pageRef.ReplaceAllString(d.Paras[j].Text(), ""), hasRed)
				heading += " " + ph
				inline = pin
				i = j
			}
			tone := toneOf(heading)
			if tone == 0 && strings.Contains(hip.PlainString(heading), "тойже") {
				tone = lastTone
			}
			var body []string
			if inline != "" {
				body = append(body, inline)
			}
			j := i + 1
			// A troparion or kontakion is a single paragraph in these files; what
			// follows is the next hymn or a Typikon instruction.
			if inline == "" && j < len(d.Paras) && !isHeading(d.Paras[j]) {
				body = append(body, pageRef.ReplaceAllString(d.Paras[j].Text(), ""))
				j++
			}
			i = j - 1
			b := CleanText(strings.Join(body, "\n"))
			if b == "" {
				continue
			}
			// The same hymn repeated later in the service (e.g. «на благословение
			// хлебов тропарь») is stored once.
			// A cue ("Днесь благоволения Божия предображение: трижды:") points to
			// a hymn given elsewhere; it is not a text.
			if strings.HasSuffix(b, ":") && len(strings.Fields(b)) <= 10 {
				continue
			}
			key := kind + "\x00" + incipitKey(b)
			if seen[key] {
				continue
			}
			seen[key] = true
			counts[kind]++
			lastTone = tone
			prevKind = kind
			u := corpus.Unit{
				ID:       fmt.Sprintf("%s.%s.%d", prefix, kind, counts[kind]),
				Book:     "menaion",
				Kind:     kind,
				Tone:     tone,
				Podoben:  podobenOf(heading),
				Lang:     "cu",
				Body:     b,
				SourceID: "orthlib.mineya",
				Meta: map[string]any{
					"service": service, "heading": CleanText(heading), "title": title, "file": filepath.Base(path),
				},
			}
			if of != "" {
				u.Meta["of"] = of
			}
			if full := completeCue(d, b); full != "" {
				u.Body, u.Meta["completed_cue"] = full, true
			}
			units = append(units, u)
		}
		return units
	}
	units := hymns(d, prefix)
	if !hasKind(units, "troparion") {
		gloryTroparion = true
		units = hymns(d, prefix)
		gloryTroparion = false
	}
	units = append(units, parseMenaionLiturgy(d, prefix, path, strings.TrimPrefix(prefix, "me."))...)
	if strings.HasPrefix(prefix, "me.") {
		units = append(units, parseCommonRefs(d, prefix, path)...)
		// The title of the day: the rank of the saint for the General Menaion
		// when the day has neither troparion nor kontakion to carry it.
		if title != "" {
			units = append(units, corpus.Unit{ID: prefix + ".title", Book: "menaion", Kind: "title", Lang: "cu",
				Body: title, SourceID: "orthlib.mineya", Meta: map[string]any{"title": title, "file": filepath.Base(path)}})
		}
		// «Тропарь праздника»: in a forefeast or afterfeast the saint without a
		// troparion of his own takes none (not the General Menaion's).
		for _, p := range d.Paras {
			if strings.Contains(hip.PlainString(p.Text()), "тропарь праздника") {
				units = append(units, corpus.Unit{ID: prefix + ".feast_troparion", Book: "menaion", Kind: "marker",
					Lang: "cu", Body: CleanText(p.Text()), SourceID: "orthlib.mineya",
					Meta: map[string]any{"file": filepath.Base(path)}})
				break
			}
		}
		// The forefeast's troparion printed after the saint's, kept out of the
		// day's troparia (forefeast.troparion).
		for i, p := range d.Paras {
			plain := hip.PlainString(p.Text())
			if strings.HasPrefix(plain, "на утрени") {
				break
			}
			if !reForefeastTroparion.MatchString(plain) || i+1 == len(d.Paras) || i == 0 || !hasUnit(units, prefix+".troparion.1") {
				continue
			}
			var saint string
			for _, u := range units {
				if u.ID == prefix+".troparion.1" {
					saint = u.Body
				}
			}
			if CleanText(pageRef.ReplaceAllString(d.Paras[i-1].Text(), "")) != saint {
				continue // after a sticheron, not the troparion
			}
			tone := toneOf(p.Text())
			for _, u := range units {
				if tone == 0 && u.ID == prefix+".troparion.1" {
					tone = u.Tone // «глас тойже»
				}
			}
			units = append(units, corpus.Unit{ID: prefix + ".forefeast.troparion", Book: "menaion", Kind: "troparion",
				Tone: tone, Lang: "cu", Body: CleanText(pageRef.ReplaceAllString(d.Paras[i+1].Text(), "")), SourceID: "orthlib.mineya",
				Meta: map[string]any{"heading": CleanText(p.Text()), "of": "предпразднства", "file": filepath.Base(path)}})
			break
		}
		// The great doxology sung at matins: the red sign of the Typikon
		// (the six-fold service, with the black sign, reads it).
		for _, p := range d.Paras {
			if reGreatDoxology.MatchString(strings.ToLower(hip.PlainString(p.Text()))) {
				units = append(units, corpus.Unit{ID: prefix + ".matins.great_doxology", Book: "menaion", Kind: "marker",
					Lang: "cu", Body: CleanText(p.Text()), SourceID: "orthlib.mineya",
					Meta: map[string]any{"file": filepath.Base(path)}})
				break
			}
		}
	}
	if hasRed {
		// A service printed after the day's, with its great vespers (a saint
		// with a polyeleos or vigil in an afterfeast): its matins are also
		// the service "<DD>a" (the troparia and kontakia as matins.troparion,
		// matins.kontakion), for the matins of the afterfeast with it.
		if strings.HasPrefix(prefix, "me.") {
			if n := appendedServiceStart(d); n > 0 {
				ad := newDoc(d.Path, d.Paras[n:])
				for _, u := range hymns(ad, prefix+"a.matins") {
					u.Meta["service"] = service + "a"
					units = append(units, u)
				}
				units = append(units, parseMenaionMatins(ad, prefix+"a", path)...)
				units = append(units, parseMenaionFeastMatins(ad, prefix+"a", path)...)
			}
		}
		units = append(units, parseMenaionVespers(d, prefix, path)...)
		units = append(units, parseMenaionMatins(d, prefix, path)...)
		units = append(units, parseMenaionGreatVespersOf(d, whole, prefix, path)...)
		units = append(units, parseMenaionFeastMatins(d, prefix, path)...)
	}
	if prefix == "me.02.24" || prefix == "me.03.09" {
		return lentPolyeleosMenaion(whole, prefix, units)
	}
	if prefix == newMartyrsService {
		return newMartyrs(d, units)
	}
	if prefix == "me.09.13" {
		units = append(units, renewalSunday(whole)...)
	}
	// The refrain of the saint's canon at compline (with the canon of the
	// Theotokos): the saint addressed by rank and name, the name as the
	// day's hymns have it.
	if strings.HasPrefix(prefix, "me.") && title != "" {
		texts := make([]string, len(units))
		for i, u := range units {
			texts[i] = u.Body
		}
		if r := complineRefrain(title, texts); r != "" {
			units = append(units, corpus.Unit{ID: prefix + ".compline.refrain", Book: "menaion", Kind: "refrain", Lang: "cu",
				Body: r, SourceID: "orthlib.mineya", Meta: map[string]any{"file": filepath.Base(path), "generated": true}})
		}
	}
	return units, nil
}

// appendedServiceStart: the paragraph where a service printed after the
// day's matins begins (its small or great vespers) when it has great
// vespers of its own — 09.09 прп. Иосиф Волоцкий, 01.09 свт. Филипп, 01.12
// свт. Савва Сербский, 02.04 блгв. кн. Георгий, 08.16 the vigil of the
// Image; 0 if none.
func appendedServiceStart(d *Doc) int {
	matins, start := false, 0
	for i, p := range d.Paras {
		if len([]rune(strings.TrimSpace(hip.PlainString(p.RedPrefix())))) <= 3 {
			continue
		}
		plain := strings.ToLower(hip.PlainString(p.Text()))
		switch {
		case !matins:
			matins = reFMStart.MatchString(plain)
		case start == 0 && (strings.HasPrefix(plain, "на малей вечерни") || strings.Contains(plain, "вечер, на малей вечерни") ||
			strings.HasPrefix(plain, "на велицей вечерни")):
			start = i
		}
		if start > 0 && reGVStart.MatchString(plain) {
			return start
		}
	}
	return 0
}

var (
	reGreatVespers = regexp.MustCompile(`вход|паремии|чтения|на велицей вечерни|на малей вечерни|лития|литию`)
	reVespStop     = regexp.MustCompile(`^(тропарь|на утрени|канон|на повечерии|на полунощнице|на велицей вечерни)`)
	// «И стых 3, глас 1. Подобен…» — the stichera of the second saint;
	// «И предтечи 3» (7 January, after those of the feast).
	reInyStichery = regexp.MustCompile(`^ины стихиры|^и (стых|стаго|стыя|мчник\S*|прпдб\S*|пре?дтечи) [гдѕ][,.]? `)
	// The sign of St Mark's chapters in the margin («Мр», 26 December)
	// before a heading.
	reMarkSign = regexp.MustCompile(`^м\\р\s+`)
	// The Lenten days of the Menaion (March, April): «Стихиры, глас 4.
	// Подобен…» at the head of the service, without «на Господи, воззвах».
	// 29 February: «Аще же есть висект, стихиры, глас ѕ…»; 14 April: «Стихиры. глас 8».
	reBareStichery = regexp.MustCompile(`^(аще же \S+ висект,? )?стихиры[,.]? глас`)
	// «Аще несть поста, бывает служба праздника… Аще ли есть пост, точию
	// стаго. На Гдси, воззвах, стихиры праздника г, и стаго г» (4 February).
	reFastLIC    = regexp.MustCompile(`^аще несть поста.* на гдси,? воззвах`)
	reOwnVespers = regexp.MustCompile(`воззвах|вечерни|^стихиры `)
	reGlory      = regexp.MustCompile(`^слава`)
	reAndNow     = regexp.MustCompile(`^и ныне`)
	reSingOn     = regexp.MustCompile(`на ([ѕдгиз])\x{0483}`)
	reCrossTheot = regexp.MustCompile(`^(или )?крстобо?городичен`)
	reTheotokion = regexp.MustCompile(`бгородичен`)
)

// parseMenaionVespers extracts the daily-vespers hymns of a Menaion service:
// stichera at «Господи, воззвах» with «Слава» / «И ныне», and the aposticha.
// A service that has an entrance, readings or a litiya is marked
// "<prefix>.vespers.great" (great vespers, not handled by daily vespers).
func parseMenaionVespers(d *Doc, prefix, path string) []corpus.Unit {
	var units []corpus.Unit
	seen := map[string]bool{}
	lastTone := 0
	add := func(key, kind, heading, body string) {
		body = CleanText(body)
		if body == "" || seen[key] {
			return
		}
		seen[key] = true
		tone := toneOf(heading)
		if tone == 0 && strings.Contains(hip.PlainString(heading), "глас тойже") {
			tone = lastTone // «Ины стихиры стаго, глас тойже» (4 February)
		}
		if tone != 0 {
			lastTone = tone
		}
		units = append(units, corpus.Unit{
			ID: prefix + ".vespers." + key, Book: "menaion", Kind: kind, Tone: tone,
			Podoben: podobenOf(heading), Lang: "cu", Body: body, SourceID: "orthlib.mineya",
			Meta: map[string]any{"heading": CleanText(heading), "file": filepath.Base(path)},
		})
	}
	section, part, heading := "", "", ""
	nSt := map[string]int{}
	pendingVerse := ""
	great := false
	octoechosAposticha := false
	pastVespers := false // a canon, matins… before any vespers section
	// Bare «Стихиры, глас…» are the vespers' only in a service without
	// «на Господи, воззвах» (else they belong to another saint of the day).
	bare := true
	for _, p := range d.Paras {
		if red := hip.PlainString(p.RedPrefix()); len([]rune(red)) > 3 && reOwnVespers.MatchString(hip.PlainString(CleanText(p.Text()))) {
			bare = false
			break
		}
	}
	for _, p := range d.Paras {
		text := CleanText(pageRef.ReplaceAllString(p.Text(), ""))
		plain := reMarkSign.ReplaceAllString(hip.PlainString(text), "")
		red := hip.PlainString(p.RedPrefix())
		isHead := len([]rune(red)) > 3
		if isHead {
			switch {
			case reVespStop.MatchString(plain) && section != "":
				goto done
			case reGreatVespers.MatchString(red):
				great = true
			}
			if reVespStop.MatchString(plain) {
				pastVespers = true
			}
			switch {
			case reLIC.MatchString(plain), reFastLIC.MatchString(plain),
				bare && section == "" && !pastVespers && reBareStichery.MatchString(plain):
				section, part, heading = "lic", "sticheron", text
				if m := reSingOn.FindStringSubmatch(text); m != nil && !seen["lic.on"] {
					seen["lic.on"] = true
					// "стихиры святых на ѕ҃": the Menaion stichera fill all the places.
					units = append(units, corpus.Unit{
						ID: fmt.Sprintf("%s.vespers.lic.on.%d", prefix, toneLetters[[]rune(m[1])[0]]), Book: "menaion",
						Kind: "marker", Lang: "cu", Body: CleanText(text), SourceID: "orthlib.mineya",
					})
				}
			case strings.HasPrefix(plain, "на стиховне"):
				switch {
				case section == "aposticha" && octoechosAposticha:
					// Stichera offered instead of the Octoechos ones
					// ("А идеже храм святых…"): kept apart, not used by default.
					part, heading = "alt_sticheron", text
				case strings.Contains(plain, "слава"):
					// "На стиховне Октоиха. Слава, святых, глас 6:"
					part, heading = "glory", text
					octoechosAposticha = strings.Contains(plain, "октоиха")
				case strings.Contains(plain, "октоиха"):
					part, octoechosAposticha = "", true
				default:
					part, heading = "sticheron", text
				}
				section = "aposticha"
			case section == "":
			case reInyStichery.MatchString(plain):
				part, heading = "sticheron", text
			case strings.HasPrefix(plain, "подобен"):
				heading += " " + text
			case part == "sticheron" && strings.HasPrefix(plain, "глас ") && strings.Contains(plain, "подобен"):
				// «Глас д. Подобен: Яко добля:» on its own after «На
				// Господи, воззвах, стихиры октоиха 3 и мелетиа 3» (12 February).
				heading += " " + text
			case reVerse.MatchString(plain):
				// "Стих: С|лыши, дщи…" — the verse itself, drop cap inside.
				pendingVerse = verseText(text)
			case reGlory.MatchString(plain) && strings.Contains(plain[:min(len(plain), 30)], "и ныне"):
				heading = text
				if reTheotokion.MatchString(plain) {
					part = "theotokion_glory_now"
				} else {
					part = "glory_now"
				}
			case reGlory.MatchString(plain):
				part, heading = "glory", text
			case reAndNow.MatchString(plain):
				part, heading = "theotokion", text
				// A cue ("И ныне, Богородице, Ты еси лоза истинная:") points
				// to a text given elsewhere; the Octoechos one is used instead.
				// («И ныне, глас тойже. Иоанна монаха:» heads a hymn printed here.)
				if rest := strings.TrimLeft(strings.TrimPrefix(plain, "и ныне"), " ,"); !strings.HasPrefix(rest, "глас ") && strings.HasSuffix(rest, ":") && len(strings.Fields(rest)) <= 10 &&
					!strings.Contains(rest, "бгородичен") && !strings.Contains(rest, "подобен") && !strings.Contains(rest, "под:") {
					part = ""
				}
			case reCrossTheot.MatchString(plain):
				part, heading = "cross_theotokion", text
			case reTheotokion.MatchString(plain) && part == "theotokion":
				// "Богородичен:" after a theotokion heading: same part.
			default:
				// Author lines ("Феофаново:") keep the part; other rubrics end
				// a run of stichera.
				if section != "" && part == "sticheron" && len(strings.Fields(plain)) > 3 {
					part = ""
				}
			}
			// A heading that also carries the hymn (red drop cap inside).
			if _, inline := splitHeading(p, text, true); inline == "" {
				continue
			} else {
				text = inline
			}
		}
		if section == "" || part == "" {
			continue
		}
		switch part {
		case "alt_sticheron":
			nSt["alt"]++
			add(fmt.Sprintf("%s.alt.sticheron.%d", section, nSt["alt"]), "sticheron", heading, text)
		case "sticheron":
			nSt[section]++
			n := nSt[section]
			if section == "aposticha" && pendingVerse != "" {
				add(fmt.Sprintf("%s.verse.%d", section, n), "verse", "", pendingVerse)
			}
			add(fmt.Sprintf("%s.sticheron.%d", section, n), "sticheron", heading, text)
			pendingVerse = ""
		case "theotokion_glory_now":
			add(section+".theotokion", "theotokion", heading, text)
			units[len(units)-1].Meta["glory_now"] = true
			part = ""
		default:
			kind := map[string]string{"glory": "sticheron", "glory_now": "sticheron", "theotokion": "theotokion", "cross_theotokion": "theotokion"}[part]
			add(section+"."+part, kind, heading, text)
			part = ""
		}
	}
done:
	if great {
		units = append(units, corpus.Unit{
			ID: prefix + ".vespers.great", Book: "menaion", Kind: "marker", Lang: "cu",
			Body: "great vespers", SourceID: "orthlib.mineya",
		})
	}
	return units
}

// incipitKey identifies a hymn by its first words (variant readings of the
// same hymn differ further on).
func incipitKey(body string) string {
	w := strings.FieldsFunc(hip.PlainString(body), func(r rune) bool { return !unicode.IsLetter(r) })
	if len(w) > 6 {
		w = w[:6]
	}
	return strings.Join(w, " ")
}

// hasInlineHymn reports whether a heading paragraph also carries the hymn.
func hasInlineHymn(p hip.Paragraph, text string, hasRed bool) bool {
	_, inline := splitHeading(p, text, hasRed)
	return inline != ""
}

var reTrailingHymn = regexp.MustCompile(`(?:^|[.:;]\s+|\sсей\s+)((?:и\s+|ин\s+)*(тропарь|кондак)([^:.]*?)глас\s+[^:.\s]+(?:\.?\s*подобен:\s*[^:]+:|[.:]))\s*$`)

// trailingHymn: a troparion or kontakion heading at the end of a paragraph
// («…на стиховне октоиха. тропарь, глас а:»; the General Menaion: «аще ли
// несть устава, глаголи сей кондак, глас в.» — its podoben the next
// paragraph): its kind, whose («праздника»),
// and the heading itself (from text); nil when there is none.
func trailingHymn(text string) []string {
	plain, pos := hip.Plain(text)
	m := reTrailingHymn.FindStringSubmatchIndex(plain)
	if m == nil {
		return nil
	}
	start := len([]rune(plain[:m[2]]))
	if start >= len(pos) {
		return nil
	}
	kind := map[string]string{"тропарь": "troparion", "кондак": "kontakion"}[plain[m[4]:m[5]]]
	return []string{kind, strings.Trim(strings.TrimSpace(plain[m[6]:m[7]]), ","), string([]rune(text)[pos[start]:])}
}

// splitHeading separates the rubric of a heading paragraph from text that
// follows it in the same paragraph (when the hymn starts right after it).
func splitHeading(p hip.Paragraph, text string, hasRed bool) (heading, inline string) {
	if hasRed {
		red := p.RedPrefix()
		rest := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(text), red))
		// A podoben incipit continues the rubric in black ("Подобен: Д|ева днесь:").
		if len(strings.Fields(rest)) >= 8 && strings.HasSuffix(strings.TrimSpace(red), ":") {
			return red, rest
		}
		return text, ""
	}
	// No colour: the rubric ends at the first ':'.
	if k := strings.Index(text, ":"); k >= 0 {
		rest := strings.TrimSpace(text[k+1:])
		if len(strings.Fields(rest)) >= 8 {
			return text[:k+1], rest
		}
	}
	return text, ""
}

var toneLetters = map[rune]int{'а': 1, 'в': 2, 'г': 3, 'д': 4, 'е': 5, 'є': 5, 'ѕ': 6, 'з': 7, 'и': 8}

// toneOf reads "гла́съ д҃" from a heading (Unicode, before folding, so that
// ѕ = 6 and з = 7 stay distinct).
func toneOf(heading string) int {
	words := strings.Fields(heading)
	for i, w := range words {
		if strings.HasPrefix(hip.PlainString(w), "глас") && i+1 < len(words) {
			var base []rune
			for _, r := range words[i+1] {
				if unicode.IsLetter(r) && !unicode.Is(unicode.Mn, r) {
					base = append(base, unicode.ToLower(r))
				}
			}
			if len(base) == 1 {
				return toneLetters[base[0]]
			}
			return 0
		}
	}
	return 0
}

func podobenOf(heading string) string {
	plain, pos := hip.Plain(heading)
	k := strings.Index(plain, "подобен:")
	if k < 0 {
		return ""
	}
	rs := []rune(heading)
	start := pos[len([]rune(plain[:k+len("подобен:")]))-1] + 1
	return strings.Trim(strings.TrimSpace(string(rs[start:])), ":. ")
}

// dayTitle collects the commemoration title: the red paragraphs after the
// "Месяца того же в N-й день" line. An additional service has one of its own,
// «Служба святителю Феофану…» (the dative: serviceTitle).
func dayTitle(paras []hip.Paragraph) string {
	var parts []string
	started := false
	for _, p := range paras {
		pl := hip.PlainString(p.Text())
		// «Въ а-й день» (1 April) for «Месяца … в 1-й день».
		if strings.HasPrefix(pl, "месяца") || strings.HasPrefix(pl, "мцса") ||
			!started && strings.HasPrefix(pl, "в ") && strings.HasSuffix(strings.TrimRight(pl, " :."), "день") {
			started = true
			continue
		}
		if !started {
			continue
		}
		if len(parts) == 0 && serviceTitle(pl) {
			if red := CleanText(p.RedPrefix()); red != "" {
				return red // without the publisher's note after it
			}
			return CleanText(p.Text())
		}
		if strings.HasPrefix(pl, "на ") || strings.HasPrefix(pl, "служба") || strings.HasPrefix(pl, "стихиры") ||
			len(parts) > 0 && (strings.HasPrefix(pl, "аще ") || strings.HasPrefix(pl, "[зри")) || len(parts) >= 3 {
			break
		}
		parts = append(parts, CleanText(p.Text()))
	}
	return strings.Join(parts, " ")
}

// serviceTitle: «служба святителю …, на память …» names whose service it is.
func serviceTitle(plain string) bool {
	return strings.HasPrefix(plain, "служба ") && len(strings.Fields(plain)) >= 3
}

// SortUnits orders units by id for stable output.
func SortUnits(us []corpus.Unit) {
	sort.Slice(us, func(i, j int) bool { return us[i].ID < us[j].ID })
}

// reCueRepeat: a hymn cited by its first words with a count («В рождестве
// девство сохранила еси: трижды.»), at the blessing of loaves and the like.
var reCueRepeat = regexp.MustCompile(`^(.+?):?\s*(трижды|дважды|единожды)\.?$`)

// completeCue returns the full text of a hymn the paragraph only cites,
// from a paragraph of the same file that begins with the cited words; ""
// when the body is not such a cue or no text is found.
func completeCue(d *Doc, body string) string {
	plain := strings.ToLower(hip.PlainString(body))
	m := reCueRepeat.FindStringSubmatch(plain)
	if m == nil || len(strings.Fields(m[1])) > 10 {
		return ""
	}
	cue := hip.Fold(strings.TrimRight(m[1], ":,. "))
	for _, p := range d.Paras {
		text := CleanText(pageRef.ReplaceAllString(p.Text(), ""))
		pp := strings.ToLower(hip.PlainString(text))
		if len(pp) > len(plain)+20 && strings.HasPrefix(hip.Fold(pp), cue) {
			return text
		}
	}
	return ""
}

// reGreatDoxology: «славословие великое» (also «славословии великое»,
// «славословие велие», «на велицем славословии»).
var reGreatDoxology = regexp.MustCompile(`славослови[еи] велик|славословие велие|велие славословие|на велицем славословии`)
