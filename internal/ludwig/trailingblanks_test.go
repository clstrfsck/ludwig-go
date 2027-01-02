package ludwig

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ludwig-go/internal/highlight"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// TestLayingOutTextIgnoresTrailingBlanks runs the word and paragraph commands on
// text with blanks at the ends of its lines, or other white space on the
// lines between paragraphs, and on the same text without. Dot and the
// visible text should end up the same.
func TestLayingOutTextIgnoresTrailingBlanks(t *testing.T) {
	lines := []string{
		"The first  line of the text", "is short", "", "", "   indented text that is a good", "deal longer than the others are", "x", "", "last one",
	}
	lineEnds := [][]string{
		{"  ", "", "   ", "", " ", "    ", " ", " ", " "},
		{"", "", "\f", "", "", "", "", "\v", ""},
		{"", "", "\f", " \f ", "", "", "", "\f\v", ""},
		{"", "", "\u00a0", " \u3000 ", "", "", "", "\u2028", ""},
	}
	oldCommands := []string{
		"yf", "2yf", ">yf", "yj", ">yj", "yc", ">yc", "yl", ">yl", "yr", ">yr", "ys", ">ys",
		"ya", "3ya", ">ya", "-ya", "-3ya", "<ya", "0ya",
	}
	newCommands := []string{
		"tff", "2tff", ">tff", "tfj", "tfs", "aw", "3aw", ">aw", "-aw", "-2aw", "<aw", "ap", "2ap", "-ap", ">ap", "<ap", "dp", "2dw",
	}
	for _, old := range []bool{true, false} {
		commands := newCommands
		if old {
			commands = oldCommands
		}
		for _, command := range commands {
			for nr := 1; nr <= len(lines); nr++ {
				for _, col := range []int{1, 7, 30} {
					run := func(ends []string) ([]string, int, int, bool) {
						content := make([]string, len(lines))
						for i, line := range lines {
							content[i] = line + ends[i]
						}
						frame, ed, _ := commandFrame(t, content...)
						loadCommands(old)
						frame.MarginLeft, frame.MarginRight = 1, 40
						frame.Dot = text.MarkCreate(frame.LineFromNumber(nr), col, frame.Dot)
						_, ok := runCommands(t, frame, ed, command)
						got := frameText(frame)
						for i := range got {
							got[i] = strings.TrimRight(got[i], " \f\v\u00a0\u3000\u2028")
						}
						return got, frame.Dot.Line.Number(), frame.Dot.Col, ok
					}
					wantText, wantLine, wantCol, wantOK := run(make([]string, len(lines)))
					for i, ends := range lineEnds {
						gotText, gotLine, gotCol, gotOK := run(ends)
						require.Equal(t, wantOK, gotOK, "%s at %d,%d, ends %d", command, nr, col, i)
						require.Equal(t, wantText, gotText, "%s at %d,%d, ends %d", command, nr, col, i)
						require.Equal(t, [2]int{wantLine, wantCol}, [2]int{gotLine, gotCol}, "%s at %d,%d, ends %d", command, nr, col, i)
					}
				}
			}
		}
	}
}

func TestLayingOutALineRemovesItsTrailingBlanks(t *testing.T) {
	for _, command := range []string{"yf", "yj", "yc", "yl", "yr", "ys"} {
		t.Run(command, func(t *testing.T) {
			frame, ed, _ := commandFrame(t, "some  text  ", "", "next  ")
			frame.MarginLeft, frame.MarginRight = 1, 40
			_, ok := runCommands(t, frame, ed, command)
			require.True(t, ok)
			got := frameText(frame)
			assert.Equal(t, strings.TrimRight(got[0], " "), got[0])
			assert.Equal(t, "next  ", got[2], "a line not laid out is left alone")
		})
	}
	t.Run("where fill breaks a line", func(t *testing.T) {
		frame, ed, _ := commandFrame(t, "one two three", "")
		frame.MarginLeft, frame.MarginRight = 1, 8
		_, ok := runCommands(t, frame, ed, "yf")
		require.True(t, ok)
		assert.Equal(t, []string{"one two", "three", ""}, frameText(frame))
	})
}

