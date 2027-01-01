// Writing where Dot and the Equals mark were left, by the mouse above all, as commands.

package ludwig

import (
	"fmt"
	"slices"
	"strconv"

	"ludwig-go/internal/text"
)

// What the mouse did, as the comment on a move says.
const (
	byClick = "click"
	byDrag  = "drag"
	// byQuit is for going to the edits that a quit which was declined would lose.
	byQuit = "did not quit"
	// byMatch is for going to a match that no search from where Dot was finds.
	byMatch = "the match"
	// byUndo is for what undoing or redoing did to a move that it came after.
	byUndo = "put back"
	// byUndone is for going to where a command that is not undone began.
	byUndone = "where this began"
	// bySetting is for going to where a mark, or something else that is kept, was set.
	bySetting = "to set it again"
	// byFailure is for where a procedure went before one in it that did not compile.
	byFailure = "did not compile"
	// byInterrupt is for an interrupt putting Dot back, but not the text.
	byInterrupt = "interrupted"
	// byWheel leaves the comment to the click or drag before it, if any.
	byWheel = ""
)

// markMove is a move of Dot, and where it and the Equals mark were left.
type markMove struct {
	from, dot recordedPlace
	equals    *recordedPlace // or nil if it is not set
	noEquals  bool           // whether it is known not to be set
	// unset takes the Equals mark away, if noEquals is set.
	unset *action
	by    string // or nothing if Dot did not move
	// unsure is set if the line may not be there, as what the command did is not written.
	unsure bool
	// absolute is set if Dot may not be at from, for the same reason.
	absolute bool
}

// mouseMoved notes that the mouse has moved Dot.
func (r *recording) mouseMoved(by string) {
	if s := r.noting(); s != nil {
		s.noteMove(s.dot, by)
	}
}

// broughtTo notes that asking whether to quit or close went from one frame to another,
// or the same one, where Dot was at was.
func (r *recording) broughtTo(from, to *Frame, was recordedPlace) {
	if r == nil {
		return
	}
	way := r.returnFramesNow().goTo(from, to)
	r.linksWritten(way)
	if asked := r.asking(); asked != nil {
		if asked.visit(to) == nil {
			asked.visits = append(asked.visits, frameVisit{frame: to, dot: was})
		}
		asked.arrive(to, way)
	}
	s := r.noting()
	if s == nil {
		return
	}
	s.actions = append(s.actions, way...)
	s.noteMoveIn(to, was, byQuit)
}

// moveInterrupted notes that an interrupt has put Dot back from where a held cursor key
// had moved it. Lines that the key added are still there.
func (r *recording) moveInterrupted(from recordedPlace) {
	s := r.noting()
	switch {
	case s == nil:
	case slices.Contains(text.ChangedFrames(), s.frame.Frame):
		s.noteMove(from, byInterrupt)
	default:
		r.rolledBack()
	}
}

// copied notes that the selection, whose text is copied, was copied. UT refuses what is
// too long for a terminal, which the copy keys do not.
func (r *recording) copied(copied string) {
	a := commandAction(CmdUserTerminalCopy, LeadParamMarker, text.MarkEquals)
	a.failed = len(copied) > maxTerminalCopy
	r.note(a)
}

// equalsLeft notes where the Equals mark is, when the commands written before leave
// it elsewhere.
func (r *recording) equalsLeft() {
	if s := r.noting(); s != nil {
		s.noteMove(recordedPlaceOf(s.frame.Dot), "")
	}
}

// equalsAfterText is equalsLeft after text was put in, the last length characters of it
// on Dot's line, unless it is all on that line with the Equals mark at its start. The
// commands that put text in do not leave the mark there from the null line.
func (r *recording) equalsAfterText(length int) {
	s := r.noting()
	if s == nil {
		return
	}
	dot, equals := s.frame.Dot, s.frame.Marks[text.MarkEquals]
	if s.fromNull || equals == nil || equals.Line != dot.Line || equals.Col != dot.Col-length {
		r.equalsLeft()
	}
}

func (s *recordedStep) noteMove(from recordedPlace, by string) { s.noteMoveIn(s.frame, from, by) }

func (s *recordedStep) noteMoveIn(frame *Frame, from recordedPlace, by string) {
	move := markMove{from: from, dot: recordedPlaceOf(frame.Dot), by: by}
	if mark := frame.Marks[text.MarkEquals]; mark != nil {
		equals := recordedPlaceOf(mark)
		move.equals = &equals
	} else {
		move.noEquals, move.unset = true, unsetEquals(frame)
	}
	s.actions = append(s.actions, action{kind: moving, frame: frame, move: move})
}

