package civil

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"testing"
)

// TestDumpTitla prints the civil form of each word of CIVIL_WORDS (a
// "count<TAB>word" list); a development aid, skipped without the variable.
func TestDumpTitla(t *testing.T) {
	path := os.Getenv("CIVIL_WORDS")
	if path == "" {
		t.Skip("CIVIL_WORDS not set")
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		n, w, _ := strings.Cut(sc.Text(), "\t")
		src := "stems"
		if _, ok := words[key(w)]; ok {
			src = "dict"
		}
		fmt.Printf("%s\t%s\t%s\t%s\n", n, w, Word(w), src)
	}
}
