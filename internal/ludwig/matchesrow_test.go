package ludwig

import (
	"fmt"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// promptScreen shows a frame of count lines, row1 and so on, on a screen of
// ten rows, with Dot on line dot.
func promptScreen(t *testing.T, count, dot int) (*Frame, *Editor, *fakeTerminal) {
	t.Helper()
	frame, ed, _ := editorStructure(t)
	ft := useFakeTerminal(t, 60, 10)
	terminal.LudwigMode = terminal.LudwigScreen
	attributes := CmdTable.Attributes
	oldScreen := Screen
	t.Cleanup(func() { CmdTable.Attributes, Screen = attributes, oldScreen })
	loadCommandSpecs()
	frame.ScrHeight, frame.ScrWidth = 10, 60
	frame.MarginTop, frame.MarginBottom = 0, 0
	lines := text.LinesCreate(count)
	for i, line := range lines {
		str := fmt.Sprintf("row%d", i+1)
		line.ChangeLength(len(str))
		line.Str.FillCopyString(str, 1, len(str), ' ')
		line.Used = len(str)
	}
	text.LinesInject(lines, frame.LastLine())
	frame.Dot = text.MarkCreate(lines[0], 1, frame.Dot)
	Screen.Fixup(frame)
	frame.Dot = text.MarkCreate(lines[dot-1], 1, frame.Dot)
	Screen.Fixup(frame)
	require.Equal(t, "row1", ft.Row(1))
	require.NoError(t, spans.create(ed.codeStore(), "HEADER", text.MarkCreate(lines[0], 1, nil), text.MarkCreate(lines[0], 5, nil)))
	return frame, ed, ft
}

func askFor(frame *Frame, cmd Commands) error {
	var got text.TPar
	return tparGet1(frame, &text.TPar{Dlm: text.TpdPrompt, Str: text.EmptyStr()}, cmd, &got)
}

func TestMatchesRowIsPutBack(t *testing.T) {
	const matches = `HEADER "row1"`
	for _, tc := range []struct {
		name       string
		lines, dot int
		cmd        Commands
		row        int
	}{
		{"UnderAPromptAtTheTop", 30, 5, CmdSpanCopy, 2},
		{"AboveAPromptAtTheBottom", 30, 1, CmdSpanCopy, 9},
		{"AboveAPromptInFreeRows", 3, 1, CmdSpanCopy, 9},
		{"WhereTheSecondPromptGoes", 30, 5, CmdSpanAssign, 2},
		{"WhereTheSecondPromptGoesAtTheBottom", 30, 1, CmdSpanAssign, 10},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, _, ft := promptScreen(t, tc.lines, tc.dot)
			before := ft.Rows()

			ft.TypeString("he")
			_ = askFor(frame, tc.cmd)
			require.True(t, terminal.Interrupted(), "the keys should run out at the prompt")
			assert.Contains(t, ft.Row(tc.row), matches)

			terminal.ClearInterrupt()
			ft.TypeString("header\r")
			require.NoError(t, askFor(frame, tc.cmd))
			if CmdTable.Attributes[tc.cmd].TpCount == 1 {
				assert.Equal(t, before, ft.Rows())
			} else {
				assert.Equal(t, before[tc.row-1], ft.Row(tc.row))
			}
		})
	}
}

func TestMatchesRowIsNotTakenWithNothingToShow(t *testing.T) {
	frame, _, ft := promptScreen(t, 30, 5)
	t.Chdir(t.TempDir())
	require.NoError(t, os.Mkdir("src", 0o755))
	require.NoError(t, os.WriteFile("src/main.go", nil, 0o644))

	ft.TypeString("src/m")
	_ = askFor(frame, CmdFileInput)
	assert.Equal(t, "row2", ft.Row(2), "the directory has not been read")

	terminal.ClearInterrupt()
	ft.TypeString("src/m\t\x7f")
	_ = askFor(frame, CmdFileInput)
	assert.Equal(t, "main.go", ft.Row(2))
}

