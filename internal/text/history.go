package text

import (
	"slices"
	"unsafe"
)

// History records the changes made to a frame's text, a step at a time, so
// that they can be undone and redone. Changes are held by line number and
// column, never by line, as lines are replaced as text is edited. A frame
// with a nil History records nothing.
//
// A history takes at most about as many bytes as its frame's SpaceLimit,
// dropping its oldest steps to stay within it. A step that alone takes more
// cannot be undone, and leaves nothing before it to undo either.
type History struct {
	done   []*step
	undone []*step
	open   *step
	// serial is the step that open belongs to.
	serial int
	// size is what the steps hold, as counted by change.size, and changeCost
	// for each mark they move.
	size int
	// overflowed is the step that outgrew the history, if any, which
	// records nothing more.
	overflowed int
	// stepLost is whether a step has outgrown the history since TakeStepLost
	// was last called.
	stepLost bool
	// moving are the marks that step movingSerial has moved so far.
	moving       map[*Mark]pendingMove
	movingSerial int
}

// NewHistory returns an empty history.
func NewHistory() *History {
	return &History{}
}

// step is the changes one top-level command made to one frame, and the
// frame's state before and after them. Undoing it turns it into the step that
// redoes it.
type step struct {
	changes []change
	moves   []markMove
	before  frameState
	after   frameState
	size    int
}

// frameState is what undoing a step puts back besides the text and the marks it
// moved.
type frameState struct {
	dot          position
	modified     position
	textModified bool
}

// position is a mark's place by line number. A line of 0 is no mark, and
// atEOP a mark on the null line, whose number moves as lines are read in.
type position struct {
	line  int
	col   int
	atEOP bool
}

type changeKind int

const (
	// lineChanged is a line whose text was changed, as edit describes.
	lineChanged changeKind = iota
	// linesInjected is count lines put in from line.
	linesInjected
	// linesExtracted is lines taken out from line; texts holds their text,
	// with the markers of any tabs.
	linesExtracted
)

// change is one change to a frame's text. Undoing it turns it into the change
// that redoes it.
type change struct {
	kind  changeKind
	line  int
	count int
	texts []string
	// breaks are the breaks of the lines taken out.
	breaks []LineBreak
	edit   *lineEdit
}

// size counts the bytes the change takes: its own cost and the text it holds,
// with a byte for its end and its line break for each whole line.
func (c *change) size() int {
	size := changeCost
	for _, t := range c.texts {
		size += len(t) + 1
	}
	size += len(c.breaks) * int(unsafe.Sizeof(BreakDefault))
	if c.edit != nil {
		size += len(c.edit.old)
	}
	return size
}

var (
	// stepSerial numbers the step that BeginStep opened, or is 0 outside
	// any step. Each step gets a number no other has had.
	stepSerial int
	stepsBegun int
	// stepFrame is the frame BeginStep was given, whose state before the
	// step stepBefore holds.
	stepFrame  *Frame
	stepBefore frameState
	// openFrames are the frames with a step open in this step.
	openFrames []*Frame
	// suspended counts the WithoutHistory calls in progress.
	suspended int
)

// BeginStep starts a step, ending any step still open. frame is the frame
// the step's command starts in, so that undoing the step puts back where
// its Dot was before the command moved it.
func BeginStep(frame *Frame) {
	EndStep()
	stepsBegun++
	stepSerial = stepsBegun
	stepFrame = frame
	if frame != nil {
		stepBefore = frame.state()
	}
}

// EndStep ends the step that BeginStep started, keeping it in each history
// it changed, once the tabs that it moved are fitted, and trims the lines the
// step left with slack, but for the line each frame's Dot is on.
func EndStep() {
	FitTabs()
	for _, f := range openFrames {
		f.closeStep()
	}
	openFrames = openFrames[:0]
	stepSerial = 0
	stepFrame = nil
	trimSlack()
}

// KeepOpenStep records the frames that the open step has changed as modified,
// for when the editor stops before the step's command has done so.
func KeepOpenStep() {
	for _, f := range openFrames {
		f.TextModified = true
	}
}

// closeStep keeps the frame's open step, with the frame's state now.
func (f *Frame) closeStep() {
	h := f.History
	if h == nil || h.open == nil {
		return
	}
	h.open.after = f.state()
	h.open.moves = f.takeMoves()
	h.charge(len(h.open.moves)*changeCost, f.SpaceLimit)
	if h.open == nil {
		return
	}
	h.done = append(h.done, h.open)
	h.open = nil
}

// WithoutHistory runs f without recording the changes it makes. It is for
// changes that leave the numbers of the lines already in a frame as they
// were, such as reading more of a file in at its end.
func WithoutHistory(f func()) {
	suspended++
	defer func() { suspended-- }()
	f()
}

// ClearHistory forgets every step of the frame's history, for when lines
// are put in or taken out without being recorded, so that the line numbers
// in the history no longer hold.
func (f *Frame) ClearHistory() {
	if f.History == nil {
		return
	}
	f.History.forget()
	f.restartStep()
}

