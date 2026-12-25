// Line manipulation commands.

package text

// lineEOPCreate creates a group containing only the EOP line
func lineEOPCreate(inframe *Frame) *lineGroup {
	newLine := &Line{}
	newGroup := &lineGroup{}

	newLine.group = newGroup

	newGroup.frame = inframe
	newGroup.firstLine = newLine
	newGroup.lastLine = newLine
	newGroup.firstLineNr = 1
	newGroup.nrLines = 1

	return newGroup
}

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
	// Scan the lines to be inserted, counting lines and checking space used
	var nrNewLines int
	var space int

	thisLine := firstLine
	for thisLine != nil {
		space += thisLine.Len()
		nrNewLines++
		thisLine = thisLine.flink
	}

	/* Define some useful pointers
	 *                       +-------------+   +-------------+
	 *                       | top_group   |   | top_line    |
	 *                       +-------------+   +-------------+
	 *                           |     ^           |     ^
	 * insert groups here ===>   |     |           |     |   <=== insert lines here
	 *                           v     |           v     |
	 *     +-------------+   +-------------+   +-------------+
	 *     | this_frame  |<--| end_group   |<--| before_line |
	 *     +-------------+   +-------------+   +-------------+
	 */
	topLine := beforeLine.blink
	endGroup := beforeLine.group
	topGroup := endGroup.blink
	thisFrame := endGroup.frame

	// Determine number of free lines available in end_group and top_group
	nrFreeLinesEnd := MaxGroupLines - endGroup.nrLines
	var nrFreeLinesTop int
	if topGroup != nil {
		nrFreeLinesTop = MaxGroupLines - topGroup.nrLines
	} else {
		nrFreeLinesTop = 0
	}
	nrFreeLines := nrFreeLinesEnd + nrFreeLinesTop
	lineNr := endGroup.firstLineNr

	// If insufficient free lines are available, insert some new groups
	var adjustGroup *lineGroup
	if nrNewLines > nrFreeLines {
		// Create a chain of new groups
		nrNewGroups := (nrNewLines-nrFreeLines-1)/MaxGroupLines + 1
		var firstGroup *lineGroup
		var lastGroup *lineGroup

		for groupNr := 1; groupNr <= nrNewGroups; groupNr++ {
			thisGroup := &lineGroup{
				blink:       lastGroup,
				frame:       thisFrame,
				firstLineNr: lineNr,
			}

			if firstGroup == nil {
				firstGroup = thisGroup
			}

			if lastGroup != nil {
				lastGroup.flink = thisGroup
			}
			lastGroup = thisGroup
		}

		// Link new groups into data structure between top_group and end_group
		lastGroup.flink = endGroup
		endGroup.blink = lastGroup
		if topGroup != nil {
			topGroup.flink = firstGroup
			adjustGroup = topGroup
		} else {
			thisFrame.firstGroup = firstGroup
			adjustGroup = firstGroup
		}
		firstGroup.blink = topGroup
	} else if nrNewLines > nrFreeLinesEnd {
		adjustGroup = topGroup
	} else {
		adjustGroup = endGroup
	}

	// Insert lines into data structure between top_line and before_line
	lastLine.flink = beforeLine
	beforeLine.blink = lastLine
	if beforeLine.offsetNr == 0 {
		endGroup.firstLine = firstLine
	}
	if topLine != nil {
		topLine.flink = firstLine
	}
	firstLine.blink = topLine

	// Now put the data structure back together
	nrLinesToAdjust := nrNewLines
	var adjustLine *Line

	if nrNewLines > nrFreeLinesEnd {
		adjustLine = endGroup.firstLine
		nrLinesToAdjust = nrLinesToAdjust + beforeLine.offsetNr
		endGroup.nrLines = 0
	} else {
		adjustLine = firstLine
		endGroup.nrLines = beforeLine.offsetNr
	}
	endGroupLastLine := endGroup.lastLine

	for nrLinesToAdjust > 0 {
		nrLinesToAdjustHere := min(MaxGroupLines-adjustGroup.nrLines, nrLinesToAdjust)

		if adjustGroup.nrLines == 0 {
			adjustGroup.firstLine = adjustLine
			adjustGroup.firstLineNr = lineNr
		}

		for offset := adjustGroup.nrLines; offset < adjustGroup.nrLines+nrLinesToAdjustHere; offset++ {
			adjustLine.group = adjustGroup
			adjustLine.offsetNr = offset
			adjustLine = adjustLine.flink
		}

		adjustGroup.lastLine = adjustLine.blink
		adjustGroup.nrLines += nrLinesToAdjustHere
		lineNr = adjustGroup.firstLineNr + adjustGroup.nrLines
		nrLinesToAdjust -= nrLinesToAdjustHere
		adjustGroup = adjustGroup.flink
	}

	nextGroupFirstLine := endGroupLastLine.flink
	offset := endGroup.nrLines

	for {
		adjustLine.offsetNr = offset
		offset++
		adjustLine = adjustLine.flink
		if adjustLine == nextGroupFirstLine {
			break
		}
	}

	endGroup.lastLine = endGroupLastLine
	if adjustGroup == endGroup {
		endGroup.firstLineNr = lineNr
		endGroup.firstLine = beforeLine
	}
	endGroup.nrLines = offset

	adjustGroup = endGroup.flink
	for adjustGroup != nil {
		adjustGroup.firstLineNr = adjustGroup.firstLineNr + nrNewLines
		adjustGroup = adjustGroup.flink
	}

	thisFrame.SpaceLeft -= space

	display.LinesInserted(firstLine, nrNewLines, beforeLine)
}