func TestRuboutInOvertypeModeAtTheEndOfALine(t *testing.T) {
	for _, tt := range []struct {
		col  int
		want string
	}{
		{5, "abc"}, {4, "ab d"}, {7, "abcd"}, {1, "abcd"},
	} {
		frame, _, _ := commandFrame(t, "abcd")
		editMode = modeOvertype
		frame.Dot.Col = tt.col
		charcmdRubout(frame, LeadParamNone, 1, true)
		assert.Equal(t, tt.want, frameText(frame)[0], "column %d", tt.col)
		assert.Equal(t, max(tt.col-1, 1), frame.Dot.Col)
	}
}

// blanksScreen shows lines, with a tab for each ^ in them, in a window 20
// wide with option V on and Dot at dotCol of the first.
func blanksScreen(t *testing.T, lines []string, dotCol int) (*Frame, *fakeTerminal) {
	t.Helper()
	ft := useFakeTerminal(t, 30, 6)
	frame, _ := screenFrame(t, 20, 6, make([]string, len(lines)))
	frame.Options.Set(text.OptTrailingBlanks)
	for i, line := range lines {
		frame.Dot = text.MarkCreate(frame.LineFromNumber(i+1), 1, frame.Dot)
		insertWithTabs(t, frame.Dot, line)
	}
	frame.Dot = text.MarkCreate(frame.FirstLine(), dotCol, frame.Dot)
	Screen.Fixup(frame)
	return frame, ft
}

func TestTrailingBlanksAreShownByCharactersWithoutATheme(t *testing.T) {
	withoutTheme(t)
	_, ft := blanksScreen(t, []string{"a b  ", "c ^", "  ", "none", strings.Repeat("x", 18) + "    "}, 1)

	assert.Equal(t, "a b··", ft.Row(1))
	assert.Equal(t, "c·→", strings.TrimRight(ft.Row(2), " "))
	assert.Equal(t, "··", ft.Row(3))
	assert.Equal(t, "none", ft.Row(4))
	assert.Equal(t, strings.Repeat("x", 18)+"··", ft.Row(5), "nothing is drawn right of the window")
}

func TestTrailingBlanksAreShownWhereverDotIs(t *testing.T) {
	withoutTheme(t)
	frame, ft := blanksScreen(t, []string{"ab    ", "cd  "}, 1)
	for _, col := range []int{3, 5, 7, 12} {
		frame.Dot.Col = col
		Screen.Fixup(frame)
		assert.Equal(t, "ab····", ft.Row(1), "column %d", col)
	}

	frame.Options.Clear(text.OptTrailingBlanks)
	Screen.redraw()
	assert.Equal(t, "ab", ft.Row(1))
}

func TestTypedBlanksAreShownOnceTypingStops(t *testing.T) {
	const (
		tab       = "\t"
		backspace = "\x7f"
	)
	for _, tc := range []struct {
		name string
		mode keyboardMode
		line string
		col  int
		keys []any
		want string
	}{
		{"Typed", modeInsert, "ab", 3, []any{"c", " ", " "}, "abc"},
		{"TypedTogether", modeInsert, "ab", 3, []any{"c  "}, "abc"},
		{"TypedAfterOthers", modeInsert, "ab  ", 5, []any{" "}, "ab··"},
		{"TypedBeforeOthers", modeInsert, "ab  ", 3, []any{" "}, "ab ··"},
		{"TypedAmongOthers", modeInsert, "ab  ", 4, []any{" "}, "ab· ·"},
		{"TypedOverOthers", modeOvertype, "ab   ", 4, []any{" "}, "ab· ·"},
		{"TypedPastTheEnd", modeInsert, "ab", 6, []any{" "}, "ab"},
		{"TextTypedAfterOthers", modeInsert, "ab  ", 5, []any{"c"}, "ab  c"},
		{"TabTyped", modeInsert, "ab", 3, []any{tab}, "ab"},
		{"TabAfterABlank", modeInsert, "ab", 3, []any{" ", tab}, "ab"},
		{"TabThatOnlyMoves", modeOvertype, "ab  ", 3, []any{tab}, "ab··"},
		{"RubbedOut", modeInsert, "ab", 3, []any{"   ", backspace}, "ab"},
		{"RubbedOutAndTypedAgain", modeInsert, "abc", 4, []any{"d", backspace, backspace, " "}, "ab"},
		{"RubbedOutWithNothingTyped", modeInsert, "ab   ", 6, []any{backspace}, "ab··"},
		{"MovedAway", modeInsert, "ab", 3, []any{"  ", ctrlA}, "ab··"},
		{"CommandThatDoesNotMove", modeInsert, "ab", 3, []any{"  ", "\\+M\r"}, "ab··"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			withoutTheme(t)
			frame, ed, ft := commandFrame(t, tc.line, "end")
			frame.Options.Set(text.OptTrailingBlanks)
			frame.Options.Set(text.OptTabKeyInserts)
			editMode = tc.mode
			frame.Dot.Col = tc.col

			t.Cleanup(func() { terminal.InsertMode(false) })
			typeKeys(t, frame, ed, ft, tc.keys...)

			assert.Equal(t, tc.want, ft.Row(1), "%q", frameText(frame))
		})
	}
}

