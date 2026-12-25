package text

import "slices"

// indexFanout is the most children an indexNode holds. It is a variable so
// that tests can build deep trees from a few groups.
var indexFanout = 64

// indexNode is a node of a frame's line index, a B-tree over its groups
// that counts the lines under each node. A line's number is the sum of the
// counts before it on its path to the root, and the line with a number is
// found by going down by counts, both in time that grows with the depth of
// the tree rather than with the number of groups. Bottom nodes hold groups;
// the others hold nodes.
type indexNode struct {
	parent   *indexNode
	slot     int
	lines    int
	children []*indexNode
	groups   []*lineGroup
}

func (n *indexNode) isBottom() bool {
	return n.children == nil
}

func (n *indexNode) size() int {
	if n.isBottom() {
		return len(n.groups)
	}
	return len(n.children)
}

// buildIndex indexes the frame's chain of groups afresh.
func (f *Frame) buildIndex() {
	f.index = &indexNode{groups: []*lineGroup{}}
	for g := f.firstGroup; g != nil; g = g.flink {
		f.appendGroup(g)
	}
}

// appendGroup adds g after every group the index holds.
func (f *Frame) appendGroup(g *lineGroup) {
	n := f.index
	for !n.isBottom() {
		n = n.children[len(n.children)-1]
	}
	f.insertGroupAt(n, len(n.groups), g)
}

// insertGroupBefore adds g to the index just before next.
func (f *Frame) insertGroupBefore(g, next *lineGroup) {
	f.insertGroupAt(next.parent, next.slot, g)
}

func (f *Frame) insertGroupAt(n *indexNode, at int, g *lineGroup) {
	n.groups = slices.Insert(n.groups, at, g)
	renumberSlots(n, at)
	f.recount(n)
	f.splitIfFull(n)
}

// removeGroup takes g out of the index, along with any node it leaves
// empty.
func (f *Frame) removeGroup(g *lineGroup) {
	n := g.parent
	n.groups = slices.Delete(n.groups, g.slot, g.slot+1)
	g.parent = nil
	renumberSlots(n, g.slot)
	for n.size() == 0 && n.parent != nil {
		parent := n.parent
		parent.children = slices.Delete(parent.children, n.slot, n.slot+1)
		renumberSlots(parent, n.slot)
		n = parent
	}
	f.recount(n)
	for !f.index.isBottom() && len(f.index.children) == 1 {
		f.index = f.index.children[0]
		f.index.parent = nil
	}
}

// recountGroups brings the index's counts up to date with the groups from
// first to last, in order.
func (f *Frame) recountGroups(first, last *lineGroup) {
	var counted *indexNode
	for g := first; g != nil; g = g.flink {
		if g.parent != counted {
			counted = g.parent
			f.recount(counted)
		}
		if g == last {
			return
		}
	}
}

// recount brings the counts of n and every node above it up to date with
// the counts of n's children.
func (f *Frame) recount(n *indexNode) {
	for ; n != nil; n = n.parent {
		lines := 0
		if n.isBottom() {
			for _, g := range n.groups {
				lines += g.nrLines
			}
		} else {
			for _, child := range n.children {
				lines += child.lines
			}
		}
		n.lines = lines
	}
}

// renumberSlots sets the parent and slot of n's children from position at.
func renumberSlots(n *indexNode, at int) {
	if n.isBottom() {
		for i := at; i < len(n.groups); i++ {
			n.groups[i].parent, n.groups[i].slot = n, i
		}
		return
	}
	for i := at; i < len(n.children); i++ {
		n.children[i].parent, n.children[i].slot = n, i
	}
}

// splitIfFull splits n in two if it holds more than indexFanout children,
// and its parent in turn, growing a new root if the root splits.
func (f *Frame) splitIfFull(n *indexNode) {
	for n.size() > indexFanout {
		half := n.size() / 2
		sibling := &indexNode{}
		if n.isBottom() {
			sibling.groups = slices.Clone(n.groups[half:])
			n.groups = slices.Clip(n.groups[:half])
		} else {
			sibling.children = slices.Clone(n.children[half:])
			n.children = slices.Clip(n.children[:half])
		}
		renumberSlots(sibling, 0)
		f.recount(sibling)
		n.lines -= sibling.lines
		parent := n.parent
		if parent == nil {
			parent = &indexNode{children: []*indexNode{n}, lines: n.lines}
			n.parent, n.slot = parent, 0
			f.index = parent
		}
		parent.children = slices.Insert(parent.children, n.slot+1, sibling)
		renumberSlots(parent, n.slot+1)
		parent.lines = 0
		f.recount(parent)
		n = parent
	}
}

// firstLineNr returns the number of g's first line. A group taken out of
// its frame is numbered as though it were the first.
func (g *lineGroup) firstLineNr() int {
	nr := 1
	n := g.parent
	if n == nil {
		return nr
	}
	for _, before := range n.groups[:g.slot] {
		nr += before.nrLines
	}
	for ; n.parent != nil; n = n.parent {
		for _, before := range n.parent.children[:n.slot] {
			nr += before.lines
		}
	}
	return nr
}

// groupHolding returns the group holding line number nr, counted from 1,
// and the line's offset in it, or nil if the frame has no such line.
func (f *Frame) groupHolding(nr int) (*lineGroup, int) {
	n := f.index
	if n == nil || nr < 1 || nr > n.lines {
		return nil, 0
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
			return nil, 0
		}
		n = next
	}
	for _, g := range n.groups {
		if nr < g.nrLines {
			return g, nr
		}
		nr -= g.nrLines
	}
	return nil, 0
}
