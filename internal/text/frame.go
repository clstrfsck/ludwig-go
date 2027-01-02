package text

// MarkArray represents an array of mark pointers
type MarkArray [MaxMarkNumber + 1]*Mark

// Frame is the part of a frame that the text operations work on: its
// lines, marks and the layout they need to report changes to the display.
// Owner is the Frame that embeds it, so code holding a line can find the
// editor's frame through line.Frame().Owner.
type Frame struct {
	Dot          *Mark
	Marks        MarkArray
	ScrWidth     int
	ScrOffset    int
	SpaceLimit   int
	SpaceLeft    int
	TextModified bool
	// edits counts the changes made to the text.
	edits       int
	MarginLeft  int
	MarginRight int
	Options     FrameOptions
	Indent      Indentation
	// TabWidth is how far apart the tab stops of the frame's file are, or 0
	// for DefaultTabWidth.
	TabWidth int
	Owner    any
	// History records the frame's changes for undo, or is nil if they are
	// not kept.
	History *History
	index   *indexNode
	eop     *Line
	// slack lists the lines to trim when the step ends. It may hold a line
	// more than once, or one that has since left the frame.
	slack []*Line
	// unfit lists the lines whose tabs FitTabs is to fit, on the same terms.
	unfit []*Line
}

// Line represents a line header
type Line struct {
	node      *indexNode
	Str       Str
	Used      int
	extra     *lineExtras
	lineBreak LineBreak
	// slot is the line's place in its index node, and scrRowNr the screen
	// row it is drawn on, 0 if none. They are 16-bit, plenty for either,
	// so that the line fits in 64 bytes.
	slot     int16
	scrRowNr int16
}

// ScrRowNr returns the screen row the line is drawn on, 0 if none.
func (line *Line) ScrRowNr() int {
	return int(line.scrRowNr)
}

// SetScrRowNr records the screen row the line is drawn on, 0 for none.
func (line *Line) SetScrRowNr(row int) {
	line.scrRowNr = int16(row)
}

// StyleRun is a run of a line drawn in one terminal style. It starts at
// code point Start, counted from 0, and lasts until the next run starts.
type StyleRun struct {
	Start int
	Style int
}

// Len returns the length of the line's buffer, 0 if it has none.
func (line *Line) Len() int {
	return line.Str.Len()
}

// Next returns the line after l, or nil if l is the last in its frame or is
// in no frame. The last line of a frame is its end-of-page sentinel, so in a
// frame Next is nil only there.
func (line *Line) Next() *Line {
	if n := line.node; n != nil && int(line.slot)+1 < len(n.leaf) {
		return n.leaf[line.slot+1]
	}
	return line.nextAcross()
}

// nextAcross returns the line after line when it is not in line's node.
// Not inlined, so that Next, which walks every line of a frame, stays small
// enough to be.
//
//go:noinline
func (line *Line) nextAcross() *Line {
	if line.node == nil {
		return nil
	}
	if n := line.node.nextBottom(); n != nil {
		return n.leaf[0]
	}
	return nil
}

// Prev returns the line before l, or nil if l is the first in its frame or
// is in no frame.
func (line *Line) Prev() *Line {
	if n := line.node; n != nil && line.slot > 0 {
		return n.leaf[line.slot-1]
	}
	return line.prevAcross()
}

// prevAcross returns the line before line when it is not in line's node.
// Not inlined, for the same reason as nextAcross.
//
//go:noinline
func (line *Line) prevAcross() *Line {
	if line.node == nil {
		return nil
	}
	if n := line.node.prevBottom(); n != nil {
		return n.leaf[len(n.leaf)-1]
	}
	return nil
}

// Frame returns the frame that holds line, or nil if no frame does.
func (line *Line) Frame() *Frame {
	if line.node == nil {
		return nil
	}
	return line.node.frame
}

// CreateEOP gives a frame with no lines its end-of-page line, which every
// frame has as its last, and returns it.
func (f *Frame) CreateEOP() *Line {
	eop := &Line{}
	f.index = &indexNode{frame: f, leaf: []*Line{eop}, lines: 1}
	eop.node = f.index
	f.eop = eop
	return eop
}

// DestroyEOP takes away a frame's end-of-page line, once every other line
// has been taken out, leaving it with no lines.
func (f *Frame) DestroyEOP() {
	f.index, f.eop = nil, nil
}

// FirstLine returns the frame's first line, or nil if the frame has no
// lines, which happens only while it is being created or destroyed.
func (f *Frame) FirstLine() *Line {
	n := f.index
	if n == nil {
		return nil
	}
	for !n.isBottom() {
		n = n.children[0]
	}
	return n.leaf[0]
}

// LastLine returns the frame's last line, its end-of-page sentinel, or nil
// if the frame has no lines.
func (f *Frame) LastLine() *Line {
	return f.eop
}

// Lines iterates over every line in the frame from the first, including the
// end-of-page sentinel last. Each line's successor, as Next gives it, is
// read before the body runs and the walk goes on from it, so the body may
// take out the line it is given or change the frame elsewhere.
func (f *Frame) Lines() func(func(*Line) bool) {
	return LinesBetween(f.FirstLine(), nil)
}

// LinesBetween iterates forwards from first up to and including last, on the
// same terms as Lines. It stops at the end of the frame if last is not
// reached, so passing a last that does not follow first walks to the end.
//
// The lines are taken from their bottom nodes' lists rather than through
// Next, which must read each line before it can find the next and so takes
// about three times as long.
func LinesBetween(first, last *Line) func(func(*Line) bool) {
	return func(yield func(*Line) bool) {
		line := first
		for line != nil {
			n := line.node
			if n == nil {
				yield(line)
				return
			}
			leaf := n.leaf
			i := int(line.slot)
			line = nil
			for ; i < len(leaf); i++ {
				cur := leaf[i]
				if i+1 == len(leaf) {
					line = cur.nextAcross()
					if !yield(cur) || cur == last {
						return
					}
					break
				}
				next := leaf[i+1]
				if !yield(cur) || cur == last {
					return
				}
				// The index changes a node's lines only by changing the
				// list's length, giving it a new array, or setting it to
				// nil, so a list with the same array and length that still
				// has next in its place still holds the lines after it.
				// Otherwise the walk goes on from wherever next now is.
				if len(n.leaf) != len(leaf) || &n.leaf[0] != &leaf[0] || leaf[i+1] != next {
					line = next
					break
				}
			}
		}
	}
}

// ModifiedAt records that the frame's text has changed, and moves its Modified
// mark to column col of line, which must be in the frame.
func (f *Frame) ModifiedAt(line *Line, col int) {
	f.TextModified = true
	f.Marks[MarkModified] = MarkCreate(line, col, f.Marks[MarkModified])
}

// ModifiedAtDot is ModifiedAt for a change that ends at Dot.
func (f *Frame) ModifiedAtDot() {
	f.ModifiedAt(f.Dot.Line, f.Dot.Col)
}

// Edits returns a count that goes up whenever the frame's text is edited, even to
// what it was before.
func (f *Frame) Edits() int {
	return f.edits
}

// ModifiedAtDotSince is ModifiedAtDot if the frame's text has been edited since
// Edits returned edits, and otherwise does nothing.
func (f *Frame) ModifiedAtDotSince(edits int) {
	if f.edits != edits {
		f.ModifiedAtDot()
	}
}

// KeepModified returns a function that puts back the modified flag and the
// Modified mark as they are now, for an edit that leaves the text as it was.
func (f *Frame) KeepModified() (restore func()) {
	before := f.state()
	return func() { f.restoreModified(before) }
}
