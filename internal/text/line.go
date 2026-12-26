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
	var space int
	for _, line := range lines {
		space += line.Len()
	}
	thisFrame := beforeLine.node.frame
	thisFrame.insertLines(beforeLine.node, int(beforeLine.slot), lines)
	thisFrame.SpaceLeft -= space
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

// ChangeLength changes the length of the allocated text of a line
func (line *Line) ChangeLength(newLength int) {
	var newStr Str

	if newLength > 0 {
		// Quantize the length to get some slack
		if newLength < MaxStrLen-10 {
			newLength = (newLength/10 + 1) * 10
		} else {
			newLength = MaxStrLen
		}

		// Create a new str_object and copy the text from the old one
		newStr = *NewStrCopy(&line.Str, 1, line.Len(), newLength)
	}

	// Update the amount of free space available in the frame
	if frame := line.Frame(); frame != nil {
		frame.SpaceLeft += line.Len() - newLength
	}

	// Change line to refer to the new str_object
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
func (frame *Frame) LineFromNumber(number int) *Line {
	return frame.lineAt(number)
}
