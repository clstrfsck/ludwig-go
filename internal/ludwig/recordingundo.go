// Taking what is undone out of a recording.

package ludwig

import (
	"maps"
	"slices"
	"strconv"
	"strings"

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
	if s.left != nil || len(s.changed) > 0 {
		return false
	}
	if s.hasState() || s.actionsSet() {
		return false
	}
	return s.moved || !s.isRemark()
}

func (s *recordedStep) actionsSet() bool {
	return slices.ContainsFunc(s.actions, func(a action) bool { return setsSomething[a.command] })
}

// hasState reports whether the step's command may have left more than text and where Dot is
// in the frame that it was typed in.
func (s *recordedStep) hasState() bool {
	return s.asked != nil && (s.asked.sets || len(s.asked.visits) > 1 || s.actionsSet())
}

func (s *recordedStep) isRemark() bool {
	return slices.ContainsFunc(s.actions, func(a action) bool { return a.kind == remark })
}

// detour is where a step that is run as it was typed has to start from in a frame, and
// where Dot is to be there before and after.
type detour struct {
	visit frameVisit
	dot   recordedPlace
	// unsure is set if undoing took out lines that the step was on. It then starts from
	// dot, and may fail.
	unsure bool
}

// withDetours returns the step's actions, with Dot moved to where the step began in each
// frame where undoing has put it back, and afterwards back again.
func (s *recordedStep) withDetours() []action {
	if len(s.detours) == 0 {
		return slices.Clone(s.actions)
	}
	last := s.frame
	if s.left != nil {
		last = s.left
	}
	done := slices.Clone(s.actions)
	// What stopped it may not now, as the text is not the same.
	failed := done[len(done)-1].failed
	var before, after []action
	returnsBefore, returnsAfter := maps.Clone(s.asked.returnsBefore), maps.Clone(s.asked.returnsAfter)
	for _, d := range s.detours {
		move := func(returns returnFrames, in *Frame, from, to recordedPlace, by string) []action {
			moved := action{kind: moving, frame: d.visit.frame, move: markMove{from: from, dot: to, by: by, unsure: d.unsure}}
			there := returns.goTo(in, d.visit.frame)
			return slices.Concat(there, []action{moved}, returns.goTo(d.visit.frame, in))
		}
		if d.dot != d.visit.dot {
			before = append(before, move(returnsBefore, s.frame, d.dot, d.visit.dot, byUndone)...)
		}
		if d.dot != d.visit.ended || failed || d.unsure {
			back := move(returnsAfter, last, d.visit.ended, d.dot, byUndo)
			for i := range back {
				if back[i].kind == moving {
					back[i].move.unsure, back[i].move.absolute = false, failed || d.unsure
				}
			}
			after = append(after, back...)
		}
	}
	if slices.ContainsFunc(s.detours, func(d detour) bool { return d.unsure }) {
		done[len(done)-1].failed = true
	}
	return slices.Concat(before, done, after)
}

// startWhereItDid notes that the step is run as it was typed though Dot is put back to dot
// in frame.
func (s *recordedStep) startWhereItDid(frame *Frame, dot recordedPlace) {
	s.detours = slices.DeleteFunc(s.detours, func(d detour) bool { return d.visit.frame == frame })
	for _, v := range s.asked.visits {
		if v.frame == frame && !v.killed {
			v.dot, v.ended = v.began, v.stopped
			unsure := max(v.dot.line, v.ended.line) >= frame.LastLine().Number() && v.dot != dot
			if unsure {
				v.ended.line += dot.line - v.dot.line
				if v.ended.col == v.dot.col {
					v.ended.col = dot.col
				}
				v.dot = dot
			}
			s.detours = append(s.detours, detour{v, dot, unsure})
		}
	}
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
	s.stray = len(r.undone[s.frame.Frame]) > 0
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
		r.undoneTo = map[*text.Frame]recordedPlace{}
	}
	for range count {
		r.undoStep(frame)
	}
	for range -count {
		r.redoStep(frame)
	}
	if count != 0 {
		r.undoneTo[frame.Frame] = recordedPlaceOf(frame.Dot)
	}
}

// isUndone reports whether the step is undone in all the frames that it changed.
func (s *recordedStep) isUndone() bool {
	return len(s.undoneIn) > 0 && len(s.undoneIn) == len(s.changed)
}

