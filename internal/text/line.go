// Line manipulation commands.

package text

// NewLine returns a new line with no text, in no frame.
func NewLine() *Line {
	return &Line{}
}

// LinesCreate returns count new lines with no text, in no frame.
func LinesCreate(count int) []*Line {
	lines := make([]*Line, count)
	for i := range lines {
		lines[i] = NewLine()
	}
	return lines
}

// LinesInject puts lines, which must be in no frame, into beforeLine's
// frame, in order, before beforeLine.
func LinesInject(lines []*Line, beforeLine *Line) {
	if len(lines) == 0 {
		return
	}
	thisFrame := beforeLine.node.frame
	thisFrame.insertLines(beforeLine.node, int(beforeLine.slot), lines)
	for _, line := range lines {
		thisFrame.SpaceLeft -= line.Len()
		line.noteSlack()
		line.noteTabs()
	}
	recordInject(lines[0], len(lines))

	display.LinesInserted(lines[0], len(lines), beforeLine)
}

// LinesExtract takes the lines from firstLine to lastLine, which must not
// include the end-of-page line, out of their frame, and returns them in
// order.
func LinesExtract(firstLine *Line, lastLine *Line) []*Line {
	topLine := firstLine.Prev()
	endLine := lastLine.Next()
	thisFrame := endLine.node.frame

	recordExtract(firstLine, lastLine)
	display.LinesRemoved(thisFrame, firstLine, lastLine)

	var lines []*Line
	for line := range LinesBetween(firstLine, lastLine) {
		lines = append(lines, line)
	}
	thisFrame.removeRun(firstLine, lastLine)
	if topLine != nil {
		thisFrame.mergeIfFits(topLine.node, endLine.node)
	}

	var space int
	for _, line := range lines {
		space += line.Len()
		line.node, line.slot = nil, 0
	}
	thisFrame.SpaceLeft += space
	return lines
}

// ChangeLength gives the line a buffer for newLength characters, rounded up
// to give a little slack, and none if newLength is 0. It is for a line whose
// final size is known; an edit that may be followed by more uses grow.
func (line *Line) ChangeLength(newLength int) {
	if newLength > 0 {
		if newLength < MaxStrLen-10 {
			newLength = (newLength/10 + 1) * 10
		} else {
			newLength = MaxStrLen
		}
	}
	line.resize(newLength)
}

// grow makes room for at least length characters, which must be no more than
// MaxStrLen. The slack it leaves is a share of the length, so that a line
// grown many times is copied only a few. Ending the step gives it back.
func (line *Line) grow(length int) {
	if length <= line.Len() {
		return
	}
	line.resize(min(length+max(length/4, 10), MaxStrLen))
	line.listSlack()
}

// resize gives the line a buffer of exactly length characters, keeping what
// fits of its text and charging the change to its frame's space.
func (line *Line) resize(length int) {
	var newStr Str
	if length > 0 {
		newStr = *NewStrCopy(&line.Str, 1, line.Len(), length)
	}
	if frame := line.Frame(); frame != nil {
		frame.SpaceLeft += line.Len() - length
	}
	line.Str = newStr
}

// Number returns the 1-based number of the line within its frame, or 0 if
// it is in no frame.
func (line *Line) Number() int {
	if line.node == nil {
		return 0
	}
	return line.lineNumber()
}

// LineFromNumber returns the line with the given 1-based number, or nil
// if the frame has no such line.
func (f *Frame) LineFromNumber(number int) *Line {
	return f.lineAt(number)
}

// usedFrom returns how many characters of the line's text are from col on.
func (line *Line) usedFrom(col int) int {
	return max(line.Used+1-col, 0)
}

// TextFrom returns length characters from col, taking those past the end of
// the text to be spaces. It gives a tab only if it takes all of it, and spaces
// for one it takes part of.
func (line *Line) TextFrom(col, length int) *Str {
	str := NewStrCopy(&line.Str, col, min(line.usedFrom(col), length), length)
	if _, end, ok := line.Str.tabAcross(col); ok {
		str.clearTabs(0, min(end-col, length))
	}
	if start, _, ok := line.Str.tabAcross(col + length); ok {
		str.clearTabs(max(start-col, 0), length)
	}
	return str
}

// TextEnd returns the column of the last character on the line that is not a
// blank, or 0 if there is none.
func (line *Line) TextEnd() int {
	return line.Str.TrimmedLen(' ', line.Used)
}

// TrimBlanks deletes the blanks at the end of the line, and reports whether
// there were any. It leaves the line's marks where they are.
func (line *Line) TrimBlanks() bool {
	end := line.TextEnd()
	if !line.eraseChars(end+1, line.Used-end) {
		return false
	}
	line.redraw()
	return true
}

// TabsToSpaces makes spaces of the line's tabs.
func (line *Line) TabsToSpaces() {
	first, width := line.Str.NextTab(1, line.Used)
	if width == 0 {
		return
	}
	line.tabToSpaces(first, line.Used+1)
	line.changed()
	line.redraw()
}

// TabIndentation makes tabs of the blanks the line starts with, each reaching
// from one tab stop of files to the next. Any left over stay as they are.
func (line *Line) TabIndentation() {
	tabWidth := line.Frame().FileTabWidth()
	made := false
	for col := 1; col+tabWidth-1 <= line.Used && line.Str.isBlank(col, tabWidth); col += tabWidth {
		if start, width := line.Str.NextTab(col, col+tabWidth-1); start == col && width == tabWidth {
			continue
		}
		recordLineChange(line, col, tabWidth, tabWidth)
		line.Str.SetTab(col, tabWidth)
		made = true
	}
	if made {
		line.changed()
		line.redraw()
	}
}

// redraw draws the line again if it is on the screen.
func (line *Line) redraw() {
	if line.ScrRowNr() != 0 {
		display.LineRedrawn(line)
	}
}
