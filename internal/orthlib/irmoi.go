package orthlib

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

// The irmoi of the Irmologion by tone (01glas.hip … 08glas.hip: «начало
// ирмосов перваго гласа. песнь а. …»): ir.irmos.<tone>.<ode>.<n>. The
// Octoechos, the Menaion and the Triodion often give an irmos by its first
// words only («ирмос: Яко по суху:»); SupplementIrmoi completes them.
var (
	reIrmTone     = regexp.MustCompile(`^(\d)glas\.hip$`)
	reIrmOde      = regexp.MustCompile(`^песнь ([а-ѳ])[.:]?\s*$`)
	reIrmNote     = regexp.MustCompile(`^\[[^\]\[]*[\]\[]\s*`) // «[вознесения:[» too
	reIrmHeadOnly = regexp.MustCompile(`^\[[^\]]*\]:?\s*$`)
)

// ImportIrmoi parses the eight tones of the Irmologion.
func ImportIrmoi(root string) ([]corpus.Unit, []string, error) {
	var units []corpus.Unit
	var warnings []string
	for tone := 1; tone <= 8; tone++ {
		file := fmt.Sprintf("%02dglas.hip", tone)
		path := filepath.Join(root, "irmologij", "irmologij", file)
		d, err := LoadDoc(path)
		if err != nil {
			return nil, warnings, err
		}
		ode, n := 0, 0
		for _, p := range d.Paras {
			text := CleanText(pageRef.ReplaceAllString(p.Text(), ""))
			plain := strings.ToLower(hip.PlainString(text))
			if plain == "" {
				continue
			}
			if reIrmOde.MatchString(plain) {
				m := reIrmOde.FindStringSubmatchIndex(plain)
				_, pos := hip.Plain(text)
				ode, n = uniNumeral(text, pos, plain, m[2], m[3]), 0
				continue
			}
			if ode == 0 || reIrmHeadOnly.MatchString(plain) || len(strings.Fields(plain)) < 6 {
				continue
			}
			// «[в ржство хрстово:] Христос раждается…» — the note is not the text.
			body := text
			if m := reIrmNote.FindStringIndex(plain); m != nil {
				_, pos := hip.Plain(text)
				body = uni(text, pos, plain, m[1], len(plain))
			}
			n++
			units = append(units, corpus.Unit{ID: fmt.Sprintf("ir.irmos.%d.%d.%d", tone, ode, n), Book: "irmologion", Kind: "irmos",
				Tone: tone, Lang: "cu", Body: strings.TrimSpace(body), SourceID: "orthlib.irmologion",
				Meta: map[string]any{"file": file}})
		}
	}
	return units, warnings, nil
}

// irmosCue: an irmos given by its first words (a short text ending with a
// colon, or a few words).
func irmosCue(body string) bool {
	b := strings.TrimSpace(body)
	w := len(strings.Fields(b))
	return w > 0 && (w <= 6 || strings.HasSuffix(b, ":") && w <= 14)
}

var reUnitOde = regexp.MustCompile(`\.ode\.(\d)\.irmos$`)
var reOctTone = regexp.MustCompile(`^oc\.(\d)\.`)