// remaining returns the actions of the step that are still to be written. What it did
// in some frames cannot be written without the rest, but what it set can.
func (s *recordedStep) remaining() []action {
	if len(s.undoneIn) == 0 && !s.displaced {
		return slices.Concat(s.ownLine(), s.withDetours())
	}
	why := ""
	switch {
	case len(s.undoneIn) > 0 && !s.isUndone():
		var names []string
		for _, frame := range s.undoneIn {
			names = append(names, frameOf(frame).Span.Name)
		}
		why = "undone only in " + strings.Join(names, ", ") + ": "
	case len(s.undoneIn) == 0 && len(s.changed) > 0:
		why = "came after what was undone: "
	case s.setsMoreThanItCanRepeat():
		why = "undone only in part: "
	}
	var left []action
	if why != "" {
		left = append(left, action{kind: remark, text: why + written(drafted(s.actions)).String()})
	}
	left = append(left, s.targets...)
	return append(left, s.whatItSet()...)
}

// ownLine returns what makes the line that typing on the null line made, if that is written
// after a file that left another line there.
func (s *recordedStep) ownLine() []action {
	if !s.afterFile || !s.fromNull || len(s.actions) == 0 || s.actions[0].kind != typing && s.actions[0].kind != pasting {
		return nil
	}
	return []action{
		moveToAction(strconv.Itoa(s.dot.line), "1", ""),
		action{command: CmdInsertLine}.counting(1),
		moveToAction(strconv.Itoa(s.dot.line), strconv.Itoa(s.dot.col), byUndo),
	}
}

// setsAnything reports whether something may be left of the step once it is undone.
func (s *recordedStep) setsAnything() bool {
	return s.left != nil || s.hasState()
}

// displace makes the step, which is kept though what came before it in frame was undone
// or is about to be redone, fit where it now runs. There, Dot is at dot.
func (s *recordedStep) displace(frame *Frame, dot recordedPlace) {
	asked := s.asked
	switch {
	case asked != nil && !asked.isProcedure() && s.left != nil && !s.placesDotIn(frame):
		return
	case !s.hasState():
		if !s.moved && len(s.changed) == 0 {
			// All that is left to write is a remark, or going to another frame, and that it left Dot
			// where that no longer is.
			s.actions = slices.DeleteFunc(slices.Clone(s.actions), func(a action) bool { return a.movesIn(frame) })
		}
		return
	case len(s.changed) > 0 && !slices.Contains(asked.editedIn, frame):
		s.startWhereItDid(frame, dot)
		return
	}
	s.displaced = true
	asked.putBackIn(frame, dot)
}

func (s *recordedStep) wasIn(frame *Frame) bool {
	return s.frame == frame || s.asked != nil && s.asked.visit(frame) != nil ||
		slices.ContainsFunc(s.actions, func(a action) bool { return a.movesIn(frame) })
}

// targetsAlone returns a step that sets the targets of a step that is taken out, if it had
// any.
func (s *recordedStep) targetsAlone() []*recordedStep {
	if len(s.targets) == 0 {
		return nil
	}
	return []*recordedStep{{frame: s.frame, nr: s.nr, actions: s.targets, targets: s.targets}}
}

// onlySetsTargets reports whether the step is one from targetsAlone.
func (s *recordedStep) onlySetsTargets() bool {
	return len(s.targets) > 0 && !slices.ContainsFunc(s.actions, func(a action) bool { return !a.onlyTarget })
}

// settle makes the step, which is kept, fit where undoing or redoing what came before it in
// frame has left Dot.
func (s *recordedStep) settle(frame *Frame, dot recordedPlace) {
	if slices.Contains(s.undoneIn, frame.Frame) {
		if s.asked != nil {
			s.asked.putBackIn(frame, dot)
			s.asked.findPlacesIn(frame)
		}
		return
	}
	s.displace(frame, dot)
	if s.isUndone() && s.asked != nil {
		s.asked.putBackIn(frame, dot)
	}
	if s.displaced || s.isUndone() && s.asked != nil {
		s.asked.findPlacesIn(frame)
	}
	s.stray = false
}

func (s *recordedStep) readsFile() bool {
	return slices.ContainsFunc(s.actions, func(a action) bool { return a.command == CmdFileEdit || a.command == CmdFileInput })
}

