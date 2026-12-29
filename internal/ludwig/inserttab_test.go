package ludwig

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ludwig-go/internal/text"
)

// useTabWidth sets how far apart the tab stops of files are, for one test.
func useTabWidth(t *testing.T, width int) {
	t.Helper()
	old := FileData.TabWidth
	t.Cleanup(func() { FileData.TabWidth = old })
	FileData.TabWidth = width
}

func TestInsertTabCommand(t *testing.T) {
	for _, tc := range []struct {
		command string
		want    string
		ok      bool
	}{
		{"UI", "ab      cd", true},
		{"+UI", "ab      cd", true},
		{"3UI", "ab                      cd", true},
		{"UII/x/", "ab      xcd", true},
		{"5000UI", "abcd", false},
	} {
		t.Run(tc.command, func(t *testing.T) {
			useTabWidth(t, 8)
			frame, ed, _ := commandFrame(t, "abcd")
			t.Cleanup(text.EndStep)
			frame.TextModified = false
			frame.Dot.Col = 3

			_, ok := runCommands(t, frame, ed, tc.command)

			assert.Equal(t, tc.ok, ok)
			assert.Equal(t, []string{tc.want}, frameText(frame))
			assert.Equal(t, tc.ok, frame.TextModified)
		})
	}
}

func TestInsertTabRefusedInAReadOnlyFrame(t *testing.T) {
	frame, ed, _ := commandFrame(t, "abcd")
	frame.Options.Set(text.OptReadOnly)

	_, ok := runCommands(t, frame, ed, "UI")

	assert.False(t, ok)
	assert.Equal(t, []string{"abcd"}, frameText(frame))
}

// tabbedText returns the text of line with each tab as ^.
func tabbedText(line *text.Line) string {
	var sb strings.Builder
	from := 1
	for start, width := range line.Str.Tabs(1, line.Used) {
		sb.WriteString(line.Str.Slice(from, start-from) + "^")
		from = start + width
	}
	return sb.String() + line.Str.Slice(from, line.Used+1-from)
}

func TestTabKeyGoesToTheStopsOfTheFrame(t *testing.T) {
	for _, tc := range []struct {
		name  string
		stops tabStops
		line  string
		col   int
		keys  int
		want  string
	}{
		{"a stop short of a tab", regularTabStops(4), "x", 1, 1, "    x"},
		{"two stops that make a tab", regularTabStops(4), "x", 1, 2, "^x"},
		{"a tab and a bit", regularTabStops(4), "x", 1, 3, "^    x"},
		{"a stop beyond several tabs", listedTabStops(20), "x", 1, 1, "^^   x"},
		{"in the text", regularTabStops(4), "ab cd", 4, 2, "ab  ^cd"},
		{"spaces in the text stay", regularTabStops(8), "a   b", 5, 1, "a   ^b"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			useTabWidth(t, 8)
			frame, ed, _ := commandFrame(t, tc.line)
			t.Cleanup(text.EndStep)
			frame.TabStops, frame.Indent = tc.stops, text.IndentTabs
			frame.Options.Set(text.OptTabKeyInserts)
			editMode = modeInsert
			frame.Dot.Col = tc.col
			frame.TextModified = false

			for range tc.keys {
				_, ok := runBinding(frame, ed, CmdTable.binding('\t'))
				require.True(t, ok)
			}

			assert.Equal(t, tc.want, tabbedText(frame.FirstLine()))
			assert.True(t, frame.TextModified)
		})
	}
}

func TestTabKeyWithNowhereToGo(t *testing.T) {
	for name, stops := range map[string]tabStops{"no stop": listedTabStops(1), "no room": listedTabStops(text.MaxStrLen)} {
		t.Run(name, func(t *testing.T) {
			frame, ed, _ := commandFrame(t, "abcd")
			frame.TabStops = stops
			frame.Options.Set(text.OptTabKeyInserts)
			editMode = modeInsert
			frame.TextModified = false

			_, ok := runBinding(frame, ed, CmdTable.binding('\t'))

			assert.False(t, ok)
			assert.Equal(t, []string{"abcd"}, frameText(frame))
			assert.Equal(t, 1, frame.Dot.Col)
			assert.False(t, frame.TextModified)
		})
	}
}

func TestTabKey(t *testing.T) {
	const tabKey = 9
	for _, tc := range []struct {
		name    string
		mode    keyboardMode
		options []text.FrameOptionsElts
		indent  text.Indentation
		want    string
	}{
		{"moves Dot", modeInsert, nil, text.IndentTabs, "abcd"},
		{"inserts a tab with option T", modeInsert, []text.FrameOptionsElts{text.OptTabKeyInserts}, text.IndentTabs, "ab^cd"},
		{"or spaces", modeInsert, []text.FrameOptionsElts{text.OptTabKeyInserts}, text.IndentSpaces, "ab      cd"},
		{"moves Dot in overtype mode", modeOvertype, []text.FrameOptionsElts{text.OptTabKeyInserts}, text.IndentTabs, "abcd"},
		{"moves Dot in command mode", modeCommand, []text.FrameOptionsElts{text.OptTabKeyInserts}, text.IndentTabs, "abcd"},
		{"moves Dot in a read-only frame", modeInsert, []text.FrameOptionsElts{text.OptTabKeyInserts, text.OptReadOnly}, text.IndentTabs, "abcd"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			useTabWidth(t, 8)
			frame, ed, ft := commandFrame(t, "abcd")
			t.Cleanup(text.EndStep)
			ft.Type('z')
			frame.TabStops = regularTabStops(8)
			frame.Dot.Col = 3
			for _, option := range tc.options {
				frame.Options.Set(option)
			}
			frame.Indent = tc.indent
			editMode = tc.mode

			_, ok := runBinding(frame, ed, CmdTable.binding(tabKey))

			require.True(t, ok)
			assert.Equal(t, tc.want, tabbedText(frame.FirstLine()))
			assert.Equal(t, 9, frame.Dot.Col)
		})
	}

	t.Run("ZT moves Dot with option T", func(t *testing.T) {
		frame, ed, _ := commandFrame(t, "abcd")
		frame.TabStops = regularTabStops(8)
		frame.Options.Set(text.OptTabKeyInserts)
		editMode = modeInsert

		_, ok := runCommands(t, frame, ed, "ZT")

		require.True(t, ok)
		assert.Equal(t, []string{"abcd"}, frameText(frame))
	})
}
