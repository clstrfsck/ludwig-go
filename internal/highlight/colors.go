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

// ColorInit sets up the terminal's colours for the colour scheme name, or
// the default scheme if name is empty, and returns how to draw each syntax
// group as an ncurses attribute value. If the scheme sets a default
// background, the screen is painted with it. It returns nil if the
// terminal cannot show enough colours. An unknown name is reported in the
// error, and the default scheme used instead.
func ColorInit(name string) (map[string]int, error) {
	if !nc.HasColors() {
		return nil, nil
	}
	nc.StartColor()
	colors := nc.Colors()
	if colors < 8 {
		return nil, nil
	}
	nc.UseDefaultColors()

	var err error
	if name == "" {
		name = DefaultScheme(colors)
	}
	scheme, loadErr := LoadScheme(name)
	if loadErr != nil {
		err = fmt.Errorf("Unknown colour scheme (%s); using the default.", name)
		scheme, _ = LoadScheme(DefaultScheme(colors))
	}
	return allocateStyles(scheme, colors), err
}

// allocateStyles makes a colour pair for each different pair of colours the
// scheme uses and returns each group's attribute value.
func allocateStyles(scheme Scheme, colors int) map[string]int {
	type colorPair struct{ fg, bg int }
	pairs := map[colorPair]int{}
	attrs := map[string]int{}
	for group, style := range scheme.Styles() {
		cp := colorPair{TerminalColor(style.FG, colors), TerminalColor(style.BG, colors)}
		pair, ok := pairs[cp]
		if !ok {
			pair = len(pairs) + 1
			if pair >= nc.ColorPairs() || !nc.InitPair(pair, cp.fg, cp.bg) {
				pair = 0
			}
			pairs[cp] = pair
		}
		attr := nc.ColorPair(pair)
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
		attrs[group] = attr
		if group == "default" && pair != 0 {
			nc.BkColor(pair)
		}
	}
	return attrs
}
