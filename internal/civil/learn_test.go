package civil

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"
	"unicode"
)

// Pronouns whose case depends on whom they refer to (Тя, Твой of God).
var pronouns = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`аз мене мне мя мною ты тебе тебя тя тобою тобой твой твоя твое твоего твоему твоим твоих твою твоею твоими
		он она оно его ему им ним него нему нем ея ей нея ней ю ю ея их ими них ним сей сия сие сего сему сим сию сея сей иже яже еже егоже юже емуже имже ихже
		свой своя свое своего своему своим своих свою своею мы нас нам ны вы вас вам вы`) {
		pronouns[w] = true
	}
}

// Learned spellings that are misalignments, not spellings.
var notSpellings = map[string]bool{"колеблемь": true, "сапоги": true, "си": true, "соломони": true, "премудрейший": true, "стеблий": true}

// TestLearnWords writes words.tsv from aligned word pairs (CIVIL_PAIRS:
// "slavonic<TAB>civil<TAB>sentence-initial"); a development aid.
func TestLearnWords(t *testing.T) {
	path := os.Getenv("CIVIL_PAIRS")
	if path == "" {
		t.Skip("CIVIL_PAIRS not set")
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	spell := map[string]map[string]int{}
	total := map[string]int{}
	caps := map[string]int{}
	mid := map[string]int{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		p := strings.Split(sc.Text(), "\t")
		if len(p) != 3 {
			continue
		}
		conv := strings.ToLower(Word(p[0]))
		civ := p[1]
		total[conv]++
		if spell[conv] == nil {
			spell[conv] = map[string]int{}
		}
		spell[conv][strings.ToLower(civ)]++
		if p[2] == "0" {
			mid[conv]++
			if unicode.IsUpper([]rune(civ)[0]) && !isAllUpper(civ) {
				caps[conv]++
			}
		}
	}
	var out []string
	for conv, n := range total {
		best, bn := "", 0
		for w, c := range spell[conv] {
			if c > bn {
				best, bn = w, c
			}
		}
		form := conv
		if best != conv && bn >= 2 && bn*10 >= n*8 && similar(best, conv) && !notSpellings[conv] {
			form = best
		}
		if !pronouns[conv] && mid[conv] >= 3 && caps[conv]*10 >= mid[conv]*9 {
			form = capitalize(form)
		}
		if form != conv {
			out = append(out, conv+"\t"+form)
		}
	}
	sort.Strings(out)
	hdr := "# Civil spellings and capitals the editions of st-sergius.org use where\n" +
		"# the plain conversion differs (names: Иоаким, Захария; Небеси …), learned\n" +
		"# by aligning them with the Slavonic corpus: converted word -> civil form.\n"
	if err := os.WriteFile("words.tsv", []byte(hdr+strings.Join(out, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	fmt.Println(len(out), "words")
}

func isAllUpper(s string) bool {
	for _, r := range s {
		if unicode.IsLower(r) {
			return false
		}
	}
	return true
}

// similar: a spelling of the same word (no glued variants): same length
// within two letters, and sharing half of it as a prefix.
func similar(a, b string) bool {
	ra, rb := []rune(a), []rune(b)
	if d := len(ra) - len(rb); d > 2 || d < -2 {
		return false
	}
	n := 0
	for n < len(ra) && n < len(rb) && ra[n] == rb[n] {
		n++
	}
	return n*2 >= min(len(ra), len(rb))
}
