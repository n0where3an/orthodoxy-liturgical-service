package admin

import (
	"path/filepath"
	"testing"
)

func TestImportPaths(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	o := importOptions{ponomar: "~/projects/Ponomar", englishMD: "~/English texts", root: "var/orthlib", manifest: "../units.yaml", textsDir: "~", germanDir: "~other/books"}
	if err := o.expandHome(); err != nil {
		t.Fatal(err)
	}
	if o.ponomar != filepath.Join(home, "projects/Ponomar") || o.englishMD != filepath.Join(home, "English texts") || o.textsDir != home || o.root != "var/orthlib" || o.manifest != "../units.yaml" || o.germanDir != "~other/books" || o.luther != "" {
		t.Fatalf("unexpected paths: %+v", o)
	}
}
