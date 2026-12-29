package ludwig

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ludwig-go/internal/text"
)

func TestSetRegularTabStops(t *testing.T) {
	cases := []struct {
		width int
		stops []int
	}{
		{8, []int{1, 9, 17}},
		{4, []int{1, 5, 9}},
		{1, []int{1, 3, 5}},   // clamped up to 2
		{20, []int{1, 9, 17}}, // clamped down to 8
	}
	for _, c := range cases {
		var d FrameDefaults
		d.SetRegularTabStops(c.width)
		for _, col := range c.stops {
			assert.True(t, d.RegularTabStops.has(col), "width %d: column %d", c.width, col)
			assert.True(t, d.TabStops.has(col), "width %d: default should match, column %d", c.width, col)
		}
		assert.False(t, d.RegularTabStops.has(2), "width %d: column 2", c.width)
	}
}

func TestSetupInitialValuesKeepsTabStops(t *testing.T) {
	saved := Defaults
	t.Cleanup(func() { Defaults = saved })

	setupInitialValues()

	assert.True(t, Defaults.TabStops.has(9), "a new frame should get a tab stop at column 9")
	assert.Equal(t, Defaults.RegularTabStops, Defaults.TabStops)
}

func TestTheCommandThatKeepsOptions(t *testing.T) {
	keepTest := func(t *testing.T) *Frame {
		t.Helper()
		frame, _ := paramTest(t)
		old, oldStartUp := Defaults, startUpDefaults
		t.Cleanup(func() { Defaults, startUpDefaults = old, oldStartUp })
		Defaults.Options = 0
		SetScreenOptions()
		Defaults.SetRegularTabStops(8)
		Defaults.Indent, Defaults.indentFrom, Defaults.tabStopsFrom = text.IndentAuto, chosenByNobody, chosenByNobody
		NoteStartUpDefaults()
		frame.Options, frame.TabStops, frame.Indent = Defaults.Options, Defaults.TabStops, Defaults.Indent
		return frame
	}
	for _, tt := range []struct{ given, want string }{
		{"O=T", ""},
		{"O=-T", "EP'$O=-T'"},
		{"O=(W,-N)", "EP'$O=(-N,W)'"},
		{"I=S", "EP'$I=S'"},
		{"I=A,T=W8", ""},
		{"O=L,I=T,T=W4", "EP'$O=L,$I=T,$T=W4'"},
		{"T=(3,9)", ""},
		{"T=W4,T=S", "EP'$T=W4'"},
		{"$O=-T", "EP'$O=-T'"},
		{"M=(5,40),H=20", ""},
	} {
		t.Run(tt.given, func(t *testing.T) {
			frame := keepTest(t)
			require.NoError(t, setParams(frame, tt.given))
			kept := frame.commandToKeep()
			require.Equal(t, tt.want, kept)
			if kept == "" {
				return
			}
			fresh := keepTest(t)
			require.NoError(t, setParams(fresh, strings.Trim(strings.TrimPrefix(kept, "EP"), "'")))
			assert.Equal(t, frame.Options, Defaults.Options)
			assert.Equal(t, frame.Indent, Defaults.Indent)
			assert.Equal(t, frame.TabStops, Defaults.TabStops)
		})
	}

	t.Run("LeavesOutWhatTheFileChose", func(t *testing.T) {
		frame := keepTest(t)
		frame.Indent, frame.indentFrom = text.IndentTabs, chosenByEditorConfig
		frame.TabStops, frame.tabStopsFrom = regularTabStops(2), chosenByEditorConfig
		assert.Empty(t, frame.commandToKeep())
	})
}

func TestTheTabsOfAFileAreNotAnOptionToKeep(t *testing.T) {
	frame, _, _ := editFile(t, "", "a\n")
	require.Equal(t, text.IndentAuto, frame.Indent)
	old := startUpDefaults
	t.Cleanup(func() { startUpDefaults = old })
	startUpDefaults = Defaults
	startUpDefaults.Options = frame.Options
	require.NoError(t, frame.changeFileSettings("-t"))
	assert.Empty(t, frame.commandToKeep())
	require.NoError(t, setParams(frame, "I=S"))
	assert.Equal(t, "EP'$I=S'", frame.commandToKeep())
}
