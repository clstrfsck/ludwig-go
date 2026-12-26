package text

// The errors Frame.Check reports, one per way a frame's lines and the index
// holding them can be inconsistent.
const (
	DbgInvalidBlink     Error = "Incorrect blink."
	DbgInvalidFramePtr  Error = "Invalid frame ptr."
	DbgInvalidLineIndex Error = "Invalid line index."
	DbgLastNotAtEnd     Error = "Last not at end."
	DbgLinePtrIsNil     Error = "Line ptr is nil."
)

// Check reports whether the frame's lines and the index that holds them
// are placed and counted consistently. It returns the first problem found.
func (f *Frame) Check() error {
	if f.index == nil || f.index.parent != nil {
		return DbgInvalidLineIndex
	}
	if f.eop == nil {
		return DbgLinePtrIsNil
	}
	var last *Line
	for _, line := range f.index.allLines() {
		if line.node == nil || line.node.frame != f {
			return DbgInvalidFramePtr
		}
		if line.slot < 0 || int(line.slot) >= len(line.node.leaf) || line.node.leaf[line.slot] != line {
			return DbgInvalidLineIndex
		}
		last = line
	}
	if last != f.eop {
		return DbgLastNotAtEnd
	}
	return f.checkIndex()
}

// allLines returns the lines under n in order, trusting nothing but the
// nodes' lists of children and lines.
func (n *indexNode) allLines() []*Line {
	if n.isBottom() {
		return n.leaf
	}
	var lines []*Line
	for _, child := range n.children {
		lines = append(lines, child.allLines()...)
	}
	return lines
}

// checkIndex reports whether the frame's index holds its lines all at the
// same depth, with each node's frame, count, parent and slot, and each
// line's node and slot, right.
func (f *Frame) checkIndex() error {
	root := f.index
	bottom := -1
	var walk func(n *indexNode, depth int) bool
	walk = func(n *indexNode, depth int) bool {
		if n.frame != f || n.size() == 0 || n.size() > indexFanout {
			return false
		}
		lines := 0
		if n.isBottom() {
			if bottom < 0 {
				bottom = depth
			}
			if depth != bottom {
				return false
			}
			for i, line := range n.leaf {
				if line.node != n || int(line.slot) != i {
					return false
				}
			}
			lines = len(n.leaf)
		} else {
			for i, child := range n.children {
				if child.parent != n || child.slot != i || !walk(child, depth+1) {
					return false
				}
				lines += child.lines
			}
		}
		return lines == n.lines
	}
	if !walk(root, 0) {
		return DbgInvalidLineIndex
	}
	return nil
}
