// Tests that UK keeps the text of the procedure that it binds to a key.

package ludwig

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/text"
)

func TestKeyKeepsItsProcedure(t *testing.T) {
	const key = 0x17
	original := []string{"alpha", "beta", "gamma", "delta"}
	for _, tc := range []struct {
		name  string
		bound []string
		want  string
	}{
		{"SeveralCommands", []string{"A 2D"}, "(A 2D)"},
		{"LeadingParameter", []string{"2D"}, "(2D)"},
		{"TextToInsert", []string{"I'x!'"}, "(I'x!')"},
		{"InBracketsAlready", []string{"2(A D)"}, "(2(A D))"},
		{"HandlerAtTheEnd", []string{"G/zip/[:A D]"}, "(G/zip/[:A D])"},
		{"SeveralLines", []string{"A", "", "  2D"}, "(A\n\n  2D)"},
		{"LinesOfAParameter", []string{"A I/x  ", "y/ D"}, "(A I/x  \ny/ D)"},
		{"CommentInside", []string{"! first", "A ! next", "D"}, "(! first\nA ! next\nD)"},
		{"CommentAtTheEnd", []string{"A 2D ! two"}, "(A 2D ! two\n)"},
		{"CommentOnTheLastLine", []string{"A 2D", "! two"}, "(A 2D\n! two\n)"},
		{"EmptyLineAfterAComment", []string{"A 2D ! two", ""}, "(A 2D ! two\n)"},
		{"TextAfterTheEndMark", []string{"A 2D <> not a command", "nor this"}, "(A 2D )"},
		{"EndMarkOnALaterLine", []string{"A 2D ! two", "<> not a command"}, "(A 2D ! two\n)"},
		{"EndMarkInAComment", []string{"A ! <>", "2D"}, "(A ! <>\n2D)"},
		{"EndMarkInAParameter", []string{"A I/<>/"}, "(A I/<>/)"},
		{"WideCharacters", []string{"A I/→é/"}, "(A I/→é/)"},
		{"AnotherKeysProcedure", []string{"~"}, "(~)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			type result struct {
				text      []string
				line, col int
			}
			run := func(name string, press func(*testing.T, *Frame, *Editor, *fakeTerminal)) (got result) {
				t.Run(name, func(t *testing.T) {
					frame, ed, ft := commandFrame(t, original...)
					bindProcedure(t, frame, ed, '~', "A D")
					bindProcedure(t, frame, ed, key, tc.bound...)
					press(t, frame, ed, ft)
					got = result{frameText(frame), frame.Dot.Line.Number(), frame.Dot.Col}
				})
				return got
			}

			typed := run("Typed", func(t *testing.T, frame *Frame, ed *Editor, ft *fakeTerminal) {
				typeKeys(t, frame, ed, ft, key)
			})
			written := run("Written", func(t *testing.T, frame *Frame, ed *Editor, _ *fakeTerminal) {
				procedure := CmdTable.binding(key).Procedure
				assert.Equal(t, tc.want, procedure)
				_, ok := runCommands(t, frame, ed, strings.Split(procedure, "\n")...)
				require.True(t, ok)
			})

			assert.NotEqual(t, original, typed.text)
			assert.Equal(t, typed, written)
		})
	}
}

func TestKeyBoundToOneCommandKeepsItsParameter(t *testing.T) {
	frame, ed, _ := commandFrame(t)

	bindProcedure(t, frame, ed, 'w', "R/one/'two'/ ! swap")

	binding := CmdTable.binding('w')
	assert.Equal(t, CmdReplace, binding.Command)
	assert.Empty(t, binding.Procedure)
	assert.Nil(t, binding.Code)
	assert.Equal(t, "one", binding.Tpar.Str.Slice(1, binding.Tpar.Len))
	assert.Equal(t, '/', binding.Tpar.Dlm)
}

func TestKeyBoundAgain(t *testing.T) {
	setup := func(t *testing.T) (*Frame, *Editor) {
		t.Helper()
		frame, ed, _ := commandFrame(t)
		assert.Empty(t, CmdTable.binding('~').Procedure, "a default binding has no text")
		bindProcedure(t, frame, ed, '~', "A D")
		return frame, ed
	}

	t.Run("ToAProcedure", func(t *testing.T) {
		frame, ed := setup(t)
		bindProcedure(t, frame, ed, '~', "2D")
		assert.Equal(t, "(2D)", CmdTable.binding('~').Procedure)
	})

	t.Run("ToOneCommand", func(t *testing.T) {
		frame, ed := setup(t)
		bindProcedure(t, frame, ed, '~', "D")
		assert.Equal(t, keyBinding{Command: CmdDeleteChar}, *CmdTable.binding('~'))
	})

	t.Run("WhileAnotherKeyUsesIt", func(t *testing.T) {
		frame, ed := setup(t)
		bindProcedure(t, frame, ed, 'w', "~")
		bindProcedure(t, frame, ed, '~', "D")
		assert.Equal(t, keyBinding{Command: CmdDeleteChar}, *CmdTable.binding('~'))
	})

	t.Run("Fails", func(t *testing.T) {
		frame, ed := setup(t)
		before := *CmdTable.binding('~')
		_, err := userKey(frame, ed.codeStore(), ed.heapFrame(), literalTpar("~"), literalTpar("A I/x"))
		require.Error(t, err)
		assert.Equal(t, before, *CmdTable.binding('~'))
	})
}

func TestKeyBoundInTheNewCommandSet(t *testing.T) {
	frame, ed, ft := commandFrame(t, "one", "two")
	loadCommands(false)

	typeKeys(t, frame, ed, ft, "\\(km/~/AL TI'x'/)")

	assert.Equal(t, "(AL TI'x')", CmdTable.binding('~').Procedure)
}

func TestKeyBoundToTheTextOfASpan(t *testing.T) {
	frame, ed, _ := commandFrame(t, "xx A I/→/", "2D xx")
	first := frame.FirstLine()
	first.Str.SetTab(5, 1)
	require.NoError(t, spans.create(ed.codeStore(), "PART", text.MarkCreate(first, 4, nil), text.MarkCreate(first.Next(), 3, nil)))

	require.NoError(t, spans.create(ed.codeStore(), "KEY", text.MarkCreate(first, 1, nil), text.MarkCreate(first, 2, nil)))

	_, ok := runCommands(t, frame, ed, "UK$key$part$")

	require.True(t, ok)
	assert.Equal(t, "(A I/→/\n2D)", CmdTable.binding('X').Procedure)
}

func TestKeyBoundInTheInitializationFile(t *testing.T) {
	frame, ed, _ := commandFrame(t, "one")
	path := filepath.Join(t.TempDir(), "init")
	require.NoError(t, os.WriteFile(path, []byte("UK|~|! two\nA 2D|\n"), 0o600))

	_, ok := ExecuteStartUpFile(frame, ed, path)

	require.True(t, ok)
	assert.Equal(t, "(! two\nA 2D)", CmdTable.binding('~').Procedure)
}
