package text

// MarkArray represents an array of mark pointers
type MarkArray [MaxMarkNumber + 1]*Mark

// Frame is the part of a frame that the text operations work on: its
// lines, marks and the layout they need to report changes to the display.
// Owner is the Frame that embeds it, so code holding a line can find the
// editor's frame through line.Group.Frame.Owner.
type Frame struct {
	FirstGroup   *Group
	LastGroup    *Group
	Dot          *Mark
	Marks        MarkArray
	ScrWidth     int
	ScrOffset    int
	SpaceLimit   int
	SpaceLeft    int
	TextModified bool
	MarginLeft   int
	MarginRight  int
	Options      FrameOptions
	Owner        any
}

// Group represents a group of lines
type Group struct {
	flink       *Group
	blink       *Group
	Frame       *Frame
	FirstLine   *Line
	LastLine    *Line
	FirstLineNr int
	NrLines     int
}

// Line represents a line header
type Line struct {
	flink    *Line
	blink    *Line
	Group    *Group
	OffsetNr int
	Marks    []*Mark
	Str      *Str
	Used     int
	ScrRowNr int
	// GutterNr is the number last drawn beside the line on screen, so the
	// screen can find the numbers that lines inserted or removed above have
	// made wrong.
	GutterNr int
	// HlState is the syntax engine's state at the end of the line, which
	// only the engine reads. HlRuns are the line's coloured runs, in order
	// of their start; nil means the line is not highlighted.
	HlState any
	HlRuns  []StyleRun
}

// StyleRun is a run of a line drawn in one terminal style. It starts at
// code point Start, counted from 0, and lasts until the next run starts.
type StyleRun struct {
	Start int
	Style int
}

// Len returns the length of the line's buffer, 0 if it has none.
func (line *Line) Len() int {
	if line.Str == nil {
		return 0
	}
	return line.Str.Len()
}

// Next returns the line after l, or nil if l is the last in its frame. The
// last line of a frame is its end-of-page sentinel, so Next is nil only
// there.
func (line *Line) Next() *Line {
	return line.flink
}

// Prev returns the line before l, or nil if l is the first in its frame.
func (line *Line) Prev() *Line {
	return line.blink
}

// Next returns the group after g, or nil if g is the last in its frame.
func (g *Group) Next() *Group {
	return g.flink
}

// Prev returns the group before g, or nil if g is the first in its frame.
func (g *Group) Prev() *Group {
	return g.blink
}

// FirstLine returns the frame's first line, or nil if the frame has no
// groups, which happens only while it is being destroyed.
func (f *Frame) FirstLine() *Line {
	if f.FirstGroup == nil {
		return nil
	}
	return f.FirstGroup.FirstLine
}

// LastLine returns the frame's last line, its end-of-page sentinel, or nil
// if the frame has no groups.
func (f *Frame) LastLine() *Line {
	if f.LastGroup == nil {
		return nil
	}
	return f.LastGroup.LastLine
}

// Lines iterates over every line in the frame from the first, including the
// end-of-page sentinel last. The successor is read before the body runs, so
// the body may unlink the line it is given.
func (f *Frame) Lines() func(func(*Line) bool) {
	return func(yield func(*Line) bool) {
		for line := f.FirstLine(); line != nil; {
			next := line.flink
			if !yield(line) {
				return
			}
			line = next
		}
	}
}

// LinesFrom iterates forwards from line to the end of the frame, on the same
// terms as Lines.
func LinesFrom(line *Line) func(func(*Line) bool) {
	return func(yield func(*Line) bool) {
		for line != nil {
			next := line.flink
			if !yield(line) {
				return
			}
			line = next
		}
	}
}

// LinesBetween iterates forwards from first up to and including last, on the
// same terms as Lines. It stops at the end of the frame if last is not
// reached, so passing a last that does not follow first walks to the end.
func LinesBetween(first, last *Line) func(func(*Line) bool) {
	return func(yield func(*Line) bool) {
		for line := first; line != nil; {
			next := line.flink
			if !yield(line) {
				return
			}
			if line == last {
				return
			}
			line = next
		}
	}
}

// Groups iterates over the frame's groups from the first, on the same terms
// as Lines.
func (f *Frame) Groups() func(func(*Group) bool) {
	return func(yield func(*Group) bool) {
		for group := f.FirstGroup; group != nil; {
			next := group.flink
			if !yield(group) {
				return
			}
			group = next
		}
	}
}
