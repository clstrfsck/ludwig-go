/**********************************************************************}
{                                                                      }
{            L      U   U   DDDD   W      W  IIIII   GGGG              }
{            L      U   U   D   D   W    W     I    G                  }
{            L      U   U   D   D   W ww W     I    G   GG             }
{            L      U   U   D   D    W  W      I    G    G             }
{            LLLLL   UUU    DDDD     W  W    IIIII   GGGG              }
{                                                                      }
{**********************************************************************/

// Name:         EXEC
//
// Description:  The primitive LUDWIG commands.

package ludwig

import (
	"math"

	"ludwig-go/internal/text"
)

const MaxExecRecursion = 100

const (
	MsgCommandRecursionLimit text.Error = "Command recursion limit exceeded."
	MsgEqualsNotSet          text.Error = "The Equals mark is not defined."
	MsgMarkNotDefined        text.Error = "Mark Not Defined."
	MsgNotWhileEditingCmd    text.Error = "Operation not allowed while editing frame COMMAND."
	MsgPaging                text.Error = "Paging."
)

func iabs(n int) int {
	if n < 0 {
		if n == math.MinInt {
			// Going to assume this is close enough
			return math.MaxInt
		}
		return -n
	}
	return n
}

// ExecComputeLineRange returns the range of lines specified by the REPT/COUNT pair.
// The final result is false if the range does not exist.
// firstLine is nil if the range is empty.
// The range returned WILL NOT include the null line.
// It is assumed that the mark (if any) has been checked for validity.
func ExecComputeLineRange(
	frame *Frame,
	rept LeadParam,
	count int,
) (firstLine, lastLine *text.Line, ok bool) {
	firstLine = frame.Dot.Line
	lastLine = frame.Dot.Line

	switch rept {
	case LeadParamNone, LeadParamPlus, LeadParamPInt:
		if count == 0 {
			firstLine = nil
		} else if count <= 20 { // TRY TO OPTIMIZE COMMON CASE
			for lineNr := 1; lineNr < count; lineNr++ {
				lastLine = lastLine.FLink
				if lastLine == nil {
					return nil, nil, false
				}
			}
			if lastLine.FLink == nil {
				return nil, nil, false
			}
		} else {
			lineNr := firstLine.Number()
			lastLine = frame.LineFromNumber(lineNr + count - 1)
			if lastLine == nil {
				return nil, nil, false
			}
			if lastLine.FLink == nil {
				return nil, nil, false
			}
		}

	case LeadParamMinus, LeadParamNInt:
		count = -count
		lastLine = frame.Dot.Line.BLink
		if lastLine == nil {
			return nil, nil, false
		}
		if count <= 20 {
			for lineNr := 1; lineNr <= count; lineNr++ {
				firstLine = firstLine.BLink
				if firstLine == nil {
					return nil, nil, false
				}
			}
		} else {
			lineNr := lastLine.Number()
			if count > lineNr {
				return nil, nil, false
			}
			lineNr = lineNr - count + 1
			firstLine = frame.LineFromNumber(lineNr)
		}

	case LeadParamPIndef:
		if frame.Dot.Line.FLink == nil {
			firstLine = nil
		} else {
			lastLine = frame.LastGroup.LastLine.BLink
		}

	case LeadParamNIndef:
		lastLine = frame.Dot.Line.BLink
		if lastLine == nil {
			firstLine = nil
		} else {
			firstLine = frame.FirstGroup.FirstLine
		}

	case LeadParamMarker:
		markLine := frame.Marks[count].Line
		if markLine == firstLine { // TRY TO OPTIMIZE MOST COMMON CASES
			firstLine = nil
		} else if markLine.FLink == firstLine {
			firstLine = markLine
			lastLine = markLine
		} else if markLine.BLink == firstLine {
			lastLine = firstLine
		} else { // DO IT THE HARD WAY!
			markLineNr := markLine.Number()
			lineNr := frame.Dot.Line.Number()
			if markLineNr < lineNr {
				firstLine = markLine
				lastLine = lastLine.BLink
			} else {
				lastLine = markLine.BLink
			}
		}
	}

	return firstLine, lastLine, true
}

// Execute executes a command with the specified parameters
func Execute(
	frame *Frame,
	ed *Editor,
	command Commands,
	rept LeadParam,
	count int,
	tparam *text.TPar,
	fromSpan bool,
) (currentFrame *Frame, cmdSuccess bool) {
	currentFrame = frame
	// cmdErr is the error from a command that returns one. It is shown here,
	// at the command boundary, rather than where it was detected.
	var cmdErr error
	ExecLevel++
	defer func() {
		Screen.Message(cmdErr)
		ExecLevel--
	}()

	if TtControlC {
		return
	}
	if ExecLevel == MaxExecRecursion {
		Screen.Message(MsgCommandRecursionLimit)
		return
	}

	// Fix commands which use marks without using @ in the syntax
	switch command {
	case CmdMark:
		if count == 0 || iabs(count) > text.MaxUserMarkNumber {
			Screen.Message(MsgIllegalMarkNumber)
			return
		}
	case CmdSpanDefine:
		if rept == LeadParamNone || rept == LeadParamPInt {
			if count == 0 || count > text.MaxUserMarkNumber {
				Screen.Message(MsgIllegalMarkNumber)
				return
			}
			rept = LeadParamMarker
		}
	}

	// Check the mark, assign theMark to the mark
	var theMark *text.Mark
	if rept == LeadParamMarker {
		theMark = currentFrame.Marks[count]
		if theMark == nil {
			Screen.Message(MsgMarkNotDefined)
			return
		}
	}

	// Save the current value of DOT and current frame for use by equals
	oldDot := *currentFrame.Dot
	oldFrame := currentFrame

	// Execute the command
	handler := commandHandlers[command]
	if handler == nil {
		Screen.Message(DbgInternalLogicError)
	} else {
		s := &execState{
			ed:           ed,
			command:      command,
			rept:         rept,
			count:        count,
			tparam:       tparam,
			fromSpan:     fromSpan,
			theMark:      theMark,
			oldFrame:     oldFrame,
			currentFrame: currentFrame,
		}
		handler(s)
		currentFrame, cmdSuccess, cmdErr = s.currentFrame, s.cmdSuccess, s.cmdErr
		if s.returned {
			return
		}
	}

	if cmdSuccess {
		eqSet := false
		switch CmdTable.Attributes[command].EqAction {
		case EqOld:
			eqSet = true
			oldFrame.Marks[text.MarkEquals] = text.MarkCreate(oldDot.Line, oldDot.Col, oldFrame.Marks[text.MarkEquals])
		case EqDel:
			eqSet = true
			oldFrame.Marks[text.MarkEquals] = text.MarkDestroy(oldFrame.Marks[text.MarkEquals])
		case EqNil:
			eqSet = true
		}
		if !eqSet {
			Screen.Message(MsgEqualsNotSet)
		}
	}
	return
}

// commandHandlers maps each command to the function that runs it, filled
// in from commands at package initialization.
var commandHandlers [CmdNoSuch + 1]func(*execState)
