// Finding the brackets that match the one at Dot and the one before it:
// shown with frame option B, and used as the marks @( and @).

package ludwig

import (
	"math"
	"slices"

	"ludwig-go/internal/highlight"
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

// The numbers a LeadParamMarker count gives the bracket marks, @( and @).
// They are past the frame's own marks, as these are never held in a frame.
const (
	markOpeningBracket = text.MaxMarkNumber + 1 + iota
	markClosingBracket
)

// matchTint is how much of a bracket's own colour is mixed into the
// background it is marked with: enough to stand out on any theme, little
// enough that the bracket stays readable on it and does not look like the
// cursor.
const matchTint = 0.4

// bracketPos is the place of a bracket in a frame.
type bracketPos struct {
	line *text.Line
	col  int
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

// findBracketMatches returns the brackets to mark for Dot: the opening
// bracket that matches a closing bracket just before Dot, where typing one
// leaves it, and the closing bracket that matches an opening bracket at
// Dot. Both are marked when Dot is between a closing and an opening
// bracket.
func findBracketMatches(dot *text.Mark, first, last *text.Line) []bracketPos {
	var matches []bracketPos
	if m, ok := openerBefore(dot, first, last); ok {
		matches = append(matches, m)
	}
	if m, ok := closerAfter(dot, first, last); ok {
		matches = append(matches, m)
	}
	return matches
}

// openerBefore returns the opening bracket that matches a closing bracket
// just before Dot.
func openerBefore(dot *text.Mark, first, last *text.Line) (bracketPos, bool) {
	if r, ok := bracketAt(dot.Line, dot.Col-1); ok && !isOpeningBracket(r) {
		return findPartner(bracketPos{dot.Line, dot.Col - 1}, first, last)
	}
	return bracketPos{}, false
}

// closerAfter returns the closing bracket that matches an opening bracket
// at Dot.
func closerAfter(dot *text.Mark, first, last *text.Line) (bracketPos, bool) {
	if r, ok := bracketAt(dot.Line, dot.Col); ok && isOpeningBracket(r) {
		return findPartner(bracketPos{dot.Line, dot.Col}, first, last)
	}
	return bracketPos{}, false
}

// bracketMark returns where the bracket mark nr is for Dot in frame. Each
// is one end of a bracketed group, so that a span from Dot to it is the
// whole group: markOpeningBracket, @(, is on the opening bracket that
// matches a closing bracket just before Dot, and markClosingBracket, @),
// is just after the closing bracket that matches an opening bracket at
// Dot. The whole frame is searched. There is no mark if there is no such
// bracket, or if the search is interrupted.
func bracketMark(frame *Frame, nr int) (bracketPos, bool) {
	first, last := frame.FirstLine(), frame.LastLine()
	switch nr {
	case markOpeningBracket:
		return openerBefore(frame.Dot, first, last)
	case markClosingBracket:
		m, ok := closerAfter(frame.Dot, first, last)
		m.col++
		return m, ok
	}
	return bracketPos{}, false
}

// findPartner returns the bracket that matches the one at from: forward for
// an opening bracket, back for a closing one. Brackets of other kinds are
// ignored, and so is whether a bracket is in a string or a comment. The
// search goes no further back than first or forward than last, and finds
// nothing if the match lies beyond them or it is interrupted.
func findPartner(from bracketPos, first, last *text.Line) (bracketPos, bool) {
	line, col := from.line, from.col
	r := line.Str.Get(col)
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
					return bracketPos{line, col}, true
				}
				depth--
			}
		}
		if terminal.Interrupted() {
			return bracketPos{}, false
		}
		if step > 0 {
			if line == last || line.Next() == nil {
				return bracketPos{}, false
			}
			line, col = line.Next(), 0
		} else {
			if line == first || line.Prev() == nil {
				return bracketPos{}, false
			}
			line = line.Prev()
			col = line.Used + 1
		}
	}
}

// showBracketMatch marks the brackets matching those by Dot, if frame
// shows matches with option B and they are on the screen, and redraws the
// lines of the brackets marked before. Only the lines on the screen are
// searched, so finding the matches never costs more than a screenful.
func (ss *ScreenState) showBracketMatch(frame *Frame) {
	var matches []bracketPos
	if frame.Options.Has(text.OptBracketMatch) && ss.Frame == frame && ss.TopLine != nil {
		matches = findBracketMatches(frame.Dot, ss.TopLine, ss.BotLine)
	}
	if slices.Equal(matches, ss.matches) {
		return
	}
	old := ss.matches
	ss.matches = matches
	var redrawn []*text.Line
	for _, m := range slices.Concat(old, matches) {
		if !slices.Contains(redrawn, m.line) && ss.isShown(m.line) {
			ss.drawLine(m.line)
			redrawn = append(redrawn, m.line)
		}
	}
}

