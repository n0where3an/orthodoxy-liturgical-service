package english

import (
	"bufio"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/bible"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
)

// BrentonSource describes the English Septuagint.
var BrentonSource = corpus.Source{
	ID: "en.brenton", Title: "The Septuagint Version of the Old Testament (tr. Sir L. C. L. Brenton)",
	Edition: "1851, as Ponomar has it (languages/en/bible/brenton)", License: "public-domain",
	Note: "The readings of the Old Testament: the Slavonic Bible follows the Septuagint, the King James Version the Hebrew.",
}

// secondRun: a chapter of the copy whose verses begin anew (Daniel 3 with the
// Song of the Three Children, Proverbs 31 with the virtuous woman) has its
// second run as chapter 100 + its number, its third as 200 + it.
const secondRun = 100

var (
	reBrentonVerse = regexp.MustCompile(`^\s*(?:\d+:)?(\d+(?:\s+\d+)*)[a-z]?\s*\|(.*)$`)
	reBrentonTag   = regexp.MustCompile(`<[^>]*>`)
	reBrentonPause = regexp.MustCompile(`\s*Pause\.`) // «Selah»
	reBrentonTail  = regexp.MustCompile(`\s*(?:Back top .*|Song of the Three Children|Chapter \d+|(?:[.;:,?!”’—]) ?\d+)$`)
	reSpaces       = regexp.MustCompile(`\s+`)
	reSpaceMark    = regexp.MustCompile(`\s+([,;:.?!])`)
)

// LoadBrenton reads the Septuagint of Ponomar's directory
// (languages/en/bible/brenton), by the names of its files («Gen»,
// «III_Kings»). The numbers are the copy's (see secondRun); of the verses that
// it joins («1 2| …») the first has the text and the others are empty.
func LoadBrenton(dir string) (bible.Bible, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.text"))
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("%s: no books", dir)
	}
	b := bible.Bible{}
	for _, f := range files {
		if b[strings.TrimSuffix(filepath.Base(f), ".text")], err = loadBrentonBook(f); err != nil {
			return nil, err
		}
	}
	return b, nil
}

func loadBrentonBook(file string) (map[int]map[int]string, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	out := map[int]map[int]string{1: {}} // Isaiah has no line for chapter 1
	chapter, last := 1, 0
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		line := strings.TrimPrefix(sc.Text(), "\ufeff")
		if n, ok := strings.CutPrefix(line, "#"); ok {
			if chapter, err = strconv.Atoi(strings.TrimSpace(n)); err != nil {
				return nil, fmt.Errorf("%s: chapter %q", file, line)
			}
			out[chapter], last = map[int]string{}, 0
			continue
		}
		m := reBrentonVerse.FindStringSubmatch(strings.ReplaceAll(html.UnescapeString(line), "\u00a0", " "))
		if m == nil {
			continue // «| », «Samae, Jessibath, …»: no verse of the readings
		}
		text := cleanBrenton(m[2])
		if text == "" {
			continue
		}
		for i, n := range strings.Fields(m[1]) {
			v, _ := strconv.Atoi(n)
			if v <= last {
				chapter += secondRun
				out[chapter] = map[int]string{}
			}
			if last = v; i > 0 {
				text = ""
			}
			out[chapter][v] = text
		}
	}
	return out, sc.Err()
}

// cleanBrenton: a verse without the tags of the added words, the brackets of
// doubtful ones, and the web page's leavings at the end of a chapter.
func cleanBrenton(s string) string {
	s = reBrentonPause.ReplaceAllString(reBrentonTag.ReplaceAllString(s, ""), "")
	s = strings.NewReplacer("[", "", "]", "").Replace(s)
	s = strings.TrimSpace(reSpaces.ReplaceAllString(s, " "))
	s = reBrentonTail.ReplaceAllStringFunc(s, func(t string) string {
		if strings.ContainsAny(t[:1], ".;:,?!") {
			return t[:1]
		}
		return ""
	})
	return reSpaceMark.ReplaceAllString(s, "$1")
}
