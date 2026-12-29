package ludwig

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/text"
)

// frameView is what undoing a command puts back.
type frameView struct {
	lines    []string
	line     int
	col      int
	modified bool
}

func viewOf(frame *Frame) frameView {
	return frameView{frameText(frame), frame.Dot.Line.Number(), frame.Dot.Col, frame.TextModified}
}

// TestUndoCommands runs each command as one step, as the editor does for a
// command line, then checks that undoing it puts back the text and Dot,
// and that redoing it gives back what the command made.
func TestUndoCommands(t *testing.T) {
	paragraph := []string{
		"The quick brown fox",
		"  jumps over the lazy dog.",
		"",
		"Pack my  box with   five dozen",
		"liquor jugs, then sleep.",
	}
	tests := []struct {
		name     string
		setup    string
		commands string
	}{
		{"Insert", "2A 5J", "I'xyz'"},
		{"InsertLines", "A", "I'one$two$three'"},
		{"Overtype", "4J", "O'QUICKER'"},
		{"DeleteForwards", "4J", "6D"},
		{"DeleteBackwards", "A 9J", "-5D"},
		{"DeleteToTheEnd", "A 9J", ">D"},
		{"InsertCharacters", "3J", "4C"},
		{"SplitLine", "A 8J", "SL"},
		{"InsertLine", "A", "3L"},
		{"KillLines", "A", "2K"},
		{"KillTheRest", "A", ">K"},
		{"SwapLines", "A", "2SW"},
		{"DittoFromAbove", "A", "5\""},
		{"DittoFromBelow", "", "4'"},
		{"ChangeCase", "4J", "5*U"},
		{"Replace", "", ">R/o/0/"},
		{"ReplaceAcrossLines", "", "3R/ /$/"},
		{"CopyASpan", "M 2A", "SD'x' A SC'x'"},
		{"CopyASpanTwice", "M 2A", "SD'x' A 2SC'x'"},
		{"TransferASpan", "M A 6J", "SD'x' 2A ST'x'"},
		{"WordDelete", "4J", "2YD"},
		{"WordSqueeze", "3A", "YS"},
		{"Fill", "11J } -11J", "YF"},
		{"FillAParagraph", "29J } -29J", ">YF"},
		{"Justify", "29J } -29J", "YJ"},
		{"Centre", "39J } -39J", "2YC"},
		{"AlignRight", "39J } -39J", "2YR"},
		{"AlignLeft", "A 39J } -35J {", "YL"},
		{"SeveralCommands", "", "I'a' A 3D 2A SL K"},
		{"RepeatedCommands", "", "3(I'-' A)"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Cleanup(text.EndStep)
			frame, ed, ft := commandFrame(t, paragraph...)
			if tc.setup != "" {
				var ok bool
				frame, ok = runCommands(t, frame, ed, tc.setup)
				require.True(t, ok, "setup %q: %q", tc.setup, ft.Shown())
			}
			before := viewOf(frame)

			text.BeginStep(frame.Frame)
			frame, ok := runCommands(t, frame, ed, tc.commands)
			text.EndStep()
			require.True(t, ok, "%q: %q", tc.commands, ft.Shown())
			after := viewOf(frame)
			require.NotEqual(t, before.lines, after.lines, "the command should change the text")
			require.NoError(t, frame.Check())

			require.True(t, frame.Undo())
			assert.Equal(t, before, viewOf(frame), "after undo")
			assert.NoError(t, frame.Check())
			assert.False(t, frame.Undo(), "the command is one step")

			require.True(t, frame.Redo())
			assert.Equal(t, after, viewOf(frame), "after redo")
			assert.NoError(t, frame.Check())
		})
	}
}

