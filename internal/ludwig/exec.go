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

import "ludwig-go/internal/text"

const MaxExecRecursion = 100

const (
	MsgCommandRecursionLimit text.Error = "Command recursion limit exceeded."
	MsgEqualsNotSet          text.Error = "The Equals mark is not defined."
	MsgMarkNotDefined        text.Error = "Mark Not Defined."
)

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
		if count == 0 || text.Abs(count) > text.MaxUserMarkNumber {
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
// in from the command definitions at package initialization.
var commandHandlers [CmdNoSuch + 1]func(*execState)

func init() {
	for cmd, spec := range commands {
		commandHandlers[cmd] = spec.run
	}
}
