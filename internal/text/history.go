package text

import "unicode/utf8"

// History records the changes made to a frame's text, a step at a time, so
// that they can be undone and redone. Changes are held by line number and
// column, never by line, as lines are replaced as text is edited. A frame
// with a nil History records nothing.
type History struct {
	done   []*step
	undone []*step
	open   *step
	// serial is the step that open belongs to.
	serial int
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
	// lineChanged is a line whose text was changed; texts holds the text
	// before.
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
	// redo holds, once the change is undone, the text that redoing it
	// puts back: the line's text after the change, or the lines injected.
	redo []string
}

var (
	// stepSerial numbers the step that BeginStep opened, or is 0 outside
	// any step.
	stepSerial int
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
	stepSerial++
	stepFrame = frame
	if frame != nil {
		stepBefore = frame.state()
	}
}

// EndStep ends the step that BeginStep started, keeping it in each history
// it changed.
func EndStep() {
	for _, f := range openFrames {
		f.closeStep()
	}
	openFrames = openFrames[:0]
	stepSerial = 0
	stepFrame = nil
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

// Clear forgets every step.
func (h *History) Clear() {
	h.done = nil
	h.undone = nil
	h.open = nil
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
		h.Clear()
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
		h.undone = nil
		openFrames = append(openFrames, f)
	}
	return h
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
		line := f.LineFromNumber(c.line)
		c.redo = []string{line.text()}
		setText(line, c.texts[0])
	case linesInjected:
		c.redo = f.takeOutLines(c.line, c.count)
	case linesExtracted:
		f.putLines(c.line, c.texts)
	}
}

func (f *Frame) reapply(c *change) {
	switch c.kind {
	case lineChanged:
		setText(f.LineFromNumber(c.line), c.redo[0])
	case linesInjected:
		f.putLines(c.line, c.redo)
	case linesExtracted:
		f.takeOutLines(c.line, len(c.texts))
	}
}

// setText replaces the text of line, which is in a frame, and shows it.
func setText(line *Line, text string) {
	fill(line, text)
	display.TextDirtied(line.Frame(), line)
	if line.ScrRowNr != 0 {
		display.LineRedrawn(line)
	}
}

func fill(line *Line, text string) {
	n := utf8.RuneCountInString(text)
	if n > line.Len() {
		line.ChangeLength(n)
	}
	if line.Len() > 0 {
		line.Str.FillCopyString(text, 1, line.Len(), ' ')
	}
	line.Used = n
}

// putLines puts lines holding texts in before line nr.
func (f *Frame) putLines(nr int, texts []string) {
	first, last := LinesCreate(len(texts))
	line := first
	for _, text := range texts {
		fill(line, text)
		line = line.flink
	}
	LinesInject(first, last, f.LineFromNumber(nr))
}

// takeOutLines takes out count lines from line nr, moving their marks to
// the line after, and returns their texts.
func (f *Frame) takeOutLines(nr, count int) []string {
	first, last := f.LineFromNumber(nr), f.LineFromNumber(nr+count-1)
	texts := make([]string, 0, count)
	for line := range LinesBetween(first, last) {
		texts = append(texts, line.text())
	}
	MarksSqueeze(first, 1, last.flink, 1)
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

// recordLineChange records the text of line, which is in a frame, before
// it is changed. A run of changes to the same line needs only the text
// before the first.
func recordLineChange(line *Line) {
	frame := line.Frame()
	if frame == nil {
		return
	}
	h := frame.recorder()
	if h == nil {
		return
	}
	nr := line.Number()
	if n := len(h.open.changes); n > 0 {
		last := &h.open.changes[n-1]
		if last.kind == lineChanged && last.line == nr {
			return
		}
	}
	h.open.changes = append(h.open.changes, change{
		kind:  lineChanged,
		line:  nr,
		texts: []string{line.text()},
	})
}

// recordInject records that count lines from first have been put into its
// frame.
func recordInject(first *Line, count int) {
	if h := first.Frame().recorder(); h != nil {
		h.open.changes = append(h.open.changes, change{kind: linesInjected, line: first.Number(), count: count})
	}
}

// recordExtract records the lines from first to last, still in their
// frame, before they are taken out.
func recordExtract(first, last *Line) {
	h := first.Frame().recorder()
	if h == nil {
		return
	}
	var texts []string
	for line := range LinesBetween(first, last) {
		texts = append(texts, line.text())
	}
	h.open.changes = append(h.open.changes, change{kind: linesExtracted, line: first.Number(), texts: texts})
}

func (line *Line) text() string {
	if line.Used == 0 {
		return ""
	}
	return line.Str.Slice(1, line.Used)
}
