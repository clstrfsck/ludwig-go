// Showing the bracket that matches the one at Dot, with frame option B.

package ludwig

import (
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// bracketPartners maps each bracket to the one that closes or opens it.
var bracketPartners = map[rune]rune{
	'(': ')', '[': ']', '{': '}',
	')': '(', ']': '[', '}': '{',
}

func isOpeningBracket(r rune) bool {
	return r == '(' || r == '[' || r == '{'
}

// bracketAt returns the character at column col of line, and whether it is
// a bracket.
func bracketAt(line *text.Line, col int) (rune, bool) {
	if col < 1 || col > line.Used {
		return 0, false
	}
	r := line.Str.Get(col)
	_, ok := bracketPartners[r]
	return r, ok
}

// findBracketMatch returns the line and column of the bracket that matches
// the one at Dot, or failing that the one just before Dot, where typing a
// closing bracket leaves it. Brackets of other kinds are ignored, and so is
// whether a bracket is in a string or a comment. The search goes no further
// than first going back or last going forward, and finds nothing if the
// match lies beyond them.
func findBracketMatch(dot *text.Mark, first, last *text.Line) (*text.Line, int, bool) {
	line, col := dot.Line, dot.Col
	r, ok := bracketAt(line, col)
	if !ok {
		col--
		if r, ok = bracketAt(line, col); !ok {
			return nil, 0, false
		}
	}
	partner := bracketPartners[r]
	step := -1
	if isOpeningBracket(r) {
		step = 1
	}
	depth := 0
	for {
		for col += step; col >= 1 && col <= line.Used; col += step {
			switch line.Str.Get(col) {
			case r:
				depth++
			case partner:
				if depth == 0 {
					return line, col, true
				}
				depth--
			}
		}
		if step > 0 {
			if line == last || line.Next() == nil {
				return nil, 0, false
			}
			line, col = line.Next(), 0
		} else {
			if line == first || line.Prev() == nil {
				return nil, 0, false
			}
			line = line.Prev()
			col = line.Used + 1
		}
	}
}

// showBracketMatch marks the bracket matching the one at Dot, if frame
// shows matches with option B and the match is on the screen, and redraws
// the line of the bracket marked before. Only the lines on the screen are
// searched, so finding a match never costs more than a screenful.
func (ss *ScreenState) showBracketMatch(frame *Frame) {
	var line *text.Line
	col := 0
	if frame.Options.Has(text.OptBracketMatch) && ss.Frame == frame && ss.TopLine != nil {
		line, col, _ = findBracketMatch(frame.Dot, ss.TopLine, ss.BotLine)
	}
	old := ss.matchLine
	if line == old && col == ss.matchCol {
		return
	}
	ss.matchLine, ss.matchCol = line, col
	if old != nil && ss.isShown(old) {
		ss.drawLine(old)
	}
	if line != nil && line != old {
		ss.drawLine(line)
	}
}

// isShown reports whether line is one of the screen's lines.
func (ss *ScreenState) isShown(line *text.Line) bool {
	return line.ScrRowNr != 0 && ss.Frame != nil && line.Group != nil && line.Group.Frame == ss.Frame.Frame
}

// drawBracketMatch draws the marked bracket over its place on line, which
// drawLine has just drawn, if it is in view.
func (ss *ScreenState) drawBracketMatch(line *text.Line) {
	col := ss.matchCol
	r, ok := bracketAt(line, col)
	if !ok || !onScreen(line, ss.Frame.ScrOffset, textWidth(ss.Frame), col) {
		return
	}
	terminal.MoveCurs(gutterWidth(ss.Frame)+cellOf(line, ss.Frame.ScrOffset, col), line.ScrRowNr)
	terminal.SetStyle(styleAt(line, col))
	terminal.BoldUnderline()
	terminal.DisplayCh(r)
	terminal.Normal()
	terminal.SetStyle(0)
}

// styleAt returns the terminal style that column col of line is highlighted
// in, or 0 if the line is not highlighted.
func styleAt(line *text.Line, col int) int {
	if line.HlRuns == nil {
		return 0
	}
	style := defaultStyle
	for _, run := range line.HlRuns {
		if run.Start >= col {
			break
		}
		style = run.Style
	}
	return style
}
