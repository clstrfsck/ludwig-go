// Tests for the frame parameter command (EP), which sets frame options,
// margins, size, memory, tabs, mode and the command introducer.

package ludwig

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// paramTest builds a frame to apply EP settings to, and restores the Initial*
// globals that "$" settings write to.
func paramTest(t *testing.T) (*FrameObject, *fakeTerminal) {
	t.Helper()
	frame, _, ft := editorStructure(t)

	oldInitial := struct {
		height, width          int
		marginL, marginR       int
		marginT, marginB       int
		options                FrameOptions
		tabs                   TabArray
		space                  int
		editMode, previousMode ModeType
		cmdIntroducer          int
	}{
		InitialScrHeight, InitialScrWidth,
		InitialMarginLeft, InitialMarginRight,
		InitialMarginTop, InitialMarginBottom,
		InitialOptions, InitialTabStops,
		FileData.Space,
		EditMode, PreviousMode,
		CommandIntroducer,
	}
	t.Cleanup(func() {
		InitialScrHeight, InitialScrWidth = oldInitial.height, oldInitial.width
		InitialMarginLeft, InitialMarginRight = oldInitial.marginL, oldInitial.marginR
		InitialMarginTop, InitialMarginBottom = oldInitial.marginT, oldInitial.marginB
		InitialOptions, InitialTabStops = oldInitial.options, oldInitial.tabs
		FileData.Space = oldInitial.space
		EditMode, PreviousMode = oldInitial.editMode, oldInitial.previousMode
		CommandIntroducer = oldInitial.cmdIntroducer
	})
	return frame, ft
}

// setParams applies an EP request to frame, as FrameParameter does.
func setParams(frame *FrameObject, request string) bool {
	tp := literalTpar(request)
	return setparam(frame, tp)
}

func TestSetParamOptions(t *testing.T) {
	t.Run("SetsSingleOption", func(t *testing.T) {
		frame, _ := paramTest(t)
		frame.Options = 0

		require.True(t, setParams(frame, "O=I"))

		assert.True(t, frame.Options.Has(OptAutoIndent), "auto indent should be on")
	})

	t.Run("ClearsOptionWithMinus", func(t *testing.T) {
		frame, _ := paramTest(t)
		frame.Options.Set(OptAutoWrap)

		require.True(t, setParams(frame, "O=-W"))

		assert.False(t, frame.Options.Has(OptAutoWrap), "auto wrap should be off")
	})

	t.Run("SetsSeveralOptions", func(t *testing.T) {
		frame, _ := paramTest(t)
		frame.Options = 0

		require.True(t, setParams(frame, "O=(I,W,N)"))

		assert.True(t, frame.Options.Has(OptAutoIndent))
		assert.True(t, frame.Options.Has(OptAutoWrap))
		assert.True(t, frame.Options.Has(OptNewLine))
	})

	t.Run("DollarAlsoSetsDefault", func(t *testing.T) {
		frame, _ := paramTest(t)
		frame.Options = 0
		InitialOptions = 0

		require.True(t, setParams(frame, "$O=W"))

		assert.True(t, frame.Options.Has(OptAutoWrap), "frame option should be set")
		assert.True(t, InitialOptions.Has(OptAutoWrap), "default should be set too")
	})

	t.Run("UnknownOptionFails", func(t *testing.T) {
		frame, ft := paramTest(t)

		assert.False(t, setParams(frame, "O=Z"))
		assert.Equal(t, MsgUnknownOption, ft.Row(24))
	})

	t.Run("BadOptionListFails", func(t *testing.T) {
		frame, ft := paramTest(t)

		assert.False(t, setParams(frame, "O=(I;W)"))
		assert.Equal(t, MsgSyntaxErrorInOptions, ft.Row(24))
	})
}

