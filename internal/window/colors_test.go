package window

import (
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"

	"ludwig-go/internal/highlight"
	"ludwig-go/internal/terminal"
)

func TestLooks(t *testing.T) {
	rgb := func(r, g, b int) highlight.Color { return highlight.Color{Index: -1, RGB: true, R: r, G: g, B: b} }
	view := &terminal.GridView{
		Styles: []highlight.Style{
			{FG: rgb(200, 100, 50), BG: rgb(0, 0, 10)},
			{FG: highlight.DefaultColor, BG: highlight.DefaultColor, Bold: true, Italic: true, Underline: true},
			{FG: highlight.Color{Index: 1}, BG: highlight.DefaultColor},
		},
		CursorColor: rgb(9, 8, 7),
	}
	fg, bg := color.RGBA{200, 100, 50, 255}, color.RGBA{0, 0, 10, 255}
	for _, tc := range []struct {
		name string
		cell terminal.GridCell
		want look
	}{
		{"TheThemesColours", terminal.GridCell{}, look{fg: fg, bg: bg}},
		{"Bold", terminal.GridCell{Bold: true}, look{fg: fg, bg: bg, bold: true}},
		{"Reverse", terminal.GridCell{Reverse: true}, look{fg: bg, bg: fg}},
		{"Dim", terminal.GridCell{Dim: true}, look{fg: color.RGBA{100, 50, 30, 255}, bg: bg}},
		{"DefaultColours", terminal.GridCell{Style: 1}, look{defaultFG, defaultBG, true, true, true}},
		{"APaletteColour", terminal.GridCell{Style: 2}, look{fg: color.RGBA{205, 0, 0, 255}, bg: defaultBG}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, lookOf(view, tc.cell))
		})
	}

	plain := lookOf(view, terminal.GridCell{})
	assert.Equal(t, look{fg: bg, bg: color.RGBA{9, 8, 7, 255}}, underCursor(view, plain))
	view.CursorColor = highlight.DefaultColor
	assert.Equal(t, look{fg: bg, bg: fg}, underCursor(view, plain), "a theme without a cursor colour reverses the cell")
}

func TestCursorCells(t *testing.T) {
	view := &terminal.GridView{Cells: [][]terminal.GridCell{
		{{Text: "a", Width: 1}, {Text: "字", Width: 2}, {}, {Text: "b", Width: 1}},
		{{Text: "a", Width: 1}, {Text: "b", Width: 1}, {Text: "字", Width: 2}, {}},
	}}
	for _, tc := range []struct{ x, y, wantX, wantN int }{
		{0, 0, 0, 1},
		{1, 0, 1, 2},
		{2, 0, 1, 2},
		{4, 0, 3, 1},
		{4, 1, 2, 2},
	} {
		view.CursorX, view.CursorY = tc.x, tc.y
		x, n := cursorCells(view)
		assert.Equal(t, []int{tc.wantX, tc.wantN}, []int{x, n}, "cursor at %d,%d", tc.x, tc.y)
	}
}
