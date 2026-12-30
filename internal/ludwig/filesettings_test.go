package ludwig

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/files"
	"ludwig-go/internal/text"
)

func TestFFMarksTheFrameOnlyIfSavingWouldChangeTheFile(t *testing.T) {
	for _, tt := range []struct {
		opened, content, options string
		saved                    string // empty if nothing is to be saved
	}{
		{"", "a\nb\n", "-e lf -Z -n", ""},
		{"", "a\r\nb\r\n", "-e crlf", ""},
		{"", "a\n", "-U", ""},
		{"", "\ta\n", "-t", ""},
		{"", "", "-n", ""},
		{"", "a\nb\n", "-e crlf", "a\r\nb\r\n"},
		{"", "a\nb\r\n", "-e LF", "a\nb\n"},
		{"", "a \n", "-z", "a\n"},
		{"", "a\nb", "-n", "a\nb\n"},
		{"", "a\n\n", "-N", "a"},
		{"", "\ta\n", "-T", "        a\n"},
		{"", "        a\n", "-t", "\ta\n"},
		{"", "caf\xe9\n", "-U", "caf\u00e9\n"},
		{"", "caf\xe9\n", "-z", ""},
		{"-z", "a \n", "-n", "a\n"},
		{"-z", "a \n", "-Z", ""},
		{"-T", "\ta\n", "-T", "        a\n"},
		{"", "a \r\n\tb", "-zT -e lf -n", "a\n        b\n"},
	} {
		frame, fs, path := editFile(t, tt.opened, tt.content)
		require.NoError(t, frame.changeFileSettings(tt.options))
		assert.Equal(t, tt.saved != "", frame.TextModified, "%+v", tt)
		if tt.saved == "" {
			tt.saved = tt.content
		}
		require.True(t, fs.command(frame, CmdFileEdit, LeadParamMinus, 0, nil, nil, true))
		assertFile(t, path, tt.saved)
	}
}

func TestFFWhenTheFileIsNotAllRead(t *testing.T) {
	content := strings.Repeat("a \n", 200)
	frame, fs, path := editFile(t, "", content[:0])
	require.True(t, fs.command(frame, CmdFileEdit, LeadParamMinus, 0, nil, nil, true))
	writeFile(t, path, content)
	frame.SpaceLimit, frame.SpaceLeft = 100, 100
	require.True(t, fs.command(frame, CmdFileEdit, LeadParamNone, 0, nil, literalTpar(path), true))
	require.False(t, frame.inputFileObj().EOF)

	require.NoError(t, frame.changeFileSettings("-z"))

	assert.True(t, frame.TextModified)
	require.True(t, fs.command(frame, CmdFileSave, LeadParamNone, 0, nil, nil, true))
	assertFile(t, path, strings.Repeat("a\n", 200))
}

func TestFFChangesWhatHasBeenWrittenAlready(t *testing.T) {
	const content = "caf\xe9 \n\tb\n\n\nc \n"
	for _, tt := range []struct{ opened, options, saved string }{
		{"", "-U -e crlf", "caf\u00e9 \r\n\tb\r\n\r\n\r\nc \r\n"},
		{"-N", "-z", "caf\xe9\n\tb\n\n\nc"},
		{"-N", "-n", "caf\xe9 \n\tb\n\n\nc \n"},
		{"-e cr", "-e lf -T", "caf\xe9 \n        b\n\n\nc \n"},
	} {
		for paged := 1; paged <= 6; paged++ {
			frame, fs, path := editFile(t, tt.opened, content)
			frame.Dot = text.MarkCreate(frame.LineFromNumber(paged), 1, frame.Dot)
			require.True(t, fs.Page(frame))
			require.False(t, frame.TextModified)

			require.NoError(t, frame.changeFileSettings(tt.options))

			assert.Equal(t, tt.saved != content, frame.TextModified, "%+v after %d", tt, paged-1)
			insertText(t, frame, "")
			require.True(t, fs.command(frame, CmdFileSave, LeadParamNone, 0, nil, nil, true), "%+v after %d", tt, paged-1)
			assertFile(t, path, tt.saved)
			require.True(t, fs.command(frame, CmdFileEdit, LeadParamMinus, 0, nil, nil, true))
			assertFile(t, path, tt.saved)
			left, err := os.ReadDir(path[:strings.LastIndex(path, "/")])
			require.NoError(t, err)
			for _, entry := range left {
				assert.NotContains(t, entry.Name(), "-lw")
			}
		}
	}
}

