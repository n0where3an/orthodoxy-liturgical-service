package orthlib

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

// The vespers of the weekdays of Great Lent, weeks 3–6 (the Triodion, «в
// понедельник… вечера»), as far as the Annunciation's vespers joined to the
// liturgy takes them (the Menaion, 25 March: «на гдси, воззвах, поем триоди
// самогласен дне, дважды, без мученична: и подобны триоди три… прокимен, и
// чтения дне»). Units under tp.w<N>_<day>.vespers:
//
//	lic.prosomoion.<K>   the Triodion's prosomoia at «Господи, воззвах»
//	lic.idiomelon.<K>    its idiomela there (Wednesday, Friday)
//	aposticha.idiomelon  the idiomelon of the day at the aposticha
//	prokeimenon.<N>      (.verse) the two prokeimena, N = 1, 2
//	reading.<N>          (.title) Genesis, Proverbs
//
// The vespers «в X вечера» are served on the day X (before the next day's
// matins): they are the day X's.
var (
	reTVHead   = regexp.MustCompile(`^во? (понедельник|вторник|среду|четверток|пяток)[^.]*вечера`)
	reTVProk   = regexp.MustCompile(`прокимен,?\s*(?:псалом [^,.:]+[,.]?\s*)?глас (\S+?)[.:,]\s*(.+?)\s*стих:*\s*(.+)$`)
	reTVRead   = regexp.MustCompile(`^(бытия|притчей) чтение`)
	reTVRubric = regexp.MustCompile(`^(подобен|и поем|ин[аы]?[.,\s]|глас|слава|и в минеи|и минеи|в минеи|вход|на гдси|на стиховне|аще|зри|мученичен|мчнчен|мчнчны|самогласен|бгородичен|крстобгородичен|таже|стих|стихословим|по обычном)`)
)

var lentVespersFiles = []struct {
	file string
	week int
}{{"3sedm", 3}, {"4sedm", 4}, {"5sedm", 5}, {"sedm_vayi", 6}}

var dayIDs = map[string]string{"понедельник": "mon", "вторник": "tue", "среду": "wed", "четверток": "thu", "пяток": "fri"}

