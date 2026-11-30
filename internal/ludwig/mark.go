/**********************************************************************}
{                                                                      }
{            L      U   U   DDDD   W      W  IIIII   GGGG              }
{            L      U   U   D   D   W    W     I    G                  }
{            L      U   U   D   D   W ww W     I    G   GG             }
{            L      U   U   D   D    W  W      I    G    G             }
{            LLLLL   UUU    DDDD     W  W    IIIII   GGGG              }
{                                                                      }
{**********************************************************************/

// Name:         MARK
//
// Description:  Mark manipulation routines.

package ludwig

// Mark represents a mark in the editor
type Mark struct {
	Line *LineHdrObject
	Col  int
}

// removeFromMarks removes a mark from a mark list.
func removeFromMarks(markList *[]*Mark, mark *Mark) {
	if markList == nil || len(*markList) == 0 {
		return
	}

	for i, m := range *markList {
		if m == mark {
			*markList = append((*markList)[:i], (*markList)[i+1:]...)
			return
		}
	}
}

// MarkCreate creates mark at the specified line and column, or moves it there
// if it already exists, and returns it. The result must be assigned back to
// the caller's variable:
//
//	frame.Dot = MarkCreate(line, col, frame.Dot)
func MarkCreate(inLine *LineHdrObject, column int, mark *Mark) *Mark {
	if mark == nil {
		mark = &Mark{
			Line: inLine,
			Col:  column,
		}
		inLine.Marks = append([]*Mark{mark}, inLine.Marks...)
		return mark
	}

	currentLine := mark.Line
	if currentLine == inLine {
		// Mark is already on this line, just update column
		mark.Col = column
		return mark
	}

	// Move mark from current line to new line
	removeFromMarks(&currentLine.Marks, mark)
	inLine.Marks = append([]*Mark{mark}, inLine.Marks...)
	mark.Line = inLine
	mark.Col = column
	return mark
}

// MarkDestroy detaches mark from its line and always returns nil. The result
// must be assigned back to the caller's variable, since a detached mark is no
// longer usable:
//
//	here = MarkDestroy(here)
func MarkDestroy(mark *Mark) *Mark {
	if mark != nil {
		removeFromMarks(&mark.Line.Marks, mark)
	}
	return nil
}

// MarksSqueeze moves all marks between first and last positions to the last position.
func MarksSqueeze(
	firstLine *LineHdrObject,
	firstColumn int,
	lastLine *LineHdrObject,
	lastColumn int,
) {
	if firstLine == lastLine {
		// Simple case: all marks are on the same line
		for _, mark := range lastLine.Marks {
			if mark.Col >= firstColumn && mark.Col < lastColumn {
				mark.Col = lastColumn
			}
		}
		return
	}

	// Multi-line case
	// Move marks in last line that are before the last column
	for _, mark := range lastLine.Marks {
		if mark.Col < lastColumn {
			mark.Col = lastColumn
		}
	}

	// Move marks from intermediate lines (first_line..last_line-1)
	currentLine := firstLine
	for currentLine != lastLine {
		marks := currentLine.Marks
		i := 0
		for i < len(marks) {
			mark := marks[i]
			if mark.Col >= firstColumn {
				// Move this mark to the last line
				mark.Col = lastColumn
				mark.Line = lastLine
				lastLine.Marks = append([]*Mark{mark}, lastLine.Marks...)
				// Remove from current list
				marks = append(marks[:i], marks[i+1:]...)
			} else {
				i++
			}
		}
		currentLine.Marks = marks
		currentLine = currentLine.FLink
		firstColumn = 1
	}
}

// MarksShift moves marks from source range to destination range.
func MarksShift(
	sourceLine *LineHdrObject,
	sourceColumn int,
	width int,
	destLine *LineHdrObject,
	destColumn int,
) {
	sourceEnd := sourceColumn + width - 1
	offset := destColumn - sourceColumn

	if sourceLine == destLine {
		// Same line: just adjust column positions
		for _, mark := range sourceLine.Marks {
			if mark.Col >= sourceColumn && mark.Col <= sourceEnd {
				mark.Col = min(mark.Col+offset, MaxStrLenP)
			}
		}
		return
	}

	// Different lines: move marks to destination line
	marks := sourceLine.Marks
	i := 0
	for i < len(marks) {
		mark := marks[i]
		if mark.Col >= sourceColumn && mark.Col <= sourceEnd {
			// Move mark to destination line with offset
			mark.Line = destLine
			mark.Col = min(mark.Col+offset, MaxStrLenP)
			destLine.Marks = append([]*Mark{mark}, destLine.Marks...)
			// Remove from source list (don't increment i)
			marks = append(marks[:i], marks[i+1:]...)
		} else {
			i++
		}
	}
	sourceLine.Marks = marks
}