// Longer readings of ambiguous cues, scoped to a single service and ode.
// Match by text so that a change in Irmologion numbering is harmless.
var irmosReadings = map[string]string{
	// Sunday cross-resurrection canons follow «Христос раждается»
	// in tone 1 and «Воду прошед» in tone 8.
	"oc.1.sun.matins.canon.2.ode.8.irmos": "Чуда преестественнаго, росодательная изобрази пещь",
	"oc.8.sun.matins.canon.2.ode.4.irmos": "Услышах Гдⷭ҇и смотрения Твоего таинство",
	// The canon is on the irmoi of the supplicatory canon of the Theotokos,
	// «Воду прошед», «Небеснаго круга»; tone 8 has four such beginnings.
	"me.12.29m.matins.canon.1.ode.4.irmos": "Услышах Гдⷭ҇и смотрения Твоего таинство",
	"tp.lent4.canon.ode.3.irmos":           "Утверди ны Бж҃е Твоею силою, и низложи еретическая шатания",
	"tp.lent5.canon.ode.4.irmos":           "Услышах Гдⷭ҇и смотрения Твоего таинство",
	"tp.meatfare.canon.ode.6.irmos":        "Возопих всем сердцем моим к Щедрому Бг҃у",
	"tp.w2_wed.canon.1.ode.3.irmos":        "Да утвердится сердце мое в воли Твоей",
	"tp.w5_fri.canon.1.ode.8.irmos":        "Чуда преестественнаго, росодательная изобрази пещь",
	// The Cross's canon of the Cross week's Wednesday: the Theotokos's
	// «Отверзу уста моя» (tone 4), not the Dormition's or the Entry's.
	"tp.w4_wed.cross.ode.5.irmos": "Ѹ҆жасо́шасѧ всѧ́чєскаѧ ѡ҆ бж҃е́ственнѣй сла́вѣ",
}

// SupplementIrmoi completes the irmoi given by their first words from the
// Irmologion: the irmos of the same ode whose text begins with the cue, of
// the unit's tone first (any tone when one only matches). Meta
// "completed_from" names the Irmologion's unit (or the katavasia of the ode). Returns the number completed
// and the cues left (warnings).
func SupplementIrmoi(units []corpus.Unit) ([]corpus.Unit, []string) {
	byOde := map[int][]irm{}
	endings := map[string]string{}
	whole := map[string]irm{} // the irmoi printed whole as the katavasia of the same ode
	for _, u := range units {
		if base, ok := strings.CutSuffix(u.ID, ".katavasia"); ok && !irmosCue(u.Body) {
			whole[base+".irmos"] = irm{id: u.ID, fold: letters(u.Body), body: u.Body}
			// Later words can differ between editions («разумейте» /
			// «уразумейте»). Require a unique match beyond the cue.
			words := strings.Fields(irmosVariant(letters(u.Body)))
			if len(words) >= 7 {
				endings[base+".irmos"] = strings.Join(words[:min(10, len(words))], " ")
			}
		}
		if !strings.HasPrefix(u.ID, "ir.irmos.") {
			continue
		}
		parts := strings.Split(u.ID, ".")
		ode, _ := strconv.Atoi(parts[3])
		byOde[ode] = append(byOde[ode], irm{u.ID, letters(u.Body), u.Tone, u.Body})
	}
	var warnings []string
	for i, u := range units {
		m := reUnitOde.FindStringSubmatch(u.ID)
		if m == nil || strings.HasPrefix(u.ID, "ir.") || !irmosCue(u.Body) {
			continue
		}
		ode, _ := strconv.Atoi(m[1])
		cue := letters(u.Body)
		if reading, ok := irmosReadings[u.ID]; ok {
			if full := letters(reading); strings.HasPrefix(full, cue+" ") {
				cue = full
			}
		}
		if len([]rune(cue)) < 5 {
			continue
		}
		tone := u.Tone
		if t := reOctTone.FindStringSubmatch(u.ID); t != nil {
			tone, _ = strconv.Atoi(t[1])
		}
		var same, all []irm
		for _, c := range byOde[ode] {
			if strings.HasPrefix(c.fold, cue) {
				all = append(all, c)
				if c.tone == tone {
					same = append(same, c)
				}
			}
		}
		// Try attested spelling and titlo variants before dropping words.
		if len(all) == 0 {
			key := irmosVariant(cue)
			for _, c := range byOde[ode] {
				if strings.HasPrefix(irmosVariant(c.fold)+" ", key+" ") {
					all = append(all, c)
					if c.tone == tone {
						same = append(same, c)
					}
				}
			}
		}
		// A repeated irmos at the end of this very canon and ode can
		// distinguish texts with identical first words, even within a tone.
		var got *irm
		if end := endings[u.ID]; end != "" && len(all) > 1 {
			var repeated []irm
			for _, c := range all {
				if strings.HasPrefix(irmosVariant(c.fold)+" ", end+" ") {
					repeated = append(repeated, c)
				}
			}
			if len(repeated) == 1 {
				got = &repeated[0]
			}
		}
		if got == nil {
			if len(same) > 0 && sameIrmos(same) {
				got = &same[0]
			} else if len(all) > 0 && sameIrmos(all) {
				got = &all[0]
			}
		}
		// The cue abbreviates or spells otherwise («прпдбным», «неверным»):
		// its first words, while they still pick one irmos of the tone.
		for w := strings.Fields(cue); got == nil && tone > 0 && len(w) > 2; {
			w = w[:len(w)-1]
			short := strings.Join(w, " ")
			var hit []irm
			for _, c := range byOde[ode] {
				if c.tone == tone && strings.HasPrefix(c.fold, short) {
					hit = append(hit, c)
				}
			}
			if len(hit) == 1 {
				got = &hit[0]
			}
			if len(hit) > 1 {
				break
			}
		}
		// Not in the Irmologion, but printed whole after the ode («Тебе видѣную
		// дверь», Cheesefare Monday).
		if k, ok := whole[u.ID]; got == nil && len(all) == 0 && ok && strings.HasPrefix(k.fold, cue+" ") {
			got = &k
		}
		if got == nil {
			reason := "not in the Irmologion"
			if len(all) > 1 {
				reason = "ambiguous in the Irmologion"
			}
			warnings = append(warnings, fmt.Sprintf("%s: irmos «%s» %s (tone %d, ode %d)", u.ID, strings.TrimSpace(u.Body), reason, tone, ode))
			continue
		}
		units[i].Body = got.body
		if units[i].Meta == nil {
			units[i].Meta = map[string]any{}
		}
		units[i].Meta["completed_from"] = got.id
	}
	return units, warnings
}

