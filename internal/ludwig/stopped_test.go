// Tests that a procedure which fails says where it stopped.

package ludwig

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// makeProcedure makes a frame called name that holds lines, leaving frame current.
func makeProcedure(t *testing.T, frame *Frame, ed *Editor, name string, lines ...string) {
	t.Helper()
	made, ok := ed.Execute(frame, CmdFrameEdit, LeadParamNone, 1, literalTpar(name), true)
	require.True(t, ok)
	var err error
	made.Marks[text.MarkEquals], err = text.InsertTpar(linesTpar(lines), made.Dot, made.Marks[text.MarkEquals])
	require.NoError(t, err)
	back, ok := ed.Execute(made, CmdFrameReturn, LeadParamNone, 1, nil, true)
	require.True(t, ok)
	require.Same(t, frame, back)
}

func TestStoppedProcedure(t *testing.T) {
	long := strings.Repeat("x", 60)
	for _, tc := range []struct {
		name  string
		fix   []string
		typed string
		want  []string
	}{
		{"SaysWhereItStopped", []string{"A", "9A", "A"}, "\\exfix\r", []string{"Stopped at line 2 of FIX: 9A"}},
		{"Succeeds", []string{"A", "D"}, "\\exfix\r", nil},
		{"CountsCommentsAndEmptyLines", []string{"! a", "", "A ! b", "  A 99A D"}, "\\exfix\r", []string{"Stopped at line 4 of FIX: 99A"}},
		{"KeepsTheParameter", []string{"G/zip/ D"}, "\\exfix\r", []string{"Stopped at line 1 of FIX: G/zip/"}},
		{"KeepsTheMarkAndSign", []string{"-9J"}, "\\exfix\r", []string{"Stopped at line 1 of FIX: -9J"}},
		{"AfterTheCommandsOwnMessage", []string{"@3J"}, "\\exfix\r", []string{string(MsgMarkNotDefined), "Stopped at line 1 of FIX: @3J"}},
		{"CutsALongCommand", []string{"G/" + long + "/"}, "\\exfix\r", []string{"Stopped at line 1 of FIX: G/" + long[:38] + "..."}},
		{"CountsTheLinesOfAParameter", []string{"I/ab", "cd/ 9A"}, "\\exfix\r", []string{"Stopped at line 2 of FIX: 9A"}},
		{"ShowsTheFirstLineOfACommand", []string{"A", "^'A", "9A'"}, "\\exfix\r", []string{"Stopped at line 2 of FIX: ^'A..."}},

		{"RepeatedUntilItFails", []string{"A", "D"}, "\\>exfix\r", []string{"Stopped at line 1 of FIX: A"}},
		{"RepeatedNTimes", []string{"A", "D"}, "\\2exfix\r", nil},
		{"InAGroup", []string{"A", ">(D", "A)"}, "\\exfix\r", []string{"Stopped at line 3 of FIX: A"}},

		{"HandledInTheProcedure", []string{"G/zip/[:A]"}, "\\exfix\r", nil},
		{"HandledByAnEmptyHandler", []string{"G/zip/[]"}, "\\exfix\r", nil},
		{"HandledByTheGroup", []string{"(G/zip/)[:A]"}, "\\exfix\r", nil},
		{"HandledOnTheCommandLine", []string{"9A"}, `\(ex/fix/[:a])`, nil},
		{"HandledOnTheCommandLineThenFails", []string{"9A"}, `\(ex/fix/[:a] 9a)`, nil},
		{"HandledOnTheCommandLineByFailing", []string{"9A"}, `\(ex/fix/[:xf])`, nil},
		{"FailsInTheHandler", []string{"9A[:", "99A]"}, "\\exfix\r", []string{"Stopped at line 2 of FIX: 99A"}},
		{"OnACommandLineInBrackets", []string{"9A"}, `\(a ex/fix/)`, []string{"Stopped at line 1 of FIX: 9A"}},

		{"XF", []string{"A", "9A[:XF]"}, "\\exfix\r", []string{"Stopped at line 2 of FIX: XF"}},
		{"XFThatIsHandled", []string{"(XF)[:A]"}, "\\exfix\r", nil},
		{"XFFromAGroup", []string{"((", ">XF))"}, "\\exfix\r", []string{"Stopped at line 2 of FIX: >XF"}},
		{"XA", []string{"A", "XA"}, "\\exfix\r", []string{"Stopped at line 2 of FIX: XA"}},
		{"XAIgnoresHandlers", []string{"(XA)[:A]"}, `\(ex/fix/[:a])`, []string{"Stopped at line 1 of FIX: XA"}},
		{"XS", []string{"XS", "9A"}, "\\exfix\r", nil},

		{"Nested", []string{"A", "EX/bad/"}, "\\exfix\r", []string{"Stopped at line 2 of FIX: EX/bad/"}},
		{"NestedAndHandled", []string{"EX/bad/[:A]"}, "\\exfix\r", nil},
		{"NestedAndHandledThenFails", []string{"EX/bad/[:A]", "9A"}, "\\exfix\r", []string{"Stopped at line 2 of FIX: 9A"}},
		{"NestedXA", []string{"A", "EX/aborts/[:A]"}, "\\exfix\r", []string{"Stopped at line 2 of FIX: EX/aborts/"}},
		{"NestedExecuteString", []string{"^'9A'"}, "\\exfix\r", []string{"Stopped at line 1 of FIX: ^'9A'"}},

		{"EN", []string{"A", "9A"}, "\\enfix\r", []string{"Stopped at line 2 of FIX: 9A"}},
		{"ExecuteString", []string{"A"}, "\\^a 9a\r", []string{"Stopped at line 1 of COMMAND: 9a"}},
		{"DoesNotCompile", []string{"A", "I/x"}, "\\exfix\r", []string{string(MsgSyntaxError)}},
		{"NotAProcedure", []string{"A"}, `\9a`, nil},
		{"NoSuchSpan", []string{"A", "EX/none/"}, "\\exfix\r", []string{string(MsgNoSuchSpan), "Stopped at line 2 of FIX: EX/none/"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ed, ft := commandFrame(t, "one", "two", "six")
			makeProcedure(t, frame, ed, "fix", tc.fix...)
			makeProcedure(t, frame, ed, "bad", "A", "", "9A")
			makeProcedure(t, frame, ed, "aborts", "XA")
			shown := shownMessages(t)

			typeKeys(t, frame, ed, ft, tc.typed)

			assert.Equal(t, tc.want, *shown)
		})
	}
}

