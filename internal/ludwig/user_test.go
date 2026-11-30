// Tests for user.go: key names, the command introducer, and undo.
//
// UserParent and UserSubprocess are not tested: they suspend Ludwig or run
// a shell. UserKey compiles a span, so it is left to the system tests.

package ludwig

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

func TestUserKeyNames(t *testing.T) {
	oldList := KeyNameList
	t.Cleanup(func() { KeyNameList = oldList })
	KeyNameList = []terminal.KeyNameRecord{
		{}, // entry 0 is unused
		{KeyName: "UP-ARROW", KeyCode: 1000},
		{KeyName: "DOWN-ARROW", KeyCode: 1001},
	}

	t.Run("CodeToName", func(t *testing.T) {
		name, found := UserKeyCodeToName(1001)
		require.True(t, found)
		assert.Equal(t, "DOWN-ARROW", name)
	})

	t.Run("UnknownCode", func(t *testing.T) {
		_, found := UserKeyCodeToName(42)
		assert.False(t, found)
	})

	t.Run("NameToCode", func(t *testing.T) {
		code, found := UserKeyNameToCode("UP-ARROW")
		require.True(t, found)
		assert.Equal(t, 1000, code)
	})

	t.Run("UnknownName", func(t *testing.T) {
		code, found := UserKeyNameToCode("NO-SUCH-KEY")
		assert.False(t, found)
		assert.Equal(t, -1, code)
	})

	t.Run("EntryZeroIgnored", func(t *testing.T) {
		_, found := UserKeyCodeToName(0)
		assert.False(t, found, "the unused entry 0 should not match code 0")
	})
}

func TestUserKeyInitialize(t *testing.T) {
	useFakeTerminal(t, 80, 24)
	oldList, oldIntroducers, oldLookup := KeyNameList, KeyIntroducers, CmdTable.Keys
	t.Cleanup(func() { KeyNameList, KeyIntroducers, CmdTable.Keys = oldList, oldIntroducers, oldLookup })
	KeyIntroducers = map[int]struct{}{99: {}}

	UserKeyInitialize()

	assert.Empty(t, KeyIntroducers, "key introducers should be cleared")
	code, found := UserKeyNameToCode("UP-ARROW")
	require.True(t, found, "the terminal's key names should be loaded")
	assert.Equal(t, CmdUp, CmdTable.Keys[code].Command, "UP-ARROW should be bound to the up command")
	code, found = UserKeyNameToCode("DOWN-ARROW")
	require.True(t, found)
	assert.Equal(t, CmdDown, CmdTable.Keys[code].Command, "DOWN-ARROW should be bound to the down command")
}

func TestUserCommandIntroducer(t *testing.T) {
	// UserCommandIntroducer types the introducer into the text, inserting or
	// overtyping according to the keyboard mode.
	cases := []struct {
		name         string
		mode         KeyboardMode
		previousMode KeyboardMode
		want         string
	}{
		{"InsertMode", ModeInsert, ModeInsert, `\abc`},
		{"OvertypeMode", ModeOvertype, ModeOvertype, `\bc`},
		{"CommandModeAfterInsert", ModeCommand, ModeInsert, `\abc`},
		{"CommandModeAfterOvertype", ModeCommand, ModeOvertype, `\bc`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			frame, line := contentLineInFrame("abc")
			frame.Dot = text.MarkCreate(line, 1, frame.Dot)
			oldMode, oldPrevious, oldIntroducer := EditMode, PreviousMode, CommandIntroducer
			t.Cleanup(func() { EditMode, PreviousMode, CommandIntroducer = oldMode, oldPrevious, oldIntroducer })
			EditMode, PreviousMode, CommandIntroducer = c.mode, c.previousMode, '\\'

			err := UserCommandIntroducer(frame)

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
		CommandIntroducer = 1000 // a function key

		err := UserCommandIntroducer(frame)

		assert.ErrorIs(t, err, MsgNonprintableIntroducer)
		assert.Equal(t, "abc", line.Str.Slice(1, line.Used), "the text should be unchanged")
	})
}

func TestUserUndo(t *testing.T) {
	assert.ErrorIs(t, UserUndo(), MsgNotImplemented)
}

func TestSpecialCommand(t *testing.T) {
	for _, cmd := range []Commands{CmdVerify, CmdExitAbort, CmdExitFail, CmdExitSuccess} {
		assert.True(t, specialCommand(cmd), "command %d", cmd)
	}
	assert.False(t, specialCommand(CmdInsertText))
}

func TestUserKey(t *testing.T) {
	// Only the paths that fail before compilation are covered here.
	// Compiling a command string needs the state ValueInitializations
	// builds, and calling that from a test resets globals the other tests
	// share. The system tests cover UK end to end.
	setup := func(t *testing.T) (*Frame, *Editor) {
		t.Helper()
		frame, ed, _ := editorStructure(t)
		oldTable := CmdTable
		t.Cleanup(func() { CmdTable = oldTable })
		CmdTable.LoadKeysAndNames(false)
		return frame, ed
	}

	t.Run("UnknownKeyNameFails", func(t *testing.T) {
		frame, ed := setup(t)

		_, err := UserKey(frame, ed.Compiler(), ed.Heap(), literalTpar("NO-SUCH-KEY"), literalTpar("zu"))

		assert.ErrorIs(t, err, MsgUnrecognizedKeyName)
	})

	t.Run("UncompilableStringFails", func(t *testing.T) {
		frame, ed := setup(t)

		_, err := UserKey(frame, ed.Compiler(), ed.Heap(), literalTpar("\x17"), literalTpar("zu"))

		assert.Error(t, err, "a command string that will not compile should fail")
	})

	t.Run("SpanIsNotLeftBehind", func(t *testing.T) {
		frame, ed := setup(t)

		// Even when compilation fails, the working span must be destroyed.
		_, err := UserKey(frame, ed.Compiler(), ed.Heap(), literalTpar("\x17"), literalTpar("zu"))

		require.Error(t, err)
		assert.False(t, spanExists(BlankFrameName), "the working span should be destroyed")
	})
}