func TestSetParamSizeAndMargins(t *testing.T) {
	t.Run("SetsHeight", func(t *testing.T) {
		frame, _ := paramTest(t)

		require.True(t, setParams(frame, "H=12"))

		assert.Equal(t, 12, frame.ScrHeight)
		assert.Equal(t, 2, frame.MarginTop, "margins should follow the height")
		assert.Equal(t, 2, frame.MarginBottom)
	})

	t.Run("HeightTallerThanTerminalFails", func(t *testing.T) {
		frame, ft := paramTest(t)

		assert.False(t, setParams(frame, "H=99"))
		assert.Equal(t, MsgInvalidScreenHeight, ft.Row(24))
	})

	t.Run("SetsWidth", func(t *testing.T) {
		frame, _ := paramTest(t)

		require.True(t, setParams(frame, "W=40"))

		assert.Equal(t, 40, frame.ScrWidth)
	})

	t.Run("WidthTooNarrowFails", func(t *testing.T) {
		frame, ft := paramTest(t)

		assert.False(t, setParams(frame, "W=5"))
		assert.Equal(t, MsgScreenWidthInvalid, ft.Row(24))
	})

	t.Run("SetsHorizontalMargins", func(t *testing.T) {
		frame, _ := paramTest(t)

		require.True(t, setParams(frame, "M=(5,60)"))

		assert.Equal(t, 5, frame.MarginLeft)
		assert.Equal(t, 60, frame.MarginRight)
	})

	t.Run("ReversedMarginsFail", func(t *testing.T) {
		frame, ft := paramTest(t)

		assert.False(t, setParams(frame, "M=(60,5)"))
		assert.Equal(t, MsgLeftMarginGeRight, ft.Row(24))
	})

	t.Run("MarginOutOfRangeFails", func(t *testing.T) {
		frame, ft := paramTest(t)

		assert.False(t, setParams(frame, "M=(1,9999)"))
		assert.Equal(t, MsgMarginOutOfRange, ft.Row(24))
	})

	t.Run("SetsVerticalMargins", func(t *testing.T) {
		frame, _ := paramTest(t)
		require.True(t, setParams(frame, "H=20"))

		require.True(t, setParams(frame, "V=(3,4)"))

		assert.Equal(t, 3, frame.MarginTop)
		assert.Equal(t, 4, frame.MarginBottom)
	})

	t.Run("VerticalMarginsLargerThanWindowFail", func(t *testing.T) {
		frame, ft := paramTest(t)
		require.True(t, setParams(frame, "H=6"))

		assert.False(t, setParams(frame, "V=(4,4)"))
		assert.Equal(t, MsgMarginOutOfRange, ft.Row(24))
	})

	t.Run("MarginSyntaxErrorFails", func(t *testing.T) {
		frame, ft := paramTest(t)

		assert.False(t, setParams(frame, "M=5,60"))
		assert.Equal(t, MsgMarginSyntaxError, ft.Row(24))
	})
}

func TestSetParamMemory(t *testing.T) {
	t.Run("SetsSpaceLimit", func(t *testing.T) {
		frame, _ := paramTest(t)

		require.True(t, setParams(frame, "S=20000"))

		assert.Equal(t, 20000, frame.SpaceLimit)
	})

	t.Run("CappedAtMaxSpace", func(t *testing.T) {
		frame, _ := paramTest(t)

		require.True(t, setParams(frame, "S=99999999"))

		assert.Equal(t, MaxSpace, frame.SpaceLimit)
	})

	t.Run("DollarSetsDefaultSpace", func(t *testing.T) {
		frame, _ := paramTest(t)

		require.True(t, setParams(frame, "$S=30000"))

		assert.Equal(t, 30000, FileData.Space)
	})
}

