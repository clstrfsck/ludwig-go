package text

import "slices"

// indexFanout is the most lines a bottom node holds, and the most children
// any other node holds. It is a variable so that tests can build deep trees
// from a few lines.
var indexFanout = 64

// indexNode is a node of a frame's line index, a B-tree that holds the
// frame's lines in order and counts the lines under each node. A line's
// number is its slot plus the counts before it on its path to the root, and
// the line with a number is found by going down by counts, both in time
// that grows with the depth of the tree rather than with the frame's
// length. Bottom nodes hold lines; the others hold nodes.
type indexNode struct {
	frame    *Frame
	parent   *indexNode
	slot     int
	lines    int
	children []*indexNode
	leaf     []*Line
}

func (n *indexNode) isBottom() bool {
	return n.children == nil
}

func (n *indexNode) size() int {
	if n.isBottom() {
		return len(n.leaf)
	}
	return len(n.children)
}

// nextBottom returns the bottom node after the bottom node n, or nil if n
// is the last. Climbing to the first node with a sibling after it and down
// that sibling's first children is short on average, as it happens only
// once for every bottom node's lines.
func (n *indexNode) nextBottom() *indexNode {
	for n.parent != nil && n.slot == len(n.parent.children)-1 {
		n = n.parent
	}
	if n.parent == nil {
		return nil
	}
	n = n.parent.children[n.slot+1]
	for !n.isBottom() {
		n = n.children[0]
	}
	return n
}

// prevBottom returns the bottom node before the bottom node n, or nil if n
// is the first.
func (n *indexNode) prevBottom() *indexNode {
	for n.parent != nil && n.slot == 0 {
		n = n.parent
	}
	if n.parent == nil {
		return nil
	}
	n = n.parent.children[n.slot-1]
	for !n.isBottom() {
		n = n.children[len(n.children)-1]
	}
	return n
}

// addLines adds count, which may be negative, to the lines counted by n and
// every node above it.
func (n *indexNode) addLines(count int) {
	for ; n != nil; n = n.parent {
		n.lines += count
	}
}

// renumberSlots sets the node and slot of n's lines or children from
// position at.
func renumberSlots(n *indexNode, at int) {
	if n.isBottom() {
		for i := at; i < len(n.leaf); i++ {
			n.leaf[i].node, n.leaf[i].slot = n, int32(i)
		}
		return
	}
	for i := at; i < len(n.children); i++ {
		n.children[i].parent, n.children[i].slot = n, i
	}
}

// insertLines puts count lines, linked from first, into the bottom node n
// from slot at. If they do not fit, n's lines and the new ones are dealt out
// in order to as many nodes as they need, each slice made at its size, so
// that reading in a large file allocates no more than it keeps.
func (f *Frame) insertLines(n *indexNode, at int, first *Line, count int) {
	total := len(n.leaf) + count
	if total <= indexFanout {
		n.leaf = slices.Grow(n.leaf, count)[:total]
		copy(n.leaf[at+count:], n.leaf[at:total-count])
		line := first
		for i := at; i < at+count; i++ {
			n.leaf[i] = line
			line = line.flink
		}
		renumberSlots(n, at)
		n.addLines(count)
		return
	}
	old := n.leaf
	next := first
	lineAt := func(i int) *Line {
		switch {
		case i < at:
			return old[i]
		case i < at+count:
			line := next
			next = next.flink
			return line
		default:
			return old[i-count]
		}
	}
	n.addLines(count)
	parts := (total + indexFanout - 1) / indexFanout
	var siblings []*indexNode
	i := 0
	for part := range parts {
		size := total*(part+1)/parts - total*part/parts
		leaf := make([]*Line, size)
		for j := range leaf {
			leaf[j] = lineAt(i)
			i++
		}
		if part == 0 {
			n.leaf = leaf
			n.lines = size
			renumberSlots(n, 0)
			continue
		}
		sibling := &indexNode{frame: f, leaf: leaf, lines: size}
		renumberSlots(sibling, 0)
		siblings = append(siblings, sibling)
	}
	parent := n.parent
	if parent == nil {
		parent = &indexNode{frame: f, children: []*indexNode{n}, lines: total}
		n.parent, n.slot = parent, 0
		f.index = parent
	}
	parent.children = slices.Insert(parent.children, n.slot+1, siblings...)
	renumberSlots(parent, n.slot+1)
	f.splitIfFull(parent)
}

