package text

// The errors Frame.Check reports, one per way a frame's lines and the index
// holding them can be inconsistent.
const (
	DbgFirstNotAtTop    Error = "First Not at Top."
	DbgInvalidBlink     Error = "Incorrect blink."
	DbgInvalidFramePtr  Error = "Invalid frame ptr."
	DbgInvalidLineIndex Error = "Invalid line index."
	DbgLastNotAtEnd     Error = "Last not at end."
	DbgLinePtrIsNil     Error = "Line ptr is nil."
)

// Check reports whether the frame's lines and the index that holds them
// are linked and counted consistently. It returns the first problem found.
func (f *Frame) Check() error {
	if f.index == nil || f.index.parent != nil {
		return DbgInvalidLineIndex
	}
	if f.eop == nil {
		return DbgLinePtrIsNil
	}
	first := f.FirstLine()
	if first.blink != nil {
		return DbgFirstNotAtTop
	}
	var prev *Line
	for line := first; line != nil; line = line.flink {
		if line.blink != prev {
			return DbgInvalidBlink
		}
		if line.node == nil || line.node.frame != f {
			return DbgInvalidFramePtr
		}
		if line.slot < 0 || int(line.slot) >= len(line.node.leaf) || line.node.leaf[line.slot] != line {
			return DbgInvalidLineIndex
		}
		prev = line
	}
	if prev != f.eop {
		return DbgLastNotAtEnd
	}
	return f.checkIndex(first)
}

// checkIndex reports whether the frame's index holds its lines in order
// from first, all at the same depth, with each node's frame, count, parent
// and slot right.
func (f *Frame) checkIndex(first *Line) error {
	root := f.index
	next := first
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
			for _, line := range n.leaf {
				if line != next {
					return false
				}
				next = line.flink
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
	if !walk(root, 0) || next != nil {
		return DbgInvalidLineIndex
	}
	return nil
}
