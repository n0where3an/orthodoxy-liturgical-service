package orthlib

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

// ImportRussianSaints reads ned2.hip, which contains several orders. §§416–417 and 1251–1266 specify
// which hymns to use on the second Sunday after Pentecost.
func ImportRussianSaints(root string) ([]corpus.Unit, error) {
	d, err := LoadDoc(filepath.Join(monthDirIn(root, 6), "ned2.hip"))
	if err != nil {
		return nil, err
	}
	if len(d.Paras) < 1267 {
		return nil, fmt.Errorf("ned2.hip: incomplete service")
	}
	var out []corpus.Unit
	body := func(i int) string { return CleanText(pageRef.ReplaceAllString(d.Paras[i].Text(), "")) }
	emit := func(k, kind string, i, tone int, s string) {
		out = append(out, corpus.Unit{ID: "me.russian_saints." + k, Book: "menaion", SourceID: "orthlib.mineya", Lang: "cu", Kind: kind, Tone: tone, Body: s, Meta: map[string]any{"file": "ned2.hip", "paragraph": i}})
	}
	put := func(k, kind string, i, tone int) { emit(k, kind, i, tone, body(i)) }
	group := func(k, kind string, tone int, pp ...int) {
		for j, i := range pp {
			put(fmt.Sprintf("%s.%d", k, j+1), kind, i, tone)
		}
	}
	put("title", "title", 1, 0)
	for j, i := range []int{125, 126, 127, 129, 130, 131} {
		tone := 3
		if j >= 3 {
			tone = 8
		}
		put(fmt.Sprintf("lic.%d", j+1), "sticheron", i, tone)
	}
	put("lic.glory", "sticheron", 134, 1)
	for j := 0; j < 3; j++ {
		k := fmt.Sprintf("reading.%d", j+1)
		put(k+".title", "title", 137+2*j, 0)
		put(k, "reading", 138+2*j, 0)
	}
	put("litiya", "sticheron", 145, 8)
	put("litiya.now", "theotokion", 164, 8)
	put("eve.glory", "sticheron", 174, 2)
	put("eve.now", "theotokion", 176, 2)
	put("troparion", "troparion", 181, 8)
	put("second", "troparion", 185, 4)
	put("now", "theotokion", 187, 4)
	group("magnification", "magnification", 0, 206, 208, 210)
	// Split the two choirs' verses and expand the abbreviated refrain in YAML.
	ps := body(212)
	plain, pos := hip.Plain(ps)
	marks := regexp.MustCompile(`(?:^| )[ав](?: лик:|\.) `).FindAllStringIndex(plain, -1)
	if len(marks) != 24 {
		return nil, fmt.Errorf("ned2.hip: %d selected psalm verses", len(marks))
	}
	for j, m := range marks {
		end := len(plain)
		if j+1 < len(marks) {
			end = marks[j+1][0]
		}
		if n := strings.Index(plain[m[1]:end], " ублажаем вас:"); n >= 0 {
			end = m[1] + n
		}
		emit(fmt.Sprintf("psalm.%d", j+1), "verse", 212, 0, uni(ps, pos, plain, m[1], end))
	}
	for j, i := range []int{191, 193, 197, 199, 215, 217, 219, 252, 254} {
		put(fmt.Sprintf("sedalen.%d", j+1), "sedalen", i, []int{2, 3, 1, 1, 5, 3, 4, 6, 4}[j])
	}
	for _, ode := range []struct{ n, start int }{{1, 229}, {3, 241}, {4, 257}, {5, 268}, {6, 279}, {7, 295}, {8, 306}, {9, 317}} {
		o, start := ode.n, ode.start
		for j := 0; j < 8; j++ {
			i := start + j
			if j == 7 {
				i++
			}
			if o == 9 && j >= 6 {
				i++
			}
			put(fmt.Sprintf("ode.%d.troparion.%d", o, j+1), "troparion", i, 8)
		}
	}
	put("kontakion", "kontakion", 290, 3)
	put("ikos", "ikos", 292, 3)
	put("light", "exapostilarion", 329, 0)
	put("light.now", "theotokion", 331, 0)
	group("praise", "sticheron", 5, 334, 335, 336)
	put("praise.4", "sticheron", 338, 4)
	group("verse", "verse", 0, 17, 19)
	group("beatitude", "troparion", 8, 392, 394, 396, 398)
	lit := body(1262)
	plain, pos = hip.Plain(lit)
	for _, x := range []struct {
		k, kind, left, right string
		tone                 int
	}{
		{"prok", "prokeimenon", "прокимен стых, глас д:", "стих:", 4},
		{"alleluia.1", "verse", "и стых, глас стих:", "стих в:", 0},
		{"alleluia.2", "verse", "ушима нашима услышахом, и отцы наши возвестиша нам. стих в:", "еиглие", 0},
		{"kinonik", "kinonik", "хвалите его в вышних. и стых:", "", 0},
	} {
		a, _, ok := strings.Cut(plain, x.left)
		start := len(a) + len(x.left)
		if !ok {
			return nil, fmt.Errorf("ned2.hip: missing %s", x.k)
		}
		end, _, ok := strings.Cut(plain[start:], x.right)
		if x.right == "" {
			end = plain[start:]
		} else if !ok {
			return nil, fmt.Errorf("ned2.hip: missing end of %s", x.k)
		}
		emit(x.k, x.kind, 1262, x.tone, uni(lit, pos, plain, start, start+len(end)))
	}
	put("ambo.now", "theotokion", 402, 3)
	put("prayer", "prayer", 117, 0)
	put("petition", "petition", 1265, 0)
	group("end", "verse", 0, 408, 409, 410, 411)
	for j, tone := range []int{1, 1, 2, 3, 4, 4, 5, 6, 6, 6, 7, 8, 8, 8} {
		put(fmt.Sprintf("veneration.%d", j+1), "sticheron", 345+2*j, tone)
	}
	put("veneration.now", "theotokion", 374, 8)
	return out, nil
}
