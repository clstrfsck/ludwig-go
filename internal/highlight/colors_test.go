package highlight

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func rgb(r, g, b int) Color { return Color{Index: -1, RGB: true, R: r, G: g, B: b} }

func TestTerminalColor(t *testing.T) {
	tests := []struct {
		c      Color
		colors int
		want   int
	}{
		{DefaultColor, 256, -1},
		{Color{Index: 0}, 256, 0},
		{Color{Index: 0}, 8, 0},
		{Color{Index: 3}, 8, 3},
		{Color{Index: 9}, 16, 9},
		{Color{Index: 9}, 8, 1},
		{Color{Index: 196}, 8, 1},
		{rgb(0x1e, 0x1e, 0x2e), 256, 234},
		{rgb(0xff, 0x00, 0x00), 256, 196},
		{rgb(0x2e, 0x34, 0x40), 256, 236},
		{rgb(0x9d, 0xcd, 0x38), 256, 113},
		{rgb(0xe0, 0xe0, 0xe0), 8, 7},
		{rgb(0x10, 0x10, 0x10), 8, 0},
	}
	for _, tc := range tests {
		assert.Equal(t, tc.want, TerminalColor(tc.c, tc.colors), "%+v on %d colours", tc.c, tc.colors)
	}
}

func TestStylesBeyondTheLastPairUsePairZero(t *testing.T) {
	var initialised []int
	a := &styleAllocator{
		colors:   256,
		maxPairs: 4,
		initPair: func(pair, _, _ int) bool { initialised = append(initialised, pair); return true },
		pairs:    map[colorPair]int{},
	}
	var got []int
	for fg := range 5 {
		got = append(got, a.pair(Style{FG: Color{Index: fg}, BG: DefaultColor}))
	}
	assert.Equal(t, []int{1, 2, 3, 0, 0}, got)
	assert.Equal(t, []int{1, 2, 3}, initialised)
	assert.Equal(t, 2, a.pair(Style{FG: Color{Index: 1}, BG: DefaultColor}), "a pair is reused")
}

func TestStylesWhosePairCannotBeInitialisedUsePairZero(t *testing.T) {
	a := &styleAllocator{
		colors:   256,
		maxPairs: 256,
		initPair: func(int, int, int) bool { return false },
		pairs:    map[colorPair]int{},
	}
	assert.Equal(t, 0, a.pair(Style{FG: Color{Index: 1}, BG: DefaultColor}))
}