func TestFFIsNotUndone(t *testing.T) {
	frame, fs, path := editFile(t, "", "a \n")
	text.BeginStep(frame.Frame)
	insertText(t, frame, "x")
	text.EndStep()
	require.NoError(t, frame.changeFileSettings("-z"))

	require.True(t, userUndo(frame, LeadParamNone, 1))

	assert.True(t, frame.TextModified, "the file is still to be changed")
	require.True(t, fs.command(frame, CmdFileSave, LeadParamNone, 0, nil, nil, true))
	assertFile(t, path, "a\n")
}

func TestFFSetsIndentation(t *testing.T) {
	frame, _, _ := editFile(t, "", "a\n")
	require.NoError(t, frame.changeFileSettings("-T"))
	assert.Equal(t, text.IndentSpaces, frame.Indent)
	frame.Indent = text.IndentTabs
	require.NoError(t, frame.changeFileSettings("-z"))
	assert.Equal(t, text.IndentTabs, frame.Indent, "only -t and -T set it")
}

func TestFFRefusesWhatIsNotASetting(t *testing.T) {
	frame, _, _ := editFile(t, "", "a \n")
	before := frame.outputFileObj().Settings
	for _, param := range []string{"z", "-", "-e", "-e dos", "-z name", "-w 4", "-b 1", "-zq"} {
		assert.Equal(t, files.MsgSettingsOnly, frame.changeFileSettings(param), param)
	}
	assert.Equal(t, before, frame.outputFileObj().Settings)
	assert.False(t, frame.TextModified)
}

func TestFFNeedsAnOutputFile(t *testing.T) {
	frame, _, _, _ := fileTest(t)
	assert.Equal(t, files.MsgNoOutput, frame.fileSettings(literalTpar("-z")))
}

func TestUndoingPastASaveLeavesTheFrameModified(t *testing.T) {
	for _, options := range []string{"", "-z"} {
		frame, fs, path := editFile(t, options, "a\n")
		text.BeginStep(frame.Frame)
		insertText(t, frame, "x")
		text.EndStep()
		text.BeginStep(frame.Frame)
		require.True(t, fs.command(frame, CmdFileSave, LeadParamNone, 0, nil, nil, true))
		text.EndStep()
		assertFile(t, path, "xa\n")

		require.True(t, userUndo(frame, LeadParamNone, 1))
		require.Equal(t, []string{"a"}, frameText(frame))
		assert.True(t, frame.TextModified)
		require.True(t, userUndo(frame, LeadParamMinus, -1))
		assert.False(t, frame.TextModified, "back to what was saved")

		require.True(t, userUndo(frame, LeadParamNone, 1))
		require.True(t, fs.command(frame, CmdFileEdit, LeadParamMinus, 0, nil, nil, true))
		assertFile(t, path, "a\n")
	}
}

