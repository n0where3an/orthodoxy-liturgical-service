package orthlib

import (
	"bufio"
	"cmp"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
)

// LectionarySource describes the ordinary readings.
var LectionarySource = corpus.Source{
	ID: "orthlib.lectionary", Title: "Апостол и Евангелие (рядовые чтения)",
	Edition: "orthlib.ru HIP; table of readings from the Ponomar project (lectionary.tsv)",
	URL:     "https://orthlib.ru",
	Note:    "Readings assembled by verse ranges; the liturgical beginnings (зачала) as marked in the source.",
}

// bookFiles maps the lectionary's book codes to orthlib files.
var bookFiles = map[string]string{
	"Acts": "apostol/apostol/05deyan.hip", "Jas": "apostol/apostol/06iak.hip",
	"I Pet": "apostol/apostol/07pet1.hip", "II Pet": "apostol/apostol/08pet2.hip",
	"I Jn": "apostol/apostol/09in1.hip", "II Jn": "apostol/apostol/10in2.hip",
	"III Jn": "apostol/apostol/11in3.hip", "Jude": "apostol/apostol/12iud.hip",
	"Rom": "apostol/apostol/13rim.hip", "I Cor": "apostol/apostol/14kor1.hip",
	"II Cor": "apostol/apostol/15kor2.hip", "Gal": "apostol/apostol/16gal.hip",
	"Eph": "apostol/apostol/17ef.hip", "Phil": "apostol/apostol/18flp.hip",
	"Col": "apostol/apostol/19kol.hip", "I Thess": "apostol/apostol/20sol1.hip",
	"II Thess": "apostol/apostol/21sol2.hip", "I Tim": "apostol/apostol/22tim1.hip",
	"II Tim": "apostol/apostol/23tim2.hip", "Tit": "apostol/apostol/24tit.hip",
	"Philem": "apostol/apostol/25flm.hip", "Philip": "apostol/apostol/18flp.hip", "Heb": "apostol/apostol/26evr.hip",
	"Mt": "evangelie/ev/Евангелие/1mf.hip", "Mk": "evangelie/ev/Евангелие/2mk.hip",
	"Lk": "evangelie/ev/Евангелие/3lk.hip", "Jn": "evangelie/ev/Евангелие/4in.hip",
}

// Reading announcements («К Римляном послания святаго апостола Павла
// чтение», «От Матфея святаго Евангелия чтение»), in HIP.
var announcements = map[string]string{
	"Acts":     "Дjья'нiй ст~ы'хъ а=п\\слъ чте'нiе.",
	"Jas":      "Собо'рнагw посла'нiя i=а'кwвля чте'нiе.",
	"I Pet":    "Собо'рнагw посла'нiя петро'ва чте'нiе.",
	"II Pet":   "Собо'рнагw посла'нiя петро'ва чте'нiе.",
	"I Jn":     "Собо'рнагw посла'нiя i=wа'ннова чте'нiе.",
	"II Jn":    "Собо'рнагw посла'нiя i=wа'ннова чте'нiе.",
	"III Jn":   "Собо'рнагw посла'нiя i=wа'ннова чте'нiе.",
	"Jude":     "Собо'рнагw посла'нiя i=у'дина чте'нiе.",
	"Rom":      "Къ ри'мляномъ посла'нiя ст~а'гw а=п\\сла па'vла чте'нiе.",
	"I Cor":    "Къ корi'нfяномъ посла'нiя ст~а'гw а=п\\сла па'vла чте'нiе.",
	"II Cor":   "Къ корi'нfяномъ посла'нiя ст~а'гw а=п\\сла па'vла чте'нiе.",
	"Gal":      "Къ гала'тwмъ посла'нiя ст~а'гw а=п\\сла па'vла чте'нiе.",
	"Eph":      "Къ _е=фесе'мъ посла'нiя ст~а'гw а=п\\сла па'vла чте'нiе.",
	"Phil":     "Къ фiлипписi'мъ посла'нiя ст~а'гw а=п\\сла па'vла чте'нiе.",
	"Philip":   "Къ фiлипписi'мъ посла'нiя ст~а'гw а=п\\сла па'vла чте'нiе.",
	"Col":      "Къ коло'ссаемъ посла'нiя ст~а'гw а=п\\сла па'vла чте'нiе.",
	"I Thess":  "Къ солу'няномъ посла'нiя ст~а'гw а=п\\сла па'vла чте'нiе.",
	"II Thess": "Къ солу'няномъ посла'нiя ст~а'гw а=п\\сла па'vла чте'нiе.",
	"I Tim":    "Къ тiмоfе'ю посла'нiя ст~а'гw а=п\\сла па'vла чте'нiе.",
	"II Tim":   "Къ тiмоfе'ю посла'нiя ст~а'гw а=п\\сла па'vла чте'нiе.",
	"Tit":      "Къ ти'ту посла'нiя ст~а'гw а=п\\сла па'vла чте'нiе.",
	"Philem":   "Къ филимо'ну посла'нiя ст~а'гw а=п\\сла па'vла чте'нiе.",
	"Heb":      "Къ _е=vре'емъ посла'нiя ст~а'гw а=п\\сла па'vла чте'нiе.",
	"Mt":       "W\\т матfе'а ст~а'гw _е=v\\гл~iа чте'нiе.",
	"Mk":       "W\\т ма'рка ст~а'гw _е=v\\гл~iа чте'нiе.",
	"Lk":       "W\\т луки` ст~а'гw _е=v\\гл~iа чте'нiе.",
	"Jn":       "W\\т i=wа'нна ст~а'гw _е=v\\гл~iа чте'нiе.",
}

