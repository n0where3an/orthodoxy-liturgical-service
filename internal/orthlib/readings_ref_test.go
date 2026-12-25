package orthlib

import (
	"reflect"
	"testing"
)

// The Gospel of the feasts of the Theotokos is of two parts: both must be in
// the reference, by which the translations are put together.
func TestFormatRef(t *testing.T) {
	ranges := []VerseRange{{FromChapter: 10, FromVerse: 38, ToChapter: 10, ToVerse: 42}, {FromChapter: 11, FromVerse: 27, ToChapter: 11, ToVerse: 28}}
	ref := formatRef("Lk", ranges)
	if ref != "Lk_10:38-10:42, 11:27-11:28" {
		t.Errorf("got %q", ref)
	}
	code, got, err := ParseRef(ref)
	if err != nil || code != "Lk" || !reflect.DeepEqual(got, ranges) {
		t.Errorf("got %s %+v, %v", code, got, err)
	}
}
