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
	shownTab   = "→"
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

// showTrailingBlanks keeps the blanks just before Dot unmarked, so that a space
// is not marked while it is being typed, and marks those that Dot has left.
func (ss *ScreenState) showTrailingBlanks(frame *Frame) {
	var typing bracketPos
	if frame.Options.Has(text.OptTrailingBlanks) && ss.Frame == frame && frame.Dot.Col > frame.Dot.Line.TextEnd() {
		typing = bracketPos{frame.Dot.Line, min(frame.Dot.Col, frame.Dot.Line.Used+1)}
	}
	old := ss.typingBlanks
	if typing == old {
		return
	}
	ss.typingBlanks = typing
	if old.line != nil && old.line != typing.line && ss.isShown(old.line) {
		ss.drawLine(old.line)
	}
	if typing.line != nil && ss.isShown(typing.line) {
		ss.drawLine(typing.line)
	}
}

// drawTrailingBlanks marks the blanks at the end of line over their places,
// which drawLine has just drawn, where they are in view.
func (ss *ScreenState) drawTrailingBlanks(line *text.Line) {
	if !ss.Frame.Options.Has(text.OptTrailingBlanks) {
		return
	}
	offset := ss.Frame.ScrOffset
	first := line.TextEnd() + 1
	if ss.typingBlanks.line == line {
		first = max(first, ss.typingBlanks.col)
	}
	first = max(first, offset+1)
	last := min(line.Used, lastOnScreen(line, offset, textWidth(ss.Frame)))
	if first > last {
		return
	}
	terminal.MoveCurs(gutterWidth(ss.Frame)+cellOf(line, offset, first), line.ScrRowNr())
	if syntaxTheme != nil && trailingStyle != 0 {
		terminal.SetStyle(trailingStyle)
		terminal.DisplayStr(spc(last-first+1), false)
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
	for col := first; col <= last; {
		start, width := line.Str.NextTab(col, line.Used)
		if width == 0 || start > last {
			start = last + 1
		}
		sb.WriteString(strings.Repeat(shownSpace, start-col))
		if start > last {
			break
		}
		end := min(start+width-1, last)
		sb.WriteString(shownTab + spc(end-start))
		col = end + 1
	}
	return sb.String()
}
