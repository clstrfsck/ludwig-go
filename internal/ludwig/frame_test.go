// Tests for the frame parameter command (EP), which sets frame options,
// margins, size, memory, tabs, mode and the command introducer.

package ludwig

import (
	"fmt"
	"math"
	"strings"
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
	keepKeyboardMode(t)

	oldSpace := FileData.Space
	oldIntroducer := CommandIntroducer
	t.Cleanup(func() {
		FileData.Space = oldSpace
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
		Defaults.Options = 0

		require.NoError(t, setParams(frame, "$O=W"))

		assert.True(t, frame.Options.Has(text.OptAutoWrap), "frame option should be set")
		assert.True(t, Defaults.Options.Has(text.OptAutoWrap), "default should be set too")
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

		assert.ErrorIs(t, setParams(frame, fmt.Sprintf("M=(1,%d)", text.MaxStrLen+1)), MsgMarginOutOfRange)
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

		require.NoError(t, setParams(frame, "S=9999999999"))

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
		want    keyboardMode
	}{
		{"K=I", modeInsert},
		{"K=O", modeOvertype},
		{"K=C", modeCommand},
	}
	for _, c := range cases {
		t.Run(c.request, func(t *testing.T) {
			frame, _ := paramTest(t)

			require.NoError(t, setParams(frame, c.request))

			assert.Equal(t, c.want, editMode)
		})
	}

	t.Run("BadModeReportsError", func(t *testing.T) {
		frame, ft := paramTest(t)
		editMode = modeInsert

		// Ludwig reports the error but, as the comment in setMode notes,
		// still succeeds and leaves the mode alone.
		assert.NoError(t, setParams(frame, "K=Z"))
		assert.Equal(t, MsgModeError, ft.Shown())
		assert.Equal(t, modeInsert, editMode, "mode should be unchanged")
	})
}

func TestSetParamTabs(t *testing.T) {
	t.Run("DefaultTabs", func(t *testing.T) {
		frame, _ := paramTest(t)
		frame.TabStops = tabStops{}

		require.NoError(t, setParams(frame, "T=D"))

		assert.Equal(t, Defaults.RegularTabStops, frame.TabStops)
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
		frame.Dot = text.MarkCreate(frame.FirstLine(), 1, frame.Dot)

		require.NoError(t, setParams(frame, "T=T"))

		// A tab stop falls on each word start after a space.
		assert.True(t, frame.TabStops.has(1), "column 1 starts a word")
		assert.True(t, frame.TabStops.has(5), "column 5 starts a word")
		assert.True(t, frame.TabStops.has(9), "column 9 starts a word")
		assert.False(t, frame.TabStops.has(2), "column 2 is inside a word")
		assert.False(t, frame.TabStops.has(4), "column 4 is a space")
	})

	t.Run("TemplateTabOnTheLastColumn", func(t *testing.T) {
		frame, _ := paramTest(t)
		insertText(t, frame, "ab c")
		frame.Dot = text.MarkCreate(frame.FirstLine(), 1, frame.Dot)
		frame.TabStops.set(20, true)

		require.NoError(t, setParams(frame, "T=T"))

		assert.Equal(t, []int{1, 4}, stopColumns(frame.TabStops))
	})

	t.Run("TemplateOfAnEmptyLineKeepsColumnOne", func(t *testing.T) {
		for _, tc := range []struct{ before, want []int }{
			{[]int{1, 9}, []int{1}},
			{[]int{2, 9}, nil},
		} {
			frame, _ := paramTest(t)
			frame.TabStops = listedTabStops(tc.before...)
			Defaults.TabStops = listedTabStops(5)

			require.NoError(t, setParams(frame, "$T=T"))

			assert.Equal(t, tc.want, stopColumns(frame.TabStops))
			assert.Empty(t, stopColumns(Defaults.TabStops))
		}
	})

	t.Run("ChangingAFramesTabsLeavesTheDefaults", func(t *testing.T) {
		frame, _ := paramTest(t)
		Defaults.SetRegularTabStops(8)
		require.NoError(t, setParams(frame, "T=D"))
		for _, col := range []int{4, 6, 9} {
			frame.Dot.Col = col
			require.NoError(t, setParams(frame, "$T=S"))
		}
		want := stopColumns(Defaults.TabStops)

		frame.Dot.Col = 5
		require.NoError(t, setParams(frame, "T=S"))
		frame.Dot.Col = 4
		require.NoError(t, setParams(frame, "T=C"))

		assert.Equal(t, []int{1, 5, 6, 9}, stopColumns(frame.TabStops)[:4])
		assert.Equal(t, want, stopColumns(Defaults.TabStops))
		assert.Equal(t, []int{1, 9, 17}, stopColumns(Defaults.RegularTabStops)[:3])
	})

	t.Run("SetsAndClearsATabAtDot", func(t *testing.T) {
		frame, _ := paramTest(t)
		frame.TabStops = tabStops{}
		frame.Dot.Col = 7

		require.NoError(t, setParams(frame, "T=S"))
		assert.Equal(t, []int{7}, stopColumns(frame.TabStops))

		require.NoError(t, setParams(frame, "T=C"))
		assert.Empty(t, stopColumns(frame.TabStops))
	})

	t.Run("DollarSetsTheDefaultTabToo", func(t *testing.T) {
		frame, _ := paramTest(t)
		frame.TabStops, Defaults.TabStops = tabStops{}, tabStops{}
		frame.Dot.Col = 7

		require.NoError(t, setParams(frame, "$T=S"))

		assert.Equal(t, []int{7}, stopColumns(frame.TabStops))
		assert.Equal(t, []int{7}, stopColumns(Defaults.TabStops))
	})

	t.Run("RegularWidth", func(t *testing.T) {
		frame, _ := paramTest(t)

		require.NoError(t, setParams(frame, "T=W4"))

		assert.Equal(t, []int{1, 5, 9, 13}, stopColumns(frame.TabStops)[:4])
	})

	t.Run("RegularWidthBeyondTheLimit", func(t *testing.T) {
		frame, _ := paramTest(t)

		require.NoError(t, setParams(frame, fmt.Sprintf("T=W%d", math.MaxInt32)))

		assert.Equal(t, []int{1}, stopColumns(frame.TabStops))
	})

	t.Run("RegularWidthOfOneFails", func(t *testing.T) {
		frame, _ := paramTest(t)

		assert.Error(t, setParams(frame, "T=W1"))
	})

	t.Run("ListedColumns", func(t *testing.T) {
		frame, _ := paramTest(t)

		require.NoError(t, setParams(frame, "T=(10,3,400,3)"))

		assert.Equal(t, []int{3, 10, 400}, stopColumns(frame.TabStops))
	})

	for _, tc := range []struct {
		request string
		want    text.Error
	}{
		{"T=(3,x)", MsgBadFormatInTabTable},
		{"T=(3;4)", MsgBadFormatInTabTable},
		{"T=(0)", MsgOutOfRangeTabValue},
		{fmt.Sprintf("T=(%d)", text.MaxStrLen+1), MsgOutOfRangeTabValue},
		{"T=Z", MsgInvalidTOption},
	} {
		t.Run("Rejects"+tc.request, func(t *testing.T) {
			frame, _ := paramTest(t)

			assert.ErrorIs(t, setParams(frame, tc.request), tc.want)
		})
	}

	t.Run("InsertsARuler", func(t *testing.T) {
		frame, _ := paramTest(t)
		insertText(t, frame, "text")
		frame.Dot = text.MarkCreate(frame.FirstLine(), 3, frame.Dot)
		frame.TabStops = listedTabStops(5, text.MaxStrLen)
		frame.MarginLeft, frame.MarginRight = 2, 9
		frame.TextModified = false

		require.NoError(t, setParams(frame, "T=I"))

		ruler := frameText(frame)[0]
		assert.Equal(t, " L  T   R", ruler[:9])
		require.Len(t, ruler, text.MaxStrLen, "a tab on the last column should be shown")
		assert.Equal(t, byte('T'), ruler[text.MaxStrLen-1])
		assert.Equal(t, "text", frameText(frame)[1])
		assert.Equal(t, frame.FirstLine(), frame.Dot.Line, "Dot should be on the ruler")
		assert.Equal(t, 3, frame.Dot.Col)
		assert.True(t, frame.TextModified)
	})

	t.Run("DollarInsertsTheDefaultRuler", func(t *testing.T) {
		frame, _ := paramTest(t)
		Defaults.TabStops = listedTabStops(4)
		Defaults.MarginLeft, Defaults.MarginRight = 1, 6

		require.NoError(t, setParams(frame, "$T=I"))

		assert.Equal(t, "L  T R", frameText(frame)[0])
	})

	t.Run("RulerSetsTabsAndMarginsAndIsRemoved", func(t *testing.T) {
		frame, _ := paramTest(t)
		_, err := text.InsertTpar(linesTpar([]string{"  L t  T  R", "next"}), frame.Dot, nil)
		require.NoError(t, err)
		frame.Dot = text.MarkCreate(frame.FirstLine(), 1, frame.Dot)
		frame.TabStops.set(20, true)

		require.NoError(t, setParams(frame, "T=R"))

		assert.Equal(t, []int{3, 5, 8, 11}, stopColumns(frame.TabStops))
		assert.Equal(t, 3, frame.MarginLeft)
		assert.Equal(t, 11, frame.MarginRight)
		assert.Equal(t, []string{"next"}, frameText(frame))
	})

	t.Run("RulerWithTheRightMarginPastTheLongestLine", func(t *testing.T) {
		frame, _ := paramTest(t)
		frame.TabStops = listedTabStops(5)
		frame.MarginLeft, frame.MarginRight = 1, text.MaxStrLenP

		require.NoError(t, setParams(frame, "T=I"))

		assert.Equal(t, "L   T", frameText(frame)[0])
	})

	for _, ruler := range []string{"T  R", "L  T", "R  L", "L  L  R", "L  R  R", "L  R  L", "L  x  R"} {
		t.Run("RejectsRuler"+ruler, func(t *testing.T) {
			frame, _ := paramTest(t)
			insertText(t, frame, ruler)
			frame.Dot = text.MarkCreate(frame.FirstLine(), 1, frame.Dot)

			assert.ErrorIs(t, setParams(frame, "T=R"), MsgInvalidRuler)
			assert.Equal(t, []string{ruler}, frameText(frame), "an invalid ruler should be left alone")
		})
	}
}

// stopColumns lists the columns with a tab stop.
func stopColumns(tabs tabStops) []int {
	var cols []int
	for i := 1; i <= text.MaxStrLen; i++ {
		if tabs.has(i) {
			cols = append(cols, i)
		}
	}
	return cols
}

func TestSetParamSyntax(t *testing.T) {
	cases := []struct {
		name    string
		request string
		want    text.Error
	}{
		{"MissingEquals", "H12", MsgSyntaxErrorInOptions},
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

	t.Run("SetsLatin1Introducer", func(t *testing.T) {
		frame, _ := paramTest(t)

		require.NoError(t, setParams(frame, "C=§"), "one character, though two bytes")

		assert.Equal(t, int('§'), CommandIntroducer)
	})

	t.Run("RejectsCombiningMark", func(t *testing.T) {
		frame, _ := paramTest(t)

		assert.ErrorIs(t, setParams(frame, "C=́"), MsgInvalidCmdIntroducer)
	})

	t.Run("RejectsCharacterBeyondKeys", func(t *testing.T) {
		frame, _ := paramTest(t)

		assert.ErrorIs(t, setParams(frame, "C=€"), MsgInvalidCmdIntroducer)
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

// parameterScreens runs EP with an empty parameter on a frame of two lines,
// with Dot on the second, answering each "New Values" prompt in turn. It
// returns the screen at each prompt.
func parameterScreens(t *testing.T, setUp func(frame *Frame), replies ...string) ([]string, *Frame, *fakeTerminal) {
	t.Helper()
	frame, ed, ft := commandFrame(t, "one", "two")
	frame.Dot = text.MarkCreate(frame.FirstLine().Next(), 1, frame.Dot)
	if setUp != nil {
		setUp(frame)
	}

	screens, frame, ok := runAnswering(t, frame, ed, ft, "EP''", replies...)

	require.True(t, ok, "EP should succeed: %q", ft.Shown())
	return screens, frame, ft
}

func TestParameterDisplay(t *testing.T) {
	t.Run("CutsALongFrameNameToItsLongest", func(t *testing.T) {
		name := strings.Repeat("N", nameLen) + "CUT"
		screens, _, _ := parameterScreens(t, func(frame *Frame) {
			frame.Span.Name = name
		}, "\r")

		require.Len(t, screens, 1)
		first, _, _ := strings.Cut(screens[0], "\n")
		assert.True(t, strings.HasSuffix(first, "Frame: "+name[:nameLen]), "%q", first)
	})
	t.Run("ShowsTheFrameAndItsSettings", func(t *testing.T) {
		screens, _, _ := parameterScreens(t, func(frame *Frame) {
			frame.Options = 0
			frame.Options.Set(text.OptAutoIndent)
			frame.Options.Set(text.OptAutoWrap)
			frame.Options.Set(text.OptNewLine)
			Defaults.Options.Set(text.OptNewLine)
			frame.MarginLeft, frame.MarginRight = 5, 30
			frame.MarginTop, frame.MarginBottom = 2, 3
			frame.TabStops = listedTabStops(10, 20)
		}, "\r")

		require.Len(t, screens, 1)
		screen := screens[0]
		assert.Contains(t, screen, "Parameters      Frame: LUDWIG")
		assert.Contains(t, screen, "The number of lines in this frame   =         2")
		assert.Contains(t, screen, "Current Line number in this frame   =         2")
		assert.Contains(t, screen, "Keyboard Mode                     K = Insert Mode")
		assert.Contains(t, screen, "Command introducer                C = \\")
		assert.Contains(t, screen, "Screen height  (lines displayed)  H =        24          --         24",
			"a number's default lines up with the others")
		assert.Contains(t, screen, "Editing options                   O = (I,N,W)            -- (N)")
		assert.Contains(t, screen, "Horizontal margins                M = (5,30)             -- (1,80)")
		assert.Contains(t, screen, "Vertical margins                  V = (2,3)              -- (0,0)")
		assert.Contains(t, screen, "Indentation                       I = Automatic (spaces) -- Automatic")
		assert.Contains(t, screen, "\n    L    T         T         R\n", "the ruler should show margins and tabs")
		assert.Contains(t, screen, "  New Values:")
	})

	for _, tc := range []struct {
		mode keyboardMode
		want string
	}{
		{modeInsert, "Insert Mode"},
		{modeOvertype, "Overtype Mode"},
		{modeCommand, "Command Mode"},
	} {
		t.Run("Shows"+strings.ReplaceAll(tc.want, " ", ""), func(t *testing.T) {
			screens, _, _ := parameterScreens(t, func(*Frame) { editMode = tc.mode }, "\r")

			assert.Contains(t, screens[0], "K = "+tc.want)
		})
	}

	t.Run("ShowsAKeyIntroducerByName", func(t *testing.T) {
		oldList := keyNameList
		t.Cleanup(func() { keyNameList = oldList })
		keyNameList = terminal.KeyboardInit(map[int]struct{}{})

		screens, _, _ := parameterScreens(t, func(*Frame) {
			CommandIntroducer = terminal.DownKey
		}, "\r")

		assert.Contains(t, screens[0], "C = DOWN-ARROW")
	})

	t.Run("AppliesNewValuesAndShowsThem", func(t *testing.T) {
		screens, frame, _ := parameterScreens(t, func(frame *Frame) { frame.Options = 0 }, "o=i,m=(3,40)\r", "\r")

		require.Len(t, screens, 2)
		assert.True(t, frame.Options.Has(text.OptAutoIndent))
		assert.Equal(t, 3, frame.MarginLeft)
		assert.Contains(t, screens[1], "O = (I)  ")
		assert.Contains(t, screens[1], "M = (3,40)  ")
	})

	t.Run("ReportsABadValueAndAsksAgain", func(t *testing.T) {
		screens, _, ft := parameterScreens(t, nil, "z=1\r", "\x7f\x7f\x7f\r")

		require.Len(t, screens, 2)
		assert.Equal(t, 1, ft.beeps)
		assert.Contains(t, screens[1], string(MsgInvalidParameterCode))
		assert.Contains(t, screens[1], "New Values: z=1", "the reply should be there to correct")
	})
}

func TestShowOptions(t *testing.T) {
	frame, ed, ft := commandFrame(t)
	frame.Options = 0
	frame.Options.Set(text.OptAutoIndent)
	frame.Options.Set(text.OptNewLine)

	screens, _, ok := runAnswering(t, frame, ed, ft, "EP'O=S'", "\r")

	require.True(t, ok)
	require.Len(t, screens, 1)
	assert.Contains(t, screens[0], "Options for frame LUDWIG")
	assert.Contains(t, screens[0], "Auto-indenting        I       On")
	assert.Contains(t, screens[0], "New Line              N       On")
	assert.Contains(t, screens[0], "Wrap at Right Margin  W       Off")
	assert.Contains(t, screens[0], "Pausing until RETURN pressed:")
}

func TestShowOptionsForNewFrames(t *testing.T) {
	frame, ed, ft := commandFrame(t)
	frame.Options = 0
	frame.Options.Set(text.OptAutoIndent)
	Defaults.Options = 0
	Defaults.Options.Set(text.OptNewLine)

	screens, _, ok := runAnswering(t, frame, ed, ft, "EP'$O=S'", "\r", "\r")

	require.True(t, ok)
	require.Len(t, screens, 1, "the options are shown once")
	assert.Contains(t, screens[0], "Options for new frames")
	assert.Contains(t, screens[0], "Auto-indenting        I       Off")
	assert.Contains(t, screens[0], "New Line              N       On")
}

func TestEachOptionLetterSetsItsOwnFlag(t *testing.T) {
	flags := map[rune]text.FrameOptionsElts{
		'A': text.OptShowTabs, 'B': text.OptBracketMatch, 'G': text.OptSearchMatches, 'I': text.OptAutoIndent,
		'F': text.OptFindAsTyped, 'H': text.OptHighlight, 'L': text.OptLineNumbers, 'N': text.OptNewLine, 'T': text.OptTabKeyInserts,
		'V': text.OptTrailingBlanks, 'W': text.OptAutoWrap,
	}
	for letter, flag := range flags {
		t.Run(string(letter), func(t *testing.T) {
			syntaxInitPlain()
			frame, _ := paramTest(t)
			frame.Options = 0

			require.NoError(t, setParams(frame, "O="+string(letter)))
			want := text.FrameOptions(0)
			want.Set(flag)
			assert.Equal(t, want, frame.Options, "only its own flag is set")

			frame.Options = ^text.FrameOptions(0)
			require.NoError(t, setParams(frame, "O=(-"+string(letter)+")"))
			assert.Equal(t, ^want, frame.Options, "only its own flag is cleared")
		})
	}
	assert.Len(t, frameOptions, len(flags), "every option is tested")
}

func TestShowOptionsListsEveryOptionInOrder(t *testing.T) {
	frame, ed, ft := commandFrame(t)
	frame.Options = 0
	frame.Options.Set(text.OptLineNumbers)

	screens, _, ok := runAnswering(t, frame, ed, ft, "EP'O=S'", "\r")

	require.True(t, ok)
	require.Len(t, screens, 1)
	assert.Contains(t, screens[0], strings.Join([]string{
		"    Show current options  S",
		"    Arrows for Tabs       A       Off",
		"    Matching Brackets     B       Off",
		"    Find as Typed         F       Off",
		"    Search Matches        G       Off",
		"    Syntax Highlighting   H       Off",
		"    Auto-indenting        I       Off",
		"    Line Numbers          L       On",
		"    New Line              N       Off",
		"    Tab Key Inserts Space T       Off",
		"    View Trailing Blanks  V       Off",
		"    Wrap at Right Margin  W       Off",
	}, "\n"))
}

func TestFrameOptionsPut(t *testing.T) {
	var options text.FrameOptions
	options.Put(text.OptNewLine, true)
	assert.True(t, options.Has(text.OptNewLine))
	options.Put(text.OptNewLine, false)
	assert.False(t, options.Has(text.OptNewLine))
}

func TestOptionList(t *testing.T) {
	var options text.FrameOptions
	assert.Equal(t, "  None", optionList(options), "None sits under the options it stands for")
	options.Set(text.OptNewLine)
	options.Set(text.OptAutoIndent)
	assert.Equal(t, "(I,N)", optionList(options))
}

func TestSettingTheWidthRedrawsTheScreen(t *testing.T) {
	frame, ed, ft := commandFrame(t, "a line that is longer than that")
	Screen.Fixup(frame)

	frame, ok := runCommands(t, frame, ed, "EP'W=20'")
	require.True(t, ok)
	assert.Equal(t, "a line that is longe", ft.Row(1))

	_, ok = runCommands(t, frame, ed, "EP'W=80'")
	require.True(t, ok)
	assert.Equal(t, "a line that is longer than that", ft.Row(1))
}

func TestSettingTheWidthOfAnotherFrameLeavesTheScreen(t *testing.T) {
	frame, _, ft := commandFrame(t, "a line that is longer than that")
	other, ok := FrameEdit(frame, "OTHER")
	require.True(t, ok)
	Screen.Fixup(frame)
	ft.ClearScreen()

	require.NoError(t, setwidth(other, 20, false))

	assert.Empty(t, ft.Row(1))
}

func TestScreenOptions(t *testing.T) {
	saved := Defaults
	t.Cleanup(func() { Defaults = saved })
	setupInitialValues()
	assert.Equal(t, "  None", optionList(Defaults.Options), "in batch mode")

	SetScreenOptions()
	assert.Equal(t, "(B,F,G,I,N,T,V)", optionList(Defaults.Options))
}
