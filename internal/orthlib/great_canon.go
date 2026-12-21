package orthlib

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

// Compline is indexed by the following liturgical day. Each row gives the
// nine ode headings (hipcat paragraph numbers) and the closing rubric.
// The full canon supplies the irmoi abbreviated in the four parts.
var andrewFiles = []struct {
	day, file string
	headings  [10]int
}{
	{"w5_thu", "5sedm", [10]int{329, 363, 411, 452, 495, 523, 583, 611, 652, 695}},
	{"w1_tue", "pn_1sedm", [10]int{132, 143, 159, 170, 182, 192, 201, 211, 221, 234}},
	{"w1_wed", "vt_1sedm", [10]int{96, 106, 120, 130, 139, 150, 161, 171, 181, 192}},
	{"w1_thu", "sr_1sedm", [10]int{99, 108, 125, 138, 148, 158, 167, 175, 183, 195}},
	{"w1_fri", "cht_1sedm", [10]int{94, 104, 114, 124, 136, 144, 153, 163, 172, 184}},
}

// ImportGreatCanon preserves the printed order, including the second irmoi
// of odes 2 and 3 and the different positions of the hymn to St Andrew.
func ImportGreatCanon(root string) ([]corpus.Unit, []string, error) {
	var units []corpus.Unit
	var full *Doc
	for _, src := range andrewFiles {
		file := src.file + ".hip"
		d, err := LoadDoc(filepath.Join(root, "triodion", "pt", file))
		if err != nil {
			return nil, nil, err
		}
		standing := src.day == "w5_thu"
		if standing {
			full = d
		}
		if len(d.Paras) <= src.headings[9] || standing && len(d.Paras) < 700 {
			return nil, nil, fmt.Errorf("%s: incomplete Great Canon", file)
		}
		text := func(i int) string { return CleanText(d.Paras[i].Text()) }
		add := func(key, kind, body string, tone int) {
			units = append(units, corpus.Unit{ID: "tp." + src.day + "." + key, Kind: kind, Book: "triodion", Tone: tone, Body: body, Lang: "cu", SourceID: "orthlib.triodion_postnaya", Meta: map[string]any{"file": file}})
		}
		for n, start := range src.headings[:9] {
			ode := n + 1
			if !strings.Contains(hip.PlainString(text(start)), "песнь ") {
				return nil, nil, fmt.Errorf("%s:%d: expected ode %d", file, start, ode)
			}
			end := src.headings[ode]
			if standing {
				switch ode {
				case 3:
					end = 445
				case 6:
					end = 545
				case 7:
					end = 610
				case 8:
					end = 651
				}
			}
			for i := start; i < end; i++ {
				body := text(i)
				s := hip.PlainString(body)
				role, kind, tone := "penitential", "troparion", 6
				// Typikon 49: the two triodes precede the Great Canon, without
				// their irmoi, Glory or Both now.
				triode := standing && (i >= 453 && i < 464 || i >= 612 && i < 623 || i >= 653 && i < 664)
				switch {
				case triode:
					if strings.Contains(s, "ирмос") {
						continue
					}
					role, tone = "apostles", 8
					if strings.HasPrefix(s, "трочен:") || strings.HasPrefix(s, "бгородичен:") {
						body = afterColon(body, 1)
					}
					if strings.HasPrefix(s, "бгородичен ") {
						_, body, _ = strings.Cut(body, " ")
					}
				case strings.HasPrefix(s, "ирмос") || strings.Contains(s, " ирмос:") || strings.Contains(s, " ирмосы "):
					role, kind = "irmos", "irmos"
					if standing {
						body = afterColon(body, 1)
					} else {
						// A cue such as «Утверди Господи» denotes a different irmos
						// from Monday's «На недвижимем».
						index := [9]int{330, 364, 412, 464, 496, 524, 584, 623, 664}[n]
						if strings.Contains(s, "видите видите") {
							index = 394
						}
						if strings.Contains(s, "утверди гдси") {
							index = 422
						}
						if !strings.HasSuffix(s, ":") && strings.HasPrefix(s, "ирмос:") {
							body = afterColon(body, 1)
						} else {
							body = afterColon(full.Paras[index].Text(), 1)
						}
					}
				case i == start, strings.HasPrefix(s, "припев:"), strings.HasPrefix(s, "запев:"), strings.HasPrefix(s, "иный канон"), strings.HasPrefix(s, "прпдбная мати марие,"), strings.HasPrefix(s, "прпдбне отче андрее,"), strings.HasPrefix(s, "андрею: прпдбне отче"), s == "и ныне, бгородичен:":
					continue
				case strings.HasPrefix(s, "кондак"):
					add("great.kontakion", "kontakion", afterColon(body, 1), 6)
					continue
				case strings.HasPrefix(s, "слава, трочен:"), strings.HasPrefix(s, "трочен:"):
					role = "glory"
					body = afterColon(body, 1)
					if standing && ode == 8 {
						role = "bare"
					}
				case strings.HasPrefix(s, "бгородичен:"):
					role, kind = "now", "theotokion"
					body = afterColon(body, 1)
				case strings.HasPrefix(s, "марии:"), strings.HasPrefix(s, "прпдбныя:"), strings.HasPrefix(s, "прпдбней:"):
					role = "mary"
					body = afterColon(body, 1)
				case strings.HasPrefix(s, "андрею:"):
					role = "andrew"
					body = afterColon(body, 1)
				case standing && (i == 357 || i == 358) || src.day == "w1_thu" && i == 134:
					role = "mary"
				case standing && (i == 360 || i == 408) || src.day == "w1_thu" && i == 194:
					role = "andrew"
				case src.day == "w1_wed" && i == 149:
					role, kind = "now", "theotokion"
				case standing && (i == 647 || i == 650):
					role, kind = "bare", "refrain"
				}
				if body == "" {
					return nil, nil, fmt.Errorf("%s:%d: empty %s", file, i, role)
				}
				add(fmt.Sprintf("great.ode.%d.%03d.%s", ode, i, role), kind, body, tone)
			}
		}
		if !standing {
			continue
		}
		for _, r := range []struct {
			key string
			i   int
		}{{"mercy", 331}, {"mary", 356}, {"andrew", 359}} {
			add("great.refrain."+r.key, "refrain", afterColon(text(r.i), 1), 0)
		}
		for j, i := range []int{446, 448, 450} {
			add(fmt.Sprintf("great.sedalen.%d", j+1), "sedalen", text(i), 8)
		}
		add("great.kontakion", "kontakion", afterColon(text(545), 1), 6)
		add("great.ikos", "ikos", afterColon(text(546), 1), 6)
		add("great.synaxarion", "reading", strings.Join([]string{text(548), text(549), readingParagraphs(strings.Replace(text(550), ".С", ". С", 1))}, "\n"), 0)
		for i := 553; i <= 582; i++ {
			body := text(i)
			s := hip.PlainString(body)
			if strings.HasPrefix(s, "стих:") || i >= 581 {
				body = afterColon(body, 1)
			}
			add(fmt.Sprintf("great.beatitudes.%d", i-552), "beatitude", body, 6)
		}
		add("matins.aposticha.idiomelon", "sticheron", text(697), 8)
		add("matins.aposticha.martyricon", "sticheron", afterColon(text(698), 1), 8)
		add("matins.aposticha.theotokion", "theotokion", afterColon(text(699), 1), 8)
	}
	typ, err := LoadDoc(filepath.Join(root, "tipikon", "tipik", "Типикон", "49.hip"))
	if err != nil {
		return nil, nil, err
	}
	refrain, err := typ.Slice("ирмосов же у трипеснца не поем", "стии апсли молите бга о нас.", "стии апсли молите бга о нас.")
	if err != nil {
		return nil, nil, err
	}
	units = append(units, corpus.Unit{ID: "tp.w5_thu.great.refrain.apostles", Book: "triodion", Kind: "refrain", Body: refrain, Lang: "cu", SourceID: "orthlib.tipikon"})
	life, err := maryLife(root)
	if err != nil {
		return nil, nil, err
	}
	return append(units, life...), nil, nil
}

