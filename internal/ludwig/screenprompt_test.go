// Tests for the messages and prompts that share the screen with the text, and
// for the screen changing size.

package ludwig

import (
	"bufio"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/files"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// showsAtEachKey records the screen each time the editor waits for a key, and
// then types the next of replies.
func showsAtEachKey(ft *fakeTerminal, replies ...string) *[]string {
	var screens []string
	ft.idle = func() {
		screens = append(screens, joinedRows(ft))
		if len(replies) > 0 {
			ft.TypeString(replies[0])
			replies = replies[1:]
		}
	}
	return &screens
}

func TestMessagesTakeRowsFromTheText(t *testing.T) {
	type window struct{ first, last, row int }
	for _, tc := range []struct {
		name   string
		window window
		dot    int
		want   []string // after each message
	}{
		{"DotOnTheTopLine", window{5, 10, 1}, 5, []string{
			"5 6 7 8 9 a", "5 6 7 8 a b", "5 6 7 a b c", "5 6 a b c d", "5 6 b c d e",
		}},
		{"DotOnTheBottomLine", window{5, 10, 1}, 10, []string{
			"6 7 8 9 10 a", "7 8 9 10 a b", "8 9 10 a b c", "9 10 a b c d", "10 a b c d e", "10 b c d e f",
		}},
		{"DotInTheMiddle", window{5, 10, 1}, 7, []string{
			"5 6 7 8 9 a", "6 7 8 9 a b", "7 8 9 a b c", "7 8 a b c d", "7 8 b c d e",
		}},
		{"RoomBelow", window{5, 6, 1}, 5, []string{
			"5 6 . . . a", "5 6 . . a b", "5 6 . a b c", "5 6 a b c d", "5 6 b c d e",
		}},
		{"RoomAbove", window{5, 8, 3}, 6, []string{
			". 5 6 7 8 a", "5 6 7 8 a b",
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ft := windowOn(t, 6, 20, tc.window.first, tc.window.last, tc.window.row)
			frame.Dot = text.MarkCreate(frame.LineFromNumber(tc.dot), 1, frame.Dot)

			var got []string
			for i := range tc.want {
				showMessageText(string(rune('a' + i)))
				got = append(got, joinedRows(ft))
			}

			assert.Equal(t, tc.want, got)
			assert.NotZero(t, frame.Dot.Line.ScrRowNr())
			assert.NotEqual(t, terminal.AttrNormal, ft.marked[[2]int{1, 6}], "a message stands out")
			ft.Type('x')
			Screen.Fixup(frame)
			shownRows(t, ft, frame)
		})
	}
}

func TestAMessageWithNoFrameOnTheScreen(t *testing.T) {
	ft := useFakeTerminal(t, 20, 4)
	for y, row := range []string{"one", "two", "three", "four"} {
		ft.MoveCursor(1, y+1)
		ft.Print(row)
	}
	ft.MoveCursor(1, 1)

	showMessageText("message")

	assert.Equal(t, "one three four message", joinedRows(ft))
}

func TestTheNextKeyClearsAMessage(t *testing.T) {
	frame, ft := windowOn(t, 6, 20, 5, 10, 1)
	showMessageText("a")
	showMessageText("b")
	screens := showsAtEachKey(ft, "x")

	Screen.Fixup(frame)

	assert.Equal(t, []string{"5 6 7 8 a b"}, *screens)
	assert.Equal(t, "5 6 7 8 9 10", shownRows(t, ft, frame))
	assert.Equal(t, 7, Screen.MsgRow)
	assert.Equal(t, int('x'), terminal.GetKey(), "the key is not lost")
}

func TestAnInterruptAtAMessageIsKept(t *testing.T) {
	frame, ft := windowOn(t, 6, 20, 5, 10, 1)
	showMessageText("a")

	Screen.Fixup(frame)

	assert.True(t, terminal.Interrupted())
	assert.Equal(t, "5 6 7 8 9 .", joinedRows(ft))
}

func TestMovingAwayFromAMessagePauses(t *testing.T) {
	paused := strings.TrimSpace(pauseMsg)
	t.Run("ToTextOffTheScreen", func(t *testing.T) {
		frame, ft := windowOn(t, 6, 20, 5, 10, 1)
		ft.width, terminal.TerminalInfo.Width, frame.ScrWidth = 40, 40, 40
		Screen.redraw()
		showMessageText("a")
		frame.Dot = text.MarkCreate(frame.LineFromNumber(12), 1, frame.Dot)
		screens := showsAtEachKey(ft, "\r")

		Screen.Fixup(frame)

		assert.Equal(t, []string{paused + " 6 7 8 9 a"}, *screens)
		assert.Equal(t, "7 8 9 10 11 12", shownRows(t, ft, frame))
		assert.Equal(t, 7, Screen.MsgRow)
	})

	t.Run("ToAnotherFrame", func(t *testing.T) {
		_, ft := windowOn(t, 6, 20, 5, 10, 1)
		showMessageText("a")
		other, _ := screenFrame(t, 20, 6, []string{"x", "y"})
		screens := showsAtEachKey(ft, "\r")

		Screen.Fixup(other)

		assert.Len(t, *screens, 1)
		assert.Equal(t, "x y . . . .", shownRows(t, ft, other))
	})
}

func TestPausePutsBackTheTopRow(t *testing.T) {
	for _, tc := range []struct {
		name             string
		first, last, row int
		want             string
	}{
		{"UnderAFullWindow", 5, 10, 1, "5 6 7 8 9 10"},
		{"AboveTheWindow", 5, 8, 3, ". . 5 6 7 8"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, ft := windowOn(t, 6, 20, tc.first, tc.last, tc.row)
			ft.MoveCursor(1, 4)
			screens := showsAtEachKey(ft, "\r")

			Screen.pause()

			require.Len(t, *screens, 1)
			assert.True(t, strings.HasPrefix((*screens)[0], "Paus"), "the prompt is on the top row")
			assert.Equal(t, tc.want, joinedRows(ft))
		})
	}

	t.Run("WithNoFrameItFollowsTheOutput", func(t *testing.T) {
		ft := useFakeTerminal(t, 40, 3)
		ft.Print("output")
		screens := showsAtEachKey(ft, "\r")

		Screen.pause()

		assert.Equal(t, []string{"output " + strings.TrimSpace(pauseMsg) + " ."}, *screens)
	})
}

