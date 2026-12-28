// Tests for screen handling, using the fake terminal.

package ludwig

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// screenFrame builds a frame whose lines hold the given content, sized to fit
// a terminal of the given width and height.
func screenFrame(t *testing.T, width, height int, lines []string) (*Frame, []*text.Line) {
	t.Helper()
	frame, textLines := contentLinesInFrame(lines)
	frame.ScrWidth = width
	frame.ScrHeight = height
	frame.ScrDotLine = 1
	frame.Dot = text.MarkCreate(textLines[0], 1, frame.Dot)
	return frame, textLines
}

func TestScreenMessage(t *testing.T) {
	t.Run("ShownOnBottomLine", func(t *testing.T) {
		ft := useFakeTerminal(t, 20, 5)

		showMessageText("Hello.")

		assert.Equal(t, "Hello.", ft.Row(5), "message should be on the bottom line")
		assert.Equal(t, terminal.AttrNormal, ft.attr, "attribute should be restored")
	})

	t.Run("WrapsOntoSuccessiveLines", func(t *testing.T) {
		ft := useFakeTerminal(t, 10, 5)

		// 23 characters into a 10-column terminal: 9 per line, since
		// Message leaves the last column alone.
		showMessageText("abcdefghijklmnopqrstuvw")

		assert.Equal(t, []string{"", "", "abcdefghi", "jklmnopqr", "stuvw"}, ft.Rows())
	})

	t.Run("WrapsByScreenCells", func(t *testing.T) {
		ft := useFakeTerminal(t, 10, 5)

		// Nine cells a line: a character above ASCII is not split, and a
		// wide one that would only half fit moves to the next line.
		showMessageText("abcdefgh€€x")
		showMessageText("abcdefgh字x")

		assert.Equal(t, []string{"", "abcdefgh€", "€x", "abcdefgh", "字x"}, ft.Rows())
	})

	t.Run("SilentWhenHungUp", func(t *testing.T) {
		ft := useFakeTerminal(t, 20, 5)
		Hangup = true

		showMessageText("Not shown.")

		assert.Equal(t, []string{"", "", "", "", ""}, ft.Rows(), "nothing should be drawn")
	})
}

func TestScreenDrawLine(t *testing.T) {
	t.Run("DrawsLineContent", func(t *testing.T) {
		ft := useFakeTerminal(t, 20, 5)
		frame, lines := screenFrame(t, 20, 5, []string{"hello", "world"})
		Screen.Frame = frame

		lines[1].SetScrRowNr(2)
		Screen.drawLine(lines[1])

		assert.Equal(t, "world", ft.Row(2))
	})

	t.Run("TruncatesToFrameWidth", func(t *testing.T) {
		ft := useFakeTerminal(t, 20, 5)
		frame, lines := screenFrame(t, 5, 5, []string{"abcdefghij"})
		Screen.Frame = frame

		lines[0].SetScrRowNr(1)
		Screen.drawLine(lines[0])

		assert.Equal(t, "abcde", ft.Row(1), "only ScrWidth characters should be drawn")
	})

	t.Run("AppliesHorizontalOffset", func(t *testing.T) {
		ft := useFakeTerminal(t, 20, 5)
		frame, lines := screenFrame(t, 5, 5, []string{"abcdefghij"})
		frame.ScrOffset = 3
		Screen.Frame = frame

		lines[0].SetScrRowNr(1)
		Screen.drawLine(lines[0])

		assert.Equal(t, "defgh", ft.Row(1), "drawing should start at ScrOffset")
	})

	t.Run("HighlightedLineFillingTheWidthIsNotCleared", func(t *testing.T) {
		for name, runs := range map[string][]text.StyleRun{
			"no runs":   {},
			"with runs": {{Start: 0, Style: 1}, {Start: 2, Style: 2}},
		} {
			t.Run(name, func(t *testing.T) {
				ft := useFakeTerminal(t, 5, 5)
				frame, lines := screenFrame(t, 5, 5, []string{"abcde"})
				Screen.Frame = frame
				lines[0].SetHlRuns(runs)

				lines[0].SetScrRowNr(1)
				Screen.drawLine(lines[0])

				assert.Equal(t, "abcde", ft.Row(1))
			})
		}
	})

	t.Run("HighlightedLineShortOfTheWidthClearsTheRest", func(t *testing.T) {
		for name, content := range map[string]string{
			"short line":                         "abc",
			"wide character that only half fits": "abcd你",
		} {
			t.Run(name, func(t *testing.T) {
				ft := useFakeTerminal(t, 5, 5)
				frame, lines := screenFrame(t, 5, 5, []string{content})
				Screen.Frame = frame
				lines[0].SetHlRuns([]text.StyleRun{})
				ft.MoveCursor(1, 1)
				ft.Print("zzzzz")

				lines[0].SetScrRowNr(1)
				Screen.drawLine(lines[0])

				assert.Equal(t, content[:min(len(content), 4)], strings.TrimRight(ft.Row(1), " "))
				assert.NotContains(t, ft.Row(1), "z", "the stale text should be cleared")
			})
		}
	})

	t.Run("ClearsRowForEmptyLine", func(t *testing.T) {
		ft := useFakeTerminal(t, 20, 5)
		frame, lines := screenFrame(t, 20, 5, []string{""})
		Screen.Frame = frame

		ft.MoveCursor(1, 1)
		ft.Print("stale content")
		lines[0].SetScrRowNr(1)
		Screen.drawLine(lines[0])

		assert.Equal(t, "", ft.Row(1), "an empty line should clear the row")
	})
}