// The OCR credits switch to Russian without switching back to Slavonic.
// Begin at the month heading and stop before the editorial notes on Zosimas.
func maryLife(root string) ([]corpus.Unit, error) {
	b, err := os.ReadFile(filepath.Join(root, "zhitia", "01mar.hip"))
	if err != nil {
		return nil, err
	}
	raw, err := hip.DecodeCP1251(b)
	if err != nil {
		return nil, err
	}
	start := strings.Index(raw, `МЦ\СЪ`)
	if start < 0 {
		return nil, fmt.Errorf("01mar.hip: missing heading")
	}
	ps := hip.Parse(raw[start:])
	if len(ps) < 10 || !strings.HasPrefix(hip.PlainString(ps[7].Text()), "статия в четверток") || !strings.HasSuffix(hip.PlainString(ps[9].Text()), "аминь.") {
		return nil, fmt.Errorf("01mar.hip: unexpected reading boundaries")
	}
	var units []corpus.Unit
	for n, part := range [][]hip.Paragraph{ps[2:7], ps[7:10]} {
		var lines []string
		for i, p := range part {
			body := CleanText(p.Text())
			if n == 1 && i == 0 {
				_, body, _ = strings.Cut(body, ". ")
			}
			lines = append(lines, readingParagraphs(body))
		}
		units = append(units, corpus.Unit{ID: fmt.Sprintf("tp.w5_thu.great.life.%d", n+1), Kind: "reading", Book: "triodion", SourceID: "orthlib.mary_egypt", Lang: "cu", Body: strings.Join(lines, "\n"), Meta: map[string]any{"file": "01mar.hip"}})
	}
	return units, nil
}

// The HIP Life prints entire conversations in a single paragraph. Break
// long readings at sentence boundaries so the reader can keep their place.
func readingParagraphs(body string) string {
	var b strings.Builder
	length := 0
	for i, r := range body {
		if r == ' ' && length >= 450 && body[i-1] == '.' {
			b.WriteByte('\n')
			length = 0
			continue
		}
		b.WriteRune(r)
		length++
	}
	return b.String()
}
