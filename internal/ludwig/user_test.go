// Tests for user.go: key names, the command introducer, and undo.
//
// UserParent and UserSubprocess are not tested: they suspend Ludwig or run
// a shell. UserKey compiles a span, so it is left to the system tests.

package ludwig

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

func TestUserKeyNames(t *testing.T) {
	oldList := keyNameList
	t.Cleanup(func() { keyNameList = oldList })
	keyNameList = []terminal.KeyNameRecord{
		{}, // entry 0 is unused
		{KeyName: "UP-ARROW", KeyCode: terminal.SpecialKeyBase},
		{KeyName: "DOWN-ARROW", KeyCode: terminal.SpecialKeyBase + 1},
	}

	t.Run("CodeToName", func(t *testing.T) {
		name, found := userKeyCodeToName(terminal.SpecialKeyBase + 1)
		require.True(t, found)
		assert.Equal(t, "DOWN-ARROW", name)
	})

	t.Run("UnknownCode", func(t *testing.T) {
		_, found := userKeyCodeToName(42)
		assert.False(t, found)
	})

	t.Run("NameToCode", func(t *testing.T) {
		code, found := userKeyNameToCode("UP-ARROW")
		require.True(t, found)
		assert.Equal(t, terminal.SpecialKeyBase, code)
	})

	t.Run("UnknownName", func(t *testing.T) {
		code, found := userKeyNameToCode("NO-SUCH-KEY")
		assert.False(t, found)
		assert.Equal(t, -1, code)
	})

	t.Run("EntryZeroIgnored", func(t *testing.T) {
		_, found := userKeyCodeToName(0)
		assert.False(t, found, "the unused entry 0 should not match code 0")
	})
}

func TestUserKeyInitialize(t *testing.T) {
	useFakeTerminal(t, 80, 24)
	oldList, oldIntroducers, oldLookup := keyNameList, keyIntroducers, CmdTable.Keys
	t.Cleanup(func() { keyNameList, keyIntroducers, CmdTable.Keys = oldList, oldIntroducers, oldLookup })
	keyIntroducers = map[int]struct{}{99: {}}

	UserKeyInitialize()

	assert.Empty(t, keyIntroducers, "key introducers should be cleared")
	code, found := userKeyNameToCode("UP-ARROW")
	require.True(t, found, "the terminal's key names should be loaded")
	assert.Equal(t, CmdUp, CmdTable.binding(code).Command, "UP-ARROW should be bound to the up command")
	code, found = userKeyNameToCode("DOWN-ARROW")
	require.True(t, found)
	assert.Equal(t, CmdDown, CmdTable.binding(code).Command, "DOWN-ARROW should be bound to the down command")
}

func TestUserCommandIntroducer(t *testing.T) {
	// UserCommandIntroducer types the introducer into the text, inserting or
	// overtyping according to the keyboard mode.
	cases := []struct {
		name         string
		mode         keyboardMode
		previousMode keyboardMode
		want         string
	}{
		{"InsertMode", modeInsert, modeInsert, `\abc`},
		{"OvertypeMode", modeOvertype, modeOvertype, `\bc`},
		{"CommandModeAfterInsert", modeCommand, modeInsert, `\abc`},
		{"CommandModeAfterOvertype", modeCommand, modeOvertype, `\bc`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			frame, line := contentLineInFrame("abc")
			frame.Dot = text.MarkCreate(line, 1, frame.Dot)
			oldMode, oldPrevious, oldIntroducer := editMode, previousMode, CommandIntroducer
			t.Cleanup(func() { editMode, previousMode, CommandIntroducer = oldMode, oldPrevious, oldIntroducer })
			editMode, previousMode, CommandIntroducer = c.mode, c.previousMode, '\\'

			err := userCommandIntroducer(frame)

			require.NoError(t, err)
			assert.Equal(t, c.want, line.Str.Slice(1, line.Used))
			assert.True(t, frame.TextModified, "the frame should be marked modified")
		})
	}

	t.Run("NonprintableIntroducerFails", func(t *testing.T) {
		useFakeTerminal(t, 80, 24)
		frame, line := contentLineInFrame("abc")
		frame.Dot = text.MarkCreate(line, 1, frame.Dot)
		oldIntroducer := CommandIntroducer
		t.Cleanup(func() { CommandIntroducer = oldIntroducer })
		CommandIntroducer = terminal.SpecialKeyBase // a function key

		err := userCommandIntroducer(frame)

		assert.ErrorIs(t, err, MsgNonprintableIntroducer)
		assert.Equal(t, "abc", line.Str.Slice(1, line.Used), "the text should be unchanged")
	})
}

func TestSpecialCommand(t *testing.T) {
	for _, cmd := range []Commands{CmdVerify, CmdExitAbort, CmdExitFail, CmdExitSuccess} {
		assert.True(t, specialCommand(cmd), "command %d", cmd)
	}
	assert.False(t, specialCommand(CmdInsertText))
}

