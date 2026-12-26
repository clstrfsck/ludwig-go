package ludwig

// expansionGroup is the set of two-character command names that share one
// prefix.
type expansionGroup struct {
	Prefix     Commands
	Expansions []commandExpansion
}

// oldExpansions lists the two-character command names of the pre-1987 command
// set, grouped by prefix. The order of the groups must follow the order of
// the CmdPrefix* constants, since the expansion table is searched by range.
var oldExpansions = []expansionGroup{
	{
		CmdPrefixAst, []commandExpansion{
			{'U', CmdCaseUp},
			{'L', CmdCaseLow},
			{'E', CmdCaseEdit},
		},
	},
	{
		CmdPrefixB, []commandExpansion{
			{'R', CmdBridge},
		},
	},
	{
		CmdPrefixE, []commandExpansion{
			{'X', CmdSpanExecute},
			{'D', CmdFrameEdit},
			{'R', CmdFrameReturn},
			{'N', CmdSpanExecuteNoRecompile},
			{'Q', CmdPrefixEq},
			{'O', CmdPrefixEo},
			{'K', CmdFrameKill},
			{'P', CmdFrameParameters},
		},
	},
	{
		CmdPrefixEo, []commandExpansion{
			{'L', CmdEqualEol},
			{'F', CmdEqualEof},
			{'P', CmdEqualEop},
		},
	},
	{
		CmdPrefixEq, []commandExpansion{
			{'S', CmdEqualString},
			{'C', CmdEqualColumn},
			{'M', CmdEqualMark},
		},
	},
	{
		CmdPrefixF, []commandExpansion{
			{'S', CmdFileSave},
			{'B', CmdFileRewind},
			{'I', CmdFileInput},
			{'E', CmdFileEdit},
			{'O', CmdFileOutput},
			{'G', CmdPrefixFg},
			{'K', CmdFileKill},
			{'X', CmdFileExecute},
			{'T', CmdFileTable},
			{'P', CmdPage},
		},
	},
	{
		CmdPrefixFg, []commandExpansion{
			{'I', CmdFileGlobalInput},
			{'O', CmdFileGlobalOutput},
			{'B', CmdFileGlobalRewind},
			{'K', CmdFileGlobalKill},
			{'R', CmdFileRead},
			{'W', CmdFileWrite},
		},
	},
	{
		CmdPrefixS, []commandExpansion{
			{'A', CmdSpanAssign},
			{'C', CmdSpanCopy},
			{'D', CmdSpanDefine},
			{'T', CmdSpanTransfer},
			{'W', CmdSwapLine},
			{'L', CmdSplitLine},
			{'J', CmdSpanJump},
			{'I', CmdSpanIndex},
			{'R', CmdSpanCompile},
		},
	},
	{
		CmdPrefixU, []commandExpansion{
			{'C', CmdUserCommandIntroducer},
			{'K', CmdUserKey},
			{'P', CmdUserParent},
			{'S', CmdUserSubprocess},
			{'T', CmdUserTerminalCopy},
			{'U', CmdUserUndo},
		},
	},
	{
		CmdPrefixW, []commandExpansion{
			{'F', CmdWindowForward},
			{'B', CmdWindowBackward},
			{'M', CmdWindowMiddle},
			{'T', CmdWindowTop},
			{'E', CmdWindowEnd},
			{'N', CmdWindowNew},
			{'R', CmdWindowRight},
			{'L', CmdWindowLeft},
			{'H', CmdWindowSetHeight},
			{'S', CmdWindowScroll},
			{'U', CmdWindowUpdate},
		},
	},
	{
		CmdPrefixX, []commandExpansion{
			{'S', CmdExitSuccess},
			{'F', CmdExitFail},
			{'A', CmdExitAbort},
		},
	},
	{
		CmdPrefixY, []commandExpansion{
			{'F', CmdLineFill},
			{'J', CmdLineJustify},
			{'S', CmdLineSquash},
			{'C', CmdLineCentre},
			{'L', CmdLineLeft},
			{'R', CmdLineRight},
			{'A', CmdWordAdvance},
			{'D', CmdWordDelete},
		},
	},
	{
		CmdPrefixZ, []commandExpansion{
			{'U', CmdUp},
			{'D', CmdDown},
			{'R', CmdRight},
			{'L', CmdLeft},
			{'H', CmdHome},
			{'C', CmdReturn},
			{'T', CmdTab},
			{'B', CmdBacktab},
			{'Z', CmdRubout},
		},
	},
	{
		CmdPrefixTilde, []commandExpansion{
			{'V', CmdValidate},
			{'D', CmdDump},
		},
	},
}

