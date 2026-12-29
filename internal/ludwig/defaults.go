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
	TabStops     tabStops
	Options      text.FrameOptions
	Indent       text.Indentation
	tabStopsFrom chooser
	indentFrom   chooser

	// RegularTabStops are the evenly spaced tab stops that EP T=D restores.
	RegularTabStops tabStops
}

// Defaults are the settings new frames start with. ScreenState.Resize
// updates the size and margins to match a new terminal size.
var Defaults FrameDefaults

// chooser is who chose a parameter that .editorconfig files can set too.
type chooser uint8

const (
	chosenByNobody chooser = iota
	chosenByEditorConfig
	// chosenByUser is for one set by EP or an option, which .editorconfig files
	// leave alone.
	chosenByUser
)

// SetRegularTabStops sets tab stops every width columns, for both the
// regular and the current default tab stops. width is clamped to 2..8.
func (d *FrameDefaults) SetRegularTabStops(width int) {
	d.RegularTabStops = regularTabStops(min(8, max(2, width)))
	d.TabStops = d.RegularTabStops
}

// ChooseRegularTabStops is SetRegularTabStops for a width that the user chose.
func (d *FrameDefaults) ChooseRegularTabStops(width int) {
	d.SetRegularTabStops(width)
	d.tabStopsFrom = chosenByUser
}
