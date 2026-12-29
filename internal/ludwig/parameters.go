// The parameters that EP sets.

package ludwig

import (
	"cmp"
	"fmt"
	"strings"

	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// parameter is one that EP sets. Its value in a frame and in new frames can
// differ only if it has ownDefault.
type parameter struct {
	letter rune
	name   string
	// label is its name in the EP display, if that is longer.
	label      string
	ownDefault bool
	screenOnly bool
	// now returns its value in frame, or in new frames.
	now func(frame *Frame, inNewFrames bool) any
	// set reads a value from p and sets it in frame, and in new frames as well
	// if inNewFrames.
	set func(p *tparParser, frame *Frame, inNewFrames bool) error
	// choices is what its value can be, if that is not only typed.
	choices []matchingName
	// limits are the least and most it can be, if it is a number.
	limits func() (least, most int)
}

// parameters are in the order EP displays them.
var parameters = []parameter{
	{letter: keyboardLetter, name: "Keyboard Mode",
		now: func(*Frame, bool) any { return keyboardModeNames[editMode] },
		set: func(p *tparParser, _ *Frame, _ bool) error {
			p.setMode()
			return nil
		},
		choices: []matchingName{
			{name: "I", detail: "Insert"}, {name: "O", detail: "Overtype"}, {name: "C", detail: "Command"},
		}},
	{letter: introducerLetter, name: "Command introducer", screenOnly: true,
		now: func(*Frame, bool) any { return commandIntroducerName() },
		set: func(p *tparParser, _ *Frame, _ bool) error { return p.setCmdIntr() }},
	{letter: 'P', name: "Mouse", label: "Mouse (clicks and the wheel)", screenOnly: true,
		now:     func(*Frame, bool) any { return onOff(mouseReporting) },
		set:     func(p *tparParser, _ *Frame, _ bool) error { return p.setMouse() },
		choices: []matchingName{{name: "ON"}, {name: "OFF"}}},
	{letter: 'S', name: "Memory", label: "Maximum memory available in frame", ownDefault: true,
		now: inFrameOrNew(func(f *Frame) int { return f.SpaceLimit }, func() int { return FileData.Space }),
		set: setNumber(func(frame *Frame, size int, inNewFrames bool) error {
			setmemory(frame, size, inNewFrames)
			return nil
		}),
		limits: func() (int, int) { return 0, MaxSpace }},
	{letter: 'H', name: "Screen height", label: "Screen height  (lines displayed)", ownDefault: true,
		now:    inFrameOrNew(func(f *Frame) int { return f.ScrHeight }, func() int { return Defaults.ScrHeight }),
		set:    setNumber((*Frame).SetHeight),
		limits: screenHeights},
	{letter: 'W', name: "Screen width", label: "Screen width   (characters)", ownDefault: true,
		now:    inFrameOrNew(func(f *Frame) int { return f.ScrWidth }, func() int { return Defaults.ScrWidth }),
		set:    setNumber(setwidth),
		limits: screenWidths},
	{letter: optionsLetter, name: "Editing options", ownDefault: true,
		now: inFrameOrNew(func(f *Frame) string { return optionList(f.Options) },
			func() string { return optionList(Defaults.Options) }),
		set: (*tparParser).setOptions},
	{letter: 'M', name: "Horizontal margins", ownDefault: true,
		now: inFrameOrNew(func(f *Frame) string { return marginPair(f.MarginLeft, f.MarginRight) },
			func() string { return marginPair(Defaults.MarginLeft, Defaults.MarginRight) }),
		set: (*tparParser).setLRMargin},
	{letter: 'V', name: "Vertical margins", ownDefault: true,
		now: inFrameOrNew(func(f *Frame) string { return marginPair(f.MarginTop, f.MarginBottom) },
			func() string { return marginPair(Defaults.MarginTop, Defaults.MarginBottom) }),
		set: (*tparParser).setTBMargin},
	{letter: 'I', name: "Indentation", ownDefault: true,
		now: inFrameOrNew((*Frame).indentName, func() string { return indentNames[Defaults.Indent] }),
		set: (*tparParser).setIndent,
		choices: []matchingName{
			{name: "A", detail: indentNames[text.IndentAuto]},
			{name: "S", detail: indentNames[text.IndentSpaces]},
			{name: "T", detail: indentNames[text.IndentTabs]},
		}},
	{letter: tabsLetter, name: "Tab settings", ownDefault: true,
		now: inFrameOrNew(func(f *Frame) string { return f.TabStops.String() },
			func() string { return Defaults.TabStops.String() }),
		set: (*tparParser).setTabs,
		choices: []matchingName{
			{name: "D", detail: "Default"},
			{name: "W", detail: "Every n columns"},
			{name: "(", detail: "Columns listed"},
			{name: "S", detail: "Set at Dot"},
			{name: "C", detail: "Clear at Dot"},
			{name: "T", detail: "At words of Dot's line"},
			{name: "I", detail: "Insert a ruler"},
			{name: "R", detail: "As Dot's line, a ruler"},
		}},
}

// The letters of the parameters that are not all read or shown as others are.
const (
	keyboardLetter   = 'K'
	introducerLetter = 'C'
	optionsLetter    = 'O'
	tabsLetter       = 'T'
)

func inFrameOrNew[T any](inFrame func(*Frame) T, inNew func() T) func(*Frame, bool) any {
	return func(frame *Frame, inNewFrames bool) any {
		if inNewFrames {
			return inNew()
		}
		return inFrame(frame)
	}
}

// setNumber returns a parameter's set, for one whose value is a number.
func setNumber(set func(frame *Frame, n int, inNewFrames bool) error) func(*tparParser, *Frame, bool) error {
	return func(p *tparParser, frame *Frame, inNewFrames bool) error {
		n, err := p.toInt()
		if err != nil {
			return err
		}
		return set(frame, n, inNewFrames)
	}
}

// screenHeights and screenWidths return the least and most that a frame can
// have.
func screenHeights() (least, most int) { return 1, terminal.TerminalInfo.Height }
func screenWidths() (least, most int)  { return 10, terminal.TerminalInfo.Width }

// current returns the value of p in frame, or in new frames, as text.
func (p parameter) current(frame *Frame, inNewFrames bool) string {
	return strings.TrimSpace(fmt.Sprint(p.now(frame, inNewFrames)))
}

// shown returns the line of the EP display for p.
func (p parameter) shown(frame *Frame) string {
	label := cmp.Or(p.label, p.name)
	switch p.letter {
	case keyboardLetter:
		return epSetting(label, p.letter, p.current(frame, false)+" Mode", nil)
	case tabsLetter:
		return epSetting(label, p.letter, "", nil)
	}
	var inNew any
	if p.ownDefault {
		inNew = p.now(frame, true)
	}
	return epSetting(label, p.letter, p.now(frame, false), inNew)
}
