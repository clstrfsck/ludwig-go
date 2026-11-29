package ludwig

// expansionGroup is the set of two-character command names that share one
// prefix.
type expansionGroup struct {
	Prefix     Commands
	Expansions []CommandExpansion
}

// oldExpansions lists the two-character command names of the pre-1987 command
// set, grouped by prefix. The order of the groups must follow the order of
// the CmdPrefix* constants, since the expansion table is searched by range.
var oldExpansions = []expansionGroup{
	{CmdPrefixAst, []CommandExpansion{{'U', CmdCaseUp}, {'L', CmdCaseLow}, {'E', CmdCaseEdit}}},
	{CmdPrefixB, []CommandExpansion{{'R', CmdBridge}}},
	{CmdPrefixE, []CommandExpansion{{'X', CmdSpanExecute}, {'D', CmdFrameEdit}, {'R', CmdFrameReturn}, {'N', CmdSpanExecuteNoRecompile}, {'Q', CmdPrefixEq}, {'O', CmdPrefixEo}, {'K', CmdFrameKill}, {'P', CmdFrameParameters}}},
	{CmdPrefixEo, []CommandExpansion{{'L', CmdEqualEol}, {'F', CmdEqualEof}, {'P', CmdEqualEop}}},
	{CmdPrefixEq, []CommandExpansion{{'S', CmdEqualString}, {'C', CmdEqualColumn}, {'M', CmdEqualMark}}},
	{CmdPrefixF, []CommandExpansion{{'S', CmdFileSave}, {'B', CmdFileRewind}, {'I', CmdFileInput}, {'E', CmdFileEdit}, {'O', CmdFileOutput}, {'G', CmdPrefixFg}, {'K', CmdFileKill}, {'X', CmdFileExecute}, {'T', CmdFileTable}, {'P', CmdPage}}},
	{CmdPrefixFg, []CommandExpansion{{'I', CmdFileGlobalInput}, {'O', CmdFileGlobalOutput}, {'B', CmdFileGlobalRewind}, {'K', CmdFileGlobalKill}, {'R', CmdFileRead}, {'W', CmdFileWrite}}},
	{CmdPrefixS, []CommandExpansion{{'A', CmdSpanAssign}, {'C', CmdSpanCopy}, {'D', CmdSpanDefine}, {'T', CmdSpanTransfer}, {'W', CmdSwapLine}, {'L', CmdSplitLine}, {'J', CmdSpanJump}, {'I', CmdSpanIndex}, {'R', CmdSpanCompile}}},
	{CmdPrefixU, []CommandExpansion{{'C', CmdUserCommandIntroducer}, {'K', CmdUserKey}, {'P', CmdUserParent}, {'S', CmdUserSubprocess}}},
	{CmdPrefixW, []CommandExpansion{{'F', CmdWindowForward}, {'B', CmdWindowBackward}, {'M', CmdWindowMiddle}, {'T', CmdWindowTop}, {'E', CmdWindowEnd}, {'N', CmdWindowNew}, {'R', CmdWindowRight}, {'L', CmdWindowLeft}, {'H', CmdWindowSetHeight}, {'S', CmdWindowScroll}, {'U', CmdWindowUpdate}}},
	{CmdPrefixX, []CommandExpansion{{'S', CmdExitSuccess}, {'F', CmdExitFail}, {'A', CmdExitAbort}}},
	{CmdPrefixY, []CommandExpansion{{'F', CmdLineFill}, {'J', CmdLineJustify}, {'S', CmdLineSquash}, {'C', CmdLineCentre}, {'L', CmdLineLeft}, {'R', CmdLineRight}, {'A', CmdWordAdvance}, {'D', CmdWordDelete}}},
	{CmdPrefixZ, []CommandExpansion{{'U', CmdUp}, {'D', CmdDown}, {'R', CmdRight}, {'L', CmdLeft}, {'H', CmdHome}, {'C', CmdReturn}, {'T', CmdTab}, {'B', CmdBacktab}, {'Z', CmdRubout}}},
	{CmdPrefixTilde, []CommandExpansion{{'V', CmdValidate}, {'D', CmdDump}}},
}

