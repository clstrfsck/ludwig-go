// The primitive LUDWIG commands.

package ludwig

import (
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

const maxExecRecursion = 100

// Messages from the dispatcher.
const (
	MsgCommandRecursionLimit text.Error = "Command recursion limit exceeded."
	MsgEqualsNotSet          text.Error = "The Equals mark is not defined."
	MsgMarkNotDefined        text.Error = "Mark not defined."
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
	execLevel++
	defer func() {
		ShowMessage(cmdErr)
		execLevel--
	}()

	if terminal.Interrupted() {
		return
	}
	if execLevel == maxExecRecursion {
		ShowMessage(MsgCommandRecursionLimit)
		return
	}
	if refusesEdits(frame) && editsFrame(frame, command, rept, fromSpan) {
		cmdErr = readOnlyError(frame)
		return
	}
	if !keepsSearchShown(command) {
		Screen.hideSearch()
	}
	if command != CmdMouse {
		Screen.hideSelection()
	}

	// Fix commands which use marks without using @ in the syntax
	switch command {
	case CmdMark:
		if count == 0 || text.Abs(count) > text.MaxUserMarkNumber {
			ShowMessage(MsgIllegalMarkNumber)
			return
		}
	case CmdSpanDefine:
		if rept == LeadParamNone || rept == LeadParamPlus || rept == LeadParamPInt {
			if count == 0 || count > text.MaxUserMarkNumber {
				ShowMessage(MsgIllegalMarkNumber)
				return
			}
			rept = LeadParamMarker
		}
	}

	// A bracket mark is worked out from Dot now and lasts only while the
	// command runs, but it is on its line like any other, so the command's
	// edits move it.
	var theMark *text.Mark
	switch {
	case rept == LeadParamMarker && (count == markOpeningBracket || count == markClosingBracket):
		pos, ok := bracketMark(currentFrame, count)
		if !ok {
			if !terminal.Interrupted() {
				ShowMessage(MsgMarkNotDefined)
			}
			return
		}
		theMark = text.MarkCreate(pos.line, pos.col, nil)
		defer text.MarkDestroy(theMark)
	case rept == LeadParamMarker:
		theMark = currentFrame.Marks[count]
		if theMark == nil {
			ShowMessage(MsgMarkNotDefined)
			return
		}
	}

	// Save the current value of DOT and current frame for use by equals
	oldDot := *currentFrame.Dot
	oldFrame := currentFrame

	// Execute the command
	handler := commandHandlers[command]
	if handler == nil {
		ShowMessage(DbgInternalLogicError)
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
		case eqOld:
			eqSet = true
			oldFrame.Marks[text.MarkEquals] = text.MarkCreate(oldDot.Line, oldDot.Col, oldFrame.Marks[text.MarkEquals])
		case eqDel:
			eqSet = true
			oldFrame.Marks[text.MarkEquals] = text.MarkDestroy(oldFrame.Marks[text.MarkEquals])
		case eqNil:
			eqSet = true
		}
		if !eqSet {
			ShowMessage(MsgEqualsNotSet)
		}
	}
	return
}

// commandHandlers maps each command to the function that runs it, filled
// in from the command definitions at package initialization.
var commandHandlers [CmdNoSuch + 1]func(*execState)

// commandEdits says when each command changes the frame it is run in.
var commandEdits [CmdNoSuch + 1]editsWhen

func init() {
	for cmd, spec := range commands {
		commandHandlers[cmd] = spec.run
		commandEdits[cmd] = spec.edits
	}
}
