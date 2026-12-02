package ludwig

import "ludwig-go/internal/text"

// FrameDefaults are the settings a new frame starts with. The EP command
// changes them when a setting is prefixed with "$".
type FrameDefaults struct {
	Marks        text.MarkArray
	ScrHeight    int
	ScrWidth     int
	ScrOffset    int
	MarginLeft   int
	MarginRight  int
	MarginTop    int
	MarginBottom int
	TabStops     tabArray
	Options      text.FrameOptions

	// RegularTabStops are the evenly spaced tab stops that EP T=D restores.
	RegularTabStops tabArray
}

// Defaults are the settings new frames start with. ScreenState.Resize
// updates the size and margins to match a new terminal size.
var Defaults FrameDefaults

// SetRegularTabStops sets tab stops every width columns, for both the
// regular and the current default tab stops. width is clamped to 2..8.
func (d *FrameDefaults) SetRegularTabStops(width int) {
	width = min(8, max(2, width))
	for i := range d.RegularTabStops {
		d.RegularTabStops[i] = (i % width) == 1
	}
	d.TabStops = d.RegularTabStops
}
