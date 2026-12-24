package terminal

import (
	"ludwig-go/internal/highlight"
	nc "ludwig-go/internal/ncurses"
)

// ncursesColors sets up ncurses' colours for the theme name, or the default
// theme if name is empty, and paints the screen with the theme's default
// background. It returns nil if the terminal cannot show enough colours.
func ncursesColors(name string) (*Colors, error) {
	if !nc.HasColors() {
		return nil, nil
	}
	nc.StartColor()
	colors := nc.Colors()
	if colors < 8 {
		return nil, nil
	}
	nc.UseDefaultColors()
	styles := &pairAllocator{
		colors:   colors,
		maxPairs: min(nc.ColorPairs(), nc.AttrPairs()),
		initPair: nc.InitPair,
		pairs:    map[colorPair]int{},
	}

	theme, err := highlight.ChooseTheme(name, colors)
	if theme == nil {
		return nil, err
	}
	if pair := styles.pair(theme.DefaultStyle()); pair != 0 {
		nc.BkColor(pair)
	}
	return &Colors{Theme: theme, attr: styles.attr}, err
}

type colorPair struct{ fg, bg int }

// pairAllocator turns styles into ncurses attribute values, setting up a
// colour pair for each different pair of terminal colours as it first
// meets them. When the terminal has no pairs left, or none that an
// attribute value can hold, pair 0 is used.
type pairAllocator struct {
	colors   int
	maxPairs int
	initPair func(pair, fg, bg int) bool
	pairs    map[colorPair]int
	next     int
}

func (a *pairAllocator) pair(style highlight.Style) int {
	cp := colorPair{highlight.TerminalColor(style.FG, a.colors), highlight.TerminalColor(style.BG, a.colors)}
	pair, ok := a.pairs[cp]
	if !ok {
		a.next++
		pair = a.next
		if pair >= a.maxPairs || !a.initPair(pair, cp.fg, cp.bg) {
			pair = 0
		}
		a.pairs[cp] = pair
	}
	return pair
}

func (a *pairAllocator) attr(style highlight.Style) int {
	attr := nc.ColorPair(a.pair(style))
	if style.Bold {
		attr |= nc.A_BOLD
	}
	if style.Italic {
		attr |= nc.A_ITALIC
	}
	if style.Underline {
		attr |= nc.A_UNDERLINE
	}
	return attr
}