func TestStoppedProcedureInTheNewCommandSet(t *testing.T) {
	for _, typed := range []string{"\\sxfix\r", "\\sefix\r"} {
		frame, ed, ft := commandFrame(t, "one", "two")
		loadCommands(false)
		makeProcedure(t, frame, ed, "fix", "AL", "9AL")
		shown := shownMessages(t)

		typeKeys(t, frame, ed, ft, typed)

		assert.Equal(t, []string{"Stopped at line 2 of FIX: 9AL"}, *shown, typed)
	}
}

func TestStoppedProcedureCountsFromTheStartOfTheSpan(t *testing.T) {
	frame, ed, ft := commandFrame(t, "one", "xx A", "9A xx")
	first := frame.FirstLine().Next()
	require.NoError(t, spans.create(ed.codeStore(), "PART", text.MarkCreate(first, 4, nil), text.MarkCreate(first.Next(), 3, nil)))
	shown := shownMessages(t)

	typeKeys(t, frame, ed, ft, "\\expart\r")

	assert.Equal(t, []string{"Stopped at line 2 of PART: 9A"}, *shown)
}

func TestStoppedProcedureRunAgainAfterItsTextHasGone(t *testing.T) {
	frame, ed, ft := commandFrame(t, "one", "two")
	makeProcedure(t, frame, ed, "fix", "D", "9A")
	span, ok := spans.find("FIX")
	require.True(t, ok)
	shown := shownMessages(t)

	typeKeys(t, frame, ed, ft, "\\srfix\r", func() { span.Frame.removeLines() }, "\\enfix\r")

	assert.Equal(t, []string{"Stopped at line 2 of FIX: 9A"}, *shown)
}

