// Taking what is undone out of a recording.

package ludwig

import (
	"slices"

	"ludwig-go/internal/text"
)

// setsSomething are the commands whose effect undoing does not take back.
var setsSomething = map[Commands]bool{
	CmdMark:             true,
	CmdSpanDefine:       true,
	CmdSpanAssign:       true,
	CmdSpanCompile:      true,
	CmdFrameEdit:        true,
	CmdFrameKill:        true,
	CmdFrameParameters:  true,
	CmdFileInput:        true,
	CmdFileOutput:       true,
	CmdFileEdit:         true,
	CmdFileWrite:        true,
	CmdFileRewind:       true,
	CmdFileKill:         true,
	CmdFileSave:         true,
	CmdFileSettings:     true,
	CmdFileDirectory:    true,
	CmdFileGlobalInput:  true,
	CmdFileGlobalOutput: true,
	CmdFileGlobalRewind: true,
	CmdFileGlobalKill:   true,
	CmdWindowSetHeight:  true,
	CmdSetMarginLeft:    true,
	CmdSetMarginRight:   true,
	CmdInsertMode:       true,
	CmdOvertypeMode:     true,
	CmdCommand:          true,
	CmdUserKey:          true,
}

// onlyMoves reports whether nothing is left of the step once Dot is put back.
func (s *recordedStep) onlyMoves() bool {
	if s.left || len(s.changed) > 0 {
		return false
	}
	if s.asked != nil && s.asked.sets ||
		slices.ContainsFunc(s.actions, func(a action) bool { return setsSomething[a.command] }) {
		return false
	}
	return s.moved || !s.isRemark()
}

func (s *recordedStep) isRemark() bool {
	return slices.ContainsFunc(s.actions, func(a action) bool { return a.kind == remark })
}

// putDotBack makes the step, which is kept though Dot has been put back to dot, end by
// moving it there.
func (s *recordedStep) putDotBack(dot recordedPlace) {
	if !s.moved || s.left || s.isRemark() {
		return
	}
	if s.putsBack {
		s.actions = s.actions[:len(s.actions)-1]
	}
	// It runs from dot, and moves as many lines from there as it did.
	from := recordedPlace{dot.line + s.ended.line - s.dot.line, s.ended.col}
	s.actions = append(s.actions, action{kind: moving, move: markMove{from: from, dot: dot, by: byUndo}})
	s.putsBack = true
}

// add puts a step in the recording. A change to a frame means that nothing
// undone in it can be redone.
func (r *recording) add(s *recordedStep) {
	for _, frame := range s.changed {
		delete(r.undone, frame)
		for _, earlier := range r.steps {
			if earlier.frame.Frame == frame {
				earlier.stray = false
			}
		}
	}
	s.stray = (s.onlyMoves() || s.moved) && len(r.undone[s.frame.Frame]) > 0
	r.steps = append(r.steps, s)
}

// undid notes that count steps of frame's history have been undone, or redone if
// it is negative.
func (r *recording) undid(frame *Frame, count int) {
	if r.noting() == nil {
		return
	}
	if r.undone == nil {
		r.undone = map[*text.Frame][][]*recordedStep{}
	}
	for range count {
		r.undoStep(frame)
	}
	for range -count {
		r.redoStep(frame)
	}
}

// undoStep takes out the last step in frame's history, and the moves in the
// frame since, as undoing puts Dot back too.
func (r *recording) undoStep(frame *Frame) {
	last := len(r.steps) - 1
	for ; last >= 0; last-- {
		s := r.steps[last]
		if s.undoes && s.frame == frame || slices.Contains(s.changed, frame.Frame) {
			break
		}
	}
	var kept, moves []*recordedStep
	for _, s := range r.steps[last+1:] {
		switch {
		case s.frame != frame:
			kept = append(kept, s)
		case !s.onlyMoves():
			s.putDotBack(recordedPlaceOf(frame.Dot))
			s.stray = false
			kept = append(kept, s)
		case !s.stray:
			moves = append(moves, s)
		}
	}
	undone := r.undone[frame.Frame]
	if n := len(undone); n > 0 && undone[n-1] != nil {
		undone[n-1] = append(moves, undone[n-1]...)
	}
	if last < 0 || r.steps[last].undoes {
		r.steps = append(r.steps[:last+1], kept...)
		r.steps = append(r.steps, &recordedStep{
			frame:   frame,
			undoes:  true,
			actions: []action{{kind: remark, text: "undid a change from before the recording"}},
		})
		r.undone[frame.Frame] = append(undone, nil)
		return
	}
	r.undone[frame.Frame] = append(undone, []*recordedStep{r.steps[last]})
	r.steps = append(r.steps[:last], kept...)
}

// redoStep puts back what the last undoStep in frame took out.
func (r *recording) redoStep(frame *Frame) {
	r.steps = slices.DeleteFunc(r.steps, func(s *recordedStep) bool {
		return s.stray && s.frame == frame && s.onlyMoves()
	})
	for _, s := range r.steps {
		if s.stray && s.frame == frame {
			s.putDotBack(s.dot)
			s.stray = false
		}
	}
	undone := r.undone[frame.Frame]
	last := len(undone) - 1
	if last < 0 {
		r.steps = append(r.steps, &recordedStep{
			frame:   frame,
			changed: []*text.Frame{frame.Frame},
			actions: []action{{kind: remark, text: "redid a change from before the recording"}},
		})
		return
	}
	r.undone[frame.Frame] = undone[:last]
	if undone[last] != nil {
		r.steps = append(r.steps, undone[last]...)
		return
	}
	for i, s := range slices.Backward(r.steps) {
		if s.undoes && s.frame == frame {
			r.steps = slices.Delete(r.steps, i, i+1)
			return
		}
	}
}
