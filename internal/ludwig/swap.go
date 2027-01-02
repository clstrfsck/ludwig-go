// Swap Line command.

package ludwig

import "ludwig-go/internal/text"

// swapLine swaps the current line with another line
func swapLine(frame *Frame, rept LeadParam, count int, mark *text.Mark) error {
	// SW is implemented as a ST of the dot line to before the other line.

	thisLine := frame.Dot.Line
	dotCol := frame.Dot.Col
	nextLine := thisLine.Next()

	if nextLine == nil {
		return text.ErrQuiet
	}

	var topMark *text.Mark
	var endMark *text.Mark
	var destMark *text.Mark

	defer func() {
		topMark = text.MarkDestroy(topMark)
		endMark = text.MarkDestroy(endMark)
		destMark = text.MarkDestroy(destMark)
	}()

	var destLine *text.Line

	switch rept {
	case LeadParamNone, LeadParamPlus, LeadParamPInt:
		destLine = nextLine
		for i := 1; i <= count; i++ {
			destLine = destLine.Next()
			if destLine == nil {
				return text.ErrQuiet
			}
		}
	case LeadParamMinus, LeadParamNInt:
		destLine = thisLine
		for i := -1; i >= count; i-- {
			destLine = destLine.Prev()
			if destLine == nil {
				return text.ErrQuiet
			}
		}
	case LeadParamPIndef:
		destLine = frame.LastLine()
	case LeadParamNIndef:
		destLine = frame.FirstLine()
	case LeadParamMarker:
		destLine = mark.Line
	}

	topMark = text.MarkCreate(thisLine, 1, topMark)
	endMark = text.MarkCreate(nextLine, 1, endMark)
	destMark = text.MarkCreate(destLine, 1, destMark)
	if destLine == thisLine || destLine == nextLine {
		restoreModified := frame.KeepModified()
		defer restoreModified()
	}
	var err error
	if frame.Dot, topMark, err = text.Move(false, 1, topMark, endMark, destMark, frame.Dot, topMark); err != nil {
		return err
	}
	frame.Dot.Col = dotCol
	frame.ModifiedAtDot()
	return nil
}
