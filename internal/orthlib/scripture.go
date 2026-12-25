package orthlib

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

// Verse is one verse of the liturgical Apostol or Gospel.
type Verse struct {
	Text string // book wording
	// Incipit: the liturgical beginning of a reading that starts at this
	// verse ("Братие, …", "Во время оно, …"); it replaces the first Replace
	// runes of Text (0: it is put in front).
	Incipit string
	Replace int
}

// Book is a book of the Apostol or Gospel: chapter -> verse -> text.
type Book struct {
	Name     string
	Chapters map[int]map[int]*Verse
	// Zachala: the pericopes marked in the text, in order.
	Zachala []Zachalo
	events  []bookEvent
}

// Zachalo is the start of a pericope (зачало) of the liturgical books.
type Zachalo struct {
	N    int
	Half bool // «от полу»: the second half, marked without a number
	// Start: the first verse; Off: where in it (runes), when the pericope
	// begins in its middle.
	Chapter, Verse, Off int
	// Incipit: the liturgical beginning, and the runes of the verse it
	// replaces.
	Incipit string
	Replace int
	// Labels: what the pericope is read on («суббота е поста», «сие же и
	// преподобным»), plain.
	Labels []string
	event  int // its place among Book.events
}

// Pos is a place in the text of a book: Off runes into a verse.
type Pos struct{ Chapter, Verse, Off int }

// bookEvent is a rubric that bounds a reading: «Конец пятку», «Преступи
// пятку» (leave out from here), «Чти пятку» (go on from here).
type bookEvent struct {
	kind  string // "end", "skip", "resume", "zach"
	label string // plain
	at    Pos
}

// slavonic numeral letters and their values
var numeral = map[rune]int{
	'а': 1, 'в': 2, 'г': 3, 'д': 4, 'є': 5, 'ѕ': 6, 'з': 7, 'и': 8, 'ѳ': 9, 'і': 10,
	'к': 20, 'л': 30, 'м': 40, 'н': 50, 'ѯ': 60, 'ѻ': 70, 'п': 80, 'ч': 90, 'р': 100, 'с': 200, 'т': 300, 'ѵ': 400, 'у': 400,
}

// numeralValue parses a Church Slavonic number written with titlo ("г҃і" = 13).
func numeralValue(tok string) int {
	v, letters, titlo := 0, 0, false
	for _, r := range tok {
		switch {
		case r == '҃':
			titlo = true
		case unicode.Is(unicode.Mn, r):
			return 0
		default:
			n, ok := numeral[r]
			if !ok {
				return 0
			}
			v += n
			letters++
		}
	}
	if !titlo || letters == 0 || letters > 3 {
		return 0
	}
	return v
}

var (
	reZach    = regexp.MustCompile(`зач`)
	reBracket = regexp.MustCompile(`\[([^\]]*)\]`)
)

// ParseBook reads one HIP file of the Apostol or Gospel.
// Book markup that is not the text of the verses:
//   - reBookCue: after a red rubric pointing to another reading ("Ста́ни здѣ̀
//     па́ки четвертку̀ вели́кому, и҆ поймѝ въ лꙋцѣ̀…"), the opening words of
//     that reading in brackets ("[Ꙗ҆ви́сѧ же є҆мꙋ̀ а҆́гг҃лъ съ небесѐ:]");
//   - reBookVariant: a variant reading in braces after the main one
//     ("@дрꙋ́же, творѝ на не́же є҆сѝ прише́лъ@{@дрꙋ́же, на сїе́ ли…@}");
//     when the main reading holds markup of its own (Mt 28:1: «@Въ ве́черъ
//     же*{…}*… сꙋббѡ́тный@{@По ве́чери же сꙋббѡ́тнѣмъ@}»), reBookVariantTail
//     drops the variant alone;
//   - reBookSourced: a variant with its source in brackets, closed otherwise
//     (1 Cor 16:22 «@мара́н а҆ѳа̀@{@гдⷭ҇ь на́шъ прїи́де@ [сѵ́рскїй гла́съ].}.»);
//     where there is no main reading it is a supplement and stays
//     (Mt 3:11 «ст҃ы́мъ@@{@и҆ ѻ҆гне́мъ@[лꙋкѝ г҃, ст. ѕ҃і].}.»).
var (
	reBookCue         = regexp.MustCompile(`%>(\s*)\[[^\]]*:\]`)
	reBookVariant     = regexp.MustCompile(`([@*])([^@*{}%]*)[@*]\{[@*][^{}%]*[@*]\}`)
	reBookSourced     = regexp.MustCompile(`@([^@{}%]*)@\{@([^@{}%]*)@\s*\[[^\]]*\]\.\}`)
	reBookVariantTail = regexp.MustCompile(`@\{@[^{}%@]*@\}`)
)