// letters: the folded plain text, letters and single spaces only (the cue
// and the full text differ in punctuation: «несть свят, якоже ты»).
func letters(body string) string {
	var b strings.Builder
	space := false
	for _, r := range hip.Fold(strings.ToLower(hip.PlainString(body))) {
		switch {
		case unicode.IsLetter(r):
			if space && b.Len() > 0 {
				b.WriteByte(' ')
			}
			if r == 'ы' { // «юношы» / «юноши»
				r = 'и'
			}
			b.WriteRune(r)
			space = false
		default:
			space = true
		}
	}
	return b.String()
}

// irm: an irmos of the Irmologion (fold: its letters, for matching).
type irm struct {
	id, fold string
	tone     int
	body     string
}

// sameIrmos: the candidates are one irmos printed in several places (their
// first 60 letters agree).
func sameIrmos(cs []irm) bool {
	head := func(s string) string {
		r := []rune(s)
		return string(r[:min(60, len(r))])
	}
	for _, c := range cs[1:] {
		if head(c.fold) != head(cs[0].fold) {
			return false
		}
	}
	return true
}

// Keys use the civil spelling produced by letters (including ы → и).
var irmosVariants = strings.NewReplacer(
	" прпдбним ", " преподобним ",
	" прпдбнии ", " преподобнии ",
	" чстаго ", " чистаго ",
	" нбснаго ", " небеснаго ",
	" не возможно ", " невозможно ",
	" гдсеви ", " гдсви ",
	" бжества ", " бжства ",
)

func irmosVariant(s string) string {
	switch s {
	case "от земнородних кто слиша таковое":
		s = "от земнородних кто слиша таково"
	case "поим гдси":
		s = "поим гдсви"
	case "в огни пламеннем":
		s = "во огни пламеннем"
	case "в пещи авраамстии отроци":
		s = "к пещи авраамстии отроци"
	case "тя преславную невесту и всепетую бцду": // the Irmologion: «и всесвятую»
		s = "тя преславную невесту"
	}
	if strings.HasPrefix(s, "услиша пророк ") || s == "услиша пророк" {
		s = "услишах" + strings.TrimPrefix(s, "услиша")
	}
	return strings.TrimSpace(irmosVariants.Replace(" " + s + " "))
}
