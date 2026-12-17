// This module sets up the terminal's colours for syntax highlighting.

package highlight

import (
	"fmt"

	nc "ludwig-go/internal/ncurses"
)

// DefaultScheme returns the colour scheme used when none is chosen: one
// that needs 256 colours if the terminal has them, and one for 8 otherwise.
func DefaultScheme(colors int) string {
	if colors >= 256 {
		return "catppuccin-mocha"
	}
	return "basic"
}

// defaultTheme is the theme used when none is chosen. No theme Ludwig ships
// is written in the terminal's palette colours, so on a terminal with
// fewer than 256 colours its colours are mapped onto the nearest there are.
const defaultTheme = "catppuccin-mocha"

// Colors is how syntax highlighting draws text: by one of micro's colour
// schemes, which styles groups, or by a TextMate theme, which styles scope
// paths.
type Colors struct {
	// Groups is how to draw each group of a colour scheme, as an ncurses
	// attribute value, or nil with a theme.
	Groups map[string]int
	// Theme is the theme, or nil with a colour scheme.
	Theme *Theme

	styles *styleAllocator
}

// Attr returns the ncurses attribute value that draws style, setting up a
// colour pair for it if none has its colours yet.
func (c *Colors) Attr(style Style) int {
	return c.styles.attr(style)
}

// ColorInit sets up the terminal's colours for the colour scheme name, or
// the default scheme if name is empty; with [ThemesEnabled], name is that
// of a theme. The screen is painted with the scheme's default background,
// if it has one. It returns nil if the terminal cannot show enough
// colours. An unknown name is reported in the error, and the default used
// instead.
func ColorInit(name string) (*Colors, error) {
	if !nc.HasColors() {
		return nil, nil
	}
	nc.StartColor()
	colors := nc.Colors()
	if colors < 8 {
		return nil, nil
	}
	nc.UseDefaultColors()
	styles := &styleAllocator{colors: colors, pairs: map[colorPair]int{}}
	if ThemesEnabled() {
		return initTheme(name, styles)
	}

	var err error
	if name == "" {
		name = DefaultScheme(colors)
	}
	scheme, loadErr := LoadScheme(name)
	if loadErr != nil {
		err = fmt.Errorf("Unknown colour scheme (%s); using the default.", name)
		scheme, _ = LoadScheme(DefaultScheme(colors))
	}
	c := &Colors{Groups: map[string]int{}, styles: styles}
	for group, style := range scheme.Styles() {
		c.Groups[group] = styles.attr(style)
		if group == "default" {
			styles.paintBackground(style)
		}
	}
	return c, err
}

func initTheme(name string, styles *styleAllocator) (*Colors, error) {
	var err error
	if name == "" {
		name = defaultTheme
	}
	theme, loadErr := LoadTheme(name)
	if loadErr != nil {
		err = fmt.Errorf("Unknown colour scheme (%s); using the default.", name)
		theme, _ = LoadTheme(defaultTheme)
	}
	if theme == nil {
		return nil, err
	}
	styles.paintBackground(theme.DefaultStyle())
	return &Colors{Theme: theme, styles: styles}, err
}

type colorPair struct{ fg, bg int }

// styleAllocator turns styles into ncurses attribute values, setting up a
// colour pair for each different pair of terminal colours as it first
// meets them. When the terminal has no pairs left, pair 0 is used.
type styleAllocator struct {
	colors int
	pairs  map[colorPair]int
	next   int
}

func (a *styleAllocator) pair(style Style) int {
	cp := colorPair{TerminalColor(style.FG, a.colors), TerminalColor(style.BG, a.colors)}
	pair, ok := a.pairs[cp]
	if !ok {
		a.next++
		pair = a.next
		if pair >= nc.ColorPairs() || !nc.InitPair(pair, cp.fg, cp.bg) {
			pair = 0
		}
		a.pairs[cp] = pair
	}
	return pair
}

func (a *styleAllocator) attr(style Style) int {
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
	if style.Reverse {
		attr |= nc.A_REVERSE
	}
	return attr
}

// paintBackground makes the screen's background that of style.
func (a *styleAllocator) paintBackground(style Style) {
	if pair := a.pair(style); pair != 0 {
		nc.BkColor(pair)
	}
}
