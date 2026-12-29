// Tests that a frame shows what was saved, once file settings have changed it.

package ludwig

import (
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/text"
)

// editFile opens a file holding content in a new frame, with options.
func editFile(t *testing.T, options, content string) (frame *Frame, fs *FileState, path string) {
	t.Helper()
	frame, fs, dir, _ := fileTest(t)
	path = filepath.Join(dir, "f.txt")
	writeFile(t, path, content)
	require.True(t, fs.command(frame, CmdFileEdit, LeadParamNone, 0, nil, literalTpar(options+" "+path), true))
	return frame, fs, path
}

func saveFile(t *testing.T, frame *Frame, fs *FileState) {
	t.Helper()
	frame.TextModified = true
	require.True(t, fs.command(frame, CmdFileSave, LeadParamNone, 0, nil, nil, true))
	require.False(t, frame.TextModified)
}

func tabbedLines(frame *Frame) []string {
	lines := []string{}
	for line := frame.FirstLine(); line.Next() != nil; line = line.Next() {
		lines = append(lines, text.NewStrCopy(&line.Str, 1, line.Used, line.Used).StringWithTabs())
	}
	return lines
}

func TestTheFrameShowsWhatWasSaved(t *testing.T) {
	for _, tt := range []struct {
		options, content string
		want             []string
	}{
		{"", "a \n  ", []string{"a ", "  "}},
		{"-z", "a \t\n \nb\n", []string{"a", "", "b"}},
		{"-z", "a\n ", []string{"a"}},
		{"-zN", "a\n \n\n", []string{"a"}},
		{"-N", "\n\n", []string{}},
		{"-n", "a\nb", []string{"a", "b"}},
		{"-n", "\n", []string{}},
		{"-n", "\n\n", []string{"", ""}},
		{"-t", "          a\tb\n    \tc\n", []string{"\t  a\tb", "\tc"}},
		{"-T", "\ta\n", []string{"        a"}},
	} {
		frame, fs, _ := editFile(t, tt.options, tt.content)
		saveFile(t, frame, fs)
		assert.Equal(t, tt.want, tabbedLines(frame), "%s: %q", tt.options, tt.content)
	}
}

func TestDotStaysWhenItsLineIsTrimmed(t *testing.T) {
	frame, fs, _ := editFile(t, "-z", "one\nab   \n")
	frame.Dot = text.MarkCreate(frame.LineFromNumber(2), 5, frame.Dot)
	saveFile(t, frame, fs)
	assert.Equal(t, 2, frame.Dot.Line.Number())
	assert.Equal(t, 5, frame.Dot.Col)
}

func TestUndoingWhatSavingChanged(t *testing.T) {
	const content = "a \n\tb\t\n\n\n"
	frame, fs, path := editFile(t, "-zNT", content)
	before := tabbedLines(frame)
	frame.TextModified = true
	text.BeginStep(frame.Frame)
	require.True(t, fs.command(frame, CmdFileSave, LeadParamNone, 0, nil, nil, true))
	text.EndStep()
	require.Equal(t, []string{"a", "        b"}, tabbedLines(frame))

	require.True(t, frame.Undo())

	assert.Equal(t, before, tabbedLines(frame))
	assert.True(t, frame.TextModified, "it is no longer what was saved")
	saveFile(t, frame, fs)
	assertFile(t, path, "a\n        b")
}

func TestRandomFramesShowWhatWasSaved(t *testing.T) {
	pieces := []string{"a", " ", "        ", "\t", "\n", "\n", "\r\n", "\r", "\u00e9"}
	options := []string{"-e lf", "-e crlf", "-e cr", "-z", "-n", "-N", "-t", "-T"}
	for seed := range uint64(300) {
		r := rand.New(rand.NewPCG(seed, 9))
		var content strings.Builder
		for range 1 + r.IntN(30) {
			content.WriteString(pieces[r.IntN(len(pieces))])
		}
		chosen := options[r.IntN(len(options))] + " " + options[r.IntN(len(options))]
		t.Run("", func(t *testing.T) {
			frame, fs, path := editFile(t, chosen, content.String())
			if r.IntN(3) == 0 {
				frame.Dot = text.MarkCreate(frame.LineFromNumber(1+r.IntN(frame.LastLine().Number())), 1, frame.Dot)
				require.True(t, fs.Page(frame))
			}
			paged := frame.outputFileObj().LCounter
			saveFile(t, frame, fs)

			saved, err := os.ReadFile(path)
			require.NoError(t, err)
			reopened, _, _ := editFile(t, "", string(saved))
			want := tabbedLines(reopened)
			require.Equal(t, want[min(paged, len(want)):], tabbedLines(frame), "seed %d, %s: %q", seed, chosen, content.String())

			saveFile(t, frame, fs)
			assertFile(t, path, string(saved))
			assert.Equal(t, len(want), frame.InputCount, "seed %d, %s: %q", seed, chosen, content.String())
		})
	}
}

func TestTextTypedAndDeletedLeavesAnEmptyFile(t *testing.T) {
	for _, tt := range []struct{ options, want string }{{"", "\n"}, {"-n", ""}, {"-N", ""}} {
		frame, fs, path := editFile(t, tt.options, "")
		text.LinesInject(text.LinesCreate(1), frame.LastLine())
		frame.TextModified = true
		require.True(t, fs.command(frame, CmdFileEdit, LeadParamMinus, 0, nil, nil, true))
		assertFile(t, path, tt.want)
	}
}