func TestScreenLoad(t *testing.T) {
	t.Run("DrawsFrameFromTop", func(t *testing.T) {
		ft := useFakeTerminal(t, 20, 5)
		frame, lines := screenFrame(t, 20, 5, []string{"one", "two", "three"})

		Screen.load(lines[0])

		assert.Same(t, frame, Screen.Frame, "frame should be loaded")
		assert.Equal(t, 1, lines[0].ScrRowNr(), "first line should be on row 1")
		rows := ft.Rows()
		assert.Equal(t, []string{"one", "two", "three"}, rows[:3])
	})

	t.Run("RedrawKeepsContent", func(t *testing.T) {
		ft := useFakeTerminal(t, 20, 5)
		_, lines := screenFrame(t, 20, 5, []string{"one", "two"})
		Screen.load(lines[0])

		Screen.redraw()

		rows := ft.Rows()
		assert.Equal(t, []string{"one", "two"}, rows[:2], "redraw should show the same content")
	})
}

func TestScreenVerify(t *testing.T) {
	oldAbort := ExitAbort
	t.Cleanup(func() { ExitAbort = oldAbort })

	cases := []struct {
		name string
		keys []int
		want verifyResponse
	}{
		{"Yes", []int{'Y'}, verifyReplyYes},
		{"No", []int{'N'}, verifyReplyNo},
		{"Always", []int{'A'}, verifyReplyAlways},
		{"Quit", []int{'Q'}, verifyReplyQuit},
		{"LowerCaseAccepted", []int{'y'}, verifyReplyYes},
		{"ReturnMeansNo", []int{13}, verifyReplyNo},
		{"InvalidKeyReprompts", []int{'z', 'Y'}, verifyReplyYes},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ft := useFakeTerminal(t, 20, 6)
			_, lines := screenFrame(t, 20, 6, []string{"text"})
			frame := frameOf(lines[0].Frame())
			Screen.load(lines[0])
			ft.Type(c.keys...)

			got := Screen.verify(frame, "Sure? ")

			require.False(t, terminal.Interrupted(), "test should not have run out of keys")
			assert.Equal(t, c.want, got)
		})
	}

	t.Run("RestoresFrameHeightAndMargins", func(t *testing.T) {
		ft := useFakeTerminal(t, 20, 10)
		_, lines := screenFrame(t, 20, 10, []string{"text"})
		frame := frameOf(lines[0].Frame())
		frame.MarginTop = 2
		frame.MarginBottom = 3
		Screen.load(lines[0])
		ft.Type('Y')

		Screen.verify(frame, "Sure? ")

		assert.Equal(t, 10, frame.ScrHeight, "height should be restored")
		assert.Equal(t, 2, frame.MarginTop, "top margin should be restored")
		assert.Equal(t, 3, frame.MarginBottom, "bottom margin should be restored")
	})
}