func TestClearingMessagesWithNoFrameClearsTheScreen(t *testing.T) {
	ft := useFakeTerminal(t, 20, 3)
	ft.Print("output")
	Screen.MsgRow = 3

	Screen.ClearMsgs(false)

	assert.Equal(t, ". . .", joinedRows(ft))
	assert.Equal(t, 4, Screen.MsgRow)
}

// TestPromptsKeepOutOfTheWayOfDot asks for two replies in turn, "p" and "q".
func TestPromptsKeepOutOfTheWayOfDot(t *testing.T) {
	type window struct{ first, last, row int }
	for _, tc := range []struct {
		name          string
		window        window
		dot           int
		first, second string
		after         string
	}{
		{"AtTheTop", window{5, 10, 1}, 7, "p 6 7 8 9 10", "p1 q 7 8 9 10", "5 6 7 8 9 10"},
		{"AtTheBottomIfDotIsAtTheTop", window{5, 10, 1}, 6, "5 6 7 8 p 10", "5 6 7 8 p1 q", "5 6 7 8 9 10"},
		{"BelowTheEndOfTheFrame", window{19, 21, 1}, 19, "19 20 end . p .", "19 20 end . p1 q", "19 20 end . . ."},
		{"PartlyBelowTheEndOfTheFrame", window{17, 21, 1}, 17, "17 18 19 20 p .", "17 18 19 20 p1 q", "17 18 19 20 end ."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ft := windowOn(t, 6, 20, tc.window.first, tc.window.last, tc.window.row)
			frame.ScrHeight = tc.window.last + 1 - tc.window.first
			frame.Dot = text.MarkCreate(frame.LineFromNumber(tc.dot), 1, frame.Dot)
			screens := showsAtEachKey(ft, "1\r", "2\r")

			first, firstLen := Screen.getLineP(frame, "p", 2, 1, promptHelp{})
			second, secondLen := Screen.getLineP(frame, "q", 2, 2, promptHelp{})

			assert.Equal(t, []string{"1", "2"}, []string{first.Slice(1, firstLen), second.Slice(1, secondLen)})
			assert.Equal(t, []string{tc.first, tc.second}, *screens)
			assert.Equal(t, tc.after, shownRows(t, ft, frame))
		})
	}

	t.Run("AboveAShortWindow", func(t *testing.T) {
		frame, ft := windowOn(t, 6, 20, 5, 7, 4)
		frame.ScrHeight = 3
		screens := showsAtEachKey(ft, "1\r", "2\r")

		Screen.getLineP(frame, "p", 2, 1, promptHelp{})
		Screen.getLineP(frame, "q", 2, 2, promptHelp{})

		assert.Equal(t, []string{"p . <TOP> 5 6 7", "p1 q <TOP> 5 6 7"}, *screens)
		assert.Equal(t, ". . <TOP> 5 6 7", joinedRows(ft))
	})
}

