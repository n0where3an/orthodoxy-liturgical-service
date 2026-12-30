package orthlib

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

// The vespers of the weekdays of Great Lent, weeks 1–6 (the Triodion, «в
// понедельник… вечера»): the daily vespers of Monday, Tuesday and Thursday
// evenings, the vespers of the liturgy of the Presanctified Gifts on
// Wednesday and Friday (and Thursday of the 5th week). Units under
// tp.w<N>_<day>.vespers:
//
//	lic.idiomelon.<K>    the idiomelon(s) of the day at «Господи, воззвах»
//	lic.martyricon       its martyricon there
//	lic.prosomoion.<K>   the Triodion's prosomoia there
//	lic.own.<K>          the stichera of the Friday's feast instead of the
//	                     Menaion's (St Theodore, the Theotokos, Lazarus)
//	lic.andrew.<K>       (.verse) the Great Canon's 24 stichera by the
//	                     alphabet, St Andrew's (Wednesday of the 5th week),
//	                     with their verses
//	lic.glory, lic.now, lic.glory_now   their own «Слава», «И ныне»
//	prokeimenon.<N>      (.verse) the two prokeimena, N = 1, 2
//	reading.<N>          (.title) Genesis, Proverbs
//	aposticha.idiomelon  the idiomelon of the day at the aposticha
//	aposticha.idiomelon.2  a second one («единожды»: 5th week)
//	aposticha.martyricon, aposticha.glory_now  the martyricon, «Слава, и
//	                     ныне» (the theotokion or the cross-theotokion)
//
// The vespers «в X вечера» are served on the day X (before the next day's
// matins): they are the day X's. The Octoechos's martyrica of Friday («и д
// мчнчны октоиха»), «Слава» of the Menaion and the theotokia of the Menaion
// and the Octoechos are not stored: the selectors take them from their books.
var (
	reTVHead     = regexp.MustCompile(`^во? (понедельник|вторник|среду|четверток|пяток)[^.]*?вечер`)
	reTVProk     = regexp.MustCompile(`прокимен(?: в)?[,:]?\s*(?:псалом [^,.:]+[,.]?\s*)?глас (\S+?)[.:,]\s*(.+?)\s*стих:*\s*(.+)$`)
	reTVRead     = regexp.MustCompile(`^(?:чтец:\s*)?(бытия|притчей) чтение`)
	reTVRubric   = regexp.MustCompile(`^(подобен|и поем|ин[аы]?[.,\s]|иный|други[йя]|глас|слава|и ныне|и в минеи|и минеи|в минеи|вход|на гдси|аще|зри|ведомо|мученичен|мчнчен|мчнчны|мученичны|самогласен|самогласны|бгородичен|крстобгородичен|таже|стих|стихослов|по обычном|обычное|во светильнич|творение|господина|гдсина|кир|егда)`)
	reTVGlory    = regexp.MustCompile(`(?:^|[.,:]\s*)слава(?:[,.:\s]|$)`)
	reTVMartyr   = regexp.MustCompile(`^(?:и\s+)?(?:\S+\s+)?(?:мчнчн|мчничн|мученичн|мчнчен|мученичен)`)
	reTVOwn      = regexp.MustCompile(`стаго феодора|престыя бцды|лазаря`)
	reTVTone     = regexp.MustCompile(`^глас \S+?[.:]\s*`)
	reTVVerseEnd = regexp.MustCompile(`[.;:]\s+(?:и посем|и абие|таже|диакон|сщенник|чтец)`)
)

var lentVespersFiles = []struct {
	file string
	week int
}{{"pn_1sedm", 1}, {"vt_1sedm", 1}, {"sr_1sedm", 1}, {"cht_1sedm", 1}, {"pt_1sedm", 1},
	{"2sedm", 2}, {"3sedm", 3}, {"4sedm", 4}, {"5sedm", 5}, {"sedm_vayi", 6}}

var dayIDs = map[string]string{"понедельник": "mon", "вторник": "tue", "среду": "wed", "четверток": "thu", "пяток": "fri"}

// ImportTriodionLentVespers parses the weekday vespers of weeks 1–6.
func ImportTriodionLentVespers(root string) ([]corpus.Unit, []string, error) {
	var units []corpus.Unit
	var warnings []string
	for _, lf := range lentVespersFiles {
		path := filepath.Join(root, "triodion", "pt", lf.file+".hip")
		d, err := LoadDoc(path)
		if err != nil {
			return nil, warnings, err
		}
		got, w := parseLentVespers(d, lf.week, lf.file+".hip")
		units = append(units, got...)
		warnings = append(warnings, w...)
	}
	eve, w, err := lentPolyeleosEvenings(root)
	if err != nil {
		return nil, append(warnings, w...), err
	}
	return append(units, eve...), append(warnings, w...), nil
}