func TestMatchesSayTheEffectOfAReply(t *testing.T) {
	_, _, _ = promptScreen(t, 3, 1)
	t.Chdir(t.TempDir())
	require.NoError(t, os.WriteFile("main.go", nil, 0o644))

	for _, tc := range []struct {
		name  string
		kind  nameKind
		reply string
		want  string
	}{
		{"Nothing", spanToDefine, "", ""},
		{"NewSpan", spanToDefine, "he", "New span"},
		{"OldSpan", spanToDefine, "header", "Redefines this span"},
		{"Frame", spanToDefine, "oops", "That is a frame"},
		{"SpanToSet", spanToSet, "header", "Replaces its text"},
		{"NewFrame", frameToEdit, "work", "New frame"},
		{"OldFrame", frameToEdit, "oops", "Existing frame"},
		{"SpanThatMustExist", spanToUse, "he", ""},
		{"UnknownSpanThatMustExist", spanToUse, "zz", "No match"},
		{"TextOfASpan", spanToUse, "$zz$", ""},
		{"NewFile", fileToWrite, "mai", "New file"},
		{"OldFile", fileToWrite, "main.go", "Replaces this file"},
		{"FileThatMustExist", fileToRead, "mai", ""},
		{"UnknownFileThatMustExist", fileToRead, "zz", "No match"},
		{"ParentDirectory", directory, "..", ""},
		{"UnknownDirectory", directory, "main", "No match"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			help := helpFor(tc.kind)
			assert.Equal(t, tc.want, help.matches(tc.reply, tc.reply).effect)
		})
	}
}

func TestMatchesShowTheStartOfText(t *testing.T) {
	_, _, _ = promptScreen(t, 3, 1)
	name := DefaultFrameName

	for _, tc := range []struct {
		name  string
		kind  nameKind
		reply string
		want  matchingName
	}{
		{"Span", spanToUse, "header", matchingName{"Spans", "HEADER", `"row1"`}},
		{"FrameAmongSpans", spanToUse, name, matchingName{"Frames", name, `"row1..."`}},
		{"FrameAmongFrames", frameToEdit, name, matchingName{"", name, `"row1..."`}},
		{"EmptyFrame", frameToEdit, "oops", matchingName{"", "OOPS", `""`}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, []matchingName{tc.want}, helpFor(tc.kind).matches(tc.reply, tc.reply).names)
		})
	}
}

func TestDrawMatches(t *testing.T) {
	long := replyMatches{names: []matchingName{
		{"", "ALPHA", `"aaaa"`}, {"", "BETA", `"bbbb"`}, {"", "GAMMA", `"cccc"`}, {"", "DELTA", `"dddd"`},
	}}
	grouped := replyMatches{names: []matchingName{
		{"Spans", "ALPHA", `"aaaa"`}, {"Spans", "BETA", `"bbbb"`}, {"Frames", "GAMMA", `"cccc"`}, {"Frames", "DELTA", `"dddd"`},
	}}
	for _, tc := range []struct {
		name  string
		width int
		m     replyMatches
		reply string
		want  string
	}{
		{"WithDetails", 60, long, "", `ALPHA "aaaa"  BETA "bbbb"  GAMMA "cccc"  DELTA "dddd"`},
		{"WithoutDetailsIfTheyDoNotFit", 40, long, "", "ALPHA  BETA  GAMMA  DELTA"},
		{"AsManyAsFit", 20, long, "", "ALPHA  BETA  +2"},
		{"AlwaysTheOneChosen", 20, long, "DELTA", "GAMMA  DELTA"},
		{"OnlyTheEffect", 40, replyMatches{effect: "No match"}, "zz", "[No match]"},
		{"Grouped", 70, grouped, "", `Spans: ALPHA "aaaa"  BETA "bbbb"  Frames: GAMMA "cccc"  DELTA "dddd"`},
		{"GroupedWithoutDetails", 45, grouped, "", "Spans: ALPHA  BETA  Frames: GAMMA  DELTA"},
		{"GroupedAsManyAsFit", 34, grouped, "", "Spans: ALPHA  BETA  +2"},
		{"HeadingOfTheFirstShown", 26, grouped, "DELTA", "Frames: GAMMA  DELTA"},
		{"NoRoomForAny", 5, long, "", "+4"},
		{"AfterTheEffect", 40, replyMatches{effect: "New span", names: long.names}, "", "[New span]  ALPHA  BETA  GAMMA  DELTA"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ft := useFakeTerminal(t, tc.width, 3)

			drawMatches(2, tc.m, tc.reply)

			assert.Equal(t, tc.want, ft.Row(2))
		})
	}
}