func TestVduDisplayStr(t *testing.T) {
	t.Run("TruncatesAtRightMargin", func(t *testing.T) {
		ft := useFakeTerminal(t, 10, 3)

		terminal.MoveCurs(6, 1)
		terminal.DisplayStr("abcdefgh", false)

		assert.Equal(t, "     abcde", ft.Row(1), "output should stop at the right margin")
	})

	t.Run("ClearsToEOLWhenAsked", func(t *testing.T) {
		ft := useFakeTerminal(t, 10, 3)
		ft.MoveCursor(1, 1)
		ft.Print("XXXXXXXXXX")

		terminal.MoveCurs(1, 1)
		terminal.DisplayStr("ab", true)

		assert.Equal(t, "ab", ft.Row(1), "the rest of the line should be cleared")
	})

	t.Run("DoesNotClearWhenOutputHitMargin", func(t *testing.T) {
		ft := useFakeTerminal(t, 5, 3)

		terminal.MoveCurs(1, 1)
		terminal.DisplayStr("abcde", true)

		assert.Equal(t, "abcde", ft.Row(1))
	})
}

func TestVduGetInput(t *testing.T) {
	t.Run("ReadsUntilReturn", func(t *testing.T) {
		ft := useFakeTerminal(t, 40, 3)
		ft.TypeString("abc")
		ft.Type(terminal.CR)

		str, outlen := terminal.GetInput("> ", 10)

		require.Equal(t, 3, outlen)
		assert.Equal(t, "abc", str.Slice(1, outlen))
		assert.Equal(t, "> abc", ft.Row(1), "prompt and input should be echoed")
	})

	t.Run("BackspaceRemovesCharacter", func(t *testing.T) {
		ft := useFakeTerminal(t, 40, 3)
		ft.TypeString("ab")
		ft.Type(terminal.BS)
		ft.TypeString("c")
		ft.Type(terminal.CR)

		str, outlen := terminal.GetInput("", 10)

		require.Equal(t, 2, outlen)
		assert.Equal(t, "ac", str.Slice(1, outlen))
	})

	t.Run("ControlCharacterBeeps", func(t *testing.T) {
		ft := useFakeTerminal(t, 40, 3)
		ft.Type(1) // CONTROL-A
		ft.TypeString("a")
		ft.Type(terminal.CR)

		str, outlen := terminal.GetInput("", 10)

		assert.Equal(t, 1, ft.beeps, "a control character should beep")
		require.Equal(t, 1, outlen)
		assert.Equal(t, "a", str.Slice(1, outlen))
	})

	t.Run("RefusesMoreThanRequestedLength", func(t *testing.T) {
		ft := useFakeTerminal(t, 40, 3)
		ft.TypeString("abcde")
		ft.Type(terminal.CR)

		str, outlen := terminal.GetInput("", 3)

		assert.False(t, terminal.Interrupted(), "RETURN should end the reply")
		assert.Equal(t, "abc", str.Slice(1, outlen))
		assert.Equal(t, 2, ft.beeps, "each character refused should beep")
	})

	t.Run("ScrollsALongReply", func(t *testing.T) {
		ft := useFakeTerminal(t, 12, 3)
		ft.TypeString("abcdefghijklmnop")
		ft.Type(terminal.CR)

		str, outlen := terminal.GetInput("P: ", text.MaxStrLen)

		assert.False(t, terminal.Interrupted(), "RETURN should end the reply")
		assert.Equal(t, "abcdefghijklmnop", str.Slice(1, outlen))
		assert.Equal(t, "P: ijklmnop", ft.Row(1))
		assert.Zero(t, ft.beeps)
	})

	t.Run("ScrollsBackAsCharactersAreRubbedOut", func(t *testing.T) {
		ft := useFakeTerminal(t, 12, 3)
		ft.TypeString("abcdefghijkl")
		ft.Type(terminal.DEL, terminal.DEL, terminal.DEL, terminal.DEL, terminal.DEL, terminal.CR)

		str, outlen := terminal.GetInput("P: ", text.MaxStrLen)

		assert.Equal(t, "abcdefg", str.Slice(1, outlen))
		assert.Equal(t, "P: abcdefg", ft.Row(1))
	})

	t.Run("CutsAPromptThatLeavesNoRoom", func(t *testing.T) {
		ft := useFakeTerminal(t, 24, 3)
		ft.TypeString("abc")
		ft.Type(terminal.CR)

		str, outlen := terminal.GetInput("A prompt as wide as this", text.MaxStrLen)

		assert.Equal(t, "abc", str.Slice(1, outlen))
		assert.Equal(t, "A prompt as wiabc", ft.Row(1))
	})
}

