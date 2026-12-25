package text

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCheck(t *testing.T) {
	t.Run("ConsistentFramesPass", func(t *testing.T) {
		frame, _ := blocksFrame(10, 20, 5)
		assert.NoError(t, frame.Check())

		frame = newTestFrame(nil)
		first, last := LinesCreate(3 * MaxGroupLines)
		LinesInject(first, last, frame.LastLine())
		assert.NoError(t, frame.Check())
	})

	// Each case breaks a frame of three bottom nodes and the end-of-page
	// line's in one way, and checks the error returned.
	cases := []struct {
		name    string
		breakIt func(frame *Frame, blocks [][]*Line)
		want    Error
	}{
		{"NoIndex", func(frame *Frame, _ [][]*Line) {
			frame.index = nil
		}, DbgInvalidLineIndex},
		{"RootWithAParent", func(frame *Frame, _ [][]*Line) {
			frame.index.parent = &indexNode{}
		}, DbgInvalidLineIndex},
		{"NoEndOfPageLine", func(frame *Frame, _ [][]*Line) {
			frame.eop = nil
		}, DbgLinePtrIsNil},
		{"LineBeforeTheFirst", func(_ *Frame, blocks [][]*Line) {
			blocks[0][0].blink = &Line{}
		}, DbgFirstNotAtTop},
		{"BadBackLink", func(_ *Frame, blocks [][]*Line) {
			blocks[1][3].blink = nil
		}, DbgInvalidBlink},
		{"LineInNoNode", func(_ *Frame, blocks [][]*Line) {
			blocks[1][3].node = nil
		}, DbgInvalidFramePtr},
		{"NodeInAnotherFrame", func(_ *Frame, blocks [][]*Line) {
			blocks[1][3].node.frame = &Frame{}
		}, DbgInvalidFramePtr},
		{"WrongSlot", func(_ *Frame, blocks [][]*Line) {
			blocks[1][3].slot = 4
		}, DbgInvalidLineIndex},
		{"SlotOutOfRange", func(_ *Frame, blocks [][]*Line) {
			blocks[2][0].slot = 99
		}, DbgInvalidLineIndex},
		{"LineInTheWrongNode", func(_ *Frame, blocks [][]*Line) {
			blocks[1][3].node = blocks[0][0].node
		}, DbgInvalidLineIndex},
		{"EndOfPageNotLast", func(frame *Frame, blocks [][]*Line) {
			frame.eop = blocks[2][4]
		}, DbgLastNotAtEnd},
		{"LinesOutOfOrderInTheIndex", func(_ *Frame, blocks [][]*Line) {
			n := blocks[1][0].node
			n.leaf[0], n.leaf[1] = n.leaf[1], n.leaf[0]
			n.leaf[0].slot, n.leaf[1].slot = 0, 1
		}, DbgInvalidLineIndex},
		{"WrongCount", func(frame *Frame, _ [][]*Line) {
			frame.index.lines++
		}, DbgInvalidLineIndex},
		{"WrongBottomCount", func(_ *Frame, blocks [][]*Line) {
			blocks[1][0].node.lines--
		}, DbgInvalidLineIndex},
		{"WrongChildSlot", func(_ *Frame, blocks [][]*Line) {
			blocks[2][0].node.slot = 0
		}, DbgInvalidLineIndex},
		{"EmptyNode", func(frame *Frame, _ [][]*Line) {
			frame.index.children = append(frame.index.children, &indexNode{frame: frame, parent: frame.index, slot: 4})
		}, DbgInvalidLineIndex},
		{"NodeTooFull", func(_ *Frame, blocks [][]*Line) {
			n := blocks[0][0].node
			for range indexFanout {
				n.leaf = append(n.leaf, n.leaf[0])
			}
		}, DbgInvalidLineIndex},
		{"BottomNodesAtDifferentDepths", func(frame *Frame, blocks [][]*Line) {
			n := blocks[1][0].node
			over := &indexNode{frame: frame, parent: n.parent, slot: n.slot, lines: n.lines, children: []*indexNode{n}}
			n.parent.children[n.slot] = over
			n.parent, n.slot = over, 0
		}, DbgInvalidLineIndex},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			frame, blocks := blocksFrame(10, 20, 5)
			c.breakIt(frame, blocks)

			assert.ErrorIs(t, frame.Check(), c.want)
		})
	}
}