func TestStoppedProcedureFromAFile(t *testing.T) {
	frame, ed, ft := commandFrame(t, "one", "two")
	path := filepath.Join(t.TempDir(), "p")
	require.NoError(t, os.WriteFile(path, []byte("A\n9A\n"), 0o600))
	shown := shownMessages(t)

	typeKeys(t, frame, ed, ft, "\\fx"+path+"\r")

	assert.Contains(t, *shown, "Stopped at line 2 of COMMAND: 9A")
}

func TestStoppedProcedureOfAKey(t *testing.T) {
	const key = 0x17
	for _, tc := range []struct {
		name, bound string
		want        []string
	}{
		{"BoundToEX", "EX'fix'", []string{"Stopped at line 2 of FIX: 9A"}},
		{"BoundToRepeatedEX", ">EX'fix'", []string{"Stopped at line 2 of FIX: 9A"}},
		{"BoundToAProcedure", "A 9A", nil},
		{"BoundToAProcedureThatRunsOne", "A EX'fix'", nil},
		{"BoundToACommand", "ER", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ed, ft := commandFrame(t, "one", "two", "six")
			makeProcedure(t, frame, ed, "fix", "A", "9A")
			bindProcedure(t, frame, ed, key, tc.bound)
			shown := shownMessages(t)

			typeKeys(t, frame, ed, ft, key)

			assert.Equal(t, tc.want, *shown)
			assert.Equal(t, 1, ft.beeps)
		})
	}

	t.Run("ThatAbortsInsideAProcedure", func(t *testing.T) {
		for _, fix := range [][]string{{"A", "~", "A"}, {"A", "~"}} {
			frame, ed, ft := commandFrame(t, "one", "two", "six")
			bindProcedure(t, frame, ed, '~', "A XA")
			makeProcedure(t, frame, ed, "fix", fix...)
			shown := shownMessages(t)

			typeKeys(t, frame, ed, ft, "\\exfix\r")

			assert.Equal(t, []string{"Stopped at line 2 of FIX: ~"}, *shown)
		}
	})
}

func TestStoppedProcedureAfterAnInterrupt(t *testing.T) {
	frame, ed, ft := commandFrame(t, "one", "two")
	makeProcedure(t, frame, ed, "fix", "A", "V&go on?&")
	shown := shownMessages(t)

	typeKeys(t, frame, ed, ft, "\\exfix\r", ctrlC)

	assert.NotContains(t, strings.Join(*shown, "|"), "Stopped")
	assert.False(t, terminal.Interrupted())
}

func TestStoppedProcedureIsShownWithoutAskingForReturn(t *testing.T) {
	lines := make([]string, 200)
	for i := range lines {
		lines[i] = "line"
	}
	frame, ed, ft := commandFrame(t, lines...)
	makeProcedure(t, frame, ed, "fix", "150A", "99A")
	var row string

	typeKeys(t, frame, ed, ft, "\\exfix\r", func() { row = ft.Row(ft.height); ft.Type('x') }, ctrlA)

	assert.Equal(t, "Stopped at line 2 of FIX: 99A", row)
	assert.Equal(t, "xline", frameText(frame)[150])
}

func TestStoppedProcedureInBatchMode(t *testing.T) {
	const failed = "\aCOMMAND FAILED\n"
	for _, tc := range []struct{ name, commands, want string }{
		{"Fails", "a\nex/fix/\n", "Stopped at line 2 of FIX: 9A\n" + failed},
		{"Handled", "ex/fix/[:a]\n", ""},
		{"HandledThenFails", "ex/fix/[:a] 9a\n", failed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ed, _ := commandFrame(t, "one", "two", "six")
			makeProcedure(t, frame, ed, "fix", "D", "9A")

			assert.Equal(t, tc.want, batchSession(t, frame, ed, tc.commands))
		})
	}
}
