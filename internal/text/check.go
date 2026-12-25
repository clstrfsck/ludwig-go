package text

// The errors Frame.Check reports, one per way a frame's lines and the groups
// holding them can be inconsistent.
const (
	DbgFirstNotAtTop    Error = "First Not at Top."
	DbgInvalidBlink     Error = "Incorrect blink."
	DbgInvalidFramePtr  Error = "Invalid frame ptr."
	DbgInvalidGroupPtr  Error = "Invalid group ptr."
	DbgInvalidLineIndex Error = "Invalid line index."
	DbgInvalidNrLines   Error = "Invalid nr lines."
	DbgInvalidOffsetNr  Error = "Invalid offset nr."
	DbgLastNotAtEnd     Error = "Last not at end."
	DbgLinePtrIsNil     Error = "Line ptr is nil."
)

// Check reports whether the frame's lines, the groups that hold them and
// the index that counts them are linked and counted consistently. It
// returns the first problem found.
func (f *Frame) Check() error {
	if f.firstGroup == nil || f.lastGroup == nil {
		return DbgInvalidGroupPtr
	}
	if f.firstGroup.blink != nil {
		return DbgFirstNotAtTop
	}
	if f.lastGroup.flink != nil {
		return DbgLastNotAtEnd
	}
	var prevGroup *lineGroup
	var prevLine *Line
	line := f.firstGroup.firstLine
	for group := f.firstGroup; group != nil; group = group.flink {
		if group.blink != prevGroup {
			return DbgInvalidBlink
		}
		if group.frame != f {
			return DbgInvalidFramePtr
		}
		if group.firstLine == nil || group.lastLine == nil {
			return DbgLinePtrIsNil
		}
		if group.firstLine != line {
			return DbgFirstNotAtTop
		}
		count := 0
		for end := group.lastLine.flink; line != end; line = line.flink {
			if line == nil {
				return DbgLinePtrIsNil
			}
			if line.blink != prevLine {
				return DbgInvalidBlink
			}
			if line.group != group {
				return DbgInvalidGroupPtr
			}
			if line.offsetNr != count {
				return DbgInvalidOffsetNr
			}
			count++
			prevLine = line
		}
		if group.lastLine != prevLine {
			return DbgLastNotAtEnd
		}
		if group.nrLines != count {
			return DbgInvalidNrLines
		}
		prevGroup = group
	}
	if prevGroup != f.lastGroup || line != nil {
		return DbgLastNotAtEnd
	}
	return f.checkIndex()
}

// checkIndex reports whether the frame's index holds its groups in order,
// all at the same depth, with each node's count, parent and slot right.
func (f *Frame) checkIndex() error {
	root := f.index
	if root == nil || root.parent != nil {
		return DbgInvalidLineIndex
	}
	next := f.firstGroup
	bottom := -1
	var walk func(n *indexNode, depth int) bool
	walk = func(n *indexNode, depth int) bool {
		if n.size() > indexFanout || (n.size() == 0 && n != root) {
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
			for i, g := range n.groups {
				if g != next || g.parent != n || g.slot != i {
					return false
				}
				lines += g.nrLines
				next = g.flink
			}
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
