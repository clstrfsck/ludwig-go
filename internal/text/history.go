package text

// History records the changes made to a frame's text, a step at a time, so
// that they can be undone. Changes are held by line number and column,
// never by line, as lines are replaced as text is edited. A frame with a
// nil History records nothing.
type History struct {
	done []*step
	open *step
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
}

var (
	// stepSerial numbers the step that BeginStep opened, or is 0 outside
	// any step.
	stepSerial int
	// stepFrame is the frame BeginStep was given, whose state before the
	// step stepBefore holds.
	stepFrame  *Frame
	stepBefore frameState
	// openHistories are the histories with a step open in this step.
	openHistories []*History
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
	for _, h := range openHistories {
		if h.open != nil && h.serial == stepSerial {
			h.done = append(h.done, h.open)
			h.open = nil
		}
	}
	openHistories = openHistories[:0]
	stepSerial = 0
	stepFrame = nil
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
	h.open = nil
}

// Steps returns how many steps can be undone.
func (h *History) Steps() int {
	if h == nil {
		return 0
	}
	return len(h.done)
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
		before := f.state()
		if f == stepFrame {
			before = stepBefore
		}
		h.open = &step{before: before}
		h.serial = stepSerial
		openHistories = append(openHistories, h)
	}
	return h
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