func ParseBook(path string) (*Book, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	src, err := hip.DecodeCP1251(raw)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	src = reBookCue.ReplaceAllString(src, "%>$1")
	src = reBookSourced.ReplaceAllStringFunc(src, func(m string) string {
		if g := reBookSourced.FindStringSubmatch(m); g[1] != "" {
			return g[1]
		} else {
			return " " + g[2]
		}
	})
	src = reBookVariant.ReplaceAllString(src, "$2")
	src = reBookVariantTail.ReplaceAllString(src, "")
	d := newDoc(path, hip.Parse(src))
	b := &Book{Name: filepath.Base(path), Chapters: map[int]map[int]*Verse{}}
	started := false
	chapter, verse := 0, 0
	var cur *Verse
	var text strings.Builder // text of the current verse
	state := 0               // 0 normal, 1 after a star (label expected), 2 collecting incipit
	var incipit strings.Builder
	replace := 0
	flush := func() {
		if cur != nil {
			cur.Text = CleanText(strings.ReplaceAll(text.String(), "*", ""))
		}
		text.Reset()
	}
	here := func() Pos {
		return Pos{chapter, verse, len([]rune(CleanText(strings.ReplaceAll(text.String(), "*", ""))))}
	}
	// A pericope and «Чти…» begin with the text that comes after them: at a
	// verse's number, or in the middle of the verse.
	var pending []int // of b.events
	repeated := 0     // the verse numbered on because its number was a repeat
	settle := func() {
		for _, i := range pending {
			e := &b.events[i]
			e.at = here()
			if e.kind == "zach" {
				z := &b.Zachala[len(b.Zachala)-1]
				z.Chapter, z.Verse, z.Off = e.at.Chapter, e.at.Verse, e.at.Off
			}
		}
		pending = nil
	}
	write := func(s string) {
		if strings.TrimSpace(s) != "" {
			settle()
		}
		text.WriteString(s)
	}
	// setIncipit: the liturgical beginning just read is of the current verse
	// and of the pericope that begins in it.
	setIncipit := func(incipit string, replace int) {
		inc := CleanText(incipit)
		if len(b.Zachala) > 0 {
			z := &b.Zachala[len(b.Zachala)-1]
			if z.Incipit == "" && (z.Verse == 0 || z.Chapter == chapter && z.Verse == verse) {
				z.Incipit, z.Replace = inc, replace
			}
		}
		if cur != nil && cur.Incipit == "" {
			cur.Incipit, cur.Replace = inc, replace
		}
	}
	addLabel := func(label string) {
		if n := len(b.Zachala); n > 0 && strings.TrimSpace(label) != "" {
			b.Zachala[n-1].Labels = append(b.Zachala[n-1].Labels, strings.TrimSpace(label))
		}
	}
	newVerse := func(n int) {
		flush()
		verse = n
		settle()
		if b.Chapters[chapter] == nil {
			b.Chapters[chapter] = map[int]*Verse{}
		}
		cur = &Verse{}
		b.Chapters[chapter][verse] = cur
	}
	for _, p := range d.Paras {
		p = splitStars(p)
		for j := 0; j < len(p); j++ {
			seg := p[j]
			plain := hip.PlainString(seg.Text)
			if seg.Red {
				trimmed := strings.TrimSpace(seg.Text)
				switch {
				case strings.HasPrefix(plain, "глава"):
					continue
				case reZach.MatchString(plain) && strings.HasPrefix(trimmed, "("):
					if !started {
						started, chapter = true, 1
					}
					z := Zachalo{}
					if w := strings.Fields(strings.Trim(trimmed, "()")); len(w) > 1 {
						z.N = numeralValue(strings.TrimRight(w[1], ").,"))
					}
					if z.N == 0 && len(b.Zachala) > 0 {
						z.N, z.Half = b.Zachala[len(b.Zachala)-1].N, true
					}
					if z.N > 0 {
						z.event = len(b.events)
						b.Zachala = append(b.Zachala, z)
						pending = append(pending, len(b.events))
						b.events = append(b.events, bookEvent{kind: "zach"})
					}
					continue
				case strings.HasPrefix(trimmed, "*"):
					// "*", "**", possibly merged with what follows it in red:
					// "*Понедельник 9 недели: В" (opening star + day label +
					// drop cap of the incipit), "* Б" (closing star + drop cap
					// of the text), "* Сие же и в понедельник…" (a note).
					if !started || cur == nil && state == 0 {
						continue
					}
					rest := strings.TrimLeft(trimmed, "*")
					// An opening star is followed by the day label ("…: В");
					// a closing one ends a collected incipit; any other star
					// is a footnote mark.
					label := ""
					if strings.Contains(rest, ":") {
						label = rest
					} else if j+1 < len(p) && p[j+1].Red && strings.Contains(p[j+1].Text, ":") && !strings.HasPrefix(strings.TrimSpace(p[j+1].Text), "*") {
						label = p[j+1].Text
						j++
					}
					switch {
					case label != "":
						replace = len([]rune(CleanText(strings.ReplaceAll(text.String(), "*", ""))))
						incipit.Reset()
						incipit.WriteString(strings.TrimLeft(label[strings.LastIndex(label, ":")+1:], " "))
						state = 2
						addLabel(hip.PlainString(label[:strings.LastIndex(label, ":")]))
					case state == 2:
						setIncipit(incipit.String(), replace)
						state = 0
						if r := strings.TrimSpace(rest); r != "" && len([]rune(hip.PlainString(r))) <= 2 {
							write(" " + r) // drop cap of the following text
						} else {
							addLabel(hip.PlainString(r))
						}
					}
					continue
				case state == 1 && strings.Contains(seg.Text, ":"):
					// "Понедельник 9 недели: В" — the drop cap starts the incipit.
					incipit.WriteString(strings.TrimLeft(seg.Text[strings.LastIndex(seg.Text, ":")+1:], " "))
					state = 2
					continue
				case len([]rune(strings.TrimSpace(plain))) <= 2 && !strings.ContainsAny(plain, ":.("):
					// a drop cap: part of the text
					if state == 2 {
						incipit.WriteString(seg.Text)
					} else if started {
						write(seg.Text)
					}
					continue
				default:
					if started {
						for _, e := range rubricEvents(plain) {
							e.at = here()
							if e.kind == "resume" {
								pending = append(pending, len(b.events))
							}
							b.events = append(b.events, e)
						}
						if m := reAlso.FindString(plain); m != "" {
							addLabel(m)
						}
					}
					continue // rubrics: "Конец среде.", "Преступи вторнику.", …
				}
			}
			if !started {
				continue
			}
			if state == 2 {
				// The closing star is sometimes printed in black, inside the text.
				k := strings.Index(seg.Text, "*")
				if k < 0 {
					incipit.WriteString(seg.Text)
					continue
				}
				incipit.WriteString(seg.Text[:k])
				setIncipit(incipit.String(), replace)
				state = 0
				seg.Text = strings.TrimLeft(seg.Text[k:], "*")
			}
			// black text: split off verse numbers
			toks := strings.Fields(reBracket.ReplaceAllStringFunc(seg.Text, func(m string) string {
				inner := m[1 : len(m)-1]
				if numeralValue(strings.TrimSpace(inner)) > 0 {
					return " " // section numbers "[л҃з]"
				}
				return inner // editorial insertions "[ѿ]"
			}))
			lead := strings.HasPrefix(seg.Text, " ") || strings.HasPrefix(seg.Text, " ")
			for i, tok := range toks {
				if hip.PlainString(tok) == "сх" { // "сⷯ" = стих
					continue
				}
				if n := numeralValue(tok); n > 0 {
					next := ""
					if i+1 < len(toks) {
						next = toks[i+1]
					}
					// Verse numbering restarting at 1 begins a new chapter.
					if n == 1 && verse > 1 && (next == "" || unicode.IsUpper([]rune(next)[0])) {
						chapter++
						repeated = 0
						newVerse(1)
						continue
					}
					upper := next == "" || unicode.IsUpper([]rune(next)[0])
					if (n == verse+1 || (verse == 0 && n == 1)) && upper {
						newVerse(n)
						continue
					}
					// Misprints: a skipped verse number (its text stays with
					// the previous verse) or a repeated one ("м҃а" for "м҃в").
					if verse > 0 && upper && (n > verse+1 && n <= verse+3 || n == verse) {
						switch {
						case n == verse && repeated == verse:
							// «24, 26, 26, 27»: the number after the repeated
							// one is taken already, so the first was the
							// misprint, and the count is one too far.
							flush()
							cur = nil // its text is written
							b.stepBack(chapter, verse)
							repeated = 0
						case n == verse:
							n = verse + 1
							repeated = n
						}
						newVerse(n)
						continue
					}
				}
				if cur == nil {
					continue
				}
				if text.Len() > 0 && (i > 0 || lead) {
					text.WriteByte(' ')
				}
				write(tok)
			}
			if strings.HasSuffix(seg.Text, " ") {
				text.WriteByte(' ')
			}
		}
		text.WriteByte(' ')
	}
	flush()
	if len(b.Chapters) == 0 {
		return b, fmt.Errorf("%s: no verses parsed", filepath.Base(path))
	}
	b.dropCatchwords()
	return b, nil
}