func (h *History) forget() {
	h.done = nil
	h.undone = nil
	h.open = nil
	h.moving = nil
	h.size = 0
}

// Steps returns how many steps can be undone, counting one still open.
func (h *History) Steps() int {
	if h == nil {
		return 0
	}
	if h.open != nil {
		return len(h.done) + 1
	}
	return len(h.done)
}

// TakeStepLost reports whether a step has outgrown the history, and so cannot
// be undone, since it was last called.
func (h *History) TakeStepLost() bool {
	if h == nil {
		return false
	}
	lost := h.stepLost
	h.stepLost = false
	return lost
}

// RedoSteps returns how many undone steps can be redone.
func (h *History) RedoSteps() int {
	if h == nil {
		return 0
	}
	return len(h.undone)
}

// recorder returns the history that a change to frame f goes in, opening a
// step in it if need be, or nil if the change is not recorded. A change
// made outside any step cannot be undone, and would leave the line numbers
// of earlier steps wrong, so it clears the history.
func (f *Frame) recorder() *History {
	h := f.History
	if h == nil || suspended > 0 {
		return nil
	}
	if stepSerial == 0 {
		h.forget()
		return nil
	}
	if h.overflowed == stepSerial {
		return nil
	}
	if h.open == nil || h.serial != stepSerial {
		f.closeStep()
		before := f.state()
		if f == stepFrame {
			before = stepBefore
		}
		h.open = &step{before: before}
		h.serial = stepSerial
		for _, s := range h.undone {
			h.size -= s.size
		}
		h.undone = nil
		openFrames = append(openFrames, f)
	}
	return h
}

// add puts c in the open step.
func (h *History) add(c change, limit int) {
	h.open.changes = append(h.open.changes, c)
	h.charge(c.size(), limit)
}

// charge counts size more in the open step, then drops the oldest steps while
// the history holds more than limit.
func (h *History) charge(size, limit int) {
	h.open.size += size
	h.size += size
	if h.size <= limit {
		return
	}
	dropped := 0
	for dropped < len(h.done) && h.size > limit {
		h.size -= h.done[dropped].size
		dropped++
	}
	h.done = append(h.done[:0], h.done[dropped:]...)
	if h.size > limit {
		h.forget()
		h.overflowed = stepSerial
		h.stepLost = true
	}
}

// recount counts again what s, one of the history's steps, holds, as undoing
// or redoing it changes that.
func (h *History) recount(s *step) {
	h.size -= s.size
	s.size = len(s.moves) * changeCost
	for i := range s.changes {
		s.size += s.changes[i].size()
	}
	h.size += s.size
}

// Undo undoes the frame's most recent step, including one still open,
// putting back its text, Dot, Modified mark and modified flag, and the marks it
// moved that have not been set since, but for the Equals mark. Redo puts back any
// other mark that this pushes off a line it takes out. It reports whether there
// was a step to undo.
func (f *Frame) Undo() bool {
	h := f.History
	return h != nil && f.replay(&h.done, &h.undone)
}

// Redo redoes the step most recently undone, if no change has been made
// since, and reports whether there was one.
func (f *Frame) Redo() bool {
	h := f.History
	return h != nil && f.replay(&h.undone, &h.done)
}

// replay undoes the last step of from, and puts the step that reverses that on
// to. It reports whether from had a step.
func (f *Frame) replay(from, to *[]*step) bool {
	// Every step must begin and end with tabs that fit, as undoing one does
	// not fit them.
	FitTabs()
	f.closeStep()
	f.History.moving = nil
	last := len(*from) - 1
	if last < 0 {
		return false
	}
	s := (*from)[last]
	*from = (*from)[:last]
	WithoutHistory(func() {
		slices.Reverse(s.changes)
		s.dropMarksSetSince()
		pushed := f.newPushedMarks(s)
		for i := range s.changes {
			pushed.note(i)
			f.undoChange(&s.changes[i])
		}
		f.undoMoves(s.moves)
		s.moves = append(s.moves, pushed.movesBack()...)
		f.restore(s.before)
	})
	s.before, s.after = s.after, s.before
	f.History.recount(s)
	*to = append(*to, s)
	f.restartStep()
	return true
}

// MarkSaved records that the frame has been saved with its text as it is now.
// Its history then leaves it modified wherever undo and redo take it, but for
// back here.
func (f *Frame) MarkSaved() {
	f.TextModified = false
	h := f.History
	if h == nil {
		return
	}
	for _, steps := range [][]*step{h.done, h.undone} {
		for _, s := range steps {
			s.before.textModified, s.after.textModified = true, true
		}
	}
	if h.open != nil {
		h.open.before.textModified = true
		return
	}
	for _, steps := range [][]*step{h.done, h.undone} {
		if n := len(steps); n > 0 {
			steps[n-1].after.textModified = false
		}
	}
	if f == stepFrame {
		stepBefore.textModified = false
	}
}

