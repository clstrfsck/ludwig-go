// Mark manipulation routines.

package text

// Mark represents a mark in the editor
type Mark struct {
	Line *Line
	Col  int
	// sets counts the times the mark has been set by SetMark or destroyed, so
	// that undo can tell it from one that only edits have moved since.
	sets int
}

// MarkCreate creates mark at the specified line and column, or moves it there
// if it already exists, and returns it. The result must be assigned back to
// the caller's variable:
//
//	frame.Dot = MarkCreate(line, col, frame.Dot)
func MarkCreate(inLine *Line, column int, mark *Mark) *Mark {
	if mark == nil {
		mark = &Mark{
			Line: inLine,
			Col:  column,
		}
		inLine.addMark(mark)
		return mark
	}

	currentLine := mark.Line
	currentLine.noteMove(mark)
	if currentLine == inLine {
		// Mark is already on this line, just update column
		mark.Col = column
		return mark
	}

	// Move mark from current line to new line
	inLine.noteMove(mark)
	currentLine.removeMark(mark)
	inLine.addMark(mark)
	mark.Line = inLine
	mark.Col = column
	return mark
}

// SetMark is MarkCreate for a mark that the user's command sets, rather than one
// that its edits move. Undoing a step leaves a mark that was set since it began.
func SetMark(inLine *Line, column int, mark *Mark) *Mark {
	mark = MarkCreate(inLine, column, mark)
	mark.sets++
	return mark
}

// MarkDestroy detaches mark from its line and always returns nil. The result
// must be assigned back to the caller's variable, since a detached mark is no
// longer usable:
//
//	here = MarkDestroy(here)
func MarkDestroy(mark *Mark) *Mark {
	if mark != nil {
		if f := mark.Line.Frame(); f != nil && f.History != nil {
			delete(f.History.moving, mark)
		}
		mark.sets++
		mark.Line.removeMark(mark)
	}
	return nil
}

// MarksSqueeze moves all marks between first and last positions to the last position.
func MarksSqueeze(
	firstLine *Line,
	firstColumn int,
	lastLine *Line,
	lastColumn int,
) {
	if firstLine == lastLine {
		// Simple case: all marks are on the same line
		for _, mark := range lastLine.Marks() {
			if mark.Col >= firstColumn && mark.Col < lastColumn {
				lastLine.noteMove(mark)
				mark.Col = lastColumn
			}
		}
		return
	}

	// Multi-line case
	// Move marks in last line that are before the last column
	for _, mark := range lastLine.Marks() {
		if mark.Col < lastColumn {
			lastLine.noteMove(mark)
			mark.Col = lastColumn
		}
	}

	// Move marks from intermediate lines (first_line..last_line-1)
	currentLine := firstLine
	for currentLine != lastLine {
		marks := currentLine.Marks()
		i := 0
		for i < len(marks) {
			mark := marks[i]
			if mark.Col >= firstColumn {
				// Move this mark to the last line
				currentLine.noteMove(mark)
				mark.Col = lastColumn
				mark.Line = lastLine
				lastLine.addMark(mark)
				// Remove from current list
				marks = append(marks[:i], marks[i+1:]...)
			} else {
				i++
			}
		}
		currentLine.setMarks(marks)
		currentLine = currentLine.Next()
		firstColumn = 1
	}
}

// MarksShift moves marks from source range to destination range.
func MarksShift(
	sourceLine *Line,
	sourceColumn int,
	width int,
	destLine *Line,
	destColumn int,
) {
	sourceEnd := sourceColumn + width - 1
	offset := destColumn - sourceColumn

	if sourceLine == destLine {
		// Same line: just adjust column positions
		for _, mark := range sourceLine.Marks() {
			if mark.Col >= sourceColumn && mark.Col <= sourceEnd {
				sourceLine.noteMove(mark)
				mark.Col = min(mark.Col+offset, MaxStrLenP)
			}
		}
		return
	}

	// Different lines: move marks to destination line
	marks := sourceLine.Marks()
	i := 0
	for i < len(marks) {
		mark := marks[i]
		if mark.Col >= sourceColumn && mark.Col <= sourceEnd {
			// Move mark to destination line with offset
			sourceLine.noteMove(mark)
			mark.Line = destLine
			mark.Col = min(mark.Col+offset, MaxStrLenP)
			destLine.addMark(mark)
			// Remove from source list (don't increment i)
			marks = append(marks[:i], marks[i+1:]...)
		} else {
			i++
		}
	}
	sourceLine.setMarks(marks)
}