// dropCatchwords removes from a verse the first words of another pericope that
// a rubric at its end leads to («Преступѝ вели́цѣй сꙋббѡ́тѣ, въ зача́ло с҃ѕ:
// Хрⷭ҇то́съ ны̀ и҆скꙋпѝ:» after 1 Cor 5:8).
func (b *Book) dropCatchwords() {
	for _, e := range b.events {
		if e.kind != "skip" || !strings.Contains(e.label, "зачал") {
			continue
		}
		v := b.Chapters[e.at.Chapter][e.at.Verse]
		if v == nil {
			continue
		}
		if rs := []rune(v.Text); e.at.Off < len(rs) && strings.HasSuffix(v.Text, ":") {
			v.Text = strings.TrimSpace(string(rs[:e.at.Off]))
		}
	}
}

// stepBack renumbers the verses of a chapter up to last one down, to the
// nearest number missing before them («24, 26, 26» → 24, 25, 26). With none
// missing a verse was printed as two («7, 8, 8, 9»): the first number of the
// pair goes, its text to the verse before.
func (b *Book) stepBack(chapter, last int) {
	ch := b.Chapters[chapter]
	hole := last - 1
	for hole > 0 && ch[hole] != nil {
		hole--
	}
	shift := 0 // the runes put before the text of a verse moved
	if hole == 0 {
		hole = last - 2
		prev, two := ch[hole], ch[hole+1]
		shift = len([]rune(prev.Text)) + 1
		two.Text = prev.Text + " " + two.Text
		two.Incipit, two.Replace = prev.Incipit, prev.Replace
	}
	for v := hole; v < last; v++ {
		ch[v] = ch[v+1]
	}
	delete(ch, last)
	move := func(p Pos) Pos {
		if p.Chapter == chapter && p.Verse > hole {
			if p.Verse == hole+1 {
				p.Off += shift
			}
			p.Verse--
		}
		return p
	}
	for i := range b.events {
		b.events[i].at = move(b.events[i].at)
	}
	for i := range b.Zachala {
		z := &b.Zachala[i]
		p := move(Pos{z.Chapter, z.Verse, z.Off})
		z.Chapter, z.Verse, z.Off = p.Chapter, p.Verse, p.Off
	}
}