// lectionaryMisprints: the rows (week, weekday, Apostle) of Ponomar's table
// numbered one week too low. Their pericopes are those of the next week in
// the Apostol and the Gospel (Monday of the 4th: Rom. 102, Matt. 40).
var lectionaryMisprints = map[string]bool{
	"3 1 Rom_9:18-33":       true,
	"4 1 Rom_12:4-5, 15-21": true,
	"4 2 Rom_14:9-18":       true,
	"4 3 Rom_15:7-16":       true,
}

// ImportReadings builds the ordinary (рядовые) Apostle and Gospel readings
// of the lectionary table (Ponomar, scripts/Perl/data/lectionary.tsv: effweek,
// weekday, epistle, pericope, gospel, pericope) from the orthlib Apostol and
// Gospel: units lect.ap.<week>.<weekday> and lect.gos.<week>.<weekday>, and
// their announcements (<key>.announce).
func ImportReadings(root, lectionaryTSV string) ([]corpus.Unit, []string, error) {
	f, err := os.Open(lectionaryTSV)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	books := map[string]*Book{}
	book := func(code string) (*Book, error) {
		if b, ok := books[code]; ok {
			return b, nil
		}
		file, ok := bookFiles[code]
		if !ok {
			return nil, fmt.Errorf("unknown book %q", code)
		}
		b, err := ParseBook(filepath.Join(root, file))
		if err != nil {
			return nil, err
		}
		books[code] = b
		return b, nil
	}
	var units []corpus.Unit
	var warnings []string
	add := func(prefix, ref, pericope, week, dow string) {
		if strings.TrimSpace(ref) == "" {
			return // no reading (e.g. Lenten weekdays)
		}
		code, ranges, err := ParseRef(ref)
		if err != nil {
			warnings = append(warnings, err.Error())
			return
		}
		b, err := book(code)
		if err != nil {
			warnings = append(warnings, err.Error())
			return
		}
		zach := strings.Fields(pericope)
		var text string
		if d, err := strconv.Atoi(dow); err == nil && len(zach) > 0 {
			n, _ := strconv.Atoi(zach[0])
			if z, spans := b.dayPericope(cmp.Or(gospelKeys[code], "ap"), n, (d+6)%7, ranges); spans != nil {
				if text, err = b.PericopeText(z, spans); err == nil {
					ref = formatRef(code, b.spanRanges(spans))
				}
			}
		}
		if text == "" {
			text, err = b.Reading(ranges)
		}
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("%s.%s.%s (%s): %v", prefix, week, dow, ref, err))
			return
		}
		key := fmt.Sprintf("%s.%s.%s", prefix, week, dow)
		meta := map[string]any{"ref": ref, "book": code}
		if len(zach) > 0 {
			if n, err := strconv.Atoi(zach[0]); err == nil {
				meta["zachalo"] = n
			}
		}
		units = append(units, corpus.Unit{ID: key, Book: "lectionary", Kind: "reading", Lang: "cu", Body: text,
			SourceID: "orthlib.lectionary", Meta: meta})
		units = append(units, corpus.Unit{ID: key + ".announce", Book: "lectionary", Kind: "announcement", Lang: "cu",
			Body: hipAnnouncement(code), SourceID: "orthlib.lectionary"})
	}
	// The rows run Monday..Saturday, Sunday for each week. The week column
	// has misprints (two runs of week 3 and 4 rows are numbered one week
	// too low), so the week is counted from the order of the rows; a
	// misprint not known (lectionaryMisprints) is a warning.
	sc := bufio.NewScanner(f)
	week, prevPos := 0, -1
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, ";;") || strings.TrimSpace(line) == "" {
			continue
		}
		v := strings.Split(line, "\t")
		if len(v) < 6 {
			continue
		}
		col, err1 := strconv.Atoi(v[0])
		dow, err2 := strconv.Atoi(v[1])
		if err1 != nil || err2 != nil || dow < 0 || dow > 6 {
			warnings = append(warnings, fmt.Sprintf("lectionary: bad row %q", line))
			continue
		}
		pos := (dow + 6) % 7 // Monday 0 … Sunday 6
		switch {
		case prevPos < 0:
			week = col
		case pos <= prevPos:
			week++
		}
		prevPos = pos
		if col != week && !lectionaryMisprints[strings.Join(v[:3], " ")] {
			warnings = append(warnings, fmt.Sprintf("lectionary: row %q counted as week %d", line, week))
		}
		w, d := strconv.Itoa(week), strconv.Itoa(dow)
		add("lect.ap", v[2], v[3], w, d)
		add("lect.gos", v[4], v[5], w, d)
	}
	return units, warnings, sc.Err()
}

