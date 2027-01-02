package window

import (
	"image/color"

	"ludwig-go/internal/highlight"
	"ludwig-go/internal/terminal"
)

// The colours for a theme that leaves them to the terminal.
var (
	defaultFG = color.RGBA{0xe5, 0xe5, 0xe5, 0xff}
	defaultBG = color.RGBA{0x00, 0x00, 0x00, 0xff}
)

func exact(c highlight.Color, def color.RGBA) color.RGBA {
	if r, g, b, ok := c.Exact(); ok {
		return color.RGBA{r, g, b, 0xff}
	}
	return def
}

// look is how a cell is drawn.
type look struct {
	fg, bg                  color.RGBA
	bold, italic, underline bool
}

func lookOf(view *terminal.GridView, cell terminal.GridCell) look {
	style := view.Styles[cell.Style]
	l := look{
		fg:        exact(style.FG, defaultFG),
		bg:        exact(style.BG, defaultBG),
		bold:      cell.Bold || style.Bold,
		italic:    cell.Italic || style.Italic,
		underline: cell.Underline || style.Underline,
	}
	if cell.Dim {
		l.fg = halfway(l.fg, l.bg)
	}
	if cell.Reverse {
		l.fg, l.bg = l.bg, l.fg
	}
	return l
}

// underCursor returns how a cell that would be drawn as l is drawn with the
// cursor on it: on a block of the cursor's colour, or of the text's own if
// the theme gives none.
func underCursor(view *terminal.GridView, l look) look {
	l.fg, l.bg = l.bg, exact(view.CursorColor, l.fg)
	return l
}

func halfway(a, b color.RGBA) color.RGBA {
	mix := func(a, b uint8) uint8 { return uint8((int(a) + int(b)) / 2) }
	return color.RGBA{mix(a.R, b.R), mix(a.G, b.G), mix(a.B, b.B), 0xff}
}

// cursorCells returns the first of the cells the cursor covers, and how many
// it covers. Past the right edge it is shown on the last column, as
// terminals show it, and on either half of a wide character it covers both.
func cursorCells(view *terminal.GridView) (x, n int) {
	row := view.Cells[view.CursorY]
	x = min(view.CursorX, len(row)-1)
	if row[x].Width == 0 {
		x--
	}
	return x, row[x].Width
}
