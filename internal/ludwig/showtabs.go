// Showing where tabs are, with frame option A.

package ludwig

import (
	"iter"

	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// shownTabs gives the first column of each tab that starts in columns first to
// last of line, if the frame on the screen shows its tabs.
func (ss *ScreenState) shownTabs(line *text.Line, first, last int) iter.Seq[int] {
	return func(yield func(int) bool) {
		if !ss.Frame.Options.Has(text.OptShowTabs) {
			return
		}
		// A tab that starts before first would seem to start at it if the
		// search did.
		for start := range line.Str.Tabs(1, line.Used) {
			if start > last || start >= first && !yield(start) {
				return
			}
		}
	}
}

// drawTabs marks the start of each tab in line over its place, which drawLine has
// just drawn, where it is in view.
func (ss *ScreenState) drawTabs(line *text.Line) {
	offset := ss.Frame.ScrOffset
	for start := range ss.shownTabs(line, offset+1, lastOnScreen(line, offset, textWidth(ss.Frame))) {
		terminal.MoveCurs(gutterWidth(ss.Frame)+cellOf(line, offset, start), line.ScrRowNr())
		displaySubdued(string(shownTab))
	}
}

// shownText returns the text in columns first to last of line as it is shown.
func (ss *ScreenState) shownText(line *text.Line, first, last int) string {
	str := line.Str.Slice(first, last-first+1)
	var chars []rune
	for start := range ss.shownTabs(line, first, last) {
		if chars == nil {
			chars = []rune(str)
		}
		chars[start-first] = shownTab
	}
	if chars == nil {
		return str
	}
	return string(chars)
}

// displaySubdued writes str at the cursor so that it stands out less than text.
func displaySubdued(str string) {
	if lineNumberStyle != 0 {
		terminal.SetStyle(lineNumberStyle)
		defer terminal.SetStyle(0)
	} else {
		terminal.Dim()
		defer terminal.Normal()
	}
	terminal.DisplayStr(str, false)
}