// formatRef writes the ranges in the form ParseRef reads.
func formatRef(code string, ranges []VerseRange) string {
	var parts []string
	for _, r := range ranges {
		from, to := "", ""
		if r.Mid {
			from = "b"
		}
		if r.EndMid {
			to = "a"
		}
		parts = append(parts, fmt.Sprintf("%d:%d%s-%d:%d%s", r.FromChapter, r.FromVerse, from, r.ToChapter, r.ToVerse, to))
	}
	return code + "_" + strings.Join(parts, ", ")
}

func hipAnnouncement(code string) string {
	return hipToUnicode(announcements[code])
}

// apostolOrder: the books of the Apostol (one numbering of pericopes).
var apostolOrder = []string{"Acts", "Jas", "I Pet", "II Pet", "I Jn", "II Jn", "III Jn", "Jude", "Rom", "I Cor", "II Cor",
	"Gal", "Eph", "Phil", "Col", "I Thess", "II Thess", "I Tim", "II Tim", "Tit", "Philem", "Heb"}

// gospelKeys: the Gospels, each with its own numbering.
var gospelKeys = map[string]string{"Mt": "mt", "Mk": "mk", "Lk": "lk", "Jn": "jn"}

// ImportZachala makes every pericope of the Apostol and the Gospels a
// reading: lect.zach.ap.<N> (one numbering for the whole Apostol),
// lect.zach.<mt|mk|lk|jn>.<N>; «от полу» — <key>.half; with announcements
// (<key>.announce). The Menaion and the feasts cite readings this way. The
// bounds are those of the rubrics (Pericope).
func ImportZachala(root string) ([]corpus.Unit, []string, error) {
	var units []corpus.Unit
	var warnings []string
	seen := map[string]bool{}
	emit := func(code, key string, b *Book, z Zachalo, spans []Span, err error) {
		id := "lect.zach." + key
		var text string
		if err == nil {
			text, err = b.PericopeText(z, spans)
		}
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("%s: %v", id, err))
			return
		}
		seen[id] = true
		units = append(units,
			corpus.Unit{ID: id, Book: "lectionary", Kind: "reading", Lang: "cu", Body: text, SourceID: "orthlib.lectionary",
				Meta: map[string]any{"book": code, "zachalo": z.N, "half": z.Half, "ref": formatRef(code, b.spanRanges(spans))}},
			corpus.Unit{ID: id + ".announce", Book: "lectionary", Kind: "announcement", Lang: "cu",
				Body: hipAnnouncement(code), SourceID: "orthlib.lectionary"})
	}
	for _, code := range append(slices.Clone(apostolOrder), slices.Sorted(maps.Keys(gospelKeys))...) {
		b, err := ParseBook(filepath.Join(root, bookFiles[code]))
		if err != nil {
			return nil, nil, err
		}
		prefix := gospelKeys[code]
		if prefix == "" {
			prefix = "ap"
		}
		for i, z := range b.Zachala {
			key := fmt.Sprintf("%s.%d", prefix, z.N)
			if z.Half {
				key += ".half"
			}
			for _, x := range pericopeExtra {
				if x.of == key && !seen["lect.zach."+x.key] && z.labelled(x.label) {
					spans, err := b.pericopeBy(i, regexp.MustCompile(x.rubric))
					emit(code, x.key, b, z, spans, err)
				}
			}
			if !seen["lect.zach."+key] && z.labelled(pericopeLabel[key]) {
				spans, err := b.Pericope(i, key)
				emit(code, key, b, z, spans, err)
			}
		}
	}
	return units, warnings, nil
}
