package english

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
)

// The verses of the aposticha are not taken from the Menaion, where their
// order differs, and a rubric before a hymn is not a part of it.
func TestAlignAposticha(t *testing.T) {
	path := filepath.Join(t.TempDir(), "0102.md")
	const md = `At Vespers

At the aposticha, these stichera, in Tone II—

First sticheron of the day, which is sung.

*Stichos:* The waters saw Thee, O God.

*The composition of Andrew of Jerusalem, in Tone II:*

Second sticheron of the day, which is sung.

In Tone III: Third sticheron of the day, which is sung.
`
	if err := os.WriteFile(path, []byte(md), 0o644); err != nil {
		t.Fatal(err)
	}
	unit := func(id, body string, tone int) corpus.Unit {
		return corpus.Unit{ID: "me.01.02.vespers.aposticha." + id, Book: "menaion", Body: body, Tone: tone}
	}
	en, _ := Align([]enService{{month: 1, day: 2, hymns: parseService(path)}}, []corpus.Unit{
		unit("sticheron.1", "Пе́рваѧ стїхи́ра.", 2),
		unit("sticheron.2", "Ви́дѣша тѧ̀ во́ды, бж҃е.", 0), // a verse among the stichera
		unit("sticheron.3", "Втора́ѧ стїхи́ра.", 2),
		unit("sticheron.4", "Тре́тїѧѧ стїхи́ра.", 3),
		unit("verse.1", "Ви́дѣша тѧ̀ во́ды, бж҃е.", 0),
	})
	want := map[string]string{
		"me.01.02.vespers.aposticha.sticheron.1": "First sticheron of the day, which is sung.",
		"me.01.02.vespers.aposticha.sticheron.3": "Second sticheron of the day, which is sung.",
		"me.01.02.vespers.aposticha.sticheron.4": "Third sticheron of the day, which is sung.",
	}
	if len(en) != len(want) {
		t.Errorf("%+v", en)
	}
	for _, u := range en {
		if u.Body != want[u.ID] {
			t.Errorf("%s = %q", u.ID, u.Body)
		}
	}
}