func TestSetParamMode(t *testing.T) {
	cases := []struct {
		request string
		want    ModeType
	}{
		{"K=I", ModeInsert},
		{"K=O", ModeOvertype},
		{"K=C", ModeCommand},
	}
	for _, c := range cases {
		t.Run(c.request, func(t *testing.T) {
			frame, _ := paramTest(t)

			require.True(t, setParams(frame, c.request))

			assert.Equal(t, c.want, EditMode)
		})
	}

	t.Run("BadModeReportsError", func(t *testing.T) {
		frame, ft := paramTest(t)
		EditMode = ModeInsert

		// Ludwig reports the error but, as the comment in setMode notes,
		// still succeeds and leaves the mode alone.
		assert.True(t, setParams(frame, "K=Z"))
		assert.Equal(t, MsgModeError, ft.Row(24))
		assert.Equal(t, ModeInsert, EditMode, "mode should be unchanged")
	})
}

func TestSetParamTabs(t *testing.T) {
	t.Run("DefaultTabs", func(t *testing.T) {
		frame, _ := paramTest(t)
		frame.TabStops = TabArray{}

		require.True(t, setParams(frame, "T=D"))

		assert.Equal(t, DefaultTabStops, frame.TabStops)
	})

	t.Run("TemplateTabsFromDotLine", func(t *testing.T) {
		frame, _ := paramTest(t)
		insertText(t, frame, "ab  cd  ef")
		frame.Dot = MarkCreate(frame.FirstGroup.FirstLine, 1, frame.Dot)

		require.True(t, setParams(frame, "T=T"))

		// A tab stop falls on each word start after a space.
		assert.True(t, frame.TabStops[1], "column 1 starts a word")
		assert.True(t, frame.TabStops[5], "column 5 starts a word")
		assert.True(t, frame.TabStops[9], "column 9 starts a word")
		assert.False(t, frame.TabStops[2], "column 2 is inside a word")
		assert.False(t, frame.TabStops[4], "column 4 is a space")
	})
}

func TestSetParamSyntax(t *testing.T) {
	cases := []struct {
		name    string
		request string
		want    string
	}{
		{"MissingEquals", "H12", MsgOptionsSyntaxError},
		{"UnknownCode", "Z=1", MsgInvalidParameterCode},
		{"MissingSeparator", "H=12 W=40", MsgSyntaxErrorInParamCmd},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			frame, ft := paramTest(t)

			assert.False(t, setParams(frame, c.request))
			assert.Equal(t, c.want, ft.Row(24))
		})
	}

	t.Run("SeveralSettingsSeparatedByCommas", func(t *testing.T) {
		frame, _ := paramTest(t)
		frame.Options = 0

		require.True(t, setParams(frame, "H=10,W=40,O=I"))

		assert.Equal(t, 10, frame.ScrHeight)
		assert.Equal(t, 40, frame.ScrWidth)
		assert.True(t, frame.Options.Has(OptAutoIndent))
	})
}

func TestSetParamCommandIntroducer(t *testing.T) {
	t.Run("SetsPunctuationIntroducer", func(t *testing.T) {
		frame, _ := paramTest(t)

		require.True(t, setParams(frame, "C=!"))

		assert.Equal(t, int('!'), CommandIntroducer)
	})

	t.Run("RejectsNonPunctuation", func(t *testing.T) {
		frame, ft := paramTest(t)

		assert.False(t, setParams(frame, "C=a"))
		assert.Equal(t, MsgInvalidCmdIntroducer, ft.Row(24))
	})

	t.Run("RejectsUnknownKeyName", func(t *testing.T) {
		frame, ft := paramTest(t)

		assert.False(t, setParams(frame, "C=NO-SUCH-KEY"))
		assert.Equal(t, MsgUnrecognizedKeyName, ft.Row(24))
	})

	t.Run("ScreenModeOnly", func(t *testing.T) {
		frame, _ := paramTest(t)
		LudwigMode = LudwigBatch

		// In batch mode the message goes to standard output, not the
		// screen, so only the result is checked here.
		assert.False(t, setParams(frame, "C=!"))
		assert.NotEqual(t, int('!'), CommandIntroducer, "introducer should be unchanged")
	})
}
