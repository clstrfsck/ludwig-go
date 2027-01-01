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
			{'E', CmdCaseEdit},
			{'L', CmdCaseLow},
			{'U', CmdCaseUp},
		},
	},
	{
		CmdPrefixB, []commandExpansion{
			{'R', CmdBridge},
		},
	},
	{
		CmdPrefixE, []commandExpansion{
			{'D', CmdFrameEdit},
			{'K', CmdFrameKill},
			{'N', CmdSpanExecuteNoRecompile},
			{'O', CmdPrefixEo},
			{'P', CmdFrameParameters},
			{'Q', CmdPrefixEq},
			{'R', CmdFrameReturn},
			{'S', CmdFrameStatus},
			{'X', CmdSpanExecute},
		},
	},
	{
		CmdPrefixEo, []commandExpansion{
			{'F', CmdEqualEof},
			{'L', CmdEqualEol},
			{'P', CmdEqualEop},
		},
	},
	{
		CmdPrefixEq, []commandExpansion{
			{'C', CmdEqualColumn},
			{'M', CmdEqualMark},
			{'S', CmdEqualString},
		},
	},
	{
		CmdPrefixF, []commandExpansion{
			{'B', CmdFileRewind},
			{'D', CmdFileDirectory},
			{'E', CmdFileEdit},
			{'F', CmdFileSettings},
			{'G', CmdPrefixFg},
			{'I', CmdFileInput},
			{'K', CmdFileKill},
			{'O', CmdFileOutput},
			{'P', CmdPage},
			{'S', CmdFileSave},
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
		CmdPrefixS, []commandExpansion{
			{'A', CmdSpanAssign},
			{'C', CmdSpanCopy},
			{'D', CmdSpanDefine},
			{'I', CmdSpanIndex},
			{'J', CmdSpanJump},
			{'L', CmdSplitLine},
			{'R', CmdSpanCompile},
			{'T', CmdSpanTransfer},
			{'W', CmdSwapLine},
		},
	},
	{
		CmdPrefixU, []commandExpansion{
			{'B', CmdUserTrimBlanks},
			{'C', CmdUserCommandIntroducer},
			{'I', CmdUserInsertTab},
			{'K', CmdUserKey},
			{'L', CmdUserLearn},
			{'M', CmdUserMoveDot},
			{'P', CmdUserParent},
			{'S', CmdUserSubprocess},
			{'T', CmdUserTerminalCopy},
			{'U', CmdUserUndo},
		},
	},
	{
		CmdPrefixW, []commandExpansion{
			{'B', CmdWindowBackward},
			{'E', CmdWindowEnd},
			{'F', CmdWindowForward},
			{'H', CmdWindowSetHeight},
			{'L', CmdWindowLeft},
			{'M', CmdWindowMiddle},
			{'N', CmdWindowNew},
			{'R', CmdWindowRight},
			{'S', CmdWindowScroll},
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
		CmdPrefixY, []commandExpansion{
			{'A', CmdWordAdvance},
			{'C', CmdLineCentre},
			{'D', CmdWordDelete},
			{'F', CmdLineFill},
			{'J', CmdLineJustify},
			{'L', CmdLineLeft},
			{'R', CmdLineRight},
			{'S', CmdLineSquash},
		},
	},
	{
		CmdPrefixZ, []commandExpansion{
			{'B', CmdBacktab},
			{'C', CmdReturn},
			{'D', CmdDown},
			{'H', CmdHome},
			{'L', CmdLeft},
			{'R', CmdRight},
			{'T', CmdTab},
			{'U', CmdUp},
			{'Z', CmdRubout},
		},
	},
	{
		CmdPrefixTilde, []commandExpansion{
			{'D', CmdDump},
			{'V', CmdValidate},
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
			{'S', CmdFrameStatus},
		},
	},
	{
		CmdPrefixEo, []commandExpansion{
			{'F', CmdEqualEof},
			{'L', CmdEqualEol},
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
			{'B', CmdFileRewind},
			{'D', CmdFileDirectory},
			{'E', CmdFileEdit},
			{'F', CmdFileSettings},
			{'G', CmdPrefixFg},
			{'I', CmdFileInput},
			{'K', CmdFileKill},
			{'O', CmdFileOutput},
			{'P', CmdPage},
			{'S', CmdFileSave},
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
			{'B', CmdUserTrimBlanks},
			{'C', CmdUserCommandIntroducer},
			{'I', CmdUserInsertTab},
			{'L', CmdUserLearn},
			{'M', CmdUserMoveDot},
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
	clear(t.ExpansionStart[:])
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
