// Tests for the frame parameter command (EP), which sets frame options,
// margins, size, memory, tabs, mode and the command introducer.

package ludwig

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// paramTest builds a frame to apply EP settings to. editorStructure restores
// the frame defaults that "$" settings write to.
func paramTest(t *testing.T) (*Frame, *fakeTerminal) {
	t.Helper()
	frame, _, ft := editorStructure(t)

	oldSpace := FileData.Space
	oldEditMode, oldPreviousMode := EditMode, PreviousMode
	oldIntroducer := CommandIntroducer
	t.Cleanup(func() {
		FileData.Space = oldSpace
		EditMode, PreviousMode = oldEditMode, oldPreviousMode
		CommandIntroducer = oldIntroducer
	})
	return frame, ft
}

// setParams applies an EP request to frame, as Frame.Parameter does.
func setParams(frame *Frame, request string) error {
	return setparam(frame, literalTpar(request))
}

func TestSetParamOptions(t *testing.T) {
	t.Run("SetsSingleOption", func(t *testing.T) {
		frame, _ := paramTest(t)
		frame.Options = 0

		require.NoError(t, setParams(frame, "O=I"))

		assert.True(t, frame.Options.Has(text.OptAutoIndent), "auto indent should be on")
	})

	t.Run("ClearsOptionWithMinus", func(t *testing.T) {
		frame, _ := paramTest(t)
		frame.Options.Set(text.OptAutoWrap)

		require.NoError(t, setParams(frame, "O=-W"))

		assert.False(t, frame.Options.Has(text.OptAutoWrap), "auto wrap should be off")
	})

	t.Run("SetsSeveralOptions", func(t *testing.T) {
		frame, _ := paramTest(t)
		frame.Options = 0

		require.NoError(t, setParams(frame, "O=(I,W,N)"))

		assert.True(t, frame.Options.Has(text.OptAutoIndent))
		assert.True(t, frame.Options.Has(text.OptAutoWrap))
		assert.True(t, frame.Options.Has(text.OptNewLine))
	})

	t.Run("DollarAlsoSetsDefault", func(t *testing.T) {
		frame, _ := paramTest(t)
		frame.Options = 0
		Screen.Defaults.Options = 0

		require.NoError(t, setParams(frame, "$O=W"))

		assert.True(t, frame.Options.Has(text.OptAutoWrap), "frame option should be set")
		assert.True(t, Screen.Defaults.Options.Has(text.OptAutoWrap), "default should be set too")
	})

	t.Run("UnknownOptionFails", func(t *testing.T) {
		frame, _ := paramTest(t)

		assert.ErrorIs(t, setParams(frame, "O=Z"), MsgUnknownOption)
	})

	t.Run("BadOptionListFails", func(t *testing.T) {
		frame, _ := paramTest(t)

		assert.ErrorIs(t, setParams(frame, "O=(I;W)"), MsgSyntaxErrorInOptions)
	})
}

func TestSetParamSizeAndMargins(t *testing.T) {
	t.Run("SetsHeight", func(t *testing.T) {
		frame, _ := paramTest(t)

		require.NoError(t, setParams(frame, "H=12"))

		assert.Equal(t, 12, frame.ScrHeight)
		assert.Equal(t, 2, frame.MarginTop, "margins should follow the height")
		assert.Equal(t, 2, frame.MarginBottom)
	})

	t.Run("HeightTallerThanTerminalFails", func(t *testing.T) {
		frame, _ := paramTest(t)

		assert.ErrorIs(t, setParams(frame, "H=99"), MsgInvalidScreenHeight)
	})

	t.Run("SetsWidth", func(t *testing.T) {
		frame, _ := paramTest(t)

		require.NoError(t, setParams(frame, "W=40"))

		assert.Equal(t, 40, frame.ScrWidth)
	})

	t.Run("WidthTooNarrowFails", func(t *testing.T) {
		frame, _ := paramTest(t)

		assert.ErrorIs(t, setParams(frame, "W=5"), MsgScreenWidthInvalid)
	})

	t.Run("SetsHorizontalMargins", func(t *testing.T) {
		frame, _ := paramTest(t)

		require.NoError(t, setParams(frame, "M=(5,60)"))

		assert.Equal(t, 5, frame.MarginLeft)
		assert.Equal(t, 60, frame.MarginRight)
	})

	t.Run("ReversedMarginsFail", func(t *testing.T) {
		frame, _ := paramTest(t)

		assert.ErrorIs(t, setParams(frame, "M=(60,5)"), MsgLeftMarginGeRight)
	})

	t.Run("MarginOutOfRangeFails", func(t *testing.T) {
		frame, _ := paramTest(t)

		assert.ErrorIs(t, setParams(frame, "M=(1,9999)"), MsgMarginOutOfRange)
	})

	t.Run("SetsVerticalMargins", func(t *testing.T) {
		frame, _ := paramTest(t)
		require.NoError(t, setParams(frame, "H=20"))

		require.NoError(t, setParams(frame, "V=(3,4)"))

		assert.Equal(t, 3, frame.MarginTop)
		assert.Equal(t, 4, frame.MarginBottom)
	})

	t.Run("VerticalMarginsLargerThanWindowFail", func(t *testing.T) {
		frame, _ := paramTest(t)
		require.NoError(t, setParams(frame, "H=6"))

		assert.ErrorIs(t, setParams(frame, "V=(4,4)"), MsgMarginOutOfRange)
	})

	t.Run("MarginSyntaxErrorFails", func(t *testing.T) {
		frame, _ := paramTest(t)

		assert.ErrorIs(t, setParams(frame, "M=5,60"), MsgMarginSyntaxError)
	})
}