func parseLentVespers(d *Doc, week int, file string) ([]corpus.Unit, []string) {
	var units []corpus.Unit
	var warnings []string
	prefix := ""
	seen := map[string]bool{}
	add := func(key, kind, body string, tone int) {
		body = CleanText(body)
		if prefix == "" || body == "" || seen[prefix+key] {
			return
		}
		seen[prefix+key] = true
		units = append(units, corpus.Unit{ID: prefix + key, Book: "triodion", Kind: kind, Tone: tone, Lang: "cu",
			Body: body, SourceID: "orthlib.triodion_postnaya", Meta: map[string]any{"file": file}})
	}
	phase := "" // lic | readings | aposticha
	// kind: what the next hymn is. At «Господи, воззвах»: idiomelon,
	// martyricon, prosomoion, own, glory, now, glory_now; skip (the Great
	// Canon's stichera: not stored); "" none. At the aposticha: idiomelon,
	// martyricon, glory_now; done.
	kind := ""
	tone := 0
	nProk, nRead := 0, 0
	pendingRead := 0 // the reading whose text follows
	counts := map[string]int{}
	finish := func() {
		if prefix == "" {
			return
		}
		day := strings.TrimSuffix(strings.TrimPrefix(prefix, "tp."), ".vespers.")
		if nProk < 2 || nRead < 2 || counts["prosomoion"]+counts["idiomelon"]+counts["own"] < 1 {
			warnings = append(warnings, fmt.Sprintf("%s %s vespers: %d prokeimena, %d readings, %d prosomoia, %d idiomela",
				file, day, nProk, nRead, counts["prosomoion"], counts["idiomelon"]))
		}
		prefix = ""
	}
	hymn := func(text string) {
		text = capitalizeFirst(strings.TrimSpace(text))
		switch phase {
		case "lic":
			switch kind {
			case "idiomelon", "prosomoion", "own":
				counts[kind]++
				add(fmt.Sprintf("lic.%s.%d", kind, counts[kind]), "sticheron", text, tone)
			case "martyricon":
				add("lic.martyricon", "sticheron", text, tone)
				kind = ""
			case "glory", "now", "glory_now":
				add("lic."+kind, "sticheron", text, tone)
				kind = ""
			case "andrew":
				counts["andrew"]++
				add(fmt.Sprintf("lic.andrew.%d", counts["andrew"]), "sticheron", text, tone)
			case "andrew_verse":
				add(fmt.Sprintf("lic.andrew.%d.verse", counts["andrew"]+1), "verse", text, 0)
				kind = "andrew"
			case "andrew_glory":
				add("lic.glory", "sticheron", text, tone)
				kind = "andrew"
			case "andrew_now":
				add("lic.now", "sticheron", text, tone)
				kind = ""
			}
		case "aposticha":
			switch kind {
			case "idiomelon":
				counts["aposticha"]++
				k := "aposticha.idiomelon"
				if counts["aposticha"] > 1 {
					k = fmt.Sprintf("aposticha.idiomelon.%d", counts["aposticha"])
				}
				add(k, "sticheron", text, tone)
			case "martyricon":
				add("aposticha.martyricon", "sticheron", text, tone)
			case "glory_now":
				add("aposticha.glory_now", "sticheron", text, tone)
				kind = "done"
			}
		}
	}
	for _, p := range d.Paras {
		text := CleanText(pageRef.ReplaceAllString(p.Text(), ""))
		plain := strings.ToLower(hip.PlainString(text))
		if plain == "" {
			continue
		}
		if m := reTVHead.FindStringSubmatch(plain); m != nil && !strings.Contains(plain, "повечери") {
			finish()
			prefix = fmt.Sprintf("tp.w%d_%s.vespers.", week, dayIDs[m[1]])
			phase, kind, tone, nProk, nRead, pendingRead = "lic", "", 0, 0, 0, 0
			counts = map[string]int{}
			continue
		}
		if prefix == "" {
			continue
		}
		if strings.Contains(plain, "на утрени") || reTLDay.MatchString(plain) || strings.HasPrefix(plain, "на повечерии") {
			finish()
			continue
		}
		// «…и прочее последование преждеосщенных»: the vespers end (on
		// Wednesday of the 5th week the Great Canon follows).
		if phase == "readings" && pendingRead == 0 && (strings.Contains(plain, "преждеосщ") || strings.Contains(plain, "преждесщ")) {
			finish()
			continue
		}
		if t := toneOf(text); t > 0 {
			tone = t
		}
		// A reading's text.
		if pendingRead > 0 {
			add(fmt.Sprintf("reading.%d", pendingRead), "reading", text, 0)
			pendingRead = 0
			continue
		}
		// Prokeimenon (possibly at the end of «и в минеи г. слава… прокимен…»).
		if i := strings.Index(plain, "прокимен"); i >= 0 && phase != "aposticha" && nProk < 2 {
			if m := reTVProk.FindStringSubmatchIndex(plain[i:]); m != nil {
				_, pos := hip.Plain(text)
				nProk++
				pt := uniNumeral(text, pos, plain, i+m[2], i+m[3])
				add(fmt.Sprintf("prokeimenon.%d", nProk), "prokeimenon", capitalizeFirst(uni(text, pos, plain, i+m[4], i+m[5])), pt)
				// «стих: …; и посем возглашает диакон: повелите»: the rubric after the verse.
				ve := i + m[7]
				if c := reTVVerseEnd.FindStringIndex(plain[i+m[6] : ve]); c != nil {
					ve = i + m[6] + c[0] + 1
				}
				add(fmt.Sprintf("prokeimenon.%d.verse", nProk), "verse", capitalizeFirst(uni(text, pos, plain, i+m[6], ve)), 0)
				phase = "readings"
				continue
			}
		}
		if m := reTVRead.FindStringSubmatchIndex(plain); m != nil && phase == "readings" {
			nRead++
			_, pos := hip.Plain(text)
			title := capitalizeFirst(uni(text, pos, plain, m[2], m[3]+len(" чтение"))) + "."
			add(fmt.Sprintf("reading.%d.title", nRead), "title", title, 0)
			pendingRead = nRead
			continue
		}
		if phase == "readings" && nRead >= 2 && strings.Contains(plain, "на стиховне") {
			phase, kind = "aposticha", "idiomelon"
			h := plain[strings.Index(plain, "на стиховне"):]
			if i := strings.Index(h, ":"); i >= 0 {
				if rest := strings.TrimSpace(h[i+1:]); len(strings.Fields(rest)) > 4 {
					_, pos := hip.Plain(text)
					hymn(uni(text, pos, plain, len(plain)-len(rest), len(plain)))
				}
			}
			continue
		}
		switch phase {
		case "lic":
			licPara(text, plain, &kind, hymn)
		case "aposticha":
			apostichaPara(text, plain, &kind, hymn)
		}
	}
	finish()
	return units, warnings
}

