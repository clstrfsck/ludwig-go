// Going from frame to frame as a recorded command did.

package ludwig

import (
	"maps"
	"slices"
)

// returnFrames is where ER leads from each frame, or nil if it leads nowhere.
type returnFrames map[*Frame]*Frame

// arrival is a command coming to a frame.
type arrival struct {
	frame *Frame
	by    []action
	// returns is where ER then led from each frame that the command had been in.
	returns returnFrames
}

func returnFramesNow() returnFrames {
	returns := returnFrames{}
	for span := range spans.frames() {
		returns[span.Frame] = span.Frame.ReturnFrame
	}
	return returns
}

// goTo returns the commands that go from one frame to another. They change where ER leads
// only from a frame where it led nowhere, if at all, unless neither frame leads to the other
// or to one that both lead to. ED always sets where ER leads from the frame that it goes to,
// so this goes up with ER, and down again the way that ER came. It updates returns.
func (r returnFrames) goTo(from, to *Frame) []action {
	up := map[*Frame]int{}
	for frame := from; frame != nil; frame = r[frame] {
		if _, seen := up[frame]; seen {
			break
		}
		up[frame] = len(up)
	}
	down := []*Frame{}
	for frame := to; frame != nil; frame = r[frame] {
		if slices.Contains(down, frame) {
			down = down[:1]
			break
		}
		if count, found := up[frame]; found {
			var way []action
			if count > 0 {
				back := action{command: CmdFrameReturn}.counting(count)
				back.frame = from
				way = append(way, back)
			}
			return append(way, r.goDown(frame, down)...)
		}
		down = append(down, frame)
	}
	return r.goDown(from, down)
}

// goDown returns the EDs that go from a frame to each of frames in turn, the last first.
func (r returnFrames) goDown(from *Frame, frames []*Frame) []action {
	var way []action
	for _, frame := range slices.Backward(frames) {
		edit := editAction(frame)
		edit.frame = from
		way = append(way, edit)
		r[frame] = from
		from = frame
	}
	return way
}

// wentTo notes that the command in progress has gone to frame, and is about to move Dot
// there.
func (r *recording) wentTo(frame *Frame) {
	if asked := r.asking(); asked != nil {
		asked.arrive(frame, nil)
	}
}

// arrive notes that the command is in frame, and the commands that go there, or nil to
// work them out. It leaves out a way round that set nothing and led back to the same state.
func (c *askedCommand) arrive(frame *Frame, by []action) {
	last := len(c.path) - 1
	from := c.path[last]
	if from.frame == frame {
		return
	}
	returns := maps.Clone(from.returns)
	if by == nil {
		if frame.ReturnFrame == from.frame {
			by = []action{editAction(frame)}
		} else {
			by = returnFramesNow().goTo(from.frame, frame)
		}
	}
	for i := range by {
		if by[i].frame == nil {
			by[i].frame = from.frame
		}
	}
	returns[frame] = nil
	for visited := range returns {
		returns[visited] = visited.ReturnFrame
	}
	if c.visit(frame) == nil {
		c.visits = append(c.visits, frameVisit{frame: frame, dot: recordedPlaceOf(frame.Dot)})
	}
	for ; last >= 0; last-- {
		if at := c.path[last]; at.frame == frame && maps.Equal(at.returns, returns) {
			c.path = c.path[:last+1]
			return
		}
		if slices.ContainsFunc(c.settings, func(m setting) bool { return m.leg == last }) {
			break
		}
	}
	c.path = append(c.path, arrival{frame: frame, by: by, returns: returns})
}

// visit returns what is noted of frame, or nil if the command has not been there.
func (c *askedCommand) visit(frame *Frame) *frameVisit {
	for i := range c.visits {
		if c.visits[i].frame == frame {
			return &c.visits[i]
		}
	}
	return nil
}

// retraced returns the commands that go from frame to frame as the step's command did, make
// those of settings that can be made again, and leave Dot where it was left in each frame.
func (s *recordedStep) retraced(by string, settings []setting) []action {
	var all []action
	dots := map[*Frame]recordedPlace{}
	for _, v := range s.asked.visits {
		dots[v.frame] = v.dot
	}
	for leg, at := range s.asked.path {
		all = append(all, at.by...)
		v := s.asked.visit(at.frame)
		unsure := slices.Contains(s.changed, v.frame.Frame) && !slices.Contains(s.undoneIn, v.frame.Frame)
		move := func(to recordedPlace, equals *recordedPlace, by string) {
			if dots[v.frame] != to || equals != nil {
				all = append(all, action{
					kind: moving, frame: v.frame, move: markMove{from: dots[v.frame], dot: to, equals: equals, by: by, unsure: unsure},
				})
				dots[v.frame] = to
			}
		}
		for _, m := range settings {
			if m.leg != leg || !s.repeats(m) || v.killed && (m.isPlaced() || m.needsColumn()) {
				continue
			}
			switch {
			case m.command == CmdSpanDefine && m.rept == LeadParamMarker:
				move(m.dot, &m.start, bySetting)
			case m.command == CmdMark && m.count > 0:
				move(m.dot, nil, bySetting)
			case m.needsColumn():
				move(recordedPlace{dots[v.frame].line, m.dot.col}, nil, bySetting)
			}
			a := m.action
			a.frame = v.frame
			// The same procedure may have made what it then took away.
			a.failed = a.failed || s.asked.isProcedure() && (a.command == CmdFrameKill || a.command == CmdSpanDefine && !a.isPlaced())
			all = append(all, a)
		}
		isLast := !slices.ContainsFunc(s.asked.path[leg+1:], func(later arrival) bool { return later.frame == v.frame })
		if isLast && !v.killed {
			move(v.ended, v.equals, by)
		}
	}
	return all
}