func TestWithAThemeTrailingBlanksHaveABackground(t *testing.T) {
	styles := numberedStyles(t)
	_, ft := blanksScreen(t, []string{"ab  "}, 1)

	assert.Equal(t, "ab", strings.TrimRight(ft.Row(1), " "))
	plain := syntaxTheme.DefaultStyle().BG
	assert.NotEqual(t, plain, styles[trailingStyle].BG)
	assert.NotEqual(t, trailingStyle, ft.styled[[2]int{2, 1}])
	assert.Equal(t, trailingStyle, ft.styled[[2]int{3, 1}])
	assert.Equal(t, trailingStyle, ft.styled[[2]int{4, 1}])
	assert.NotEqual(t, trailingStyle, ft.styled[[2]int{5, 1}])
	assert.Zero(t, ft.style, "the style is put back")
}

func TestTrailingBlanksAreShownInAWindowMovedRight(t *testing.T) {
	withoutTheme(t)
	_, ft := blanksScreen(t, []string{"ab" + strings.Repeat(" ", 28)}, 1)

	Screen.slide(5)
	assert.Equal(t, strings.Repeat("·", 20), ft.Row(1))

	Screen.slide(20)
	assert.Equal(t, strings.Repeat("·", 5), ft.Row(1))
}

func TestTrailingBlanksCanBeSeenInEveryTheme(t *testing.T) {
	t.Cleanup(syntaxInitPlain)
	for _, name := range highlight.ThemeNames() {
		theme, err := highlight.LoadTheme(name)
		require.NoError(t, err)
		styles := numberStylesOf(t, theme)
		if plain := theme.DefaultStyle(); plain.BG.RGB && plain.FG.RGB {
			require.NotZero(t, trailingStyle, name)
			assert.GreaterOrEqual(t, contrast(styles[trailingStyle].BG, plain.BG), minTrailingContrast, name)
		} else {
			assert.Zero(t, trailingStyle, name)
		}
	}
}

func TestTheCommandThatRemovesTrailingBlanks(t *testing.T) {
	for _, tt := range []struct {
		command string
		want    string
		ok      bool
	}{
		{"ub", "a  |b |c|d |", true},
		{"+ub", "a  |b |c|d |", true},
		{"2ub", "a  |b |c|d|", true},
		{"9ub", "a  |b |c   |d |", false},
		{"-ub", "a  |b|c   |d |", true},
		{"-2ub", "a|b|c   |d |", true},
		{">ub", "a  |b |c|d|", true},
		{"<ub", "a|b|c   |d |", true},
		{"<ub>ub", "a|b|c|d|", true},
		{"@1ub", "a|b|c   |d |", true},
		{">zd ub", "a  |b |c   |d |", false},
	} {
		for _, old := range []bool{true, false} {
			t.Run(tt.command, func(t *testing.T) {
				frame, ed, _ := commandFrame(t, "a  ", "b ", "c   ", "d ", "")
				loadCommands(old)
				command := tt.command
				if !old {
					command = strings.ReplaceAll(command, "zd", "kd")
				}
				frame.Marks[1] = text.MarkCreate(frame.FirstLine(), 1, nil)
				frame.Dot = text.MarkCreate(frame.LineFromNumber(3), 4, frame.Dot)
				frame.TextModified = false
				before := strings.Join(frameText(frame), "|")

				_, ok := runCommands(t, frame, ed, command)

				assert.Equal(t, tt.ok, ok)
				assert.Equal(t, tt.want, strings.Join(frameText(frame), "|"))
				if tt.want != before {
					assert.True(t, frame.TextModified)
					modified := frame.Marks[text.MarkModified]
					assert.Equal(t, modified.Line.Used+1, modified.Col)
					assert.Equal(t, 3, frame.Dot.Line.Number(), "Dot should stay where it was")
					assert.Equal(t, 4, frame.Dot.Col)
				}
			})
		}
	}
}