// licPara handles a paragraph at «Господи, воззвах»: a heading sets the
// kind of the next hymns (its text may follow inline), a hymn is stored.
func licPara(text, plain string, kind *string, hymn func(string)) {
	lp := strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(plain, "таже"), ","))
	if strings.HasPrefix(*kind, "andrew") {
		andrewPara(text, plain, lp, kind, hymn)
		return
	}
	for _, p := range []string{"и поем ", "поем "} {
		lp = strings.TrimPrefix(lp, p)
	}
	// label: the heading before its first colon (the hymn may follow).
	label := lp
	if i := strings.Index(lp, ":"); i >= 0 {
		label = lp[:i]
	}
	glory := reTVGlory.FindStringIndex(plain)
	if glory != nil && glory[0] > 40 {
		glory = nil // «слава» inside a hymn
	}
	if !reTVRubric.MatchString(lp) && !strings.Contains(plain, "на гдси воззвах") && glory == nil &&
		!reTVMartyr.MatchString(label) && !(reTVOwn.MatchString(label) && len(strings.Fields(plain)) < 25) {
		if len(strings.Fields(plain)) >= 12 {
			hymn(text)
		}
		return
	}
	inline := func() string {
		if m := reTVTone.FindStringIndex(lp); m != nil && len(strings.Fields(lp[m[1]:])) > 6 {
			_, pos := hip.Plain(text)
			return uni(text, pos, plain, len(plain)-len(lp)+m[1], len(plain))
		}
		return tlInline(text, plain)
	}
	switch {
	case strings.HasPrefix(lp, "аще") || strings.HasPrefix(lp, "зри") || strings.HasPrefix(lp, "ведомо") ||
		strings.HasPrefix(lp, "стих:") || strings.HasPrefix(lp, "стих ") || strings.HasPrefix(lp, "стихослов"):
		if !strings.Contains(plain, "на гдси воззвах") {
			return
		}
	}
	switch {
	case strings.Contains(plain, "на гдси воззвах"):
		// «…на гдси воззвах, поставим стихов з, и поем настоящыя подобны…»
		h := plain[strings.Index(plain, "на гдси воззвах"):]
		*kind = "prosomoion"
		if (strings.Contains(h, "самоглас") || strings.Contains(h, "осмоглас")) && !strings.Contains(h, "подоб") ||
			strings.Contains(h, "самогласен дне") {
			*kind = "idiomelon"
		}
		return
	case strings.HasPrefix(lp, "и ныне"):
		if strings.Contains(label, "бгородичен") || strings.Contains(label, "бцдичен") {
			*kind = ""
			return
		}
		*kind = "now"
	case glory != nil:
		g := label[min(len(label), max(0, glory[0]-(len(plain)-len(lp)))):]
		*kind = "glory"
		if strings.Contains(g, "и ныне") {
			*kind = "glory_now"
		}
		if strings.Contains(g, "бгородичен") || strings.Contains(g, "бцдичен") || strings.Contains(g, "покоин") ||
			strings.Contains(g, "мертвен") || strings.Contains(g, "стаго") || strings.Contains(g, "оцу") {
			*kind = ""
			return
		}
	case strings.Contains(label, "по алфавиту"):
		*kind = "andrew" // the Great Canon's stichera (Wednesday of the 5th week)
		return
	case reTVMartyr.MatchString(label):
		if strings.Contains(label, "октоих") || strings.Contains(label, "гласа") {
			*kind = "" // «и д мчнчны октоиха»: the Octoechos's
			return
		}
		*kind = "martyricon"
	case reTVOwn.MatchString(label):
		*kind = "own"
		return
	case *kind == "own" || *kind == "skip":
		// «подобен: …»: the cue of the feast's own stichera.
	case strings.Contains(label, "подоб") || strings.Contains(label, "иосифа") || strings.Contains(label, "феодора") ||
		strings.Contains(label, "трипеснца"):
		*kind = "prosomoion"
	case strings.HasPrefix(lp, "самоглас"):
		*kind = "idiomelon"
	case strings.HasPrefix(lp, "ин"):
		if *kind != "idiomelon" {
			*kind = "prosomoion"
		}
	}
	// «ин. глас е: <text>», «мчнчен: <text>», «слава, глас з: <text>»: the
	// hymn inline.
	if b := inline(); b != "" && !strings.HasPrefix(lp, "подобен") {
		hymn(b)
	}
}

