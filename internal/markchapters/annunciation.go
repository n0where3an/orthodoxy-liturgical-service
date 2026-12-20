// Package markchapters indexes March 24–26 in Typikon ch. 48.
package markchapters

import (
	"fmt"
	"slices"
)

// Chapter references inclusive paragraphs of 48_03.hip. Offsets are
// measured on the day in question, including the forefeast and apodosis.
type Chapter struct {
	Day, First, Last int
	Offsets          []int
}

func (c Chapter) ID(i int) string {
	return fmt.Sprintf("ty.03.%02d.mark.%03d", c.Day, i)
}

// A few chapters continue after a page marker without a new heading.
func (c Chapter) Heading(i int) bool {
	return i == c.First && !slices.Contains([]int{175, 191, 226, 239, 244, 266}, i)
}

// Source order. Chapters without offsets are the ordinary order or notes.
var Annunciation = []Chapter{
	{24, 142, 149, nil},
	{24, 151, 152, []int{-29, -22}},
	{24, 153, 154, []int{-28}},
	{24, 155, 156, []int{-27, -20, -13}},
	{24, 157, 158, []int{-25, -23}},
	{24, 159, 160, []int{-24}},
	{24, 161, 162, []int{-19}},
	{24, 163, 164, []int{-17}},
	{24, 166, 167, []int{-21, -14}},
	{24, 168, 169, []int{-15}},
	{24, 170, 171, []int{-8}},
	{25, 172, 173, nil},
	{25, 175, 180, nil},
	{26, 181, 189, nil},
	{26, 191, 191, nil},
	{25, 192, 193, []int{-29, -22}},
	{25, 194, 195, []int{-28}},
	{25, 196, 197, []int{-27, -20, -13}},
	{25, 198, 199, []int{-25}},
	{25, 200, 201, []int{-21, -14}},
	{25, 202, 203, []int{-18}},
	{25, 204, 205, []int{-17}},
	{25, 206, 207, []int{-16}},
	{25, 208, 209, []int{-15}},
	{25, 210, 211, []int{-8}},
	{25, 212, 213, []int{-7}},
	{25, 215, 218, []int{-6}},
	{25, 219, 220, []int{-5}},
	{25, 221, 222, []int{-4}},
	{25, 223, 224, []int{-3}},
	{25, 226, 228, []int{-3}},
	{25, 229, 230, []int{-2}},
	{25, 231, 234, []int{-1}},
	{25, 235, 237, []int{0}},
	{25, 239, 240, []int{0}},
	{25, 241, 242, []int{1, 2, 3}},
	{25, 243, 244, nil},
	{25, 246, 247, []int{-8, -7, -6, -5, -4, -3, -2, -1}},
	{26, 248, 248, nil},
	{26, 249, 250, []int{-29, -22}},
	{26, 251, 252, []int{-28}},
	{26, 253, 254, []int{-28}}, // church dedicated to the Archangel
	{26, 255, 256, []int{-21, -14}},
	{26, 257, 258, []int{-27, -20, -13}},
	{26, 259, 260, []int{-25}},
	{26, 261, 262, []int{-17}},
	{26, 263, 264, []int{-15}},
	{26, 266, 266, []int{-8, -7, -6, -5, -4, -3, -2, -1, 0, 1, 2, 3, 4}},
}

// Select keeps the common weekday order when a special chapter only
// describes a transfer. In Holy and Bright Weeks the eve is described
// in the chapter for the following feast, with no separate forefeast.
func Select(day, offset int) []Chapter {
	if day == 24 && offset >= -7 {
		day, offset = 25, offset+1
	}
	var ordinary, specific []Chapter
	for _, c := range Annunciation {
		if c.Day != day {
			continue
		}
		if slices.Contains(c.Offsets, offset) {
			specific = append(specific, c)
		}
		if c.Offsets == nil && c.First < 192 {
			ordinary = append(ordinary, c)
		}
	}
	if len(specific) == 0 {
		return ordinary
	}
	if day == 25 && slices.Contains([]int{-27, -25, -20, -18, -17, -16, -13}, offset) {
		return append(ordinary, specific...)
	}
	return specific
}