func TestUndoHistories(t *testing.T) {
	t.Run("SpecialFramesKeepNone", func(t *testing.T) {
		_, ed, _ := commandFrame(t)
		for _, f := range []*Frame{ed.oopsFrame(), ed.cmdFrame(), ed.heapFrame()} {
			assert.Nil(t, f.History, "frame %s", f.Span.Name)
		}
	})

	t.Run("DeletedTextGoesToOopsWithoutAHistory", func(t *testing.T) {
		t.Cleanup(text.EndStep)
		frame, ed, _ := commandFrame(t, "abc def")
		text.BeginStep(frame.Frame)
		frame, ok := runCommands(t, frame, ed, "4D")
		text.EndStep()
		require.True(t, ok)
		require.Equal(t, []string{"def"}, frameText(frame))

		require.True(t, frame.Undo())
		assert.Equal(t, []string{"abc def"}, frameText(frame))
		assert.Equal(t, 1, frame.History.RedoSteps())
	})

	t.Run("ANewFrameKeepsOne", func(t *testing.T) {
		frame, ed, _ := commandFrame(t)
		frame, ok := runCommands(t, frame, ed, "ED'other'")
		require.True(t, ok)
		assert.NotNil(t, frame.History)
	})
}

func TestUndoAndFiles(t *testing.T) {
	// pagedFrame returns a frame reading a file too large for its space,
	// so that only some of the file is read in.
	pagedFrame := func(t *testing.T) (*Frame, *FileState, []string) {
		_, fs, dir, _ := fileTest(t)
		FileData.Space = 12000
		frame, ok := FrameEdit(nil, "PAGED")
		require.True(t, ok)
		lines := make([]string, 2000)
		for i := range lines {
			lines[i] = fmt.Sprintf("line %06d of text", i+1)
		}
		path := filepath.Join(dir, "paged.txt")
		writeFile(t, path, strings.Join(lines, "\n")+"\n")
		require.True(t, fs.command(frame, CmdFileInput, LeadParamNone, 0, nil, literalTpar(path), true))
		require.False(t, fs.Files[frame.InputFile].EOF, "the file should be too large to read whole")
		return frame, fs, lines
	}
	edit := func(t *testing.T, frame *Frame) {
		t.Helper()
		text.BeginStep(frame.Frame)
		insertText(t, frame, "x")
		text.EndStep()
	}

	t.Run("ReadingInMoreKeepsTheHistory", func(t *testing.T) {
		t.Cleanup(text.EndStep)
		frame, fs, lines := pagedFrame(t)
		edit(t, frame)
		read := len(frameText(frame))
		// More space, as EP $S gives, lets more of the file be read in.
		frame.SpaceLimit += 12000
		frame.SpaceLeft += 12000

		text.BeginStep(frame.Frame)
		require.True(t, fs.Page(frame))
		text.EndStep()
		require.Greater(t, len(frameText(frame)), read, "more of the file should be read in")

		assert.Equal(t, 1, frame.History.Steps())
		require.True(t, frame.Undo())
		assert.Equal(t, lines[:len(frameText(frame))], frameText(frame))
	})

	t.Run("PagingOutForgetsTheHistory", func(t *testing.T) {
		t.Cleanup(text.EndStep)
		frame, fs, _ := pagedFrame(t)
		edit(t, frame)
		frame.Dot = text.MarkCreate(frame.FirstLine().Next().Next(), 1, frame.Dot)

		text.BeginStep(frame.Frame)
		require.True(t, fs.Page(frame))
		text.EndStep()

		assert.Zero(t, frame.History.Steps())
		assert.False(t, frame.Undo())
	})

	t.Run("ClosingTheOutputForgetsTheHistory", func(t *testing.T) {
		t.Cleanup(text.EndStep)
		frame, fs, dir, _ := fileTest(t)
		path := filepath.Join(dir, "out.txt")
		require.True(t, fs.command(frame, CmdFileOutput, LeadParamNone, 0, nil, literalTpar(path), true))
		edit(t, frame)

		text.BeginStep(frame.Frame)
		require.True(t, fs.command(frame, CmdFileOutput, LeadParamMinus, 0, nil, nil, true))
		text.EndStep()

		assert.Empty(t, frameText(frame))
		assert.Zero(t, frame.History.Steps())
	})
}

