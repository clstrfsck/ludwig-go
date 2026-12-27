package ludwig

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// readOnlyFrame returns the current frame of an editor, read-only and holding
// lines, with a mark set and a span S over the start of its second line.
func readOnlyFrame(t *testing.T, lines ...string) (*Frame, *Editor, *fakeTerminal) {
	t.Helper()
	frame, ed, ft := commandFrame(t, lines...)
	frame, ok := runCommands(t, frame, ed, "A M 2J SD'S' J")
	require.True(t, ok)
	frame.TextModified = false
	frame.Options.Set(text.OptReadOnly)
	return frame, ed, ft
}

// frameMarks returns where a frame's marks are, Dot last.
func frameMarks(frame *Frame) [][2]int {
	var at [][2]int
	for _, mark := range append(frame.Marks[:len(frame.Marks):len(frame.Marks)], frame.Dot) {
		if mark == nil {
			at = append(at, [2]int{})
			continue
		}
		at = append(at, [2]int{mark.Line.Number(), mark.Col})
	}
	return at
}

var readOnlyText = []string{"one two three", "four five six", "", "seven eight"}

// TestNoCommandEditsAReadOnlyFrame runs every command, so that a new one that
// edits its frame cannot be left unmarked.
func TestNoCommandEditsAReadOnlyFrame(t *testing.T) {
	// These leave the editor, or wait for its user.
	leaves := map[Commands]bool{CmdQuit: true, CmdUserParent: true, CmdUserSubprocess: true, CmdHelp: true}
	params := func(t *testing.T, cmd Commands) *text.TPar {
		first, second := "S", "new"
		switch cmd {
		case CmdFileInput, CmdFileOutput, CmdFileEdit, CmdFileExecute, CmdFileGlobalInput, CmdFileGlobalOutput:
			first = filepath.Join(t.TempDir(), "f")
			require.NoError(t, os.WriteFile(first, []byte("a\n"), 0o600))
		case CmdFileDirectory:
			first = t.TempDir()
		case CmdFrameParameters:
			first = "T=I"
		case CmdReplace, CmdGet:
			first = "e"
		case CmdExecuteString:
			first = "K"
		case CmdOpSysCommand:
			first = "echo hello"
		}
		tpar := literalTpar(first)
		tpar.Nxt = literalTpar(second)
		return tpar
	}
	for cmd, spec := range commands {
		if spec.run == nil || leaves[cmd] {
			continue
		}
		for _, where := range []struct {
			name     string
			line     int
			fromSpan bool
		}{{"Typed", 2, false}, {"InASpan", 2, true}, {"TypedAtTheEnd", 5, false}, {"InASpanAtTheEnd", 5, true}} {
			for _, rept := range spec.lead {
				if cmd == CmdSpanDefine && rept == LeadParamPlus {
					continue // It has no mark to use, and panics.
				}
				t.Run(cmd.String()+"/"+where.name+"/"+rept.String(), func(t *testing.T) {
					frame, ed, _ := readOnlyFrame(t, append(readOnlyText, "")...)
					t.Cleanup(func() {
						for _, f := range ed.Files().Files {
							if f != nil && f.OsFile != nil {
								f.OsFile.Close()
							}
						}
					})
					t.Chdir(t.TempDir())
					frame.Options.Set(text.OptNewLine)
					frame.Dot = text.MarkCreate(frame.LineFromNumber(where.line), 3, frame.Dot)
					if where.line == 5 {
						frame.Dot = text.MarkCreate(frame.LastLine(), 3, frame.Dot)
					}
					before, marks := frameText(frame), frameMarks(frame)
					count := 1
					if rept == LeadParamMinus || rept == LeadParamNInt {
						count = -1
					}
					refused := editsFrame(frame, cmd, rept, where.fromSpan)

					_, ok := Execute(frame, ed, cmd, rept, count, params(t, cmd), where.fromSpan)

					assert.Equal(t, before, frameText(frame))
					assert.False(t, frame.TextModified)
					assert.Zero(t, frame.InputFile+frame.OutputFile)
					assert.Empty(t, frameText(ed.oopsFrame()))
					require.NoError(t, frame.Check())
					if refused {
						assert.False(t, ok)
						assert.Equal(t, marks, frameMarks(frame))
					}
				})
			}
		}
	}
}

