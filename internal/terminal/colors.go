package terminal

import "ludwig-go/internal/highlight"

// Colors is how syntax highlighting draws text: by a TextMate theme, whose
// styles the terminal draws with the style numbers Attr gives.
type Colors struct {
	Theme *highlight.Theme

	attr func(highlight.Style) int
}

// Attr returns the style number that draws style, for StyleOn and StyleOff.
func (c *Colors) Attr(style highlight.Style) int {
	return c.attr(style)
}