func TestVduGetText(t *testing.T) {
	t.Run("ReadsUpToLength", func(t *testing.T) {
		ft := useFakeTerminal(t, 40, 3)
		ft.TypeString("abc")
		str := text.NewBlankStr(text.MaxStrLen)

		n := terminal.GetText(3, str)

		require.Equal(t, 3, n)
		assert.Equal(t, "abc", str.Slice(1, n))
	})

	t.Run("StopsAtTerminator", func(t *testing.T) {
		ft := useFakeTerminal(t, 40, 3)
		terminal.NewIntroducer('\\')
		ft.TypeString("ab\\cd")
		str := text.NewBlankStr(text.MaxStrLen)

		n := terminal.GetText(5, str)

		require.Equal(t, 2, n, "reading should stop at the introducer")
		assert.Equal(t, "ab", str.Slice(1, n))
		assert.Equal(t, '\\', rune(terminal.GetKey()), "the terminator should be pushed back")
	})
}

func TestVduDisplayCrLf(t *testing.T) {
	t.Run("MovesToNextLine", func(t *testing.T) {
		ft := useFakeTerminal(t, 10, 3)
		terminal.MoveCurs(5, 1)

		terminal.DisplayCrLf()

		x, y := ft.CursorPos()
		assert.Equal(t, 1, x, "cursor should go to the first column")
		assert.Equal(t, 2, y, "cursor should go to the next line")
	})

	t.Run("ScrollsOnBottomLine", func(t *testing.T) {
		ft := useFakeTerminal(t, 10, 3)
		ft.MoveCursor(1, 1)
		ft.Print("top")
		terminal.MoveCurs(1, 3)

		terminal.DisplayCrLf()

		_, y := ft.CursorPos()
		assert.Equal(t, 3, y, "cursor should stay on the bottom line")
		assert.Equal(t, "", ft.Row(1), "the screen should have scrolled up")
	})
}

func TestQueryAtAPrompt(t *testing.T) {
	help := terminal.ReplyHelp{Check: func(reply string) string {
		if reply == "bad" {
			return "Wrong"
		}
		return ""
	}}
	for _, tc := range []struct {
		name, keys, want string
		row              string
		interrupted      bool
	}{
		{"TakesAGoodReply", "good\r", "good", "? good", false},
		{"SaysWhatIsWrong", "bad\r", "bad", "? bad  Wrong; RETURN again to use it", true},
		{"TakesItOnASecondReturn", "bad\r\r", "bad", "? bad  Wrong; RETURN again to use it", false},
		{"KeepsItToBeChanged", "bad\r\x7fr\r", "bar", "? bar", false},
		{"AsksAgainOnceChanged", "bad\r\x7fd\r", "bad", "? bad  Wrong; RETURN again to use it", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ft := useFakeTerminal(t, 50, 2)
			ft.TypeString(tc.keys)

			reply, n := terminal.GetHelpedInput("? ", 20, help)

			assert.Equal(t, tc.interrupted, terminal.Interrupted())
			assert.Equal(t, tc.want, reply.Slice(1, n))
			assert.Equal(t, tc.row, ft.Row(1))
		})
	}
}

func TestQueryLeavesRoomForTheReply(t *testing.T) {
	ft := useFakeTerminal(t, 24, 2)
	ft.TypeString("abcdefghijklmnop\r\r")

	reply, n := terminal.GetHelpedInput("? ", 20, terminal.ReplyHelp{Check: func(string) string { return "Wrong" }})

	assert.Equal(t, "abcdefghijklmnop", reply.Slice(1, n))
	assert.Equal(t, "? ghijklmnop  Wrong; RE", ft.Row(1))
}
