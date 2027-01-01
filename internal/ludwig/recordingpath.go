// Going from frame to frame as a recorded command did.

package ludwig

import (
	"maps"
	"slices"
)

// passingFrameName is for a frame that a script makes and then kills, with all that is in it,
// so it has to be a name that no one is likely to have given a frame of their own.
const passingFrameName = "LUDWIG-SCRIPT-NOWHERE"

// returnFrames is where ER leads from each frame.
type returnFrames map[*Frame]returnLink

// returnLink is where ER leads from a frame.
type returnLink struct {
	to *Frame // or nil if it leads nowhere
	// known is set if it leads there in a script too, wherever that is run.
	known bool
}

// arrival is a command coming to a frame.
type arrival struct {
	frame *Frame
	by    []action
	// returns is where ER then led from each frame that the command had been in.
	returns returnFrames
}

// returnFramesNow returns where ER leads now. If the command in progress is to be written as
// where it went, that makes known where ER leads from the frames on the way.
func (r *recording) returnFramesNow() returnFrames {
	returns := returnFrames{}
	for span := range spans.frames() {
		returns[span.Frame] = returnLink{span.Frame.ReturnFrame, r.linked[span.Frame]}
	}
	if asked := r.asking(); asked != nil {
		for frame, link := range asked.path[len(asked.path)-1].returns {
			if link.known && link.to == frame.ReturnFrame {
				returns[frame] = link
			}
		}
	}
	return returns
}

// linkMade notes that the command in progress has set where ER leads from frame.
func (r *recording) linkMade(frame *Frame) {
	if r == nil {
		return
	}
	if r.linked == nil {
		r.linked = map[*Frame]bool{}
	}
	r.linked[frame] = true
}

// linksUsed notes that a command has gone up with ER, count times from frame. A script that
// does the same relies on where that leads, whatever set it.
func (r *recording) linksUsed(frame *Frame, count int) {
	asked := r.asking()
	for ; count > 0 && frame != nil; count-- {
		r.linkMade(frame)
		if before, found := asked.returnsBefore[frame]; found && before.to == frame.ReturnFrame {
			asked.returnsBefore[frame] = returnLink{before.to, true}
		}
		frame = frame.ReturnFrame
	}
}

// linkMissed notes that an ER of the command, count times from frame, failed as ER leads
// nowhere, if it leads somewhere in a script as that had to go there with ED.
func (r *recording) linkMissed(frame *Frame, count int) {
	for ; count > 1 && frame.ReturnFrame != nil; count-- {
		frame = frame.ReturnFrame
	}
	asked := r.asking()
	if known, set := r.linked[frame]; frame.ReturnFrame == nil && set && !known && !slices.Contains(asked.leadNowhere, frame) {
		asked.leadNowhere = append(asked.leadNowhere, frame)
	}
}

// unlink adds a step, before s, that makes ER lead nowhere from each of the frames where the
// procedure s found that it did.
func (r *recording) unlink(s *recordedStep) {
	returns := maps.Clone(s.asked.returnsBefore)
	for _, frame := range s.asked.leadNowhere {
		// Killing the frame that ER leads to is all that makes it lead nowhere.
		name := unusedFrameName(passingFrameName)
		way := returns.goTo(s.frame, frame)
		for _, a := range []action{
			{command: CmdFrameEdit, params: newParams(name)}, editAction(frame), {command: CmdFrameKill, params: newParams(name)},
		} {
			a.frame = frame
			way = append(way, a)
		}
		way = append(way, returns.goTo(frame, s.frame)...)
		r.add(&recordedStep{frame: s.frame, nr: s.nr, dot: s.dot, ended: s.dot, actions: way})
		r.linked[frame] = true
	}
}

// linksWritten notes where ER leads in a script once it has gone from frame to frame with
// those of actions that are EDs. Typing may have gone there in a way that set nothing.
func (r *recording) linksWritten(actions []action) {
	for frame, from := range linksSetBy(actions) {
		r.linkMade(frame)
		r.linked[frame] = frame.ReturnFrame == from
	}
}

