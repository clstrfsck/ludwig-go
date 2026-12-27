package ludwig

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

func TestTparToMark(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want int
		err  text.Error
	}{
		{"UserMark", "3", 3, ""},
		{"HighestUserMark", "9", text.MaxUserMarkNumber, ""},
		{"Equals", "=", text.MarkEquals, ""},
		{"Modified", "%", text.MarkModified, ""},
		{"Empty", "", -1, MsgIllegalMarkNumber},
		{"Zero", "0", -1, MsgIllegalMarkNumber},
		{"TooHigh", "10", -1, MsgIllegalMarkNumber},
		{"NotANumber", "x", -1, MsgIllegalMarkNumber},
		{"TrailingJunk", "3x", -1, MsgIllegalMarkNumber},
		{"TwoCharacters", "==", -1, MsgIllegalMarkNumber},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mark, err := tparToMark(literalTpar(c.in))

			if c.err == "" {
				require.NoError(t, err)
			} else {
				assert.ErrorIs(t, err, c.err)
			}
			assert.Equal(t, c.want, mark)
		})
	}
}

func TestTparToInt(t *testing.T) {
	t.Run("ReadsNumber", func(t *testing.T) {
		n, next, err := tparToInt(literalTpar("42x"), 1)

		require.NoError(t, err)
		assert.Equal(t, 42, n)
		assert.Equal(t, 3, next, "next should be the position after the digits")
	})

	t.Run("NotANumber", func(t *testing.T) {
		_, _, err := tparToInt(literalTpar("x"), 1)

		assert.ErrorIs(t, err, MsgInvalidInteger)
	})

	t.Run("Overflow", func(t *testing.T) {
		_, _, err := tparToInt(literalTpar("999999999999999999999999"), 1)

		assert.ErrorIs(t, err, MsgInvalidInteger)
	})
}

func TestTparGet1(t *testing.T) {
	t.Run("NoParameterIsQuiet", func(t *testing.T) {
		frame, _ := contentLineInFrame("text")
		var tran text.TPar

		err := tparGet1(frame, nil, CmdSpanDefine, &tran)

		assert.ErrorIs(t, err, text.ErrQuiet, "a missing parameter has no message of its own")
	})

	t.Run("CopiesLiteralParameter", func(t *testing.T) {
		frame, _ := contentLineInFrame("text")
		var tran text.TPar

		err := tparGet1(frame, literalTpar("SPANNAME"), CmdSpanDefine, &tran)

		require.NoError(t, err)
		assert.Equal(t, "SPANNAME", tran.Str.Slice(1, tran.Len))
	})

	t.Run("UnknownSpanReference", func(t *testing.T) {
		useFakeTerminal(t, 80, 24)
		saveAndClearSpans(t)
		frame, _ := contentLineInFrame("text")
		var tran text.TPar
		// A span delimiter asks for the named span's contents.
		tpar := &text.TPar{Dlm: text.TpdSpan, Len: 6, Str: text.NewStrFrom("NOSUCH")}

		err := tparGet1(frame, tpar, CmdSpanDefine, &tran)

		assert.ErrorIs(t, err, MsgNoSuchSpan)
	})

	t.Run("PromptNotAllowedInBatchMode", func(t *testing.T) {
		useFakeTerminal(t, 80, 24)
		terminal.LudwigMode = terminal.LudwigBatch
		frame, _ := contentLineInFrame("text")
		var tran text.TPar
		tpar := &text.TPar{Dlm: text.TpdPrompt, Len: 3, Str: text.NewStrFrom("Hm?")}

		err := tparGet1(frame, tpar, CmdSpanDefine, &tran)

		assert.ErrorIs(t, err, MsgInteractiveModeOnly)
	})
}

func TestTparAnalyseRecursionLimit(t *testing.T) {
	useFakeTerminal(t, 80, 24)
	frame, _ := contentLineInFrame("text")
	tran := literalTpar("x")

	err := tparAnalyse(frame, CmdSpanDefine, tran, maxTparRecursion+1, 1, spanToDefine)

	assert.ErrorIs(t, err, MsgTparTooDeep)
}