// andrewPara handles a paragraph of the Great Canon's stichera at «Господи,
// воззвах» (Wednesday of the 5th week): «Стих: …» before each, «И творим на
// кийждо стих по 3 поклоны», «Слава…» and «И ныне, богородичен: …».
func andrewPara(text, plain, lp string, kind *string, hymn func(string)) {
	after := func() string { // the text after the first colon
		i := strings.Index(plain, ":")
		if i < 0 {
			return ""
		}
		_, pos := hip.Plain(text)
		return strings.TrimSpace(uni(text, pos, plain, i+1, len(plain)))
	}
	switch {
	case strings.HasPrefix(lp, "стих") || strings.HasPrefix(lp, "припеваем"):
		if v := after(); v != "" {
			*kind = "andrew_verse"
			hymn(v)
		}
	case strings.HasPrefix(lp, "и творим") || strings.HasPrefix(lp, "подобен"):
	case strings.HasPrefix(lp, "слава оцу") || strings.HasPrefix(lp, "слава отцу"):
		*kind = "andrew_glory"
	case strings.HasPrefix(lp, "и ныне"):
		if h := after(); h != "" {
			*kind = "andrew_now"
			hymn(h)
		}
	case len(strings.Fields(plain)) >= 12:
		// The initial of the alphabet («{А} Все житие мое…»).
		if f := strings.Fields(text); len(f) > 1 && len([]rune(f[0])) == 1 {
			text = strings.Join(f[1:], " ")
		}
		hymn(text)
	}
}

// apostichaPara handles a paragraph at the aposticha.
func apostichaPara(text, plain string, kind *string, hymn func(string)) {
	if *kind == "done" {
		return
	}
	lp := strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(plain, "таже"), ","))
	switch {
	case strings.HasPrefix(lp, "стих") || strings.HasPrefix(lp, "паки") || strings.HasPrefix(lp, "и повторяем") ||
		strings.HasPrefix(lp, "подобен"):
		return
	case strings.HasPrefix(lp, "слава"):
		*kind = "glory_now"
	case reTVMartyr.MatchString(lp):
		*kind = "martyricon"
	case strings.HasPrefix(lp, "ин") || strings.HasPrefix(lp, "самоглас"):
		*kind = "idiomelon"
	case reTVTone.MatchString(lp):
		// «глас е. <text>»: the idiomelon inline.
		m := reTVTone.FindStringIndex(lp)
		if len(strings.Fields(lp[m[1]:])) > 6 {
			_, pos := hip.Plain(text)
			hymn(uni(text, pos, plain, len(plain)-len(lp)+m[1], len(plain)))
		}
		return
	default:
		if len(strings.Fields(plain)) >= 8 {
			hymn(text)
		}
		return
	}
	if b := tlInline(text, plain); b != "" {
		hymn(b)
	}
}
