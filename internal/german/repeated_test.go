package german

import (
	"reflect"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
)

func TestRepeatedUnits(t *testing.T) {
	const body = "Сла́ва въ вы́шнихъ Богу."
	units := []corpus.Unit{
		{ID: "original", Body: body},
		{ID: "copy", Body: "Слава въ вышнихъ Богу!"},
		{ID: "short", Body: "Слава вышнихъ Богу"},
		{ID: "ellipsis", Body: body + "…"},
		{ID: "marker", Body: body, Kind: "marker"},
		{ID: "other", Body: "Воскресение Твое Христе Спасе"},
		{ID: "another", Body: "Воскресение Твое Христе Спасе"},
	}
	de := []corpus.Unit{{ID: "original", Lang: "de", SourceID: "book", Body: "Ehre sei Gott in den Höhen!"}, {ID: "other", Lang: "de", SourceID: "book", Body: "Deine Auferstehung, o Christos, Erlöser!"}}
	want := []corpus.Unit{de[0], de[1]}
	want[0].ID = "copy"
	want[1].ID = "another"
	got := RepeatedUnits(units, de)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v", got)
	}
	if again := RepeatedUnits(units, append(de, got...)); len(again) != 0 {
		t.Errorf("repeated import: %+v", again)
	}
	units = append(units, corpus.Unit{ID: "variant", Body: body})
	de = append(de, corpus.Unit{ID: "variant", Lang: "de", SourceID: "second book", Body: "Ehre sei Gott in der Höhe!"})
	if got := RepeatedUnits(units, de); !reflect.DeepEqual(got, want[1:]) {
		t.Errorf("ambiguous text reused: %+v", got)
	}
}

// The hours' translation is no rival of the other books' one, and is copied
// where they have none.
func TestRepeatedUnitsHours(t *testing.T) {
	units := []corpus.Unit{
		{ID: "menaion", Body: "Дѣва днесь превѣчное слово"},
		{ID: "hours", Body: "Дѣва днесь превѣчное слово"},
		{ID: "copy", Body: "Дѣва днесь превѣчное слово"},
		{ID: "hours2", Body: "Насъ ради распятаго пріидите"},
		{ID: "copy2", Body: "Насъ ради распятаго пріидите"},
	}
	de := []corpus.Unit{
		{ID: "menaion", Lang: "de", SourceID: "book", Body: "Die Jungfrau naht heut"},
		{ID: "hours", Lang: "de", SourceID: GottesdienstSource.ID, Body: "Die Jungfrau kommt heute"},
		{ID: "hours2", Lang: "de", SourceID: GottesdienstSource.ID, Body: "Den um unseretwillen Gekreuzigten"},
	}
	got := RepeatedUnits(units, de)
	want := []corpus.Unit{de[0], de[2]}
	want[0].ID, want[1].ID = "copy", "copy2"
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v", got)
	}
}