// newExpansions lists the two-character command names of the current command
// set, grouped by prefix. The order of the groups must follow the order of
// the CmdPrefix* constants, since the expansion table is searched by range.
var newExpansions = []expansionGroup{
	{
		CmdPrefixA, []commandExpansion{
			{'C', CmdJump},
			{'L', CmdAdvance},
			{'O', CmdBridge},
			{'P', CmdAdvanceParagraph},
			{'S', CmdNoop},
			{'T', CmdNext},
			{'W', CmdWordAdvance},
		},
	},
	{
		CmdPrefixB, []commandExpansion{
			{'B', CmdNoop},
			{'C', CmdNoop},
			{'D', CmdNoop},
			{'I', CmdNoop},
			{'K', CmdNoop},
			{'M', CmdNoop},
			{'O', CmdNoop},
		},
	},
	{
		CmdPrefixC, []commandExpansion{
			{'C', CmdInsertChar},
			{'L', CmdInsertLine},
		},
	},
	{
		CmdPrefixD, []commandExpansion{
			{'C', CmdDeleteChar},
			{'L', CmdDeleteLine},
			{'P', CmdDeleteParagraph},
			{'S', CmdNoop},
			{'W', CmdWordDelete},
		},
	},
	{
		CmdPrefixE, []commandExpansion{
			{'D', CmdFrameEdit},
			{'K', CmdFrameKill},
			{'O', CmdPrefixEo},
			{'P', CmdFrameParameters},
			{'Q', CmdPrefixEq},
			{'R', CmdFrameReturn},
		},
	},
	{
		CmdPrefixEo, []commandExpansion{
			{'L', CmdEqualEol},
			{'F', CmdEqualEof},
			{'P', CmdEqualEop},
		},
	},
	{
		CmdPrefixEq, []commandExpansion{
			{'C', CmdEqualColumn},
			{'L', CmdNoop},
			{'M', CmdEqualMark},
			{'S', CmdEqualString},
		},
	},
	{
		CmdPrefixF, []commandExpansion{
			{'S', CmdFileSave},
			{'B', CmdFileRewind},
			{'E', CmdFileEdit},
			{'G', CmdPrefixFg},
			{'I', CmdFileInput},
			{'K', CmdFileKill},
			{'O', CmdFileOutput},
			{'P', CmdPage},
			{'S', CmdNoop},
			{'T', CmdFileTable},
			{'X', CmdFileExecute},
		},
	},
	{
		CmdPrefixFg, []commandExpansion{
			{'B', CmdFileGlobalRewind},
			{'I', CmdFileGlobalInput},
			{'K', CmdFileGlobalKill},
			{'O', CmdFileGlobalOutput},
			{'R', CmdFileRead},
			{'W', CmdFileWrite},
		},
	},
	{
		CmdPrefixK, []commandExpansion{
			{'B', CmdBacktab},
			{'C', CmdReturn},
			{'D', CmdDown},
			{'H', CmdHome},
			{'I', CmdInsertMode},
			{'L', CmdLeft},
			{'M', CmdUserKey},
			{'O', CmdOvertypeMode},
			{'R', CmdRight},
			{'T', CmdTab},
			{'U', CmdUp},
			{'X', CmdRubout},
		},
	},
	{
		CmdPrefixL, []commandExpansion{
			{'R', CmdNoop},
			{'S', CmdNoop},
		},
	},
	{
		CmdPrefixO, []commandExpansion{
			{'P', CmdUserParent},
			{'S', CmdUserSubprocess},
			{'X', CmdOpSysCommand},
		},
	},
	{
		CmdPrefixP, []commandExpansion{
			{'C', CmdPositionColumn},
			{'L', CmdPositionLine},
		},
	},
	{
		CmdPrefixS, []commandExpansion{
			{'A', CmdSpanAssign},
			{'C', CmdSpanCopy},
			{'D', CmdSpanDefine},
			{'E', CmdSpanExecuteNoRecompile},
			{'J', CmdSpanJump},
			{'M', CmdSpanTransfer},
			{'R', CmdSpanCompile},
			{'T', CmdSpanIndex},
			{'X', CmdSpanExecute},
		},
	},
	{
		CmdPrefixT, []commandExpansion{
			{'B', CmdSplitLine},
			{'C', CmdPrefixTc},
			{'F', CmdPrefixTf},
			{'I', CmdInsertText},
			{'N', CmdInsertInvisible},
			{'O', CmdOvertypeText},
			{'R', CmdNoop},
			{'S', CmdSwapLine},
			{'X', CmdExecuteString},
		},
	},
	{
		CmdPrefixTc, []commandExpansion{
			{'E', CmdCaseEdit},
			{'L', CmdCaseLow},
			{'U', CmdCaseUp},
		},
	},
	{
		CmdPrefixTf, []commandExpansion{
			{'C', CmdLineCentre},
			{'F', CmdLineFill},
			{'J', CmdLineJustify},
			{'L', CmdLineLeft},
			{'R', CmdLineRight},
			{'S', CmdLineSquash},
		},
	},
	{
		CmdPrefixU, []commandExpansion{
			{'C', CmdUserCommandIntroducer},
			{'T', CmdUserTerminalCopy},
			{'U', CmdUserUndo},
		},
	},
	{
		CmdPrefixW, []commandExpansion{
			{'B', CmdWindowBackward},
			{'C', CmdWindowMiddle},
			{'E', CmdWindowEnd},
			{'F', CmdWindowForward},
			{'H', CmdWindowSetHeight},
			{'L', CmdWindowLeft},
			{'M', CmdWindowScroll},
			{'N', CmdWindowNew},
			{'O', CmdNoop},
			{'R', CmdWindowRight},
			{'S', CmdNoop},
			{'T', CmdWindowTop},
			{'U', CmdWindowUpdate},
		},
	},
	{
		CmdPrefixX, []commandExpansion{
			{'A', CmdExitAbort},
			{'F', CmdExitFail},
			{'S', CmdExitSuccess},
		},
	},
	{
		CmdPrefixTilde, []commandExpansion{
			{'D', CmdDump},
			{'V', CmdValidate},
		},
	},
}

// loadExpansions fills in the two-character command names and the index of
// each prefix's first entry. Entry 0 is unused, and a sentinel entry marks
// the end, so that a prefix with no names has an empty range.
func (t *CommandTable) loadExpansions(groups []expansionGroup) {
	next := 1
	for _, g := range groups {
		t.ExpansionStart[g.Prefix] = next
		for _, e := range g.Expansions {
			t.Expansions[next] = e
			next++
		}
	}
	t.Expansions[next] = commandExpansion{'?', CmdNoSuch}

	// Prefixes with no names of their own, and the sentinel, start where the
	// following group does.
	last := next
	for cmd := CmdNoSuch; cmd >= CmdPrefixAst; cmd-- {
		if t.ExpansionStart[cmd] == 0 {
			t.ExpansionStart[cmd] = last
		} else {
			last = t.ExpansionStart[cmd]
		}
	}
}