// splitIfFull splits n into as many nodes as it needs to hold no more than
// indexFanout lines or children each, and its parent in turn, growing a new
// root if the root splits.
func (f *Frame) splitIfFull(n *indexNode) {
	for n.size() > indexFanout {
		parts := (n.size() + indexFanout - 1) / indexFanout
		total := n.lines
		siblings := make([]*indexNode, 0, parts-1)
		size := n.size()
		for part := parts - 1; part >= 1; part-- {
			from := size * part / parts
			sibling := &indexNode{frame: f}
			if n.isBottom() {
				sibling.leaf = slices.Clone(n.leaf[from:])
				n.leaf = n.leaf[:from]
				sibling.lines = len(sibling.leaf)
			} else {
				sibling.children = slices.Clone(n.children[from:])
				n.children = n.children[:from]
				for _, child := range sibling.children {
					sibling.lines += child.lines
				}
			}
			renumberSlots(sibling, 0)
			n.lines -= sibling.lines
			siblings = append(siblings, sibling)
		}
		slices.Reverse(siblings)
		// A copy, so that n does not keep the whole of a large insert's
		// array alive.
		if n.isBottom() {
			n.leaf = slices.Clone(n.leaf)
		} else {
			n.children = slices.Clone(n.children)
		}
		parent := n.parent
		if parent == nil {
			parent = &indexNode{frame: f, children: []*indexNode{n}, lines: total}
			n.parent, n.slot = parent, 0
			f.index = parent
		}
		parent.children = slices.Insert(parent.children, n.slot+1, siblings...)
		renumberSlots(parent, n.slot+1)
		n = parent
	}
}

// removeLines takes the lines in slots from to to, inclusive, out of the
// bottom node n, removing n if that leaves it empty.
func (f *Frame) removeLines(n *indexNode, from, to int) {
	n.leaf = slices.Delete(n.leaf, from, to+1)
	renumberSlots(n, from)
	n.addLines(from - to - 1)
	if len(n.leaf) == 0 {
		f.removeNode(n)
	}
}

// mergeIfFits moves the lines of the bottom node b into a, the bottom node
// before it, if they fit there, so that cutting lines out between them does
// not leave a trail of nearly empty nodes.
func (f *Frame) mergeIfFits(a, b *indexNode) {
	if a == b || len(a.leaf)+len(b.leaf) > indexFanout {
		return
	}
	at := len(a.leaf)
	a.leaf = append(a.leaf, b.leaf...)
	renumberSlots(a, at)
	a.addLines(len(b.leaf))
	b.addLines(-len(b.leaf))
	b.leaf = nil
	f.removeNode(b)
}

// removeNode takes n, which counts no lines, out of the index, along with
// any node that leaves empty, and drops roots with one child.
func (f *Frame) removeNode(n *indexNode) {
	for n.size() == 0 && n.parent != nil {
		parent := n.parent
		parent.children = slices.Delete(parent.children, n.slot, n.slot+1)
		renumberSlots(parent, n.slot)
		n.parent = nil
		n = parent
	}
	for !f.index.isBottom() && len(f.index.children) == 1 {
		f.index = f.index.children[0]
		f.index.parent = nil
	}
}

// removeRun takes the lines from first to last out of the index.
func (f *Frame) removeRun(first, last *Line) {
	firstNode, lastNode := first.node, last.node
	if firstNode == lastNode {
		f.removeLines(firstNode, int(first.slot), int(last.slot))
		return
	}
	var between []*indexNode
	for n := firstNode.nextBottom(); n != lastNode; n = n.nextBottom() {
		between = append(between, n)
	}
	lastSlot := int(last.slot)
	f.removeLines(firstNode, int(first.slot), len(firstNode.leaf)-1)
	for _, n := range between {
		n.addLines(-n.lines)
		n.leaf = nil
		f.removeNode(n)
	}
	f.removeLines(lastNode, 0, lastSlot)
}

// lineNumber returns the number of line, counted from 1.
func (line *Line) lineNumber() int {
	nr := int(line.slot) + 1
	for n := line.node; n.parent != nil; n = n.parent {
		for _, before := range n.parent.children[:n.slot] {
			nr += before.lines
		}
	}
	return nr
}

// lineAt returns the line numbered nr, counted from 1, or nil if the frame
// has no such line.
func (f *Frame) lineAt(nr int) *Line {
	n := f.index
	if n == nil || nr < 1 || nr > n.lines {
		return nil
	}
	nr--
	for !n.isBottom() {
		next := n
		for _, child := range n.children {
			if nr < child.lines {
				next = child
				break
			}
			nr -= child.lines
		}
		if next == n {
			return nil
		}
		n = next
	}
	if nr >= len(n.leaf) {
		return nil
	}
	return n.leaf[nr]
}
