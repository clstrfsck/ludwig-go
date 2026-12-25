// Line manipulation commands.

package text

// LinesCreate creates a linked list of lines
func LinesCreate(lineCount int) (*Line, *Line) {
	var topLine *Line
	var prevLine *Line
	var thisLine *Line

	for lineNr := 1; lineNr <= lineCount; lineNr++ {
		thisLine = &Line{
			blink: prevLine,
		}

		if topLine == nil {
			topLine = thisLine
		}

		if prevLine != nil {
			prevLine.flink = thisLine
		}
		prevLine = thisLine
	}

	return topLine, thisLine
}

// LinesInject injects a linked list of lines into the data structure
func LinesInject(firstLine *Line, lastLine *Line, beforeLine *Line) {
	count := 0
	var space int
	for line := firstLine; line != nil; line = line.flink {
		space += line.Len()
		count++
	}
	thisFrame := beforeLine.node.frame

	topLine := beforeLine.blink
	lastLine.flink = beforeLine
	beforeLine.blink = lastLine
	if topLine != nil {
		topLine.flink = firstLine
	}
	firstLine.blink = topLine

	thisFrame.insertLines(beforeLine.node, beforeLine.slot, firstLine, count)
	thisFrame.SpaceLeft -= space
	recordInject(firstLine, count)

	display.LinesInserted(firstLine, count, beforeLine)
}

// LinesExtract extracts lines from the data structure
func LinesExtract(firstLine *Line, lastLine *Line) {
	topLine := firstLine.blink
	endLine := lastLine.flink
	thisFrame := endLine.node.frame

	recordExtract(firstLine, lastLine)
	display.LinesRemoved(thisFrame, firstLine, lastLine)

	thisFrame.removeRun(firstLine, lastLine)

	if topLine != nil {
		topLine.flink = endLine
		thisFrame.mergeIfFits(topLine.node, endLine.node)
	}
	firstLine.blink = nil
	lastLine.flink = nil
	endLine.blink = topLine

	var space int
	for line := firstLine; line != nil; line = line.flink {
		space += line.Len()
		line.node, line.slot = nil, 0
	}
	thisFrame.SpaceLeft += space
}

// ChangeLength changes the length of the allocated text of a line
func (line *Line) ChangeLength(newLength int) {
	var newStr *Str

	if newLength > 0 {
		// Quantize the length to get some slack
		if newLength < MaxStrLen-10 {
			newLength = (newLength/10 + 1) * 10
		} else {
			newLength = MaxStrLen
		}

		// Create a new str_object and copy the text from the old one
		newStr = NewStrCopy(line.Str, 1, line.Len(), newLength)
	} else {
		newStr = nil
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
