package orthlib

import (
	"fmt"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

// ImportBridegroomMatins reads the sections between Compline and the Hours.
// The kontakion of each day is already imported with the Hours.
func ImportBridegroomMatins(root string) ([]corpus.Unit, []string, error) {
	var units []corpus.Unit
	var warnings []string
	books := map[string]*Book{}
	for _, day := range []struct{ file, id, gospel string }{
		{"pn_vel.hip", "great_mon", "Mt_21:18-43"},
		{"vt_vel.hip", "great_tue", "Mt_22:15-23:39"},
		{"sr_vel.hip", "great_wed", "Jn_12:17-50"},
	} {
		d, err := LoadDoc(filepath.Join(root, "triodion", "pt", day.file))
		if err != nil {
			return nil, warnings, err
		}
		got := bridegroomTexts(d, day.id, day.file)
		if len(got) == 0 || got[len(got)-1].ID != "tp."+day.id+".matins.aposticha.glory_now" {
			warnings = append(warnings, fmt.Sprintf("%s: incomplete Bridegroom Matins", day.file))
		}
		units = append(units, got...)
		if err := addReading(root, books, &units, &warnings, "lect."+day.id+".matins.gospel", day.gospel); err != nil {
			return nil, warnings, err
		}
	}
	return units, warnings, nil
}

func bridegroomTexts(d *Doc, day, file string) []corpus.Unit {
	var units []corpus.Unit
	add := func(key, kind, body string, tone int) {
		units = append(units, corpus.Unit{ID: "tp." + day + "." + key, Book: "triodion", Kind: kind, Tone: tone, Lang: "cu",
			Body: strings.TrimSpace(body), SourceID: "orthlib.triodion_postnaya", Meta: map[string]any{"file": file}})
	}
	active := false
	var ode, section, pending string
	var synaxarion []string
	var sed, tone, n int
	for _, p := range d.Paras {
		text := CleanText(pageRef.ReplaceAllString(p.Text(), ""))
		plain := hip.PlainString(text)
		if plain == "" {
			continue
		}
		if !active {
			active = strings.Contains(plain, "на утрени") && strings.HasPrefix(plain, "во ст")
			continue
		}
		if strings.HasPrefix(plain, "синаксар") || len(synaxarion) > 0 {
			if plain != "песнь и." && !strings.Contains(plain, "двоепеснец") {
				synaxarion = append(synaxarion, text)
				continue
			}
			add("matins.synaxarion", "reading", strings.Join(synaxarion, "\n"), 0)
			synaxarion = nil
		}
		if strings.HasPrefix(plain, "се жених грядет") {
			_, pos := hip.Plain(text)
			add("troparion", "troparion", uni(text, pos, plain, 0, len(strings.TrimSuffix(plain, " трижды."))), 8)
			continue
		}
		if i := strings.Index(plain, "стихословии седален"); i >= 0 {
			_, pos := hip.Plain(text)
			tone = toneOf(uni(text, pos, plain, i, len(plain)))
			sed++
			pending = "sedalen"
			continue
		}
		if strings.HasPrefix(plain, "подобен") || strings.HasPrefix(plain, "творение кассианы") {
			continue
		}
		switch pending {
		case "sedalen":
			add(fmt.Sprintf("matins.sedalen.%d", sed), "sedalen", text, tone)
			pending = ""
			continue
		case "exapostilarion":
			add("matins.exapostilarion", "exapostilarion", text, 0)
			pending = ""
			continue
		}
		if o := map[string]string{"песнь а.": "1", "песнь г.": "3", "песнь и.": "8", "песнь ф.": "9"}[plain]; o != "" {
			ode = "canon.ode." + o + "."
			n = 0
			continue
		}
		if ode != "" {
			if strings.Contains(plain, "кондак, глас") || strings.Contains(plain, "хвалим, блгословим") || strings.HasPrefix(plain, "таже ирмос") || strings.HasPrefix(plain, "и паки вместо") {
				ode = ""
				continue
			}
			// The initial printed apart is the Greek acrostic, not part of the text.
			if first, rest, ok := strings.Cut(text, " "); ok && utf8.RuneCountInString(first) == 1 {
				text = rest
			}
			if _, rest, ok := strings.Cut(text, ":"); ok && strings.Contains(plain, "ирмос:") {
				add(ode+"irmos", "irmos", rest, 2)
			} else {
				n++
				add(fmt.Sprintf("%stroparion.%d", ode, n), "troparion", text, 2)
			}
			continue
		}
		switch {
		case strings.HasPrefix(plain, "икос:"):
			_, body, _ := strings.Cut(text, ":")
			add("ikos", "ikos", body, 0)
		case strings.HasPrefix(plain, "ексапостиларий"):
			pending = "exapostilarion"
		case strings.HasPrefix(plain, "на хвалитех"):
			section = "matins.praises."
			tone, n = 1, 0
		case strings.HasPrefix(plain, "на стиховне"):
			section = "matins.aposticha."
			tone, n = toneOf(text), 0
		case section != "" && !strings.HasPrefix(plain, "стих:"):
			heading := strings.HasPrefix(plain, "глас ") || strings.HasPrefix(plain, "слава,") || strings.HasPrefix(plain, "и ныне,")
			if heading {
				if t := toneOf(text); t != 0 {
					tone = t
				}
				switch {
				case strings.HasPrefix(plain, "слава, и ныне"):
					pending = "glory_now"
				case strings.HasPrefix(plain, "слава,"):
					pending = "glory"
				case strings.HasPrefix(plain, "и ныне,"):
					pending = "now"
				}

				_, text, _ = strings.Cut(text, ":")
				if strings.TrimSpace(text) == "" {
					continue
				}
			}
			if pending != "" {
				add(section+pending, "sticheron", text, tone)
				if section == "matins.aposticha." {
					return units
				}
				pending = ""
			} else {
				n++
				add(fmt.Sprintf("%ssticheron.%d", section, n), "sticheron", tlTwice(text), tone)
			}
		}
	}
	return units
}