func TestSetParamMemory(t *testing.T) {
	t.Run("SetsSpaceLimit", func(t *testing.T) {
		frame, _ := paramTest(t)

		require.NoError(t, setParams(frame, "S=20000"))

		assert.Equal(t, 20000, frame.SpaceLimit)
	})

	t.Run("CappedAtMaxSpace", func(t *testing.T) {
		frame, _ := paramTest(t)

		require.NoError(t, setParams(frame, "S=99999999"))

		assert.Equal(t, MaxSpace, frame.SpaceLimit)
	})

	t.Run("DollarSetsDefaultSpace", func(t *testing.T) {
		frame, _ := paramTest(t)

		require.NoError(t, setParams(frame, "$S=30000"))

		assert.Equal(t, 30000, FileData.Space)
	})
}

func TestSetParamMode(t *testing.T) {
	cases := []struct {
		request string
		want    KeyboardMode
	}{
		{"K=I", ModeInsert},
		{"K=O", ModeOvertype},
		{"K=C", ModeCommand},
	}
	for _, c := range cases {
		t.Run(c.request, func(t *testing.T) {
			frame, _ := paramTest(t)

			require.NoError(t, setParams(frame, c.request))

			assert.Equal(t, c.want, EditMode)
		})
	}

	t.Run("BadModeReportsError", func(t *testing.T) {
		frame, ft := paramTest(t)
		EditMode = ModeInsert

		// Ludwig reports the error but, as the comment in setMode notes,
		// still succeeds and leaves the mode alone.
		assert.NoError(t, setParams(frame, "K=Z"))
		assert.Equal(t, MsgModeError, ft.Shown())
		assert.Equal(t, ModeInsert, EditMode, "mode should be unchanged")
	})
}

func TestSetParamTabs(t *testing.T) {
	t.Run("DefaultTabs", func(t *testing.T) {
		frame, _ := paramTest(t)
		frame.TabStops = TabArray{}

		require.NoError(t, setParams(frame, "T=D"))

		assert.Equal(t, Screen.Defaults.RegularTabStops, frame.TabStops)
	})

	t.Run("SetTabAtLastColumnFails", func(t *testing.T) {
		frame, _ := paramTest(t)
		frame.Dot.Col = text.MaxStrLenP

		assert.ErrorIs(t, setParams(frame, "T=S"), MsgOutOfRangeTabValue)
	})

	t.Run("ClearTabAtLastColumnFails", func(t *testing.T) {
		frame, _ := paramTest(t)
		frame.Dot.Col = text.MaxStrLenP

		assert.ErrorIs(t, setParams(frame, "T=C"), MsgOutOfRangeTabValue)
	})

	t.Run("TemplateTabsFromDotLine", func(t *testing.T) {
		frame, _ := paramTest(t)
		insertText(t, frame, "ab  cd  ef")
		frame.Dot = text.MarkCreate(frame.FirstGroup.FirstLine, 1, frame.Dot)

		require.NoError(t, setParams(frame, "T=T"))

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
		want    text.Error
	}{
		{"MissingEquals", "H12", MsgOptionsSyntaxError},
		{"UnknownCode", "Z=1", MsgInvalidParameterCode},
		{"MissingSeparator", "H=12 W=40", MsgSyntaxErrorInParamCmd},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			frame, _ := paramTest(t)

			assert.ErrorIs(t, setParams(frame, c.request), c.want)
		})
	}

	t.Run("SeveralSettingsSeparatedByCommas", func(t *testing.T) {
		frame, _ := paramTest(t)
		frame.Options = 0

		require.NoError(t, setParams(frame, "H=10,W=40,O=I"))

		assert.Equal(t, 10, frame.ScrHeight)
		assert.Equal(t, 40, frame.ScrWidth)
		assert.True(t, frame.Options.Has(text.OptAutoIndent))
	})
}

func TestSetParamCommandIntroducer(t *testing.T) {
	t.Run("SetsPunctuationIntroducer", func(t *testing.T) {
		frame, _ := paramTest(t)

		require.NoError(t, setParams(frame, "C=!"))

		assert.Equal(t, int('!'), CommandIntroducer)
	})

	t.Run("RejectsNonPunctuation", func(t *testing.T) {
		frame, _ := paramTest(t)

		assert.ErrorIs(t, setParams(frame, "C=a"), MsgInvalidCmdIntroducer)
	})

	t.Run("RejectsUnknownKeyName", func(t *testing.T) {
		frame, _ := paramTest(t)

		assert.ErrorIs(t, setParams(frame, "C=NO-SUCH-KEY"), MsgUnrecognizedKeyName)
	})

	t.Run("ScreenModeOnly", func(t *testing.T) {
		frame, _ := paramTest(t)
		terminal.LudwigMode = terminal.LudwigBatch

		assert.ErrorIs(t, setParams(frame, "C=!"), MsgScreenModeOnly)
		assert.NotEqual(t, int('!'), CommandIntroducer, "introducer should be unchanged")
	})
}