func TestUserKey(t *testing.T) {
	// The paths that fail. TestUserKeyBindingRunsAsTyped covers keys that
	// are bound, and the interactive tests cover UK in the editor.
	setup := func(t *testing.T) (*Frame, *Editor) {
		t.Helper()
		frame, ed, _ := editorStructure(t)
		oldTable, oldAbort := CmdTable, ExitAbort
		t.Cleanup(func() { CmdTable, ExitAbort = oldTable, oldAbort })
		CmdTable.LoadKeysAndNames(false)
		return frame, ed
	}

	t.Run("UnknownKeyNameFails", func(t *testing.T) {
		frame, ed := setup(t)

		_, err := userKey(frame, ed.codeStore(), ed.heapFrame(), literalTpar("NO-SUCH-KEY"), literalTpar("zu"))

		assert.ErrorIs(t, err, MsgUnrecognizedKeyName)
	})

	t.Run("UncompilableStringFails", func(t *testing.T) {
		frame, ed := setup(t)

		_, err := userKey(frame, ed.codeStore(), ed.heapFrame(), literalTpar("\x17"), literalTpar("zu"))

		assert.Error(t, err, "a command string that will not compile should fail")
	})

	t.Run("SpanIsNotLeftBehind", func(t *testing.T) {
		frame, ed := setup(t)

		// Even when compilation fails, the working span must be destroyed.
		_, err := userKey(frame, ed.codeStore(), ed.heapFrame(), literalTpar("\x17"), literalTpar("zu"))

		require.Error(t, err)
		assert.False(t, spanExists(blankFrameName), "the working span should be destroyed")
	})
}

func TestUserKeyBindingRunsAsTyped(t *testing.T) {
	pressKey := func(t *testing.T, frame *Frame, ed *Editor, ft *fakeTerminal, key int) *Frame {
		t.Helper()
		frame, ok := runBinding(frame, ed, CmdTable.binding(key))
		require.True(t, ok, "the message line says %q", ft.Rows()[len(ft.Rows())-1])
		return frame
	}
	const key = 0x17
	setup := func(t *testing.T) (*Frame, *Editor, *fakeTerminal) {
		t.Helper()
		frame, ed, ft := commandFrame(t, "alpha")
		oldAbort, oldMode := ExitAbort, editMode
		t.Cleanup(func() { ExitAbort, editMode = oldAbort, oldMode })
		ExitAbort = false
		editMode = modeOvertype
		return frame, ed, ft
	}
	firstLine := func(frame *Frame) string {
		return string(frame.FirstLine().Str.Slice(1, frame.FirstLine().Used))
	}

	for _, tc := range []struct {
		procedure string
		want      string
	}{
		{`I"x"`, "xalpha"},
		{`O"zz"`, "zzpha"},
		{`(I"x")`, "xalpha"},
	} {
		t.Run(tc.procedure, func(t *testing.T) {
			frame, ed, ft := setup(t)
			_, err := userKey(frame, ed.codeStore(), ed.heapFrame(), literalTpar(string(rune(key))), literalTpar(tc.procedure))
			require.NoError(t, err)

			frame = pressKey(t, frame, ed, ft, key)

			assert.Equal(t, tc.want, firstLine(frame), "the key puts its text in")
			assert.Equal(t, modeOvertype, editMode, "and leaves the mode alone")
		})
	}

	t.Run("TheOldInsertKeyStillSwitchesModes", func(t *testing.T) {
		frame, ed, ft := setup(t)

		frame = pressKey(t, frame, ed, ft, 'I')

		assert.Equal(t, modeInsert, editMode)
		assert.Equal(t, "alpha", firstLine(frame))
	})
}

func TestSuspendsEditor(t *testing.T) {
	frame, ed, _ := commandFrame(t)
	const controlZ, controlX = 0x1a, 0x18
	assert.True(t, suspendsEditor(controlZ), "bound to the parent command, as it is at first")
	assert.True(t, suspendsEditor(controlX), "or unbound")

	_, err := userKey(frame, ed.codeStore(), ed.heapFrame(), literalTpar(string(rune(controlZ))), literalTpar("UU"))

	require.NoError(t, err)
	assert.False(t, suspendsEditor(controlZ), "bound to another command")
}

func TestSubprocessThatCannotRunSaysWhy(t *testing.T) {
	ft := useFakeTerminal(t, 80, 6)
	_, lines := screenFrame(t, 80, 6, []string{"text"})
	Screen.load(lines[0])
	t.Setenv("SHELL", "/none")

	assert.False(t, userSubprocess())

	assert.Equal(t, "text", strings.TrimSpace(ft.Row(1)), "the text is drawn again")
	assert.Contains(t, ft.Messages(), "Cannot run /none")
}
