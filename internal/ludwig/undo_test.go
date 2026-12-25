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