func TestAnEmptyReplyEndsThePrompts(t *testing.T) {
	frame, ft := windowOn(t, 6, 20, 5, 10, 1)
	frame.Dot = text.MarkCreate(frame.LineFromNumber(8), 1, frame.Dot)
	promptRegion[2].LineNr = 3
	screens := showsAtEachKey(ft, "\r")

	_, outlen := Screen.getLineP(frame, "p", 2, 1, promptHelp{})

	assert.Zero(t, outlen)
	assert.Equal(t, []string{"p 6 7 8 9 10"}, *screens)
	assert.Equal(t, "5 6 7 8 9 10", shownRows(t, ft, frame))
	assert.Zero(t, promptRegion[2].LineNr)
}

func TestAPromptIsNotGivenAfterAnInterrupt(t *testing.T) {
	frame, ft := windowOn(t, 6, 20, 5, 10, 1)
	terminal.GetKey()
	require.True(t, terminal.Interrupted())
	ft.TypeString("reply\r")

	reply, _ := Screen.getLineP(frame, "p", 1, 1, promptHelp{})

	assert.Nil(t, reply)
	assert.Equal(t, "5 6 7 8 9 10", joinedRows(ft))
}

// batchInput makes the editor read input, in batch mode, for the rest of the
// test.
func batchInput(t *testing.T, input string) {
	t.Helper()
	terminal.LudwigMode = terminal.LudwigBatch
	old := files.Stdin
	files.Stdin = bufio.NewReader(strings.NewReader(input))
	t.Cleanup(func() { files.Stdin = old })
}

// output returns what f writes to standard output, which must fit in a pipe.
func output(t *testing.T, f func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	require.NoError(t, err)
	old := os.Stdout
	os.Stdout = w
	defer func() { os.Stdout = old }()
	f()
	require.NoError(t, w.Close())
	written, err := io.ReadAll(r)
	require.NoError(t, err)
	return string(written)
}

func TestRepliesInBatchMode(t *testing.T) {
	long := strings.Repeat("x", text.MaxStrLen)
	for _, tc := range []struct {
		name, input string
		want        []string
	}{
		{"ALineEach", "one\ntwo\n", []string{"one", "two"}},
		{"CarriageReturns", "one\r\ntwo\r\n", []string{"one", "two"}},
		{"NoLastLineBreak", "one", []string{"one"}},
		{"AnEmptyLine", "\ntwo\n", []string{"", "two"}},
		{"TooLong", long + "yz\ntwo\n", []string{long, "two"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			useFakeTerminal(t, 20, 6)
			frame, _ := screenFrame(t, 20, 6, []string{"text"})
			batchInput(t, tc.input)

			shown := output(t, func() {
				for _, want := range tc.want {
					reply, n := Screen.getLineP(frame, "p: ", 1, 1, promptHelp{})
					assert.Equal(t, want, reply.Slice(1, n))
				}
				reply, _ := Screen.getLineP(frame, "p: ", 1, 1, promptHelp{})
				assert.Nil(t, reply, "the input has ended")
			})

			assert.Equal(t, strings.Repeat("p: ", len(tc.want)+1), shown)
		})
	}
}

func TestVerifyShowsSomeOfTheText(t *testing.T) {
	for _, tc := range []struct {
		name    string
		replies []string
		screens []string
		beeps   int
	}{
		{"FirstShown", []string{"y"}, []string{"4 5 6 7 8 <BOTTOM> . Sure?"}, 0},
		{"AnotherLine", []string{"m", "y"}, []string{
			"4 5 6 7 8 <BOTTOM> . Sure?", "4 5 6 7 8 9 <BOTTOM> Sure?",
		}, 0},
		{"SeveralMoreLines", []string{"2", "y"}, []string{"4 5 6 7 8 <BOTTOM> . Sure?", "4 5 6 7 8 9 10 Sure?"}, 0},
		{"MoreLinesThanFit", []string{"9", "y"}, []string{"4 5 6 7 8 <BOTTOM> . Sure?", "4 5 6 7 8 9 10 Sure?"}, 0},
		{"AnUnknownReply", []string{"z", "y"}, []string{
			"4 5 6 7 8 <BOTTOM> . Sure?", "4 5 6 7 8 <BOTTOM> . " + ynaqmMsg,
		}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ft := useFakeTerminal(t, 40, 8)
			frame, _ := screenFrame(t, 40, 8, numberedLines(20))
			frame.Dot = text.MarkCreate(frame.LineFromNumber(6), 1, frame.Dot)
			frame.ScrDotLine = 3
			screens := showsAtEachKey(ft, tc.replies...)

			assert.Equal(t, verifyReplyYes, Screen.verify(frame, "Sure?"))

			assert.Equal(t, tc.screens, *screens)
			assert.Equal(t, tc.beeps, ft.beeps)
		})
	}
}