// runStep runs commands as one step, as the editor runs a command line.
func runStep(t *testing.T, frame *Frame, ed *Editor, commands string) (*Frame, bool) {
	t.Helper()
	text.BeginStep(frame.Frame)
	defer text.EndStep()
	return runCommands(t, frame, ed, commands)
}

// typedSteps returns a frame in which a, b and c were each typed by a
// command line of their own.
func typedSteps(t *testing.T) (*Frame, *Editor) {
	t.Cleanup(text.EndStep)
	frame, ed, _ := commandFrame(t)
	for _, s := range []string{"a", "b", "c"} {
		var ok bool
		frame, ok = runStep(t, frame, ed, "I'"+s+"'")
		require.True(t, ok)
	}
	return frame, ed
}

func TestUserUndo(t *testing.T) {
	tests := []struct {
		name     string
		commands []string
		want     string
		ok       bool
	}{
		{"UndoOne", []string{"UU"}, "ab", true},
		{"UndoOneWithPlus", []string{"+UU"}, "ab", true},
		{"UndoTwo", []string{"2UU"}, "a", true},
		{"UndoThemAll", []string{">UU"}, "", true},
		{"UndoTooMany", []string{"4UU"}, "abc", false},
		{"RedoOne", []string{"2UU", "-UU"}, "ab", true},
		{"RedoTwo", []string{">UU", "-2UU"}, "ab", true},
		{"RedoThemAll", []string{">UU", "<UU"}, "abc", true},
		{"RedoTooMany", []string{"UU", "-2UU"}, "ab", false},
		{"RedoNothing", []string{"-UU"}, "abc", false},
		{"UndoInTheSameLine", []string{"I'x' UU"}, "abc", true},
		{"EditAfterUndoInTheSameLine", []string{"I'x' UU I'y'", "UU"}, "abc", true},
		{"RedoAfterUndoInTheSameLine", []string{"I'x' UU I'y'", "UU", "-UU"}, "abcy", true},
		{"AnEditDropsTheRedo", []string{"UU", "I'z'", "-UU"}, "abz", false},
		{"UndoAnUndo", []string{"2UU", "UU"}, "", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			frame, ed := typedSteps(t)
			ok := true
			for _, commands := range tc.commands {
				frame, ok = runStep(t, frame, ed, commands)
			}
			assert.Equal(t, tc.ok, ok)
			got := ""
			if lines := frameText(frame); len(lines) > 0 {
				got = lines[0]
			}
			assert.Equal(t, tc.want, got)
		})
	}

	t.Run("DotComesBack", func(t *testing.T) {
		frame, ed := typedSteps(t)
		frame, ok := runStep(t, frame, ed, "-2J 5I'-'")
		require.True(t, ok)
		require.Equal(t, 7, frame.Dot.Col)

		frame, ok = runStep(t, frame, ed, "UU")
		require.True(t, ok)
		assert.Equal(t, []string{"abc"}, frameText(frame))
		assert.Equal(t, 4, frame.Dot.Col, "Dot is where it was before the command")
	})

	t.Run("NothingToUndo", func(t *testing.T) {
		t.Cleanup(text.EndStep)
		frame, ed, _ := commandFrame(t, "a")

		frame, ok := runStep(t, frame, ed, "UU")

		assert.False(t, ok)
		assert.Equal(t, []string{"a"}, frameText(frame))
	})

	t.Run("OneStepOfManyLineChanges", func(t *testing.T) {
		t.Cleanup(text.EndStep)
		original := []string{"ab", "a", "a", "a", "a"}
		frame, ed, _ := commandFrame(t, original...)
		frame.TextModified = false // as for a file just read
		frame, ok := runStep(t, frame, ed, "2R/a/z/ 3(I/x/A) -A K SL")
		require.True(t, ok)
		require.NotEqual(t, original, frameText(frame))

		frame, ok = runStep(t, frame, ed, "UU")

		require.True(t, ok)
		assert.Equal(t, original, frameText(frame), "replaces, inserts, a kill and a split are undone together")
		assert.False(t, frame.TextModified, "and the frame is unmodified again")
	})

	t.Run("InTheNewCommandSet", func(t *testing.T) {
		frame, ed := typedSteps(t)
		FileData.OldCmds = false
		loadCommandSpecs()
		CmdTable.LoadKeysAndNames(FileData.OldCmds)

		frame, ok := runStep(t, frame, ed, "UU")
		require.True(t, ok)
		assert.Equal(t, []string{"ab"}, frameText(frame))
	})
}

