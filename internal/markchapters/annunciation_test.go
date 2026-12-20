package markchapters

import (
	"slices"
	"testing"
)

func TestAnnunciationChapters(t *testing.T) {
	// Only standalone page numbers are skipped.
	var got []int
	for _, c := range Annunciation {
		for i := c.First; i <= c.Last; i++ {
			got = append(got, i)
		}
	}
	var want []int
	for i := 142; i <= 266; i++ {
		if !slices.Contains([]int{150, 165, 174, 190, 214, 225, 238, 245, 265}, i) {
			want = append(want, i)
		}
	}
	if !slices.Equal(got, want) {
		t.Fatalf("chapter order or coverage: %v", got)
	}
	for _, tc := range []struct {
		day, offset int
		first       []int
	}{
		{24, -19, []int{161}}, {24, -8, []int{170}}, {25, -31, []int{172, 175}},
		{25, -25, []int{172, 175, 198}}, {25, -18, []int{172, 175, 202}},
		{25, -17, []int{172, 175, 204}}, {25, -15, []int{208}},
		{25, -8, []int{210, 246}}, {25, -7, []int{212, 246}},
		{25, -6, []int{215, 246}}, {25, -5, []int{219, 246}},
		{25, -4, []int{221, 246}}, {25, -3, []int{223, 226, 246}},
		{25, -2, []int{229, 246}}, {25, -1, []int{231, 246}},
		{25, 0, []int{235, 239}}, {25, 1, []int{241}}, {25, 3, []int{241}},
		{26, -28, []int{251, 253}}, {26, -25, []int{259}}, {26, -9, []int{181, 191}},
		{26, -8, []int{266}}, {26, 4, []int{266}},
	} {
		var first []int
		for _, c := range Select(tc.day, tc.offset) {
			first = append(first, c.First)
		}
		if !slices.Equal(first, tc.first) {
			t.Errorf("March %d, offset %d: got %v, want %v", tc.day, tc.offset, first, tc.first)
		}
	}
}
