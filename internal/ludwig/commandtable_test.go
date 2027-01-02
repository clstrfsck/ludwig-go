package ludwig

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/help"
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

func TestLoadingAnotherCommandSetLeavesNoNamesOfTheFirst(t *testing.T) {
	for _, old := range []bool{false, true} {
		var fresh, reloaded CommandTable
		fresh.LoadKeysAndNames(old)
		reloaded.LoadKeysAndNames(!old)
		reloaded.LoadKeysAndNames(old)

		assert.Equal(t, fresh.ExpansionStart, reloaded.ExpansionStart, "old command set: %v", old)
	}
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

// oldCommandNames and newCommandNames are every command name of more than one
// character in each command set, written out so that a slip in the tables,
// such as a lost entry, shows up here.
var oldCommandNames = map[string]Commands{
	"*E":  CmdCaseEdit,
	"*L":  CmdCaseLow,
	"*U":  CmdCaseUp,
	"BR":  CmdBridge,
	"ED":  CmdFrameEdit,
	"EK":  CmdFrameKill,
	"EN":  CmdSpanExecuteNoRecompile,
	"EO":  CmdPrefixEo,
	"EP":  CmdFrameParameters,
	"EQ":  CmdPrefixEq,
	"ER":  CmdFrameReturn,
	"ES":  CmdFrameStatus,
	"EX":  CmdSpanExecute,
	"EOF": CmdEqualEof,
	"EOL": CmdEqualEol,
	"EOP": CmdEqualEop,
	"EQC": CmdEqualColumn,
	"EQM": CmdEqualMark,
	"EQS": CmdEqualString,
	"FB":  CmdFileRewind,
	"FD":  CmdFileDirectory,
	"FE":  CmdFileEdit,
	"FF":  CmdFileSettings,
	"FG":  CmdPrefixFg,
	"FI":  CmdFileInput,
	"FK":  CmdFileKill,
	"FO":  CmdFileOutput,
	"FP":  CmdPage,
	"FS":  CmdFileSave,
	"FT":  CmdFileTable,
	"FX":  CmdFileExecute,
	"FGB": CmdFileGlobalRewind,
	"FGI": CmdFileGlobalInput,
	"FGK": CmdFileGlobalKill,
	"FGO": CmdFileGlobalOutput,
	"FGR": CmdFileRead,
	"FGW": CmdFileWrite,
	"SA":  CmdSpanAssign,
	"SC":  CmdSpanCopy,
	"SD":  CmdSpanDefine,
	"SI":  CmdSpanIndex,
	"SJ":  CmdSpanJump,
	"SL":  CmdSplitLine,
	"SR":  CmdSpanCompile,
	"ST":  CmdSpanTransfer,
	"SW":  CmdSwapLine,
	"UC":  CmdUserCommandIntroducer,
	"UB":  CmdUserTrimBlanks,
	"UI":  CmdUserInsertTab,
	"UM":  CmdUserMoveDot,
	"UK":  CmdUserKey,
	"UP":  CmdUserParent,
	"US":  CmdUserSubprocess,
	"UT":  CmdUserTerminalCopy,
	"UU":  CmdUserUndo,
	"WB":  CmdWindowBackward,
	"WE":  CmdWindowEnd,
	"WF":  CmdWindowForward,
	"WH":  CmdWindowSetHeight,
	"WL":  CmdWindowLeft,
	"WM":  CmdWindowMiddle,
	"WN":  CmdWindowNew,
	"WR":  CmdWindowRight,
	"WS":  CmdWindowScroll,
	"WT":  CmdWindowTop,
	"WU":  CmdWindowUpdate,
	"XA":  CmdExitAbort,
	"XF":  CmdExitFail,
	"XS":  CmdExitSuccess,
	"YA":  CmdWordAdvance,
	"YC":  CmdLineCentre,
	"YD":  CmdWordDelete,
	"YF":  CmdLineFill,
	"YJ":  CmdLineJustify,
	"YL":  CmdLineLeft,
	"YR":  CmdLineRight,
	"YS":  CmdLineSquash,
	"ZB":  CmdBacktab,
	"ZC":  CmdReturn,
	"ZD":  CmdDown,
	"ZH":  CmdHome,
	"ZL":  CmdLeft,
	"ZR":  CmdRight,
	"ZT":  CmdTab,
	"ZU":  CmdUp,
	"ZZ":  CmdRubout,
	"~D":  CmdDump,
	"~V":  CmdValidate,
}

var newCommandNames = map[string]Commands{
	"AC":  CmdJump,
	"AL":  CmdAdvance,
	"AO":  CmdBridge,
	"AP":  CmdAdvanceParagraph,
	"AS":  CmdNoop,
	"AT":  CmdNext,
	"AW":  CmdWordAdvance,
	"BB":  CmdNoop,
	"BC":  CmdNoop,
	"BD":  CmdNoop,
	"BI":  CmdNoop,
	"BK":  CmdNoop,
	"BM":  CmdNoop,
	"BO":  CmdNoop,
	"CC":  CmdInsertChar,
	"CL":  CmdInsertLine,
	"DC":  CmdDeleteChar,
	"DL":  CmdDeleteLine,
	"DP":  CmdDeleteParagraph,
	"DS":  CmdNoop,
	"DW":  CmdWordDelete,
	"ED":  CmdFrameEdit,
	"EK":  CmdFrameKill,
	"EO":  CmdPrefixEo,
	"EP":  CmdFrameParameters,
	"EQ":  CmdPrefixEq,
	"ER":  CmdFrameReturn,
	"ES":  CmdFrameStatus,
	"EOF": CmdEqualEof,
	"EOL": CmdEqualEol,
	"EOP": CmdEqualEop,
	"EQC": CmdEqualColumn,
	"EQL": CmdNoop,
	"EQM": CmdEqualMark,
	"EQS": CmdEqualString,
	"FB":  CmdFileRewind,
	"FD":  CmdFileDirectory,
	"FE":  CmdFileEdit,
	"FF":  CmdFileSettings,
	"FG":  CmdPrefixFg,
	"FI":  CmdFileInput,
	"FK":  CmdFileKill,
	"FO":  CmdFileOutput,
	"FP":  CmdPage,
	"FS":  CmdFileSave,
	"FT":  CmdFileTable,
	"FX":  CmdFileExecute,
	"FGB": CmdFileGlobalRewind,
	"FGI": CmdFileGlobalInput,
	"FGK": CmdFileGlobalKill,
	"FGO": CmdFileGlobalOutput,
	"FGR": CmdFileRead,
	"FGW": CmdFileWrite,
	"KB":  CmdBacktab,
	"KC":  CmdReturn,
	"KD":  CmdDown,
	"KH":  CmdHome,
	"KI":  CmdInsertMode,
	"KL":  CmdLeft,
	"KM":  CmdUserKey,
	"KO":  CmdOvertypeMode,
	"KR":  CmdRight,
	"KT":  CmdTab,
	"KU":  CmdUp,
	"KX":  CmdRubout,
	"LR":  CmdNoop,
	"LS":  CmdNoop,
	"OP":  CmdUserParent,
	"OS":  CmdUserSubprocess,
	"OX":  CmdOpSysCommand,
	"PC":  CmdPositionColumn,
	"PL":  CmdPositionLine,
	"SA":  CmdSpanAssign,
	"SC":  CmdSpanCopy,
	"SD":  CmdSpanDefine,
	"SE":  CmdSpanExecuteNoRecompile,
	"SJ":  CmdSpanJump,
	"SM":  CmdSpanTransfer,
	"SR":  CmdSpanCompile,
	"ST":  CmdSpanIndex,
	"SX":  CmdSpanExecute,
	"TB":  CmdSplitLine,
	"TC":  CmdPrefixTc,
	"TF":  CmdPrefixTf,
	"TI":  CmdInsertText,
	"TN":  CmdInsertInvisible,
	"TO":  CmdOvertypeText,
	"TR":  CmdNoop,
	"TS":  CmdSwapLine,
	"TX":  CmdExecuteString,
	"TCE": CmdCaseEdit,
	"TCL": CmdCaseLow,
	"TCU": CmdCaseUp,
	"TFC": CmdLineCentre,
	"TFF": CmdLineFill,
	"TFJ": CmdLineJustify,
	"TFL": CmdLineLeft,
	"TFR": CmdLineRight,
	"TFS": CmdLineSquash,
	"UC":  CmdUserCommandIntroducer,
	"UB":  CmdUserTrimBlanks,
	"UI":  CmdUserInsertTab,
	"UM":  CmdUserMoveDot,
	"UT":  CmdUserTerminalCopy,
	"UU":  CmdUserUndo,
	"WB":  CmdWindowBackward,
	"WC":  CmdWindowMiddle,
	"WE":  CmdWindowEnd,
	"WF":  CmdWindowForward,
	"WH":  CmdWindowSetHeight,
	"WL":  CmdWindowLeft,
	"WM":  CmdWindowScroll,
	"WN":  CmdWindowNew,
	"WO":  CmdNoop,
	"WR":  CmdWindowRight,
	"WS":  CmdNoop,
	"WT":  CmdWindowTop,
	"WU":  CmdWindowUpdate,
	"XA":  CmdExitAbort,
	"XF":  CmdExitFail,
	"XS":  CmdExitSuccess,
	"~D":  CmdDump,
	"~V":  CmdValidate,
}

// commandNames lists every command name that can be typed, by following each
// key bound to a prefix through the expansions it leads to, and any name the
// tables hold more than once.
func commandNames(tbl *CommandTable) (names map[string]Commands, repeated []string) {
	names = map[string]Commands{}
	var walk func(name string, prefix Commands)
	walk = func(name string, prefix Commands) {
		for i := tbl.ExpansionStart[prefix]; i < tbl.ExpansionStart[prefix+1]; i++ {
			e := tbl.Expansions[i]
			full := name + string(e.Extn)
			if _, seen := names[full]; seen {
				repeated = append(repeated, full)
				continue
			}
			names[full] = e.Command
			if e.Command.isPrefix() {
				walk(full, e.Command)
			}
		}
	}
	for key := '!'; key <= '~'; key++ {
		if cmd := tbl.Keys[key].Command; cmd.isPrefix() {
			walk(string(key), cmd)
		}
	}
	return names, repeated
}

// commandText spells out each command, so that a failure names the commands
// rather than giving their numbers.
func commandText(names map[string]Commands) map[string]string {
	text := make(map[string]string, len(names))
	for name, cmd := range names {
		text[name] = cmd.String()
	}
	return text
}

func TestCommandNames(t *testing.T) {
	for _, set := range []struct {
		name string
		old  bool
		want map[string]Commands
	}{
		{"old", true, oldCommandNames},
		{"current", false, newCommandNames},
	} {
		t.Run(set.name, func(t *testing.T) {
			var tbl CommandTable
			tbl.LoadKeysAndNames(set.old)
			names, repeated := commandNames(&tbl)
			assert.Equal(t, commandText(set.want), commandText(names))
			assert.Empty(t, repeated, "a repeated name can never be reached")
		})
	}
}

// typedCommands returns what each command name of a command set runs, those of
// one character included.
func typedCommands(oldVersion bool) map[string]Commands {
	var tbl CommandTable
	tbl.LoadKeysAndNames(oldVersion)
	names, _ := commandNames(&tbl)
	for key := '!'; key <= '~'; key++ {
		names[string(key)] = tbl.Keys[key].Command
	}
	for name, command := range names {
		if command.isPrefix() || command == CmdNoop {
			delete(names, name)
		}
	}
	return names
}

func TestHelpOnOldAndNewCommandNames(t *testing.T) {
	t.Setenv("LUD_HELPFILE", "")
	file, err := help.Open(true)
	require.NoError(t, err)
	oldNames, newNames := typedCommands(true), typedCommands(false)

	renamed := map[string]bool{}
	for _, row := range file.Entry("7").Rows(78, 100) {
		var names []string
		for _, span := range row.Spans {
			if span.Style == help.Code {
				names = append(names, span.Text)
			}
		}
		if len(names) < 2 {
			continue
		}
		for len(names) > 0 {
			was, now := names[0], names[1]
			names = names[2:]
			if was == "I" || was == "O" {
				// These became a mode and a command that takes text.
				now, names = names[0], names[1:]
			}
			renamed[was] = true
			require.Contains(t, oldNames, was)
			require.Contains(t, newNames, now)
			assert.Equal(t, oldNames[was].String(), newNames[now].String(), "%s is now %s", was, now)
		}
	}

	for name, command := range oldNames {
		now, isNew := newNames[name]
		assert.Equal(t, !isNew || now != command, renamed[name], "%s is listed if its name changed", name)
	}
}