func TestFFPutsTheModifiedMarkOnTheFirstLineToChange(t *testing.T) {
	manyLines := func(count, changed int) string {
		return strings.Repeat("abc\r\n", changed-1) + "abc\n" + strings.Repeat("abc\r\n", count-changed)
	}
	for _, tt := range []struct {
		opened, content, options string
		line                     int
	}{
		{"", "a\nb\n", "-e crlf", 1},
		{"", "a\r\nb\nc\n", "-e crlf", 2},
		{"", "a\r\nb\nc\n", "-e crlf -n", 2},
		{"", "a\r\n\nc\n", "-e crlf -N", 2},
		{"", "a\nb \nc \n", "-z", 2},
		{"", "a\n\tb\n", "-T", 2},
		{"", "a\ncaf\xe9\n", "-U", 2},
		{"", "a\nb", "-n", 2},
		{"", "a\nb\n", "-N", 2},
		{"", "a\nb\n\n\n", "-N", 2},
		{"", manyLines(3000, 1), "-e crlf", 1},
		{"", manyLines(3000, 2000), "-e crlf", 2000},
		{"", manyLines(3000, 2000), "-e crlf -n", 2000},
		{"", manyLines(3000, 3000), "-e crlf", 3000},
	} {
		frame, _, _ := editFile(t, tt.opened, tt.content)

		require.NoError(t, frame.changeFileSettings(tt.options))

		require.True(t, frame.TextModified, "%.20q %s", tt.content, tt.options)
		mark := frame.Marks[text.MarkModified]
		require.NotNil(t, mark, "%.20q %s", tt.content, tt.options)
		assert.Equal(t, tt.line, mark.Line.Number(), "%.20q %s", tt.content, tt.options)
		assert.Equal(t, mark.Line.Used+1, mark.Col, "%.20q %s", tt.content, tt.options)
	}
}

func TestFFMovesTheModifiedMarkOfAnEditThatWasSaved(t *testing.T) {
	frame, fs, _ := editFile(t, "", "a\nb\nc \n")
	insertText(t, frame, "x")
	frame.ModifiedAtDot()
	require.True(t, fs.command(frame, CmdFileSave, LeadParamNone, 0, nil, nil, true))
	require.Equal(t, 1, frame.Marks[text.MarkModified].Line.Number())

	require.NoError(t, frame.changeFileSettings("-z"))

	assert.Equal(t, 3, frame.Marks[text.MarkModified].Line.Number())
}

func TestFFPutsTheModifiedMarkAtDotIfTheChangeIsNotInTheFrame(t *testing.T) {
	requireMarkAtDot := func(t *testing.T, frame *Frame) {
		t.Helper()
		require.True(t, frame.TextModified)
		mark := frame.Marks[text.MarkModified]
		require.NotNil(t, mark)
		assert.Same(t, frame.Dot.Line, mark.Line)
		assert.Equal(t, frame.Dot.Col, mark.Col)
	}

	t.Run("written out already", func(t *testing.T) {
		frame, fs, _ := editFile(t, "", "a \nb\nc\nd\n")
		frame.Dot = text.MarkCreate(frame.LineFromNumber(3), 1, frame.Dot)
		require.True(t, fs.Page(frame))
		require.NoError(t, frame.changeFileSettings("-z"))
		requireMarkAtDot(t, frame)
	})

	t.Run("a line break held back from what is written out", func(t *testing.T) {
		frame, fs, _ := editFile(t, "-N", "a\nb\n")
		frame.Dot = text.MarkCreate(frame.LineFromNumber(2), 1, frame.Dot)
		require.True(t, fs.Page(frame))
		require.NoError(t, frame.changeFileSettings("-e crlf"))
		requireMarkAtDot(t, frame)
	})

	t.Run("not read yet", func(t *testing.T) {
		frame, fs, path := editFile(t, "", "")
		require.True(t, fs.command(frame, CmdFileEdit, LeadParamMinus, 0, nil, nil, true))
		writeFile(t, path, strings.Repeat("a \n", 200))
		frame.SpaceLimit, frame.SpaceLeft = 100, 100
		require.True(t, fs.command(frame, CmdFileEdit, LeadParamNone, 0, nil, literalTpar(path), true))
		require.False(t, frame.inputFileObj().EOF)
		require.NoError(t, frame.changeFileSettings("-z"))
		requireMarkAtDot(t, frame)
	})
}
