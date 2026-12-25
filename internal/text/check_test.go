package text

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCheck(t *testing.T) {
	t.Run("ConsistentFramesPass", func(t *testing.T) {
		frame, _ := groupsFrame(10, 20, 5)
		assert.NoError(t, frame.Check())

		frame = newTestFrame(nil)
		first, last := LinesCreate(3 * MaxGroupLines)
		LinesInject(first, last, frame.LastLine())
		assert.NoError(t, frame.Check())
	})

	// Each case breaks a frame of three groups in one way, and checks the
	// error returned.
	cases := []struct {
		name    string
		breakIt func(frame *Frame, groups []*lineGroup)
		want    Error
	}{
		{"NoGroups", func(frame *Frame, _ []*lineGroup) {
			frame.firstGroup = nil
		}, DbgInvalidGroupPtr},
		{"GroupBeforeTheFirst", func(frame *Frame, _ []*lineGroup) {
			frame.firstGroup.blink = &lineGroup{}
		}, DbgFirstNotAtTop},
		{"GroupAfterTheLast", func(frame *Frame, _ []*lineGroup) {
			frame.lastGroup.flink = &lineGroup{}
		}, DbgLastNotAtEnd},
		{"BadGroupBackLink", func(_ *Frame, groups []*lineGroup) {
			groups[1].blink = nil
		}, DbgInvalidBlink},
		{"GroupInAnotherFrame", func(_ *Frame, groups []*lineGroup) {
			groups[1].frame = &Frame{}
		}, DbgInvalidFramePtr},
		{"GroupWithNoLines", func(_ *Frame, groups []*lineGroup) {
			groups[1].lastLine = nil
		}, DbgLinePtrIsNil},
		{"GroupStartingInTheWrongPlace", func(_ *Frame, groups []*lineGroup) {
			groups[1].firstLine = groups[1].firstLine.flink
		}, DbgFirstNotAtTop},
		{"BadLineBackLink", func(_ *Frame, groups []*lineGroup) {
			groups[0].firstLine.flink.blink = nil
		}, DbgInvalidBlink},
		{"LineInAnotherGroup", func(_ *Frame, groups []*lineGroup) {
			groups[0].lastLine.group = groups[1]
		}, DbgInvalidGroupPtr},
		{"BadLineOffset", func(_ *Frame, groups []*lineGroup) {
			groups[0].firstLine.offsetNr = 5
		}, DbgInvalidOffsetNr},
		{"NoIndex", func(frame *Frame, _ []*lineGroup) {
			frame.index = nil
		}, DbgInvalidLineIndex},
		{"WrongIndexCount", func(frame *Frame, _ []*lineGroup) {
			frame.index.lines++
		}, DbgInvalidLineIndex},
		{"IndexOutOfOrder", func(_ *Frame, groups []*lineGroup) {
			n := groups[0].parent
			n.groups[0], n.groups[1] = n.groups[1], n.groups[0]
		}, DbgInvalidLineIndex},
		{"GroupMissingFromIndex", func(frame *Frame, groups []*lineGroup) {
			frame.removeGroup(groups[1])
		}, DbgInvalidLineIndex},
		{"WrongSlot", func(_ *Frame, groups []*lineGroup) {
			groups[2].slot = 0
		}, DbgInvalidLineIndex},
		{"BadGroupLineCount", func(_ *Frame, groups []*lineGroup) {
			groups[1].nrLines = 7
		}, DbgInvalidNrLines},
		{"LastGroupNotReached", func(frame *Frame, groups []*lineGroup) {
			frame.lastGroup = groups[1]
		}, DbgLastNotAtEnd},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			frame, groups := groupsFrame(10, 20, 5)
			c.breakIt(frame, groups)

			assert.ErrorIs(t, frame.Check(), c.want)
		})
	}
}
