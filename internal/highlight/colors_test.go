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

func TestExactColor(t *testing.T) {
	for _, tc := range []struct {
		color   Color
		r, g, b uint8
		ok      bool
	}{
		{rgb(1, 2, 255), 1, 2, 255, true},
		{Color{Index: 1}, 205, 0, 0, true},
		{Color{Index: 231}, 255, 255, 255, true},
		{DefaultColor, 0, 0, 0, false},
	} {
		if r, g, b, ok := tc.color.Exact(); r != tc.r || g != tc.g || b != tc.b || ok != tc.ok {
			t.Errorf("%+v is %d %d %d %v", tc.color, r, g, b, ok)
		}
	}
}
