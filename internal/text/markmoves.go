package text

// markMove is where a step moved a mark from and to, by the numbers that the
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
