package text

import (
	"slices"
	"strings"
	"unicode/utf8"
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
	// size is what the steps hold, as counted by change.size.
	size int
	// overflowed is the step that outgrew the history, if any, which
	// records nothing more.
	overflowed int
}

// NewHistory returns an empty history.
func NewHistory() *History {
	return &History{}
}

// step is the changes one top-level command made to one frame, and the
// frame's state before them.
type step struct {
	changes []change
	before  frameState
	after   frameState
	size    int
}

// frameState is what undoing a step puts back besides the text.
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
	// linesExtracted is lines taken out from line; texts holds their text.
	linesExtracted
)

type change struct {
	kind  changeKind
	line  int
	count int
	texts []string
	// redo holds, once linesInjected is undone, the text of the lines that
	// redoing it puts back.
	redo []string
	edit *lineEdit
}

// changeCost is about how many bytes a change takes besides its text. Edits
// to a line with less text than that between them are kept as one.
const changeCost = 100

// lineEdit is what an edit replaced in a line: added characters are now at
// col in place of old, and used was the length of the line's text. Undoing it
// swaps the two, which leaves the edit that redoes it. A line is taken to be
// spaces for ever after its text, so old may have more or fewer spaces at the
// end of the line than it had.
type lineEdit struct {
	col   int
	old   []byte
	added int
	used  int
}

// include widens e to take in an edit about to be made to line, which replaces
// removed characters at col with added others. It reports whether the two are
// near enough to be kept as one.
func (e *lineEdit) include(line *Line, col, removed, added int) bool {
	end := e.col + e.added
	if col > end+changeCost || col+removed < e.col-changeCost {
		return false
	}
	if col < e.col {
		e.old = slices.Concat([]byte(line.padded(col, e.col-col)), e.old)
	}
	newEnd := max(end, col+removed)
	e.old = append(e.old, line.padded(end, newEnd-end)...)
	e.col = min(e.col, col)
	e.added = newEnd - e.col - removed + added
	return true
}

// swap puts back the text that e holds, leaving e to hold what it replaced.
func (e *lineEdit) swap(line *Line) {
	oldLen := utf8.RuneCount(e.old)
	tail := e.col + e.added
	tailLen := max(line.Used+1-tail, 0)
	replaced := []byte(line.padded(e.col, min(e.added, max(line.Used+1-e.col, 0))))
	textEnd := min(e.col-1+oldLen+tailLen, e.used)

	if e.used > line.Len() {
		line.ChangeLength(e.used)
	}
	line.Str.Copy(&line.Str, tail, min(tailLen, textEnd+1-e.col-oldLen), e.col+oldLen)
	line.Str.FillCopyString(string(e.old), e.col, min(oldLen, textEnd+1-e.col), ' ')
	line.Str.Fill(' ', textEnd+1, max(line.Used, e.used))

	e.old, e.added = replaced, oldLen
	line.Used, e.used = e.used, line.Used
}

// size counts the bytes the change takes: its own cost and the text it holds,
// with a line break for each whole line.
func (c *change) size() int {
	size := changeCost
	for _, texts := range [][]string{c.texts, c.redo} {
		for _, t := range texts {
			size += len(t) + 1
		}
	}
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
// it changed, and trims the lines the step left with slack, but for the line
// each frame's Dot is on.
func EndStep() {
	for _, f := range openFrames {
		f.closeStep()
	}
	openFrames = openFrames[:0]
	stepSerial = 0
	stepFrame = nil
	trimSlack()
}

// closeStep keeps the frame's open step, with the frame's state now.
func (f *Frame) closeStep() {
	h := f.History
	if h == nil || h.open == nil {
		return
	}
	h.open.after = f.state()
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
	}
}

// recount counts again what s, one of the history's steps, holds, as undoing
// or redoing it changes that.
func (h *History) recount(s *step) {
	h.size -= s.size
	s.size = 0
	for i := range s.changes {
		s.size += s.changes[i].size()
	}
	h.size += s.size
}

// Undo undoes the frame's most recent step, including one still open,
// putting back its text, Dot, Modified mark and modified flag. It reports
// whether there was a step to undo.
func (f *Frame) Undo() bool {
	h := f.History
	if h == nil {
		return false
	}
	f.closeStep()
	if len(h.done) == 0 {
		return false
	}
	s := h.done[len(h.done)-1]
	h.done = h.done[:len(h.done)-1]
	WithoutHistory(func() {
		for i := len(s.changes) - 1; i >= 0; i-- {
			f.revert(&s.changes[i])
		}
		f.restore(s.before)
	})
	h.recount(s)
	h.undone = append(h.undone, s)
	f.restartStep()
	return true
}