// linksSetBy returns where ER leads from each frame that actions go to with ED, for those
// that say where they go from.
func linksSetBy(actions []action) map[*Frame]*Frame {
	links := map[*Frame]*Frame{}
	for _, a := range actions {
		if a.kind != command || a.command != CmdFrameEdit || a.frame == nil || len(a.params.parts) == 0 {
			continue
		}
		if span, found := spans.find(a.params.parts[0]); found && span.Frame != nil && span.Frame != a.frame {
			links[span.Frame] = a.frame
		}
	}
	return links
}

// goTo returns the commands that go from one frame to another. They change where ER leads
// only from a frame where it led nowhere, if at all. ED always sets where ER leads from the
// frame that it goes to, so this goes up with ER, and down again the way that ER came. If ER
// may lead elsewhere in a script, or never leads to a frame that both lead to, it goes down
// from the furthest frame that ER leads to. If ER leads round in a ring, it goes right round
// that, which leaves every frame in it leading where it did. It updates returns.
func (r returnFrames) goTo(from, to *Frame) []action {
	up, allKnown := map[*Frame]int{}, map[*Frame]bool{}
	known := true
	for frame := from; frame != nil; frame = r[frame].to {
		if _, seen := up[frame]; seen {
			break
		}
		up[frame], allKnown[frame] = len(up), known
		known = known && r[frame].known
	}
	down := []*Frame{}
	for frame := to; frame != nil; frame = r[frame].to {
		if count, found := up[frame]; found && allKnown[frame] {
			var way []action
			if count > 0 {
				back := action{command: CmdFrameReturn}.counting(count)
				back.frame = from
				way = append(way, back)
			}
			return append(way, r.goDown(frame, down)...)
		}
		inRing := slices.Contains(down, frame)
		down = append(down, frame)
		if inRing {
			break
		}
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
		r[frame] = returnLink{from, true}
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
			by = recorder.returnFramesNow().goTo(from.frame, frame)
		}
	}
	for i := range by {
		if by[i].frame == nil {
			by[i].frame = from.frame
		}
	}
	now, set := recorder.returnFramesNow(), linksSetBy(by)
	returns[frame] = returnLink{}
	for visited := range returns {
		returns[visited] = returnLink{to: visited.ReturnFrame, known: now[visited].known}
		if link, found := set[visited]; found {
			returns[visited] = returnLink{to: visited.ReturnFrame, known: link == visited.ReturnFrame}
		}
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

// placesDotIn reports whether the step left Dot in frame elsewhere than it found it, or is
// written with moves to where it was left.
func (s *recordedStep) placesDotIn(frame *Frame) bool {
	v := s.asked.visit(frame)
	return v != nil && !v.killed && (v.began != v.stopped || slices.ContainsFunc(s.actions, func(a action) bool { return a.movesIn(frame) }))
}

func (a action) movesIn(frame *Frame) bool { return a.kind == moving && a.frame == frame }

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
		move := func(m markMove) {
			m.from, m.unsure = dots[v.frame], unsure
			if m.from != m.dot || m.equals != nil || m.noEquals {
				all = append(all, action{kind: moving, frame: v.frame, move: m})
				dots[v.frame] = m.dot
			}
		}
		for _, m := range settings {
			if m.leg != leg || !s.repeats(m) || v.killed && (m.isPlaced() || m.needsColumn()) {
				continue
			}
			switch {
			case m.command == CmdSpanDefine && m.rept == LeadParamMarker:
				move(markMove{dot: m.dot, equals: &m.start, by: bySetting})
			case m.command == CmdMark && m.count > 0:
				move(markMove{dot: m.dot, by: bySetting})
			case m.needsColumn():
				move(markMove{dot: recordedPlace{dots[v.frame].line, m.dot.col}, by: bySetting})
			}
			a := m.action
			a.frame = v.frame
			// The same procedure may have made what it then took away.
			a.failed = a.failed || s.asked.isProcedure() && (a.command == CmdFrameKill || a.command == CmdSpanDefine && !a.isPlaced())
			all = append(all, a)
		}
		isLast := !slices.ContainsFunc(s.asked.path[leg+1:], func(later arrival) bool { return later.frame == v.frame })
		if isLast && !v.killed {
			move(markMove{dot: v.ended, equals: v.equals, noEquals: v.equals == nil, unset: unsetEquals(v.frame), by: by})
		}
	}
	return all
}
