/**********************************************************************}
{                                                                      }
{            L      U   U   DDDD   W      W  IIIII   GGGG              }
{            L      U   U   D   D   W    W     I    G                  }
{            L      U   U   D   D   W ww W     I    G   GG             }
{            L      U   U   D   D    W  W      I    G    G             }
{            LLLLL   UUU    DDDD     W  W    IIIII   GGGG              }
{                                                                      }
{**********************************************************************/

// Name:         SWAP
// Description:  Swap Line command.

package ludwig

import "ludwig-go/internal/text"

// SwapLine swaps the current line with another line
func SwapLine(frame *Frame, rept LeadParam, count int) error {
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
		destLine = frame.LastGroup.LastLine
	case LeadParamNIndef:
		destLine = frame.FirstGroup.FirstLine
	case LeadParamMarker:
		destLine = frame.Marks[count].Line
	}

	topMark = text.MarkCreate(thisLine, 1, topMark)
	endMark = text.MarkCreate(nextLine, 1, endMark)
	destMark = text.MarkCreate(destLine, 1, destMark)
	var err error
	if frame.Dot, topMark, err = text.Move(false, 1, topMark, endMark, destMark, frame.Dot, topMark); err != nil {
		return err
	}
	frame.TextModified = true
	frame.Dot.Col = dotCol
	frame.Marks[text.MarkModified] = text.MarkCreate(frame.Dot.Line, frame.Dot.Col, frame.Marks[text.MarkModified])
	return nil
}