// noteWhereLeft notes where the step's command, which is not to be written, left Dot in
// each frame that it was in, and the frame that it ended in.
func (s *recordedStep) noteWhereLeft(by string) {
	s.actions = append(s.actions, s.retraced(by, nil)...)
}

// withMovesAsCommands returns the actions with each run of moves as the fewest
// commands that leave Dot, and the Equals mark if that is used, where the run did.
func withMovesAsCommands(actions []action) []action {
	needed, missed := equalsNeeded(actions), equalsMissed(actions)
	var all []action
	for i := 0; i < len(actions); {
		if actions[i].kind != moving {
			all = append(all, actions[i])
			i++
			continue
		}
		end := i + 1
		for end < len(actions) && actions[end].kind == moving && actions[end].frame == actions[i].frame {
			end++
		}
		for _, a := range moveCommands(actions[i:end], needed[end-1]) {
			a.frame = actions[i].frame
			a.failed = slices.ContainsFunc(actions[i:end], func(a action) bool { return a.move.unsure })
			all = append(all, a)
		}
		if actions[end-1].move.noEquals && missed[end-1] {
			unset := *actions[end-1].move.unset
			unset.frame = actions[i].frame
			all = append(all, unset)
		}
		i = end
	}
	return all
}

// unsetEquals returns what takes the Equals mark away in frame, and leaves Dot where it is.
func unsetEquals(frame *Frame) *action {
	if !refusesEdits(frame) {
		nothing := action{command: CmdDeleteChar}.counting(0) // Deleting that takes the mark away.
		return &nothing
	}
	// So does SJ from another frame, which has to be where ER leads, as SJ sets that.
	span, other := newParams(unusedFrameName("equals")), newParams(unusedFrameName("nowhere"))
	leave, tidy := action{command: CmdFrameReturn}, ""
	if frame.ReturnFrame == nil {
		leave = action{command: CmdFrameEdit, params: other}
		tidy = " " + action{command: CmdFrameKill, params: other}.String()
	}
	toDot := moveDotAction(0, "+0", "") // SJ goes to the end of the span, so that has to be empty.
	define := commandAction(CmdSpanDefine, LeadParamMarker, text.MarkEquals)
	define.params = span
	remove := action{command: CmdSpanDefine, params: span}.counting(-1)
	jump := action{command: CmdSpanJump, params: span}
	unset := procedureAction("(" + toDot.String() + " " + define.String() + " " + leave.String() + " " + jump.String() + tidy + " " + remove.String() + ")")
	unset.failed = true
	return &unset
}

func moveCommands(run []action, needsEquals bool) []action {
	last := run[len(run)-1].move
	from, dot, equals, by := run[0].move.from, last.dot, last.equals, ""
	for _, a := range slices.Backward(run) {
		if by = a.move.by; by != "" {
			break
		}
	}
	if by == "" && from != dot {
		by = byClick
	}
	absolute := slices.ContainsFunc(run, func(a action) bool { return a.move.absolute })
	first := func(to recordedPlace, comment string) action {
		if absolute {
			return moveToAction(strconv.Itoa(to.line), strconv.Itoa(to.col), comment)
		}
		return moveCommand(from, to, comment)
	}
	// UM sets the Equals mark to where it starts from.
	var moves []action
	if equals != nil && (needsEquals || by == byDrag && *equals != dot) {
		if from != *equals || absolute {
			moves = append(moves, first(*equals, ""))
		}
		return append(moves, moveCommand(*equals, dot, by))
	}
	if from != dot || absolute {
		moves = append(moves, first(dot, by))
	}
	return moves
}

func editAction(frame *Frame) action {
	return action{command: CmdFrameEdit, params: newParams(frame.Span.Name)}
}

func moveCommand(from, to recordedPlace, comment string) action {
	return moveDotAction(to.line-from.line, strconv.Itoa(to.col), comment)
}

func moveDotAction(lines int, col, comment string) action {
	return moveToAction(fmt.Sprintf("%+d", lines), col, comment)
}

func moveToAction(line, col, comment string) action {
	return action{command: CmdUserMoveDot, params: newParams(line + "," + col), comment: comment}
}
