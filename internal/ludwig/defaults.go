package ludwig

import (
	"fmt"
	"strings"

	"ludwig-go/internal/files"
	"ludwig-go/internal/text"
)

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

// startUpDefaults are Defaults as they were before the initialization file.
var startUpDefaults FrameDefaults

// NoteStartUpDefaults takes Defaults as what an initialization file changes. It
// is called just before one is run.
func NoteStartUpDefaults() {
	startUpDefaults = Defaults
}

// commandToKeep returns the command that, in an initialization file, would have
// new frames start with the options, indentation and regular tab stops that the
// user has chosen for frame. It is empty if they would have them without it.
func (frame *Frame) commandToKeep() string {
	var options, settings []string
	for _, opt := range frameOptions {
		if on := frame.Options.Has(opt.flag); on != startUpDefaults.Options.Has(opt.flag) {
			sign := "-"
			if on {
				sign = ""
			}
			options = append(options, sign+string(opt.letter))
		}
	}
	switch len(options) {
	case 0:
	case 1:
		settings = append(settings, "$O="+options[0])
	default:
		settings = append(settings, "$O=("+strings.Join(options, ",")+")")
	}
	if frame.indentFrom == chosenByUser && frame.Indent != startUpDefaults.Indent && !frame.indentsAsFileIsWritten() {
		settings = append(settings, "$I="+indentNames[frame.Indent][:1])
	}
	if every := frame.TabStops.every; frame.tabStopsFrom == chosenByUser &&
		frame.TabStops.areRegular() && every != startUpDefaults.TabStops.every {
		settings = append(settings, fmt.Sprintf("$T=W%d", every))
	}
	if len(settings) == 0 {
		return ""
	}
	return "EP'" + strings.Join(settings, ",") + "'"
}

// indentsAsFileIsWritten reports whether the frame's indentation is what -t or
// -T chose for its file.
func (frame *Frame) indentsAsFileIsWritten() bool {
	out := frame.outputFileObj()
	return out != nil && (out.Entab == files.EntabAlways && frame.Indent == text.IndentTabs ||
		out.Entab == files.EntabNever && frame.Indent == text.IndentSpaces)
}

// chooser is who chose a parameter that .editorconfig files can set too.
type chooser uint8

const (
	chosenByNobody chooser = iota
	chosenByEditorConfig
	// chosenByOption is for indentation set by -t or -T, which lasts as long as
	// the frame has a file with that option.
	chosenByOption
	// chosenByUser is for one set by EP, or by -w at start-up, which
	// .editorconfig files leave alone.
	chosenByUser
)

// SetRegularTabStops sets tab stops every width columns, for both the
// regular and the current default tab stops. width is clamped to what files can
// have.
func (d *FrameDefaults) SetRegularTabStops(width int) {
	d.RegularTabStops = regularTabStops(min(text.MaxTabWidth, max(text.MinTabWidth, width)))
	d.TabStops = d.RegularTabStops
}

// ChooseRegularTabStops is SetRegularTabStops for a width that the user chose.
func (d *FrameDefaults) ChooseRegularTabStops(width int) {
	d.SetRegularTabStops(width)
	d.tabStopsFrom = chosenByUser
}