// LinesExtract extracts lines from the data structure
func LinesExtract(firstLine *Line, lastLine *Line) {
	// Define some useful pointers
	topLine := firstLine.blink
	endLine := lastLine.flink

	firstGroup := firstLine.group
	lastGroup := lastLine.group
	var topGroup *lineGroup
	if topLine != nil {
		topGroup = topLine.group
	}
	endGroup := endLine.group
	thisFrame := endGroup.frame

	firstLineOffsetNr := firstLine.offsetNr
	firstLineNr := firstGroup.firstLineNr + firstLineOffsetNr
	nrLinesToRemove := lastGroup.firstLineNr + lastLine.offsetNr - firstLineNr + 1

	display.LinesRemoved(thisFrame, firstLine, lastLine)

	// Unlink the lines
	if topLine != nil {
		topLine.flink = endLine
	}
	firstLine.blink = nil
	lastLine.flink = nil
	endLine.blink = topLine

	// Determine the space being released by removing these lines
	var space int
	thisLine := firstLine
	for lineNr := 1; lineNr <= nrLinesToRemove; lineNr++ {
		space += thisLine.Len()
		thisLine = thisLine.flink
	}
	thisFrame.SpaceLeft += space

	// Adjust top_group and end_group
	if topGroup != endGroup {
		if topGroup != nil {
			topGroup.lastLine = topLine
		}
		endGroup.firstLine = endLine
		endGroup.firstLineNr = firstLineNr
	}

	// Adjust groups below end_group
	thisGroup := endGroup.flink
	for thisGroup != nil {
		thisGroup.firstLineNr -= nrLinesToRemove
		thisGroup = thisGroup.flink
	}

	// Adjust first_group..last_group for removed lines
	if firstGroup == topGroup {
		nrLinesToRemove -= firstGroup.nrLines - firstLineOffsetNr
		firstGroup.nrLines = firstLineOffsetNr
		if firstGroup != lastGroup {
			firstGroup = firstGroup.flink
		}
	}

	thisGroup = firstGroup
	for nrLinesToRemove > 0 {
		nrLinesToRemove = nrLinesToRemove - thisGroup.nrLines
		thisGroup.nrLines = 0
		thisGroup = thisGroup.flink
	}

	// Adjust end_group for remaining lines
	if nrLinesToRemove < 0 {
		var offset int
		if topGroup == endGroup {
			offset = firstLineOffsetNr
			endGroup.nrLines = offset - nrLinesToRemove
		} else {
			offset = 0
			endGroup.nrLines = -nrLinesToRemove
		}

		thisLine = endLine
		for ; offset < endGroup.nrLines; offset++ {
			thisLine.offsetNr = offset
			thisLine = thisLine.flink
		}
	}

	// Dispose of empty groups
	if firstGroup.nrLines == 0 {
		lastGroup = firstGroup
		endGroup = lastGroup.flink
		for endGroup.nrLines == 0 {
			lastGroup = endGroup
			endGroup = endGroup.flink
		}

		topGroup = firstGroup.blink
		if topGroup != nil {
			topGroup.flink = endGroup
		} else {
			thisFrame.firstGroup = endGroup
		}
		firstGroup.blink = nil
		lastGroup.flink = nil
		endGroup.blink = topGroup
	}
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
	if line.group != nil {
		line.group.frame.SpaceLeft += line.Len() - newLength
	}

	// Change line to refer to the new str_object
	line.Str = newStr
}

// Number returns the 1-based number of the line within its frame.
func (line *Line) Number() int {
	return line.group.firstLineNr + line.offsetNr
}

// LineFromNumber returns the line with the given 1-based number, or nil
func (frame *Frame) LineFromNumber(number int) *Line {
	thisGroup := frame.lastGroup

	if number >= thisGroup.firstLineNr+thisGroup.nrLines || number < 1 {
		return nil
	}
	for thisGroup.firstLineNr > number {
		thisGroup = thisGroup.blink
		if thisGroup == nil {
			return nil
		}
	}

	thisLine := thisGroup.firstLine
	for lineNr := 1; lineNr <= number-thisGroup.firstLineNr; lineNr++ {
		thisLine = thisLine.flink
		if thisLine == nil {
			return nil
		}
	}
	return thisLine
}