func TestVerifyInBatchMode(t *testing.T) {
	for _, tc := range []struct {
		name, input string
		want        verifyResponse
		shown       string
	}{
		{"Yes", "yes\n", verifyReplyYes, "Sure? "},
		{"UpperCase", "A\n", verifyReplyAlways, "Sure? "},
		{"AnEmptyLine", "\n", verifyReplyNo, "Sure? "},
		{"EndOfInput", "", verifyReplyNo, "Sure? "},
		{"AnUnknownReply", "z\nq\n", verifyReplyQuit, "Sure? " + ynaqmMsg},
	} {
		t.Run(tc.name, func(t *testing.T) {
			useFakeTerminal(t, 20, 6)
			frame, _ := screenFrame(t, 20, 6, []string{"text"})
			batchInput(t, tc.input)
			ExitAbort = false

			shown := output(t, func() { assert.Equal(t, tc.want, Screen.verify(frame, "Sure? ")) })

			assert.Equal(t, tc.shown, shown)
			assert.Equal(t, tc.want == verifyReplyQuit, ExitAbort)
		})
	}
}

func TestResizingAFrame(t *testing.T) {
	defaults := FrameDefaults{ScrHeight: 24, ScrWidth: 80, MarginTop: 4, MarginBottom: 4, MarginRight: 80}
	type size struct{ height, width, top, bottom, left, right int }
	for _, tc := range []struct {
		name          string
		height, width int
		frame, want   size
	}{
		{"DefaultsGrow", 36, 100, size{24, 80, 4, 4, 1, 80}, size{36, 100, 6, 6, 1, 100}},
		{"DefaultsShrink", 12, 40, size{24, 80, 4, 4, 1, 80}, size{12, 40, 2, 2, 1, 40}},
		{"ChosenSizesAreKept", 36, 100, size{10, 60, 2, 3, 5, 50}, size{10, 60, 2, 3, 5, 50}},
		{"ChosenSizesThatJustFit", 12, 40, size{12, 40, 5, 5, 40, 40}, size{12, 40, 5, 5, 40, 40}},
		{"ChosenSizesThatDoNotFit", 12, 40, size{13, 41, 6, 6, 41, 41}, size{12, 40, 2, 2, 1, 40}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, _, ft := commandFrame(t, "text")
			Screen.Fixup(frame)
			Defaults = defaults
			frame.ScrHeight, frame.ScrWidth = tc.frame.height, tc.frame.width
			frame.MarginTop, frame.MarginBottom = tc.frame.top, tc.frame.bottom
			frame.MarginLeft, frame.MarginRight = tc.frame.left, tc.frame.right
			ft.resize(tc.width, tc.height)
			ft.Print("stale")
			Screen.MsgRow = 2

			Screen.Fixup(frame)

			assert.Equal(t, tc.want, size{
				frame.ScrHeight, frame.ScrWidth, frame.MarginTop, frame.MarginBottom, frame.MarginLeft, frame.MarginRight,
			})
			band := tc.height / 6
			assert.Equal(t, FrameDefaults{
				ScrHeight: tc.height, ScrWidth: tc.width, MarginTop: band, MarginBottom: band, MarginRight: tc.width,
			}, Defaults)
			assert.False(t, terminal.TtWinChanged)
			assert.Equal(t, tc.height+1, Screen.MsgRow)
			assert.Equal(t, "text", ft.Row(1))
		})
	}
}

