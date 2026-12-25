package terminal

import "ludwig-go/internal/highlight"

// Colors is how syntax highlighting draws text: by a TextMate theme, whose
// styles the terminal draws with the style numbers StyleNr gives.
type Colors struct {
	Theme *highlight.Theme

	styleNr func(highlight.Style) int
}

// StyleNr returns the number that selects style, for SetStyle.
func (c *Colors) StyleNr(style highlight.Style) int {
	return c.styleNr(style)
}