func TestEditsToAReadOnlyFrameAreRefused(t *testing.T) {
	const message = text.Error("Frame LUDWIG is read-only.")
	for _, commands := range []string{
		"I'x'", "O'x'", "K", "D", "@1D", "YD", "R/f/g/", "SL", "L", "SC'S'", "ST'S'",
		"SA'S'x'", "EP'T=I'", "EP'T=R'", "4ZC", "FP", "UU", "FI'f'", "FO'f'", "FE'f'", "^'K'",
	} {
		t.Run(commands, func(t *testing.T) {
			frame, ed, ft := readOnlyFrame(t, readOnlyText...)
			before, marks := frameText(frame), frameMarks(frame)

			after, ok := runCommands(t, frame, ed, commands)

			assert.False(t, ok)
			assert.Same(t, frame, after)
			assert.Equal(t, message, ft.Shown())
			assert.Equal(t, before, frameText(frame))
			assert.Equal(t, marks, frameMarks(frame))
			assert.Empty(t, frameText(ed.oopsFrame()))
		})
	}
}

func TestAProcedureCanHandleAnEditRefused(t *testing.T) {
	frame, ed, _ := readOnlyFrame(t, readOnlyText...)

	frame, ok := runCommands(t, frame, ed, "K [ : >A ]")

	assert.True(t, ok)
	assert.Nil(t, frame.Dot.Line.Next())
}

func TestAReadOnlyFrameFromAnother(t *testing.T) {
	for _, tc := range []struct {
		commands string
		want     []string
	}{
		{"SC'S'", []string{"fo"}},
		{"ST'S'", nil},
		{"SA'S'x'", nil},
		{"SA'LUDWIG'x'", nil},
		{"EX'LUDWIG'", nil},
	} {
		t.Run(tc.commands, func(t *testing.T) {
			frame, ed, _ := readOnlyFrame(t, readOnlyText...)
			before, marks := frameText(frame), frameMarks(frame)
			other := newNamedFrame(t, "OTHER")

			after, ok := runCommands(t, other, ed, tc.commands)

			assert.Equal(t, tc.want != nil, ok)
			assert.Same(t, other, after)
			assert.Equal(t, tc.want, frameText(other))
			assert.Equal(t, before, frameText(frame))
			assert.Equal(t, marks, frameMarks(frame))
			assert.Empty(t, frameText(ed.oopsFrame()))
		})
	}
}

func TestMarksAndSpansCanBeSetInAReadOnlyFrame(t *testing.T) {
	frame, ed, _ := readOnlyFrame(t, readOnlyText...)

	frame, ok := runCommands(t, frame, ed, "2M A SD'T' SJ'S'")

	assert.True(t, ok)
	assert.Equal(t, [2]int{2, 4}, frameMarks(frame)[2])
}

func TestAPasteIntoAReadOnlyFrameIsRefused(t *testing.T) {
	frame, _, ft := readOnlyFrame(t, readOnlyText...)
	before := frameText(frame)
	ft.Type(terminal.PasteKey)
	ft.pastes = []terminal.Paste{{Text: "a\nb"}}
	terminal.GetKey()

	err := insertPaste(frame)

	assert.EqualError(t, err, "Frame LUDWIG is read-only.")
	assert.Equal(t, before, frameText(frame))
}

func TestAFileIsNotOpenedInAnEmptyReadOnlyFrame(t *testing.T) {
	frame, ed, dir, _ := openTest(t)
	frame.Options.Set(text.OptReadOnly)
	path := filepath.Join(dir, "f.txt")
	writeFile(t, path, "a\n")

	opened, ok := openFiles(frame, ed, []string{path})

	require.True(t, ok)
	assert.Equal(t, "F.TXT", opened.Span.Name)
	assert.Empty(t, frameText(frame))
}
