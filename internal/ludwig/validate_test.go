// Tests for ValidateCommand.

package ludwig

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// editorStructure builds the frames Ludwig creates at start-up (OOPS,
// COMMAND, HEAP and LUDWIG) with FrameEdit, and returns the LUDWIG frame and
// the special frames. Globals it touches are restored when the test ends.
func editorStructure(t *testing.T) (*Frame, *Editor, *fakeTerminal) {
	t.Helper()
	saveAndClearSpans(t)
	ft := useFakeTerminal(t, 80, 24)

	oldDefaults, oldSpace := Defaults, FileData.Space
	t.Cleanup(func() {
		Defaults, FileData.Space = oldDefaults, oldSpace
	})
	Defaults.ScrHeight, Defaults.ScrWidth = 24, 80
	Defaults.MarginLeft, Defaults.MarginRight = 1, 80
	FileData.Space = MaxSpace

	frames := map[string]*Frame{}
	for _, name := range []string{"OOPS", "COMMAND", "HEAP", DefaultFrameName} {
		f, ok := FrameEdit(nil, name)
		require.True(t, ok, "FrameEdit(%s)", name)
		frames[name] = f
	}
	for _, name := range []string{"OOPS", "COMMAND", "HEAP"} {
		frames[name].Options.Set(text.OptSpecialFrame)
	}
	ed := NewEditor()
	ed.SetFrames(frames["COMMAND"], frames["HEAP"], frames["OOPS"])
	return frames[DefaultFrameName], ed, ft
}

func TestValidateCommand(t *testing.T) {
	t.Run("ValidStructurePasses", func(t *testing.T) {
		frame, ed, ft := editorStructure(t)

		err := validateCommand(frame, ed)

		assert.NoError(t, err)
		assert.Equal(t, "", ft.Row(24), "no message should be shown")
	})

	t.Run("ValidAfterDefiningSpan", func(t *testing.T) {
		frame, ed, _ := editorStructure(t)
		require.NoError(t, spans.create(ed.codeStore(), "S", frame.Dot, frame.Dot))

		assert.NoError(t, validateCommand(frame, ed))
	})

	// Each case breaks the structure in one way, and checks the error
	// returned.
	cases := []struct {
		name    string
		breakIt func(frame *Frame, ed *Editor)
		want    text.Error
	}{
		{"NilCurrentFrame", nil, DbgInvalidFramePtr},
		{"NoSpans", func(*Frame, *Editor) { spans.first = nil }, DbgInvalidSpanPtr},
		{"BadSpanBackLink", func(*Frame, *Editor) {
			spans.first.FLink.BLink = nil
		}, DbgInvalidBlink},
		{"NilSpanMark", func(*Frame, *Editor) {
			spans.first.MarkOne = nil
		}, DbgMarkPtrIsNil},
		{"BadLineOffset", func(frame *Frame, _ *Editor) {
			frame.FirstGroup.FirstLine.OffsetNr = 5
		}, DbgInvalidOffsetNr},
		{"BadGroupLineCount", func(frame *Frame, _ *Editor) {
			frame.FirstGroup.NrLines = 7
		}, DbgInvalidNrLines},
		{"UsedLongerThanLine", func(frame *Frame, _ *Editor) {
			line := frame.FirstGroup.FirstLine
			line.Used = line.Len() + 1
		}, DbgInvalidLineUsedLength},
		{"MarkPointsAtWrongLine", func(frame *Frame, _ *Editor) {
			line := frame.FirstGroup.FirstLine
			line.Marks = append(line.Marks, &text.Mark{Line: &text.Line{}})
		}, DbgInvalidLinePtr},
		{"MarginsReversed", func(frame *Frame, _ *Editor) {
			frame.MarginLeft, frame.MarginRight = 10, 5
		}, MsgLeftMarginGeRight},
		{"WindowTallerThanTerminal", func(frame *Frame, _ *Editor) {
			frame.ScrHeight = terminal.TerminalInfo.Height + 1
		}, DbgInvalidScrParam},
		{"SpecialFrameMissing", func(_ *Frame, ed *Editor) {
			spans.remove(ed.heapFrame().Span)
		}, DbgNeededFrameNotFound},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			frame, ed, _ := editorStructure(t)
			if c.breakIt == nil {
				frame = nil
			} else {
				c.breakIt(frame, ed)
			}

			err := validateCommand(frame, ed)

			assert.ErrorIs(t, err, c.want, "a broken structure should report the problem")
		})
	}
}