// putBack puts a step that is redone in frame in the recording again, before what was done
// after it at first and has been kept, as redoing it does not set again what it set.
func (r *recording) putBack(s *recordedStep, frame *Frame) {
	// Reading a file changed the text, which cannot be undone.
	read := 0
	for i, later := range r.steps {
		if later.frame == frame && later.nr > s.nr && later.readsFile() {
			read = i + 1
		}
	}
	s.afterFile = read > 0
	at := slices.IndexFunc(r.steps[read:], func(later *recordedStep) bool {
		return later.nr > s.nr && (read == 0 || later.frame == frame)
	})
	if at < 0 || s.frame != frame || s.left != nil || len(s.changed) > 1 {
		r.steps = append(r.steps, s)
		return
	}
	at += read
	r.steps = slices.Insert(r.steps, at, s)
	for _, later := range r.steps[at+1:] {
		if later.wasIn(frame) {
			later.settle(frame, s.ended)
		}
	}
}

// undoStep takes out the last step in frame's history, and the moves in the
// frame since, as undoing puts Dot back too.
func (r *recording) undoStep(frame *Frame) {
	dot := recordedPlaceOf(frame.Dot)
	last := len(r.steps) - 1
	for ; last >= 0; last-- {
		s := r.steps[last]
		if s.undoes && s.frame == frame ||
			slices.Contains(s.changed, frame.Frame) && !slices.Contains(s.undoneIn, frame.Frame) {
			break
		}
	}
	var kept, moves []*recordedStep
	for _, s := range r.steps[last+1:] {
		switch {
		case !s.wasIn(frame):
			kept = append(kept, s)
		case s.onlySetsTargets() || slices.Contains(s.undoneIn, frame.Frame) || s.frame != frame || !s.onlyMoves():
			s.settle(frame, dot)
			kept = append(kept, s)
		default:
			if !s.stray {
				moves = append(moves, s)
			}
			kept = append(kept, s.targetsAlone()...)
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
	s := r.steps[last]
	r.undone[frame.Frame] = append(undone, []*recordedStep{s})
	s.undoneIn = append(s.undoneIn, frame.Frame)
	if s.asked != nil {
		s.asked.undoneIn(frame)
		if s.isUndone() {
			for _, d := range s.detours {
				s.asked.putBackIn(d.visit.frame, d.dot)
			}
		}
	}
	if !s.isUndone() || s.setsAnything() {
		last++
	} else {
		kept = append(s.targetsAlone(), kept...)
	}
	r.steps = append(r.steps[:last], kept...)
}

// redoStep puts back what the last undoStep in frame took out.
func (r *recording) redoStep(frame *Frame) {
	var left []*recordedStep
	for _, s := range r.steps {
		if s.stray && s.frame == frame && s.onlyMoves() {
			left = append(left, s.targetsAlone()...)
		} else {
			left = append(left, s)
		}
	}
	r.steps = left
	for _, s := range r.steps {
		if s.stray && s.frame == frame {
			s.displace(frame, r.undoneTo[frame.Frame])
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
		for _, s := range undone[last] {
			s.undoneIn = slices.DeleteFunc(s.undoneIn, func(f *text.Frame) bool { return f == frame.Frame })
			if at := slices.Index(r.steps, s); at >= 0 {
				if len(s.changed) > 1 || s.left != nil || s.frame != frame {
					if s.asked != nil && s.asked.visit(frame) != nil {
						dot := s.asked.redoneIn(frame)
						r.undoneTo[frame.Frame] = dot
						for _, later := range r.steps[at+1:] {
							if later.wasIn(frame) {
								later.settle(frame, dot)
							}
						}
					}
					continue // What came after it in another frame has to stay after it.
				}
				// What it set was kept, but it is redone after what was redone before it.
				r.steps = slices.Delete(r.steps, at, at+1)
			}
			if from := r.undoneTo[frame.Frame]; s.frame == frame && s.dot != from {
				// A step that moved Dot before it was undone is kept only for what it set.
				r.putBack(&recordedStep{
					frame: frame, nr: s.nr, dot: from, ended: s.dot, moved: true,
					actions: []action{{kind: moving, move: markMove{from: from, dot: s.dot, by: byUndone}}},
				}, frame)
			}
			r.putBack(s, frame)
			if s.frame == frame {
				r.undoneTo[frame.Frame] = s.ended
			}
		}
		return
	}
	for i, s := range slices.Backward(r.steps) {
		if s.undoes && s.frame == frame {
			r.steps = slices.Delete(r.steps, i, i+1)
			return
		}
	}
}