// VerseRange is a span of verses, possibly across chapters.
type VerseRange struct {
	FromChapter, FromVerse, ToChapter, ToVerse int
	Mid                                        bool // starts in the middle of the first verse ("8b")
	EndMid                                     bool // ends in the middle of the last verse ("23a")
}

var reRefPart = regexp.MustCompile(`^(?:(\d+):)?(\d+)([ab]?)(?:-(?:(\d+):)?(\d+)([ab]?))?$`)

// ParseRef parses "Mt_18:18-22, 19:1-2, 13-15" into the book code and ranges.
func ParseRef(ref string) (string, []VerseRange, error) {
	k := strings.LastIndex(ref, "_")
	if k < 0 {
		return "", nil, fmt.Errorf("bad reference %q", ref)
	}
	book := ref[:k]
	var out []VerseRange
	chapter := 0
	for _, part := range strings.Split(ref[k+1:], ",") {
		part = strings.TrimSpace(part)
		m := reRefPart.FindStringSubmatch(part)
		if m == nil {
			return book, nil, fmt.Errorf("bad reference part %q in %q", part, ref)
		}
		if m[1] != "" {
			chapter, _ = strconv.Atoi(m[1])
		}
		if chapter == 0 {
			return book, nil, fmt.Errorf("no chapter in %q", ref)
		}
		r := VerseRange{FromChapter: chapter, Mid: m[3] == "b"}
		r.FromVerse, _ = strconv.Atoi(m[2])
		r.ToChapter, r.ToVerse, r.EndMid = chapter, r.FromVerse, m[3] == "a" || m[6] == "a"
		if m[5] != "" {
			if m[4] != "" {
				r.ToChapter, _ = strconv.Atoi(m[4])
				chapter = r.ToChapter
			}
			r.ToVerse, _ = strconv.Atoi(m[5])
		}
		out = append(out, r)
	}
	return book, out, nil
}