func TestUndoKeys(t *testing.T) {
	const undoKey, redoKey = 0x1f, 0x19
	press := func(t *testing.T, frame *Frame, ed *Editor, key int) (*Frame, bool) {
		t.Helper()
		text.BeginStep(frame.Frame)
		defer text.EndStep()
		return runBinding(frame, ed, CmdTable.binding(key))
	}

	t.Run("Pressed", func(t *testing.T) {
		frame, ed := typedSteps(t)
		for _, step := range []struct {
			key  int
			want string
		}{
			{undoKey, "ab"},
			{undoKey, "a"},
			{redoKey, "ab"},
			{redoKey, "abc"},
		} {
			var ok bool
			frame, ok = press(t, frame, ed, step.key)
			require.True(t, ok)
			assert.Equal(t, []string{step.want}, frameText(frame))
		}
		_, ok := press(t, frame, ed, redoKey)
		assert.False(t, ok, "with nothing to redo")
	})

	t.Run("InACommandLine", func(t *testing.T) {
		frame, ed := typedSteps(t)
		frame, ok := runStep(t, frame, ed, string(rune(undoKey)))
		require.True(t, ok)
		require.Equal(t, []string{"ab"}, frameText(frame))

		frame, ok = runStep(t, frame, ed, string(rune(redoKey)))

		require.True(t, ok)
		assert.Equal(t, []string{"abc"}, frameText(frame), "the redo key keeps its leading parameter")
	})

	t.Run("WithALeadingParameterOfItsOwn", func(t *testing.T) {
		oldAbort := ExitAbort
		t.Cleanup(func() { ExitAbort = oldAbort })
		frame, ed := typedSteps(t)
		frame, ok := runStep(t, frame, ed, "2UU")
		require.True(t, ok)

		_, ok = runStep(t, frame, ed, "2"+string(rune(redoKey)))

		assert.False(t, ok, "a key with a leading parameter takes no other")
		assert.Equal(t, []string{"a"}, frameText(frame))
	})

	t.Run("RebindingDropsTheLeadingParameter", func(t *testing.T) {
		frame, ed := typedSteps(t)

		_, err := userKey(frame, ed.codeStore(), ed.heapFrame(), literalTpar(string(rune(redoKey))), literalTpar("A"))

		require.NoError(t, err)
		assert.Equal(t, keyBinding{Command: CmdAdvance, Rep: LeadParamNone}, *CmdTable.binding(redoKey))
	})
}

func TestWarnOfLostSteps(t *testing.T) {
	t.Cleanup(text.EndStep)
	frame, ed, _ := commandFrame(t, "one", "two", "three")
	other, ok := runStep(t, frame, ed, "ED'OTHER'")
	require.True(t, ok)
	require.NotSame(t, frame, other)
	frame.SpaceLimit, other.SpaceLimit = 250, 250
	shown := shownMessages(t)

	_, ok = runStep(t, frame, ed, "*U")
	require.True(t, ok)
	warnOfLostSteps(frame)
	assert.Empty(t, *shown, "the step can be undone")

	_, ok = runStep(t, frame, ed, "1M 2A 5J @1*U ED'OTHER' 3(I'x' SL)")
	require.True(t, ok)
	warnOfLostSteps(frame)
	warnOfLostSteps(frame)
	assert.Equal(t, []string{MsgTooLargeToUndo.Error()}, *shown, "once, though two frames lost it")
	assert.False(t, userUndo(frame, LeadParamNone, 1))
}