// ImportTriodionLentVespers parses the weekday vespers of weeks 3–6.
func ImportTriodionLentVespers(root string) ([]corpus.Unit, []string) {
	var units []corpus.Unit
	var warnings []string
	for _, lf := range lentVespersFiles {
		path := filepath.Join(root, "triodion", "pt", lf.file+".hip")
		d, err := LoadDoc(path)
		if err != nil {
			warnings = append(warnings, err.Error())
			continue
		}
		got, w := parseLentVespers(d, lf.week, lf.file+".hip")
		units = append(units, got...)
		warnings = append(warnings, w...)
	}
	return units, warnings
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
	kind := ""  // prosomoion | idiomelon | martyricon (at «Господи, воззвах»)
	tone := 0   // the current tone
	nProk, nRead := 0, 0
	pendingRead := 0 // the reading whose text follows
	counts := map[string]int{}
	finish := func() {
		if prefix == "" {
			return
		}
		day := strings.TrimSuffix(strings.TrimPrefix(prefix, "tp."), ".vespers.")
		if nProk < 2 || nRead < 2 || counts["prosomoion"]+counts["idiomelon"] < 1 {
			warnings = append(warnings, fmt.Sprintf("%s %s vespers: %d prokeimena, %d readings, %d prosomoia, %d idiomela",
				file, day, nProk, nRead, counts["prosomoion"], counts["idiomelon"]))
		}
		prefix = ""
	}
	hymn := func(text string) {
		switch phase {
		case "lic":
			if kind == "martyricon" {
				return
			}
			counts[kind]++
			add(fmt.Sprintf("lic.%s.%d", kind, counts[kind]), "sticheron", capitalizeFirst(text), tone)
		case "aposticha":
			if kind == "idiomelon" {
				add("aposticha.idiomelon", "sticheron", capitalizeFirst(strings.TrimSpace(text)), tone)
			}
			kind = "done"
		}
	}
	for _, p := range d.Paras {
		text := CleanText(pageRef.ReplaceAllString(p.Text(), ""))
		plain := strings.ToLower(hip.PlainString(text))
		if plain == "" {
			continue
		}
		if m := reTVHead.FindStringSubmatch(plain); m != nil {
			finish()
			prefix = fmt.Sprintf("tp.w%d_%s.vespers.", week, dayIDs[m[1]])
			phase, kind, tone, nProk, nRead, pendingRead = "lic", "prosomoion", 0, 0, 0, 0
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
		if i := strings.Index(plain, "прокимен"); i >= 0 {
			if m := reTVProk.FindStringSubmatchIndex(plain[i:]); m != nil {
				_, pos := hip.Plain(text)
				nProk++
				pt := uniNumeral(text, pos, plain, i+m[2], i+m[3])
				add(fmt.Sprintf("prokeimenon.%d", nProk), "prokeimenon", capitalizeFirst(uni(text, pos, plain, i+m[4], i+m[5])), pt)
				add(fmt.Sprintf("prokeimenon.%d.verse", nProk), "verse", capitalizeFirst(uni(text, pos, plain, i+m[6], i+m[7])), 0)
				phase = "readings"
				continue
			}
		}
		if reTVRead.MatchString(plain) {
			nRead++
			title := text
			if j := strings.Index(title, "["); j > 0 {
				title = strings.TrimSpace(title[:j])
			}
			add(fmt.Sprintf("reading.%d.title", nRead), "title", title, 0)
			pendingRead = nRead
			continue
		}
		if strings.HasPrefix(plain, "на стиховне") {
			phase, kind = "aposticha", ""
			if strings.Contains(plain, "самоглас") {
				kind = "idiomelon"
			}
			if b := tlInline(text, plain); b != "" {
				hymn(b)
			}
			continue
		}
		if phase == "readings" || phase == "" {
			continue
		}
		// Headings at «Господи, воззвах» (also «обычное стихословие. на гдси
		// воззвах…», «по предначинательном стихословим… кафисму»).
		if reTVRubric.MatchString(plain) || strings.Contains(plain, "на гдси воззвах") ||
			strings.Contains(plain, "стихослов") || strings.Contains(plain, "кафисм") {
			switch {
			case strings.HasPrefix(plain, "слава") || regexp.MustCompile(`[.,:]\s*слава`).MatchString(plain):
				if phase == "lic" {
					phase = "" // «Слава, и ныне» ends the stichera
				}
				continue
			case strings.Contains(plain, "на гдси воззвах"):
				// «…на гдси воззвах, поставим стихов з, и поем настоящыя подобны…»
				h := plain[strings.Index(plain, "на гдси воззвах"):]
				kind = "prosomoion"
				if strings.Contains(h, "самоглас") && !strings.Contains(h, "подоб") {
					kind = "idiomelon"
				}
				if b := tlInline(text, plain); b != "" && strings.HasSuffix(strings.TrimSpace(h), ":") == false {
					_ = b // the hymn follows in its own paragraph
				}
				continue
			case strings.HasPrefix(plain, "стих"), strings.HasPrefix(plain, "таже"):
				continue
			case strings.HasPrefix(plain, "мученичен") || strings.HasPrefix(plain, "мчнчен") ||
				strings.Contains(plain, "мученичен") && !strings.Contains(plain, "самоглас"):
				kind = "martyricon"
			case strings.Contains(plain, "подоб"):
				kind = "prosomoion"
			case strings.Contains(plain, "самоглас"), strings.HasPrefix(plain, "ин"):
				if phase == "lic" && !strings.Contains(plain, "подоб") {
					kind = "idiomelon"
				}
			}
			// «ин. глас е: <text>», «мученичен: <text>»: the hymn inline.
			if b := tlInline(text, plain); b != "" && !strings.HasPrefix(plain, "на гдси") && !strings.HasPrefix(plain, "подобен") {
				hymn(b)
			}
			continue
		}
		if len(strings.Fields(plain)) >= 12 {
			hymn(text)
		}
	}
	finish()
	return units, warnings
}
