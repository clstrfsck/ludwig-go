package ludwig

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// expandCommand resolves a two-character command name the way scanCommand
// does: search the prefix's range of expansions for the second character.
func expandCommand(t *CommandTable, prefix Commands, ch byte) (Commands, bool) {
	i, j := t.ExpansionStart[prefix], t.ExpansionStart[prefix+1]
	for ; i < j; i++ {
		if t.Expansions[i].Extn == ch {
			return t.Expansions[i].Command, true
		}
	}
	return CmdNoSuch, false
}

func TestLoadKeysAndNames(t *testing.T) {
	for _, old := range []bool{false, true} {
		name := "current"
		if old {
			name = "old"
		}
		t.Run(name, func(t *testing.T) {
			var tbl CommandTable
			tbl.LoadKeysAndNames(old)

			t.Run("UnboundKeysAreNoop", func(t *testing.T) {
				assert.Equal(t, CmdNoop, tbl.Keys[1].Command)
			})

			t.Run("SharedKeyBindings", func(t *testing.T) {
				assert.Equal(t, CmdTab, tbl.Keys[9].Command)
				assert.Equal(t, CmdDown, tbl.Keys[10].Command)
				assert.Equal(t, CmdReturn, tbl.Keys[13].Command)
			})

			t.Run("UndoAndRedoKeys", func(t *testing.T) {
				assert.Equal(t, keyBinding{Command: CmdUserUndo, Rep: LeadParamNone}, tbl.Keys[0x1f], "CONTROL-_ undoes")
				assert.Equal(t, keyBinding{Command: CmdUserUndo, Rep: LeadParamMinus}, tbl.Keys[0x19], "CONTROL-Y redoes")
			})

			t.Run("ExpansionsResolve", func(t *testing.T) {
				cmd, ok := expandCommand(&tbl, CmdPrefixW, 'F')
				require.True(t, ok)
				assert.Equal(t, CmdWindowForward, cmd)

				cmd, ok = expandCommand(&tbl, CmdPrefixEq, 'S')
				require.True(t, ok)
				assert.Equal(t, CmdEqualString, cmd)
			})

			t.Run("UnknownExpansionRejected", func(t *testing.T) {
				_, ok := expandCommand(&tbl, CmdPrefixW, 'Q')
				assert.False(t, ok)
			})

			t.Run("PrefixWithNoNamesHasEmptyRange", func(t *testing.T) {
				// A prefix that defines no names of its own must start where
				// the following prefix does, so its range is empty.
				_, ok := expandCommand(&tbl, CmdPrefixI, 'X')
				assert.False(t, ok)
			})

			t.Run("RangesAreOrderedAndInBounds", func(t *testing.T) {
				prev := 0
				for cmd := CmdPrefixAst; cmd <= CmdNoSuch; cmd++ {
					start := tbl.ExpansionStart[cmd]
					assert.GreaterOrEqual(t, start, prev, "start for %d should not go backwards", cmd)
					assert.LessOrEqual(t, start, expandLim, "start for %d should be in bounds", cmd)
					prev = start
				}
			})

			t.Run("EntriesStartAtSlotOne", func(t *testing.T) {
				assert.Equal(t, 1, tbl.ExpansionStart[CmdPrefixAst], "the first prefix should start at slot 1")
				assert.NotZero(t, tbl.Expansions[1].Extn, "slot 1 should hold the first entry")
				assert.Zero(t, tbl.Expansions[0], "slot 0 is unused")
			})

			t.Run("SentinelEndsTheTable", func(t *testing.T) {
				last := tbl.ExpansionStart[CmdNoSuch]
				assert.Equal(t, CmdNoSuch, tbl.Expansions[last].Command)
			})
		})
	}
}

func TestLoadKeysAndNamesDiffersByVersion(t *testing.T) {
	var current, old CommandTable
	current.LoadKeysAndNames(false)
	old.LoadKeysAndNames(true)

	// The old command set reaches the case commands through the * prefix;
	// the current set uses the AS prefix, and binds * to nothing.
	cmd, ok := expandCommand(&old, CmdPrefixAst, 'U')
	require.True(t, ok)
	assert.Equal(t, CmdCaseUp, cmd)

	_, ok = expandCommand(&current, CmdPrefixAst, 'U')
	assert.False(t, ok, "the current set should have no * expansions")
}

func TestCommandTableBinding(t *testing.T) {
	var tbl CommandTable
	tbl.Keys['x'].Command = CmdInsertChar
	tbl.Keys[text.MaxBindableChar+1+3].Command = CmdUp

	assert.Equal(t, CmdInsertChar, tbl.binding('x').Command)
	assert.Equal(t, CmdUp, tbl.binding(terminal.SpecialKeyBase+3).Command,
		"special keys follow the characters in the table")

	assert.Equal(t, CmdNoop, tbl.binding('ł').Command,
		"a character beyond U+00FF has no binding, and is never taken for a special key")
	tbl.binding('ж').Command = CmdDeleteLine
	assert.Equal(t, CmdNoop, tbl.binding('ж').Command, "and binding one is not kept")
	assert.Equal(t, CmdNoop, tbl.binding(terminal.SpecialKeyBase+maxSpecialKeys+1).Command)
	assert.Equal(t, CmdNoop, tbl.binding(-1).Command)
}