// isShown reports whether line is one of the screen's lines.
func (ss *ScreenState) isShown(line *text.Line) bool {
	return line.ScrRowNr() != 0 && ss.Frame != nil && line.Frame() == ss.Frame.Frame
}

// drawBracketMatches draws the marked brackets on line over their places,
// which drawLine has just drawn, where they are in view.
func (ss *ScreenState) drawBracketMatches(line *text.Line) {
	for _, m := range ss.matches {
		if m.line == line {
			ss.drawBracketMatch(line, m.col)
		}
	}
}

// drawBracketMatch draws the bracket at column col of line marked, as
// drawMarked does.
func (ss *ScreenState) drawBracketMatch(line *text.Line, col int) {
	if _, ok := bracketAt(line, col); ok {
		ss.drawMarked(line, col, col, false)
	}
}

// drawMarked draws columns first to last of line, and any combining marks
// on the last, over their places, each on a background tinted with its own
// colour, or in reverse video where the colours cannot be mixed: without a
// theme, or with one in a terminal's palette colours. If they are to stand
// out, they are in bold and reverse video instead. Only the columns in view
// are drawn.
func (ss *ScreenState) drawMarked(line *text.Line, first, last int, standOut bool) {
	offset, width := ss.Frame.ScrOffset, textWidth(ss.Frame)
	for first <= last && charCells(line, first) == 0 {
		first++
	}
	first = max(first, offset+1)
	last = min(last, line.Used, lastOnScreen(line, offset, width))
	if first > last {
		return
	}
	for last < line.Used && charCells(line, last+1) == 0 {
		last++
	}
	for col := first; col <= last; {
		style := styleAt(line, col)
		end := col
		for end < last && styleAt(line, end+1) == style {
			end++
		}
		ss.drawMarkedText(line, col, line.Str.Slice(col, end-col+1), style, standOut)
		col = end + 1
	}
}

// drawMarkedText draws str, all of it in style, at column col of line, marked as
// drawMarked does.
func (ss *ScreenState) drawMarkedText(line *text.Line, col int, str string, style int, standOut bool) {
	terminal.MoveCurs(gutterWidth(ss.Frame)+cellOf(line, ss.Frame.ScrOffset, col), line.ScrRowNr())
	if standOut {
		terminal.SetStyle(style)
		terminal.Bold()
		terminal.Reverse()
	} else if tinted, ok := tintedStyle(style); ok {
		terminal.SetStyle(tinted)
	} else {
		terminal.SetStyle(style)
		terminal.Reverse()
	}
	terminal.DisplayStr(str, false)
	terminal.Normal()
	terminal.SetStyle(0)
}

// styleAt returns the terminal style that column col of line is highlighted
// in, or 0 if the line is not highlighted.
func styleAt(line *text.Line, col int) int {
	if line.HlRuns() == nil {
		return 0
	}
	style := defaultStyle
	for _, run := range line.HlRuns() {
		if run.Start >= col {
			break
		}
		style = run.Style
	}
	return style
}

// tintedStyles caches tintedStyle's results, by the style tinted. It is
// emptied when the theme changes.
var tintedStyles = map[int]int{}

// tintedStyle returns the terminal style that draws text in style nr on a
// background mixed from the text's colour and its usual background, and
// whether there is one: there is not without a theme, or where the theme's
// colours are a terminal's palette colours, which cannot be mixed. Style 0,
// for text that is not highlighted, is the theme's default.
func tintedStyle(nr int) (int, bool) {
	if syntaxTheme == nil {
		return 0, false
	}
	if tinted, ok := tintedStyles[nr]; ok {
		return tinted, true
	}
	def := syntaxTheme.DefaultStyle()
	style := def
	if nr != 0 {
		s, ok := themeStyles[nr]
		if !ok {
			return 0, false
		}
		style = s
	}
	if !style.FG.RGB {
		style.FG = def.FG
	}
	if !style.BG.RGB {
		style.BG = def.BG
	}
	if !style.FG.RGB || !style.BG.RGB {
		return 0, false
	}
	style.BG = mixColors(style.FG, style.BG, matchTint)
	tinted := syntaxStyleNr(style)
	tintedStyles[nr] = tinted
	return tinted, true
}

// mixColors returns the colour that is part a and the rest b.
func mixColors(a, b highlight.Color, part float64) highlight.Color {
	mix := func(x, y int) int {
		return int(math.Round(float64(x)*part + float64(y)*(1-part)))
	}
	return highlight.Color{Index: -1, RGB: true, R: mix(a.R, b.R), G: mix(a.G, b.G), B: mix(a.B, b.B)}
}
