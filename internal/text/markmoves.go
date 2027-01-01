package text

import "slices"

// markMove is where a step, or undoing it, moved a mark from and to, by the numbers that the
// frame's lines have before and after the step.
type markMove struct {
	mark   *Mark
	sets   int
	before position
	after  position
}

// pendingMove is where a mark was before the step in progress first moved it,
// by the numbers that lines had once the step had made as many changes as
// changes says.
type pendingMove struct {
	sets    int
	changes int
	from    position
}

// noteMove records where mark is, before the step in progress moves it. It opens
// no step, as marks are moved before the change to the text is recorded, and
// even if there is none.
func (f *Frame) noteMove(mark *Mark) {
	h := f.History
	if h == nil || suspended > 0 || stepSerial == 0 || h.overflowed == stepSerial || f.keepsOwn(mark) {
		return
	}
	if h.movingSerial != stepSerial {
		h.moving, h.movingSerial = nil, stepSerial
	}
	if m, ok := h.moving[mark]; ok && m.sets == mark.sets {
		return
	}
	if h.moving == nil {
		h.moving = make(map[*Mark]pendingMove)
	}
	changes := 0
	if h.open != nil {
		changes = len(h.open.changes)
	}
	h.moving[mark] = pendingMove{sets: mark.sets, changes: changes, from: f.positionOf(mark)}
}

// noteMove is Frame.noteMove for a mark going from or to line, which may be in no
// frame.
func (line *Line) noteMove(mark *Mark) {
	if f := line.Frame(); f != nil {
		f.noteMove(mark)
	}
}

// keepsOwn reports whether mark is one that the moves leave out: Dot and the
// Modified mark, which restore puts back, and the Equals mark, which undo leaves.
func (f *Frame) keepsOwn(mark *Mark) bool {
	return mark == f.Dot || mark == f.Marks[MarkEquals] || mark == f.Marks[MarkModified]
}

// takeMoves returns the moves of the open step's marks, and forgets that they
// were pending. It leaves out marks that the step has since set or removed.
func (f *Frame) takeMoves() []markMove {
	h := f.History
	if h.movingSerial != h.serial {
		return nil
	}
	moves := make([]markMove, 0, len(h.moving))
	for mark, m := range h.moving {
		if m.sets == mark.sets && !f.keepsOwn(mark) {
			before := h.open.startOf(m.from, m.changes)
			moves = append(moves, markMove{mark: mark, sets: m.sets, before: before, after: f.positionOf(mark)})
		}
	}
	h.moving = nil
	return moves
}

// startOf returns where p, a place after the first made of the step's changes,
// was before them. A place on a line that the step put in goes to the line
// after, as it does when the line is taken out again.
func (s *step) startOf(p position, made int) position {
	if p.line == 0 || p.atEOP {
		return p
	}
	for i := made - 1; i >= 0; i-- {
		switch c := &s.changes[i]; {
		case c.kind == lineChanged || p.line < c.line:
		case c.kind == linesExtracted:
			p.line += len(c.texts)
		case p.line >= c.line+c.count:
			p.line -= c.count
		default:
			p.line, p.col = c.line, 1
		}
	}
	return p
}

// isLeft reports whether the mark is still one that undoing the move puts back: it
// was not set or removed since, and is in f unless the move took it elsewhere.
func (m *markMove) isLeft(f *Frame) bool {
	return m.mark.sets == m.sets && (m.after.line == 0 || m.mark.Line.Frame() == f)
}

// pushedMarks are the marks that undoing step pushes off the lines it takes out,
// and that the step did not move there, as they were set since. The step that
// redoes it is to put them back.
type pushedMarks struct {
	frame *Frame
	step  *step
	moves []markMove
	// known are the marks in moves and in the step's own.
	known map[*Mark]bool
}

// newPushedMarks returns none yet for s, dropping the moves of s whose marks have
// been set or removed since, as nothing will put those back.
func (f *Frame) newPushedMarks(s *step) *pushedMarks {
	s.moves = slices.DeleteFunc(s.moves, func(m markMove) bool { return m.sets != m.mark.sets })
	known := make(map[*Mark]bool, len(s.moves))
	for _, m := range s.moves {
		known[m.mark] = true
	}
	return &pushedMarks{frame: f, step: s, known: known}
}

// note notes the marks that undoing change i of the step is about to push. The
// changes before it have been undone, and so now say how to redo them.
func (p *pushedMarks) note(i int) {
	c := &p.step.changes[i]
	if c.kind != linesInjected {
		return
	}
	first, last := p.frame.LineFromNumber(c.line), p.frame.LineFromNumber(c.line+c.count-1)
	for line := range LinesBetween(first, last) {
		for _, mark := range line.Marks() {
			if p.known[mark] || p.frame.keepsOwn(mark) {
				continue
			}
			p.known[mark] = true
			from := p.step.startOf(p.frame.positionOf(mark), i)
			p.moves = append(p.moves, markMove{mark: mark, sets: mark.sets, before: from})
		}
	}
}

// movesBack returns the moves that put the marks back, once the step is undone.
func (p *pushedMarks) movesBack() []markMove {
	for i := range p.moves {
		p.moves[i].after = p.frame.positionOf(p.moves[i].mark)
	}
	return p.moves
}

// undoMoves puts back the marks that moves says were moved, and turns the moves
// into those that redo them.
func (f *Frame) undoMoves(moves []markMove) {
	for i := range moves {
		m := &moves[i]
		if line := f.lineAtPosition(m.before); line != nil && m.isLeft(f) {
			MarkCreate(line, m.before.col, m.mark)
		}
		m.before, m.after = m.after, m.before
	}
}
