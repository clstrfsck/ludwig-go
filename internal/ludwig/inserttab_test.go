package ludwig

import (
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

func TestTabKey(t *testing.T) {
	const tabKey = 9
	for _, tc := range []struct {
		name    string
		mode    keyboardMode
		options []text.FrameOptionsElts
		want    string
	}{
		{"moves Dot", modeInsert, nil, "abcd"},
		{"inserts a tab with option T", modeInsert, []text.FrameOptionsElts{text.OptInsertTabs}, "ab      cd"},
		{"moves Dot in overtype mode", modeOvertype, []text.FrameOptionsElts{text.OptInsertTabs}, "abcd"},
		{"moves Dot in command mode", modeCommand, []text.FrameOptionsElts{text.OptInsertTabs}, "abcd"},
		{"moves Dot in a read-only frame", modeInsert, []text.FrameOptionsElts{text.OptInsertTabs, text.OptReadOnly}, "abcd"},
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
			editMode = tc.mode

			_, ok := runBinding(frame, ed, CmdTable.binding(tabKey))

			require.True(t, ok)
			assert.Equal(t, []string{tc.want}, frameText(frame))
			assert.Equal(t, 9, frame.Dot.Col)
		})
	}

	t.Run("ZT moves Dot with option T", func(t *testing.T) {
		frame, ed, _ := commandFrame(t, "abcd")
		frame.TabStops = regularTabStops(8)
		frame.Options.Set(text.OptInsertTabs)
		editMode = modeInsert

		_, ok := runCommands(t, frame, ed, "ZT")

		require.True(t, ok)
		assert.Equal(t, []string{"abcd"}, frameText(frame))
	})
}
