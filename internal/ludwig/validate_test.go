// Tests for ValidateCommand.

package ludwig

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// editorStructure builds the frames Ludwig creates at start-up (OOPS,
// COMMAND, HEAP and LUDWIG) with FrameEdit, and returns the LUDWIG frame and
// the special frames. Globals it touches are restored when the test ends.
func editorStructure(t *testing.T) (*FrameObject, *SpecialFrames, *fakeTerminal) {
	t.Helper()
	saveAndClearSpans(t)
	ft := useFakeTerminal(t, 80, 24)

	oldHeight, oldWidth := InitialScrHeight, InitialScrWidth
	oldMarginLeft, oldMarginRight := InitialMarginLeft, InitialMarginRight
	oldSpace := FileData.Space
	t.Cleanup(func() {
		InitialScrHeight, InitialScrWidth = oldHeight, oldWidth
		InitialMarginLeft, InitialMarginRight = oldMarginLeft, oldMarginRight
		FileData.Space = oldSpace
	})
	InitialScrHeight, InitialScrWidth = 24, 80
	InitialMarginLeft, InitialMarginRight = 1, 80
	FileData.Space = MaxSpace

	frames := map[string]*FrameObject{}
	for _, name := range []string{"OOPS", "COMMAND", "HEAP", DefaultFrameName} {
		f, ok := FrameEdit(nil, name)
		require.True(t, ok, "FrameEdit(%s)", name)
		frames[name] = f
	}
	for _, name := range []string{"OOPS", "COMMAND", "HEAP"} {
		frames[name].Options.Set(OptSpecialFrame)
	}
	sf := NewSpecialFrames(frames["COMMAND"], frames["HEAP"], frames["OOPS"])
	return frames[DefaultFrameName], sf, ft
}

func TestValidateCommand(t *testing.T) {
	t.Run("ValidStructurePasses", func(t *testing.T) {
		frame, sf, ft := editorStructure(t)

		ok := ValidateCommand(frame, sf)

		assert.True(t, ok)
		assert.Equal(t, "", ft.Row(24), "no message should be shown")
	})

	t.Run("ValidAfterDefiningSpan", func(t *testing.T) {
		frame, sf, _ := editorStructure(t)
		require.True(t, SpanCreate("S", frame.Dot, frame.Dot))

		assert.True(t, ValidateCommand(frame, sf))
	})

	// Each case breaks the structure in one way, and checks the debug
	// message reported.
	cases := []struct {
		name   string
		break_ func(frame *FrameObject, sf *SpecialFrames)
		want   string
	}{
		{"NilCurrentFrame", nil, DbgInvalidFramePtr},
		{"NoSpans", func(*FrameObject, *SpecialFrames) { FirstSpan = nil }, DbgInvalidSpanPtr},
		{"BadSpanBackLink", func(*FrameObject, *SpecialFrames) {
			FirstSpan.FLink.BLink = nil
		}, DbgInvalidBlink},
		{"NilSpanMark", func(*FrameObject, *SpecialFrames) {
			FirstSpan.MarkOne = nil
		}, DbgMarkPtrIsNil},
		{"BadLineOffset", func(frame *FrameObject, _ *SpecialFrames) {
			frame.FirstGroup.FirstLine.OffsetNr = 5
		}, DbgInvalidOffsetNr},
		{"BadGroupLineCount", func(frame *FrameObject, _ *SpecialFrames) {
			frame.FirstGroup.NrLines = 7
		}, DbgInvalidNrLines},
		{"UsedLongerThanLine", func(frame *FrameObject, _ *SpecialFrames) {
			line := frame.FirstGroup.FirstLine
			line.Used = line.Len() + 1
		}, DbgInvalidLineUsedLength},
		{"MarkPointsAtWrongLine", func(frame *FrameObject, _ *SpecialFrames) {
			line := frame.FirstGroup.FirstLine
			line.Marks = append(line.Marks, &MarkObject{Line: &LineHdrObject{}})
		}, DbgInvalidLinePtr},
		{"MarginsReversed", func(frame *FrameObject, _ *SpecialFrames) {
			frame.MarginLeft, frame.MarginRight = 10, 5
		}, MsgLeftMarginGeRight},
		{"WindowTallerThanTerminal", func(frame *FrameObject, _ *SpecialFrames) {
			frame.ScrHeight = TerminalInfo.Height + 1
		}, DbgInvalidScrParam},
		{"SpecialFrameMissing", func(_ *FrameObject, sf *SpecialFrames) {
			// Unlink HEAP's span, so the HEAP frame is never found.
			span := sf.Heap().Span
			if span.BLink != nil {
				span.BLink.FLink = span.FLink
			} else {
				FirstSpan = span.FLink
			}
			if span.FLink != nil {
				span.FLink.BLink = span.BLink
			}
		}, DbgNeededFrameNotFound},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			frame, sf, ft := editorStructure(t)
			if c.break_ == nil {
				frame = nil
			} else {
				c.break_(frame, sf)
			}

			ok := ValidateCommand(frame, sf)

			assert.False(t, ok, "a broken structure should not validate")
			assert.Equal(t, c.want, ft.Row(24), "the problem should be reported")
		})
	}
}