// newExpansions lists the two-character command names of the current command
// set, grouped by prefix. The order of the groups must follow the order of
// the CmdPrefix* constants, since the expansion table is searched by range.
var newExpansions = []expansionGroup{
	{CmdPrefixA, []CommandExpansion{{'C', CmdJump}, {'L', CmdAdvance}, {'O', CmdBridge}, {'P', CmdAdvanceParagraph}, {'S', CmdNoop}, {'T', CmdNext}, {'W', CmdWordAdvance}}},
	{CmdPrefixB, []CommandExpansion{{'B', CmdNoop}, {'C', CmdNoop}, {'D', CmdNoop}, {'I', CmdNoop}, {'K', CmdNoop}, {'M', CmdNoop}, {'O', CmdNoop}}},
	{CmdPrefixC, []CommandExpansion{{'C', CmdInsertChar}, {'L', CmdInsertLine}}},
	{CmdPrefixD, []CommandExpansion{{'C', CmdDeleteChar}, {'L', CmdDeleteLine}, {'P', CmdDeleteParagraph}, {'S', CmdNoop}, {'W', CmdWordDelete}}},
	{CmdPrefixE, []CommandExpansion{{'D', CmdFrameEdit}, {'K', CmdFrameKill}, {'O', CmdPrefixEo}, {'P', CmdFrameParameters}, {'Q', CmdPrefixEq}, {'R', CmdFrameReturn}}},
	{CmdPrefixEo, []CommandExpansion{{'L', CmdEqualEol}, {'F', CmdEqualEof}, {'P', CmdEqualEop}}},
	{CmdPrefixEq, []CommandExpansion{{'C', CmdEqualColumn}, {'L', CmdNoop}, {'M', CmdEqualMark}, {'S', CmdEqualString}}},
	{CmdPrefixF, []CommandExpansion{{'S', CmdFileSave}, {'B', CmdFileRewind}, {'E', CmdFileEdit}, {'G', CmdPrefixFg}, {'I', CmdFileInput}, {'K', CmdFileKill}, {'O', CmdFileOutput}, {'P', CmdPage}, {'S', CmdNoop}, {'T', CmdFileTable}, {'X', CmdFileExecute}}},
	{CmdPrefixFg, []CommandExpansion{{'B', CmdFileGlobalRewind}, {'I', CmdFileGlobalInput}, {'K', CmdFileGlobalKill}, {'O', CmdFileGlobalOutput}, {'R', CmdFileRead}, {'W', CmdFileWrite}}},
	{CmdPrefixK, []CommandExpansion{{'B', CmdBacktab}, {'C', CmdReturn}, {'D', CmdDown}, {'H', CmdHome}, {'I', CmdInsertMode}, {'L', CmdLeft}, {'M', CmdUserKey}, {'O', CmdOvertypeMode}, {'R', CmdRight}, {'T', CmdTab}, {'U', CmdUp}, {'X', CmdRubout}}},
	{CmdPrefixL, []CommandExpansion{{'R', CmdNoop}, {'S', CmdNoop}}},
	{CmdPrefixO, []CommandExpansion{{'P', CmdUserParent}, {'S', CmdUserSubprocess}, {'X', CmdOpSysCommand}}},
	{CmdPrefixP, []CommandExpansion{{'C', CmdPositionColumn}, {'L', CmdPositionLine}}},
	{CmdPrefixS, []CommandExpansion{{'A', CmdSpanAssign}, {'C', CmdSpanCopy}, {'D', CmdSpanDefine}, {'E', CmdSpanExecuteNoRecompile}, {'J', CmdSpanJump}, {'M', CmdSpanTransfer}, {'R', CmdSpanCompile}, {'T', CmdSpanIndex}, {'X', CmdSpanExecute}}},
	{CmdPrefixT, []CommandExpansion{{'B', CmdSplitLine}, {'C', CmdPrefixTc}, {'F', CmdPrefixTf}, {'I', CmdInsertText}, {'N', CmdInsertInvisible}, {'O', CmdOvertypeText}, {'R', CmdNoop}, {'S', CmdSwapLine}, {'X', CmdExecuteString}}},
	{CmdPrefixTc, []CommandExpansion{{'E', CmdCaseEdit}, {'L', CmdCaseLow}, {'U', CmdCaseUp}}},
	{CmdPrefixTf, []CommandExpansion{{'C', CmdLineCentre}, {'F', CmdLineFill}, {'J', CmdLineJustify}, {'L', CmdLineLeft}, {'R', CmdLineRight}, {'S', CmdLineSquash}}},
	{CmdPrefixU, []CommandExpansion{{'C', CmdUserCommandIntroducer}}},
	{CmdPrefixW, []CommandExpansion{{'B', CmdWindowBackward}, {'C', CmdWindowMiddle}, {'E', CmdWindowEnd}, {'F', CmdWindowForward}, {'H', CmdWindowSetHeight}, {'L', CmdWindowLeft}, {'M', CmdWindowScroll}, {'N', CmdWindowNew}, {'O', CmdNoop}, {'R', CmdWindowRight}, {'S', CmdNoop}, {'T', CmdWindowTop}, {'U', CmdWindowUpdate}}},
	{CmdPrefixX, []CommandExpansion{{'A', CmdExitAbort}, {'F', CmdExitFail}, {'S', CmdExitSuccess}}},
	{CmdPrefixTilde, []CommandExpansion{{'D', CmdDump}, {'V', CmdValidate}}},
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
	t.Expansions[next] = CommandExpansion{'?', CmdNoSuch}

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
