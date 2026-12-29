package ludwig

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

func TestSetIndentation(t *testing.T) {
	frame, _ := paramTest(t)
	require.Equal(t, text.IndentAuto, frame.Indent)

	require.NoError(t, setParams(frame, "I=T"))
	assert.Equal(t, text.IndentTabs, frame.Indent)
	assert.Equal(t, text.IndentAuto, Defaults.Indent, "only in this frame")

	require.NoError(t, setParams(frame, "$I=S"))
	assert.Equal(t, text.IndentSpaces, frame.Indent)
	assert.Equal(t, text.IndentSpaces, Defaults.Indent)
	made, ok := FrameEdit(frame, "NEW")
	require.True(t, ok)
	assert.Equal(t, text.IndentSpaces, made.Indent)

	require.NoError(t, setParams(frame, "I=A,O=I"))
	assert.Equal(t, text.IndentAuto, frame.Indent)
	require.ErrorIs(t, setParams(frame, "I=X"), MsgIndentError)
	assert.Equal(t, text.IndentAuto, frame.Indent)
}

func TestIndentationDisplayed(t *testing.T) {
	for name, tt := range map[string]struct {
		file, line, param, want string
	}{
		"by language":    {"x.go", "package main", "A", "Automatic (tabs)"},
		"by nearby text": {"x.go", "    package main", "A", "Automatic (spaces)"},
		"other language": {"x.py", "import os", "A", "Automatic (spaces)"},
		"tabs":           {"x.py", "import os", "T", "Tabs"},
		"spaces":         {"x.go", "package main", "S", "Spaces"},
	} {
		t.Run(name, func(t *testing.T) {
			frame := openPlain(t, "", tt.file, tt.line)
			require.NoError(t, setParams(frame, "I="+tt.param))
			assert.Equal(t, tt.want, frame.indentName())
		})
	}
}

func TestTabLanguagesExist(t *testing.T) {
	for _, name := range tabLanguages {
		assert.Contains(t, SyntaxLanguages(), name)
	}
}

// indentedForTyping returns a frame with Dot at column 9 of an empty line, as RETURN
// leaves it, and with tabs for new indentation.
func indentedForTyping(t *testing.T) (*Frame, *text.Line, *fakeTerminal) {
	t.Helper()
	useTabWidth(t, 8)
	ft := useFakeTerminal(t, 40, 6)
	frame, lines := screenFrame(t, 40, 6, []string{"", "end"})
	Screen.load(lines[0])
	frame.Indent = text.IndentTabs
	frame.Options.Set(text.OptAutoIndent)
	frame.Dot = text.MarkCreate(lines[0], 9, frame.Dot)
	oldMode, oldIntroducer := editMode, CommandIntroducer
	editMode, CommandIntroducer = modeInsert, '\\'
	terminal.NewIntroducer(CommandIntroducer)
	t.Cleanup(func() { editMode, CommandIntroducer = oldMode, oldIntroducer })
	return frame, lines[0], ft
}

func TestTypedTextIsIndentedWithTabs(t *testing.T) {
	const ctrlR = 18
	for name, typeIt := range map[string]func(*Frame, int) (int, bool){"live": typeTextLive, "echoed": typeTextEchoed} {
		for modeName, mode := range map[string]keyboardMode{"insert": modeInsert, "overtype": modeOvertype} {
			t.Run(name+" "+modeName, func(t *testing.T) {
				frame, line, ft := indentedForTyping(t)
				editMode = mode
				ft.Type('a', 'b', ctrlR)

				n, ok := typeIt(frame, 10)

				require.True(t, ok)
				assert.Equal(t, 2, n)
				assert.Equal(t, "^ab", tabbedText(line))
				assert.Equal(t, 11, frame.Dot.Col)
				assert.Equal(t, "        ab", ft.Row(1))
			})
		}
	}

	t.Run("interrupted", func(t *testing.T) {
		frame, line, ft := indentedForTyping(t)
		ft.TypeString("ab")

		typeTextLive(frame, 10)

		require.True(t, terminal.Interrupted())
		assert.Empty(t, tabbedText(line))
		assert.Equal(t, 9, frame.Dot.Col)
	})

	t.Run("the introducer", func(t *testing.T) {
		frame, line, _ := indentedForTyping(t)
		require.NoError(t, userCommandIntroducer(frame))
		assert.Equal(t, `^\`, tabbedText(line))
	})
}

func TestPastedTextIsIndentedWithTabs(t *testing.T) {
	for paste, want := range map[string][]string{
		"ab":      {"^ab", "end"},
		"ab\ncd":  {"^ab", "cd", "end"},
		"\ncd":    {"", "cd", "end"},
		"\tab\nc": {"^^ab", "c", "end"},
	} {
		frame, _, _ := indentedForTyping(t)

		require.NoError(t, insertPaste(frame, terminal.Paste{Text: paste}))

		var got []string
		for line := frame.FirstLine(); line.Next() != nil; line = line.Next() {
			got = append(got, tabbedText(line))
		}
		assert.Equal(t, want, got, "%q", paste)
	}
}

func TestAProcedureIndentsWithTheSpacesItSkips(t *testing.T) {
	frame, ed, _ := commandFrame(t, "\x20", "end")
	t.Cleanup(text.EndStep)
	frame.Indent = text.IndentTabs
	frame.Options.Set(text.OptAutoIndent)

	_, ok := runCommands(t, frame, ed, "8zri/x/")

	require.True(t, ok)
	assert.Equal(t, "        x", tabbedText(frame.FirstLine()))
}

func TestTheTabOptionsSetIndentation(t *testing.T) {
	for _, command := range []Commands{CmdFileEdit, CmdFileOutput} {
		for option, want := range map[string]text.Indentation{
			"": text.IndentAuto, "-t ": text.IndentTabs, "-T ": text.IndentSpaces,
		} {
			frame, fs, dir, _ := fileTest(t)
			path := filepath.Join(dir, "f.txt")
			writeFile(t, path, "one\n")

			require.True(t, fs.command(frame, command, LeadParamNone, 0, nil, literalTpar(option+path), true))

			assert.Equal(t, want, frame.Indent, "%v %q", command, option)
			assert.Equal(t, text.IndentAuto, Defaults.Indent, "only in this frame")
		}
	}

	t.Run("at start-up", func(t *testing.T) {
		frame, _, _ := commandLineFrame(t, "f.txt", []string{"one"}, "-t")
		assert.Equal(t, text.IndentTabs, frame.Indent)
	})
}
