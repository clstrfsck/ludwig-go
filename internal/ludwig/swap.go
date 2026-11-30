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
	nextLine := thisLine.FLink

	if nextLine == nil {
		return text.ErrQuiet
	}

	var topMark *Mark
	var endMark *Mark
	var destMark *Mark

	defer func() {
		topMark = MarkDestroy(topMark)
		endMark = MarkDestroy(endMark)
		destMark = MarkDestroy(destMark)
	}()

	var destLine *Line

	switch rept {
	case LeadParamNone, LeadParamPlus, LeadParamPInt:
		destLine = nextLine
		for i := 1; i <= count; i++ {
			destLine = destLine.FLink
			if destLine == nil {
				return text.ErrQuiet
			}
		}
	case LeadParamMinus, LeadParamNInt:
		destLine = thisLine
		for i := -1; i >= count; i-- {
			destLine = destLine.BLink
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

	topMark = MarkCreate(thisLine, 1, topMark)
	endMark = MarkCreate(nextLine, 1, endMark)
	destMark = MarkCreate(destLine, 1, destMark)
	var err error
	if frame.Dot, topMark, err = TextMove(false, 1, topMark, endMark, destMark, frame.Dot, topMark); err != nil {
		return err
	}
	frame.TextModified = true
	frame.Dot.Col = dotCol
	frame.Marks[text.MarkModified] = MarkCreate(frame.Dot.Line, frame.Dot.Col, frame.Marks[text.MarkModified])
	return nil
}
