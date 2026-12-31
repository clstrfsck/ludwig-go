// Showing the blanks at the ends of lines, with frame option V.

package ludwig

import (
	"strings"

	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// trailingTint is how much of the theme's colour for an error is mixed into the
// background of the blanks at the end of a line, and minTrailingContrast the
// least contrast with the usual background that leaves them easy to see.
const (
	trailingTint        = 0.35
	minTrailingContrast = 1.2
)

// The characters that show blanks where no background can.
const (
	shownSpace = "·"
	shownTab   = '→'
)

// trailingStyle is the terminal style of the blanks at the end of a line, or 0
// if the theme has no colours that can be mixed, or there is no theme.
var trailingStyle int

func setTrailingStyle() {
	trailingStyle = 0
	style := syntaxTheme.DefaultStyle()
	red := themeRed()
	if !style.FG.RGB || !style.BG.RGB || !red.RGB {
		return
	}
	plain := style.BG
	style.BG = mixColors(red, plain, trailingTint)
	if contrast(style.BG, plain) < minTrailingContrast {
		style.BG = mixColors(style.FG, plain, trailingTint)
	}
	trailingStyle = syntaxStyleNr(style)
}

// blanksTyped are the columns of line from first to before end, where typing has
// put any blanks that are at its end.
type blanksTyped struct {
	line       *text.Line
	first, end int
}

// noteTyping records that what is typed at Dot goes on from what was typed before
// it, or if that has ended, begins there.
func (ss *ScreenState) noteTyping(frame *Frame) {
	line, first := frame.Dot.Line, min(frame.Dot.Col, frame.Dot.Line.Used+1)
	if ss.typing.line == line {
		first = min(first, ss.typing.col)
	}
	ss.typing = textPos{line, first}
}

// endTyping ends the run of typing, unless command only goes on with it.
func (ss *ScreenState) endTyping(frame *Frame, command Commands) {
	if command != CmdRubout && !tabInserts(frame, command) {
		ss.typing = textPos{}
	}
}

// showTrailingBlanks keeps the blanks being typed before Dot unmarked, so that a
// space between words is not marked in passing, and marks those left behind.
func (ss *ScreenState) showTrailingBlanks(frame *Frame) {
	var typed blanksTyped
	line := frame.Dot.Line
	if ss.Frame == frame && ss.typing.line == line && showsBlanks(frame, line) && frame.Dot.Col > max(line.TextEnd(), ss.typing.col) {
		typed = blanksTyped{line, ss.typing.col, min(frame.Dot.Col, line.Used+1)}
	}
	old := ss.typedBlanks
	if typed == old {
		return
	}
	ss.typedBlanks = typed
	if old.line != nil && old.line != typed.line && ss.isShown(old.line) {
		ss.drawLine(old.line)
	}
	if typed.line != nil && ss.isShown(typed.line) {
		ss.drawLine(typed.line)
	}
}

// showsBlanks reports whether line, which is in frame, ends with blanks to mark.
func showsBlanks(frame *Frame, line *text.Line) bool {
	return frame.Options.Has(text.OptTrailingBlanks) && line.Used > line.TextEnd()
}

// drawTrailingBlanks marks the blanks at the end of line over their places,
// which drawLine has just drawn, where they are in view.
func (ss *ScreenState) drawTrailingBlanks(line *text.Line) {
	if !showsBlanks(ss.Frame, line) {
		return
	}
	first := line.TextEnd() + 1
	if typed := ss.typedBlanks; typed.line == line {
		ss.drawBlanks(line, first, min(typed.first-1, line.Used))
		first = max(first, typed.end)
	}
	ss.drawBlanks(line, first, line.Used)
}

// drawBlanks marks columns first to last of line, all of them blank, where they
// are in view.
func (ss *ScreenState) drawBlanks(line *text.Line, first, last int) {
	offset := ss.Frame.ScrOffset
	first = max(first, offset+1)
	last = min(last, lastOnScreen(line, offset, textWidth(ss.Frame)))
	if first > last {
		return
	}
	terminal.MoveCurs(gutterWidth(ss.Frame)+cellOf(line, offset, first), line.ScrRowNr())
	if syntaxTheme != nil && trailingStyle != 0 {
		terminal.SetStyle(trailingStyle)
		terminal.DisplayStr(ss.shownText(line, first, last), false)
		terminal.SetStyle(0)
		return
	}
	terminal.Dim()
	terminal.DisplayStr(shownBlanks(line, first, last), false)
	terminal.Normal()
}

// shownBlanks returns the characters that show columns first to last of line,
// all of them blank.
func shownBlanks(line *text.Line, first, last int) string {
	var sb strings.Builder
	for start, width := range line.Str.Tabs(first, line.Used) {
		if start > last {
			break
		}
		end := min(start+width-1, last)
		sb.WriteString(strings.Repeat(shownSpace, start-first))
		sb.WriteString(string(shownTab) + spc(end-start))
		first = end + 1
	}
	sb.WriteString(strings.Repeat(shownSpace, last+1-first))
	return sb.String()
}
