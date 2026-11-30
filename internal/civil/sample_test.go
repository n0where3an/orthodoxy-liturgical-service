package civil

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestDumpTexts(t *testing.T) {
	path := os.Getenv("CIVIL_TEXTS")
	if path == "" {
		t.Skip("CIVIL_TEXTS not set")
	}
	f, _ := os.Open(path)
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		id, body, _ := strings.Cut(sc.Text(), "\t")
		fmt.Printf("== %s\n%s\n", id, Text(strings.ReplaceAll(body, `\n`, "\n")))
	}
}

// TestDumpUnstressed lists the polysyllables of CIVIL_TEXTS that come out
// without stress, with their counts and the Slavonic word.
func TestDumpUnstressed(t *testing.T) {
	path := os.Getenv("CIVIL_TEXTS")
	if path == "" {
		t.Skip("CIVIL_TEXTS not set")
	}
	f, _ := os.Open(path)
	defer f.Close()
	count := map[string]int{}
	example := map[string]string{}
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<22)
	for sc.Scan() {
		_, body, _ := strings.Cut(sc.Text(), "\t")
		rs := []rune(body)
		for i := 0; i < len(rs); {
			if !isWordRune(rs[i]) {
				i++
				continue
			}
			j := i
			for j < len(rs) && isWordRune(rs[j]) {
				j++
			}
			cs := string(rs[i:j])
			w := Word(cs)
			i = j
			if vowelCount(w) > 1 && stressIndex(w) == 0 {
				k := strings.ToLower(w)
				count[k]++
				example[k] = cs
			}
		}
	}
	for k, n := range count {
		fmt.Printf("%d\t%s\t%s\n", n, k, example[k])
	}
}