func TestWritingAListing(t *testing.T) {
	for _, tc := range []struct {
		name          string
		write         func()
		screen, batch string
	}{
		{"Str", func() { screenWriteStr(2, "text") }, "  text|", "  text"},
		{"StrWidth", func() { screenWriteStrWidth(1, "text", 6); screenWriteFileNameStr(0, "|") }, " text  ||", " text|"},
		{"StrTooWide", func() { screenWriteStrWidth(1, "text", 2) }, " te|", " text"},
		{"NameStr", func() { screenWriteNameStr(1, "héllo", 6); screenWriteFileNameStr(0, "|") }, " héllo ||", " héllo |"},
		{"NameStrTooWide", func() { screenWriteNameStr(1, "héllo", 2) }, " hé|", " hé"},
		{"FileNameStr", func() { screenWriteFileNameStr(1, "a.txt") }, " a.txtxxxxxxxxx|", " a.txt"},
		{"Lines", func() { screenWriteLines("a", "b") }, "a|b|", "a\nb\n"},
		{"Writeln", func() { screenWriteln() }, "xxxxxxxxxxxxxxx|", "\n"},
		{"Home", func() { screenHome(true) }, "|", "\n\n"},
		{"HomeWithoutClearing", func() { screenHome(false) }, "xxxxxxxxxxxxxxx|", "\n\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ft := useFakeTerminal(t, 15, 4)
			for y := range 4 {
				ft.MoveCursor(1, y+1)
				ft.Print(strings.Repeat("x", 15))
			}
			ft.MoveCursor(1, 1)
			tc.write()
			assert.True(t, strings.HasPrefix(strings.Join(ft.Rows(), "|"), tc.screen), "%q", ft.Rows())

			terminal.LudwigMode = terminal.LudwigBatch
			assert.Equal(t, tc.batch, output(t, tc.write))
		})
	}
}

func TestTheHelpPromptShowsWhatIsTyped(t *testing.T) {
	ft := useFakeTerminal(t, 40, 3)
	screens := showsAtEachKey(ft, "a", "b", "\x7f", "\x7f", "\x7f", "c", "\r")

	reply, _ := screenHelpPrompt("Topic:", "", "")
	assert.Equal(t, "c", reply)

	assert.Equal(t, []string{
		"Topic: . .", "Topic:a . .", "Topic:ab . .", "Topic:a . .", "Topic: . .", "Topic: . .", "Topic:c . .",
	}, *screens)
	assert.Equal(t, terminal.AttrNormal, ft.attr)
	_, y := ft.CursorPos()
	assert.Equal(t, 2, y)
	assert.NotContains(t, ft.marked, [2]int{7, 1}, "the reply is not bold")
	assert.Contains(t, ft.marked, [2]int{1, 1}, "the prompt is bold")
}

func TestEditingTheReplyToTheHelpPrompt(t *testing.T) {
	scrolling := []int{homeKey, endKey, terminal.UpKey, delKey}
	for _, tc := range []struct {
		name    string
		keys    []any
		want    string
		command int
		beeps   int
	}{
		{"InTheMiddle", []any{"sx", leftKey, "d", rightKey, delKey, retKey}, "sd", 0, 0},
		{"HomeAndEndMoveWithinIt", []any{"d", homeKey, "s", endKey, "x", retKey}, "sdx", 0, 0},
		{"HomeScrollsWhenEmpty", []any{homeKey}, "", homeKey, 0},
		{"EndScrollsOnceEmptyAgain", []any{"s", delKey, endKey}, "", endKey, 0},
		{"DeleteCharEmptiesItToo", []any{"s", homeKey, charKey, delKey}, "", delKey, 0},
		{"UpDoesNotScrollOtherwise", []any{"s", terminal.UpKey, retKey}, "s", 0, 1},
		{"TheFourthCharacterEndsItAnywhere", []any{"abd", leftKey, "c"}, "abcd", 0, 0},
		{"ASpaceEndsItAnywhere", []any{"sd", homeKey, " "}, "sd ", 0, 0},
		{"ASpaceAlone", []any{" "}, " ", 0, 0},
		{"AResizeKeepsIt", []any{"sd", leftKey, terminal.ResizeKey}, "sd", terminal.ResizeKey, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ft := useFakeTerminal(t, 40, 3)
			typeAll(ft, tc.keys...)

			reply, command := screenHelpPrompt("Topic:", "", "", append(scrolling, terminal.ResizeKey)...)

			require.False(t, terminal.Interrupted())
			assert.Equal(t, tc.want, reply)
			assert.Equal(t, tc.command, command)
			assert.Equal(t, tc.beeps, ft.beeps)
			assert.Empty(t, ft.keys)
		})
	}
}

func TestTheHelpPromptKeepsItsNote(t *testing.T) {
	ft := useFakeTerminal(t, 30, 3)
	screens := showsAtEachKey(ft, "a", "b", "\x7f", "\r")

	screenHelpPrompt("Topic:", "50%", "")

	assert.Equal(t, []string{
		"Topic:                     50% . .", "Topic:a                    50% . .",
		"Topic:ab                   50% . .", "Topic:a                    50% . .",
	}, *screens)
}

func TestPastingATopicAtTheHelpPrompt(t *testing.T) {
	ft := useFakeTerminal(t, 30, 3)
	ft.QueuePaste(terminal.Paste{Text: "sd"})
	typeAll(ft, retKey)

	reply, _ := screenHelpPrompt("Topic:", "", "")

	assert.Equal(t, "sd", reply)
}