// Redo redoes the step most recently undone, if no change has been made
// since, and reports whether there was one.
func (f *Frame) Redo() bool {
	h := f.History
	if h == nil {
		return false
	}
	f.closeStep()
	if len(h.undone) == 0 {
		return false
	}
	s := h.undone[len(h.undone)-1]
	h.undone = h.undone[:len(h.undone)-1]
	WithoutHistory(func() {
		for i := range s.changes {
			f.reapply(&s.changes[i])
		}
		f.restore(s.after)
	})
	h.recount(s)
	h.done = append(h.done, s)
	f.restartStep()
	return true
}

// restartStep makes the state undo or redo left f in the starting state of
// changes made later in the step that undid or redid, which go in a step
// of their own.
func (f *Frame) restartStep() {
	if f == stepFrame {
		stepBefore = f.state()
	}
}

func (f *Frame) revert(c *change) {
	switch c.kind {
	case lineChanged:
		f.swapEdit(c)
	case linesInjected:
		c.redo = f.takeOutLines(c.line, c.count)
	case linesExtracted:
		f.putLines(c.line, c.texts)
	}
}

func (f *Frame) reapply(c *change) {
	switch c.kind {
	case lineChanged:
		f.swapEdit(c)
	case linesInjected:
		f.putLines(c.line, c.redo)
		c.redo = nil
	case linesExtracted:
		f.takeOutLines(c.line, len(c.texts))
	}
}

// swapEdit undoes or redoes c, a change to a line's text, and shows it.
func (f *Frame) swapEdit(c *change) {
	line := f.LineFromNumber(c.line)
	c.edit.swap(line)
	line.noteSlack()
	display.TextDirtied(f, line)
	if line.ScrRowNr() != 0 {
		display.LineRedrawn(line)
	}
}

// putLines puts lines holding texts in before line nr.
func (f *Frame) putLines(nr int, texts []string) {
	lines := LinesCreate(len(texts))
	for i, text := range texts {
		if n := utf8.RuneCountInString(text); n > 0 {
			lines[i].ChangeLength(n)
			lines[i].Str.FillCopyString(text, 1, lines[i].Len(), ' ')
			lines[i].Used = n
		}
	}
	LinesInject(lines, f.LineFromNumber(nr))
}

// takeOutLines takes out count lines from line nr, moving their marks to
// the line after, and returns their texts.
func (f *Frame) takeOutLines(nr, count int) []string {
	first, last := f.LineFromNumber(nr), f.LineFromNumber(nr+count-1)
	texts := make([]string, 0, count)
	for line := range LinesBetween(first, last) {
		texts = append(texts, line.text())
	}
	MarksSqueeze(first, 1, last.Next(), 1)
	LinesExtract(first, last)
	return texts
}

// restore puts back the frame's Dot, Modified mark and modified flag.
func (f *Frame) restore(st frameState) {
	if line := f.lineAtPosition(st.dot); line != nil {
		f.Dot = MarkCreate(line, st.dot.col, f.Dot)
	}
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

// recordLineChange records that removed characters of line at col are about to
// be replaced with added others. removed may run past the end of the text.
func recordLineChange(line *Line, col, removed, added int) {
	frame := line.Frame()
	if frame == nil {
		return
	}
	h := frame.recorder()
	if h == nil {
		return
	}
	removed = min(removed, max(line.Used+1-col, 0))
	nr := line.Number()
	if n := len(h.open.changes); n > 0 {
		last := &h.open.changes[n-1]
		if last.kind == lineChanged && last.line == nr {
			size := last.size()
			if last.edit.include(line, col, removed, added) {
				h.charge(last.size()-size, frame.SpaceLimit)
				return
			}
		}
	}
	edit := &lineEdit{col: col, old: []byte(line.padded(col, removed)), added: added, used: line.Used}
	h.add(change{kind: lineChanged, line: nr, edit: edit}, frame.SpaceLimit)
}

// recordInject records that count lines from first have been put into its
// frame.
func recordInject(first *Line, count int) {
	frame := first.Frame()
	if h := frame.recorder(); h != nil {
		h.add(change{kind: linesInjected, line: first.Number(), count: count}, frame.SpaceLimit)
	}
}

// recordExtract records the lines from first to last, still in their
// frame, before they are taken out.
func recordExtract(first, last *Line) {
	frame := first.Frame()
	h := frame.recorder()
	if h == nil {
		return
	}
	var texts []string
	for line := range LinesBetween(first, last) {
		texts = append(texts, line.text())
	}
	h.add(change{kind: linesExtracted, line: first.Number(), texts: texts}, frame.SpaceLimit)
}

func (line *Line) text() string {
	if line.Used == 0 {
		return ""
	}
	return line.Str.Slice(1, line.Used)
}

// padded returns length characters from col, taking those past the end of the
// text to be spaces.
func (line *Line) padded(col, length int) string {
	inText := min(length, max(line.Used+1-col, 0))
	return line.Str.Slice(col, inText) + strings.Repeat(" ", length-inText)
}
