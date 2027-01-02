// Colours from the theme for text that is not source code.

package ludwig

import (
	"math"

	"ludwig-go/internal/highlight"
)

// minContrast is the least contrast with the background for readableStyle. Many
// themes draw comments with half of it, which is too faint for a column of
// figures. It is what WCAG asks of text at level AA. Some themes draw plain text
// with less, so minContrastShare of plain text's is enough, or every colour
// would become that of plain text.
const (
	minContrast      = 4.5
	minContrastShare = 0.75
)

// themeColor returns the colour the theme gives the first of scopes that it
// does not draw as plain text, or otherwise if there is none.
func themeColor(otherwise highlight.Color, scopes ...string) highlight.Color {
	for _, scope := range scopes {
		if fg := syntaxTheme.Push(nil, scope).Style().FG; fg != syntaxTheme.DefaultStyle().FG {
			return fg
		}
	}
	return otherwise
}

// themeRed returns the colour the theme draws errors in, or red if it has none.
func themeRed() highlight.Color {
	red := highlight.Color{Index: 1}
	if syntaxTheme.DefaultStyle().BG.RGB {
		red = highlight.Color{Index: -1, RGB: true, R: 0xe0, G: 0x40, B: 0x40}
	}
	return themeColor(red, "invalid.illegal")
}

// readableStyle returns the terminal style for text in color on the theme's
// background, with color made more like that of plain text if it is too faint,
// and bold, italic or underlined as in shape.
func readableStyle(color highlight.Color, shape highlight.Style) int {
	style := shape
	plain := syntaxTheme.DefaultStyle().FG
	style.FG, style.BG = color, syntaxTheme.DefaultStyle().BG
	if color.RGB && plain.RGB && style.BG.RGB {
		enough := min(minContrast, minContrastShare*contrast(plain, style.BG))
		for part := 0.9; part > 0 && contrast(style.FG, style.BG) < enough; part -= 0.1 {
			style.FG = mixColors(color, plain, part)
		}
	}
	return syntaxStyleNr(style)
}

// contrast returns the contrast ratio of two colours as WCAG defines it, from
// 1 to 21.
func contrast(a, b highlight.Color) float64 {
	x, y := luminance(a), luminance(b)
	return (max(x, y) + 0.05) / (min(x, y) + 0.05)
}

func luminance(c highlight.Color) float64 {
	linear := func(level int) float64 {
		v := float64(level) / 255
		if v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	return 0.2126*linear(c.R) + 0.7152*linear(c.G) + 0.0722*linear(c.B)
}