// Reading assembles the text of the ranges, starting with the liturgical
// incipit when the source marks one at the first verse.
func (b *Book) Reading(ranges []VerseRange) (string, error) {
	return b.reading(b.alignStart(ranges), true)
}

// Continuation: the verses of the ranges as they stand, without the
// liturgical incipit (a later part of a composite reading).
func (b *Book) Continuation(ranges []VerseRange) (string, error) {
	return b.reading(ranges, false)
}

func (b *Book) reading(ranges []VerseRange, incipit bool) (string, error) {
	var parts []string
	for i, r := range ranges {
		for c := r.FromChapter; c <= r.ToChapter; c++ {
			ch := b.Chapters[c]
			if ch == nil {
				return "", fmt.Errorf("%s: no chapter %d", b.Name, c)
			}
			from, to := 1, 1<<30
			if c == r.FromChapter {
				from = r.FromVerse
			}
			if c == r.ToChapter {
				to = r.ToVerse
			}
			for v := from; v <= to; v++ {
				vs := ch[v]
				if vs == nil {
					// An intermediate chapter can also have a verse printed
					// with its predecessor. Keep reading past that gap.
					if to == 1<<30 && ch[v+1] == nil {
						break
					}
					// A verse whose number is missing in the source is printed
					// together with the previous one.
					if v > from && ch[v-1] != nil && (ch[v+1] != nil || v == to) {
						continue
					}
					return "", fmt.Errorf("%s: no verse %d:%d", b.Name, c, v)
				}
				t := vs.Text
				if incipit && i == 0 && c == r.FromChapter && v == r.FromVerse && r.Mid && vs.Incipit == "" {
					// "8b": the Slavonic verse division differs; the reading
					// starts at the next verse, where its incipit is marked.
					if nx := ch[v+1]; nx != nil && nx.Incipit != "" {
						continue
					}
				}
				first := incipit && i == 0 && c == r.FromChapter && (v == r.FromVerse || (r.Mid && v == r.FromVerse+1 && len(parts) == 0))
				if first && vs.Incipit != "" {
					rs := []rune(t)
					rest := ""
					if vs.Replace <= len(rs) {
						rest = strings.TrimSpace(string(rs[vs.Replace:]))
					}
					inc := vs.Incipit
					if strings.HasSuffix(inc, ";") { // «Рече гдсь своим учеником;» (Jn 13:31): a misprint for «:»
						inc = strings.TrimSuffix(inc, ";") + ":"
					}
					t = strings.TrimSpace(inc + " " + rest)
				}
				parts = append(parts, t)
			}
		}
	}
	return CleanText(strings.Join(parts, " ")), nil
}