// restartStep makes the state undo or redo left f in the starting state of
// changes made later in the step that undid or redid, which go in a step
// of their own.
func (f *Frame) restartStep() {
	if f == stepFrame {
		stepBefore = f.state()
	}
}

// undoChange undoes c, turning it into the change that redoes it.
func (f *Frame) undoChange(c *change) {
	switch c.kind {
	case lineChanged:
		f.swapEdit(c)
	case linesInjected:
		c.kind = linesExtracted
		c.texts, c.breaks = f.takeOutLines(c.line, c.count)
	case linesExtracted:
		f.putLines(c.line, c.texts, c.breaks)
		c.kind, c.count, c.texts, c.breaks = linesInjected, len(c.texts), nil, nil
	}
}

// swapEdit undoes c, a change to a line's text, and shows the line.
func (f *Frame) swapEdit(c *change) {
	line := f.LineFromNumber(c.line)
	c.edit.swap(line)
	line.noteSlack()
	display.TextDirtied(f, line)
	line.redraw()
}

// putLines puts lines holding texts, with the breaks given, in before line nr.
func (f *Frame) putLines(nr int, texts []string, breaks []LineBreak) {
	lines := LinesCreate(len(texts))
	for i, text := range texts {
		chars := decodeRaw(text)
		if n := len(chars); n > 0 {
			lines[i].ChangeLength(n)
			lines[i].Str.putChars(chars, 1, n)
			lines[i].Str.Fill(' ', n+1, lines[i].Len())
			lines[i].Used = n
		}
		lines[i].lineBreak = breaks[i]
	}
	LinesInject(lines, f.LineFromNumber(nr))
}

// takeOutLines takes out count lines from line nr, moving their marks to
// the line after, and returns their texts and breaks.
func (f *Frame) takeOutLines(nr, count int) ([]string, []LineBreak) {
	first, last := f.LineFromNumber(nr), f.LineFromNumber(nr+count-1)
	texts, breaks := contentsBetween(first, last)
	MarksSqueeze(first, 1, last.Next(), 1)
	LinesExtract(first, last)
	return texts, breaks
}

// restore puts back the frame's Dot, Modified mark and modified flag. If the
// frame had no such mark but now differs from what was saved since, the mark
// goes at Dot.
func (f *Frame) restore(st frameState) {
	if line := f.lineAtPosition(st.dot); line != nil {
		f.Dot = MarkCreate(line, st.dot.col, f.Dot)
	}
	f.restoreModified(st)
	if f.TextModified && f.Marks[MarkModified] == nil {
		f.ModifiedAtDot()
	}
}

func (f *Frame) restoreModified(st frameState) {
	if line := f.lineAtPosition(st.modified); line != nil {
		f.Marks[MarkModified] = MarkCreate(line, st.modified.col, f.Marks[MarkModified])
	} else {
		f.Marks[MarkModified] = MarkDestroy(f.Marks[MarkModified])
	}
	f.TextModified = st.textModified
}

// lineAtPosition returns the line at p, or nil for no mark. A line beyond
// the end, as lines may have been read in or out since, is the null line.
func (f *Frame) lineAtPosition(p position) *Line {
	switch {
	case p.line == 0:
		return nil
	case p.atEOP:
		return f.eop
	}
	if line := f.LineFromNumber(p.line); line != nil {
		return line
	}
	return f.eop
}

func (f *Frame) state() frameState {
	return frameState{
		dot:          f.positionOf(f.Dot),
		modified:     f.positionOf(f.Marks[MarkModified]),
		textModified: f.TextModified,
	}
}

func (f *Frame) positionOf(m *Mark) position {
	if m == nil || m.Line == nil || m.Line.Frame() != f {
		return position{}
	}
	return position{line: m.Line.Number(), col: m.Col, atEOP: m.Line == f.eop}
}

// recordInject records that count lines from first have been put into its
// frame.
func recordInject(first *Line, count int) {
	frame := first.Frame()
	frame.edits++
	if h := frame.recorder(); h != nil {
		h.add(change{kind: linesInjected, line: first.Number(), count: count}, frame.SpaceLimit)
	}
}

// recordExtract records the lines from first to last, still in their
// frame, before they are taken out.
func recordExtract(first, last *Line) {
	frame := first.Frame()
	frame.edits++
	if h := frame.recorder(); h != nil {
		texts, breaks := contentsBetween(first, last)
		h.add(change{kind: linesExtracted, line: first.Number(), texts: texts, breaks: breaks}, frame.SpaceLimit)
	}
}

func contentsBetween(first, last *Line) (texts []string, breaks []LineBreak) {
	for line := range LinesBetween(first, last) {
		texts = append(texts, line.text())
		breaks = append(breaks, line.lineBreak)
	}
	return texts, breaks
}

// text returns the line's text as encodeRaw does.
func (line *Line) text() string {
	return line.rawText(1, line.Used)
}

func (line *Line) rawText(col, length int) string {
	if length == 0 {
		return ""
	}
	return line.Str.encodeRaw(col-1, col-1+length)
}
