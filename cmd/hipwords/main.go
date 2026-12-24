// Command hipwords lists the words of .hip files (or of directories of them)
// as "HIP<TAB>civil script", one a line, with a blank line after each
// paragraph. scripts/civil2hip.py learns the spelling of the books from it.
package main

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/civil"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

var (
	reForeign = regexp.MustCompile(`(?s)<::(рус|лат|греч|англ)>.*?(<::слав>|$)`)
	reComment = regexp.MustCompile(`(?s)%\{[^}]*\}`)
	rePara    = regexp.MustCompile(`\n\s*\n`)
	marks     = strings.NewReplacer("%<", "", "%>", "", "<::слав>", "", "{", "", "}", "")
)

const punct = ".,:;!?()[]*-"

func main() {
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	for _, root := range os.Args[1:] {
		err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.EqualFold(filepath.Ext(p), ".hip") {
				return nil
			}
			return dump(w, p)
		})
		if err != nil {
			w.Flush()
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
}

func dump(w *bufio.Writer, path string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	s, err := hip.DecodeCP1251(b)
	if err != nil {
		return err
	}
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = marks.Replace(reComment.ReplaceAllString(reForeign.ReplaceAllString(s, ""), ""))
	for _, para := range rePara.Split(s, -1) {
		for _, t := range strings.Fields(para) {
			t = strings.Trim(t, punct)
			if c := civilWord(t); c != "" {
				fmt.Fprintf(w, "%s\t%s\n", t, c)
			}
		}
		fmt.Fprintln(w)
	}
	return nil
}

// civilWord is "" for a token the parser cannot read (a stray «<»).
func civilWord(t string) (c string) {
	defer func() {
		if recover() != nil {
			c = ""
		}
	}()
	return strings.ToLower(civil.Word(hip.ToUnicode(t)))
}
