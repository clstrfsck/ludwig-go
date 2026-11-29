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
func editorStructure(t *testing.T) (*FrameObject, *Editor, *fakeTerminal) {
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
	ed := NewEditor()
	ed.SetFrames(frames["COMMAND"], frames["HEAP"], frames["OOPS"])
	return frames[DefaultFrameName], ed, ft
}

func TestValidateCommand(t *testing.T) {
	t.Run("ValidStructurePasses", func(t *testing.T) {
		frame, ed, ft := editorStructure(t)

		ok := ValidateCommand(frame, ed)

		assert.True(t, ok)
		assert.Equal(t, "", ft.Row(24), "no message should be shown")
	})

	t.Run("ValidAfterDefiningSpan", func(t *testing.T) {
		frame, ed, _ := editorStructure(t)
		require.True(t, SpanCreate(ed.Compiler(), "S", frame.Dot, frame.Dot))

		assert.True(t, ValidateCommand(frame, ed))
	})

	// Each case breaks the structure in one way, and checks the debug
	// message reported.
	cases := []struct {
		name   string
		break_ func(frame *FrameObject, ed *Editor)
		want   string
	}{
		{"NilCurrentFrame", nil, DbgInvalidFramePtr},
		{"NoSpans", func(*FrameObject, *Editor) { FirstSpan = nil }, DbgInvalidSpanPtr},
		{"BadSpanBackLink", func(*FrameObject, *Editor) {
			FirstSpan.FLink.BLink = nil
		}, DbgInvalidBlink},
		{"NilSpanMark", func(*FrameObject, *Editor) {
			FirstSpan.MarkOne = nil
		}, DbgMarkPtrIsNil},
		{"BadLineOffset", func(frame *FrameObject, _ *Editor) {
			frame.FirstGroup.FirstLine.OffsetNr = 5
		}, DbgInvalidOffsetNr},
		{"BadGroupLineCount", func(frame *FrameObject, _ *Editor) {
			frame.FirstGroup.NrLines = 7
		}, DbgInvalidNrLines},
		{"UsedLongerThanLine", func(frame *FrameObject, _ *Editor) {
			line := frame.FirstGroup.FirstLine
			line.Used = line.Len() + 1
		}, DbgInvalidLineUsedLength},
		{"MarkPointsAtWrongLine", func(frame *FrameObject, _ *Editor) {
			line := frame.FirstGroup.FirstLine
			line.Marks = append(line.Marks, &MarkObject{Line: &LineHdrObject{}})
		}, DbgInvalidLinePtr},
		{"MarginsReversed", func(frame *FrameObject, _ *Editor) {
			frame.MarginLeft, frame.MarginRight = 10, 5
		}, MsgLeftMarginGeRight},
		{"WindowTallerThanTerminal", func(frame *FrameObject, _ *Editor) {
			frame.ScrHeight = TerminalInfo.Height + 1
		}, DbgInvalidScrParam},
		{"SpecialFrameMissing", func(_ *FrameObject, ed *Editor) {
			// Unlink HEAP's span, so the HEAP frame is never found.
			span := ed.Heap().Span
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
			frame, ed, ft := editorStructure(t)
			if c.break_ == nil {
				frame = nil
			} else {
				c.break_(frame, ed)
			}

			ok := ValidateCommand(frame, ed)

			assert.False(t, ok, "a broken structure should not validate")
			assert.Equal(t, c.want, ft.Row(24), "the problem should be reported")
		})
	}
}