// alignStart moves a reading whose first verse has no liturgical beginning
// marked to the neighbouring verse that has one: the verse division of the
// Slavonic text sometimes differs by one from the references. The end stays.
func (b *Book) alignStart(ranges []VerseRange) []VerseRange {
	if len(ranges) == 0 || ranges[0].Mid {
		return ranges
	}
	r := ranges[0]
	ch := b.Chapters[r.FromChapter]
	if ch == nil || ch[r.FromVerse] == nil || ch[r.FromVerse].Incipit != "" {
		return ranges
	}
	for _, d := range []int{1, -1} {
		v := ch[r.FromVerse+d]
		if v == nil || v.Incipit == "" {
			continue
		}
		out := append([]VerseRange(nil), ranges...)
		out[0].FromVerse += d
		return out
	}
	return ranges
}

var reStars = regexp.MustCompile(`\*+`)

// splitStars puts every run of stars into a red segment of its own: the
// stars that delimit a liturgical beginning are printed now in red, now in
// black, alone or merged with a drop cap ("И҆*") or a label.
func splitStars(p hip.Paragraph) hip.Paragraph {
	var out hip.Paragraph
	for _, seg := range p {
		locs := reStars.FindAllStringIndex(seg.Text, -1)
		if locs == nil {
			out = append(out, seg)
			continue
		}
		prev := 0
		for _, l := range locs {
			if l[0] > prev {
				s := seg
				s.Text = seg.Text[prev:l[0]]
				out = append(out, s)
			}
			s := seg
			s.Text, s.Red = seg.Text[l[0]:l[1]], true
			out = append(out, s)
			prev = l[1]
		}
		if prev < len(seg.Text) {
			s := seg
			s.Text = seg.Text[prev:]
			out = append(out, s)
		}
	}
	return out
}

var (
	reAlso        = regexp.MustCompile(`сие же и .*`)
	reRubricEvent = regexp.MustCompile(`(конец|преступи|прейди|чти)\s`)
	eventKinds    = map[string]string{"конец": "end", "преступи": "skip", "прейди": "skip", "чти": "resume"}
)

// rubricEvents: «Конец субботе. Чти вторнику:» → end, resume.
func rubricEvents(plain string) []bookEvent {
	var out []bookEvent
	locs := reRubricEvent.FindAllStringSubmatchIndex(plain, -1)
	for i, l := range locs {
		end := len(plain)
		if i+1 < len(locs) {
			end = locs[i+1][0]
		}
		out = append(out, bookEvent{kind: eventKinds[plain[l[2]:l[3]]], label: strings.Trim(plain[l[1]:end], " .:,")})
	}
	return out
}
