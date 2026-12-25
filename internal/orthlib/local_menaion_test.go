package orthlib

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const localTestManifest = `
sources:
  - {id: local.test, title: Test, license: unknown}
services:
  - {service: me.09.16m, file: a.hip, source: local.test}
  - {service: me.09.17m, file: absent.hip, source: local.test}
`

func TestImportLocalMenaion(t *testing.T) {
	dir := t.TempDir()
	write := func(name, text string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	// «Тропарь, глас 4:» in CP1251.
	write("a.hip", "%<\xD2\xF0\xEE\xEF\xE0'\xF0\xFC, \xE3\xEB\xE0'\xF1\xFA \xE4~:%>\r\n\r\n%<\xCC%>\xF3'\xF7\xE5\xED\xE8\xF6\xE5 \xF1\xEB\xE0'\xE2\xED\xE0\xFF, \xEC\xEE\xEB\xE8` \xF5\xF0\\\xF1\xF2\xE0` \xEE \xED\xE0'\xF1\xFA \xE2\xF1jь'\xF5\xFA.\r\n")
	src, units, warnings, err := ImportLocalMenaion(write("m.yaml", localTestManifest), dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(src) != 1 || src[0].License != "unknown" {
		t.Errorf("sources %v", src)
	}
	if !hasUnit(units, "me.09.16m.troparion.1") {
		t.Errorf("no troparion: %v", units)
	}
	for _, u := range units {
		if u.SourceID != "local.test" {
			t.Errorf("%s: source %s", u.ID, u.SourceID)
		}
	}
	if len(warnings) != 1 || !strings.HasPrefix(warnings[0], "me.09.17m: no file") {
		t.Errorf("warnings %v", warnings)
	}
	for name, bad := range map[string]string{
		"suffix":  strings.Replace(localTestManifest, "me.09.16m", "me.09.16", 1),
		"twice":   strings.Replace(localTestManifest, "me.09.17m", "me.09.16m", 1),
		"source":  strings.Replace(localTestManifest, "id: local.test", "id: local.other", 1),
		"license": strings.Replace(localTestManifest, ", license: unknown", "", 1),
	} {
		if _, _, _, err := ImportLocalMenaion(write("bad.yaml", bad), dir); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

// The manifest of the project is well formed (the texts may be absent).
func TestLocalMenaionManifest(t *testing.T) {
	if _, _, _, err := ImportLocalMenaion(repoFile("data/menaion/services.yaml"), t.TempDir()); err != nil {
		t.Error(err)
	}
}
