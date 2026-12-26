package ludwig

import "ludwig-go/internal/text"

// LoadKeysAndNames fills in the key bindings and the two-character command
// names. oldVersion selects the pre-1987 command set.
func (t *CommandTable) LoadKeysAndNames(oldVersion bool) {
	for i := 0; i <= text.MaxBindableChar; i++ {
		t.Keys[i].Command = CmdNoop
		t.Keys[i].Rep = LeadParamNone
	}

	t.Keys[2].Command = CmdWindowBackward
	t.Keys[4].Command = CmdDeleteChar
	t.Keys[5].Command = CmdWindowEnd
	t.Keys[6].Command = CmdWindowForward
	t.Keys[7].Command = CmdDoLastCommand
	t.Keys[9].Command = CmdTab
	t.Keys[10].Command = CmdDown
	t.Keys[11].Command = CmdDeleteLine
	t.Keys[12].Command = CmdInsertLine
	t.Keys[13].Command = CmdReturn
	t.Keys[14].Command = CmdWindowNew
	t.Keys[16].Command = CmdUserCommandIntroducer
	t.Keys[18].Command = CmdRight
	t.Keys[20].Command = CmdWindowTop
	t.Keys[21].Command = CmdUp
	t.Keys[23].Command = CmdWordAdvance
	t.Keys[25].Command = CmdUserUndo
	t.Keys[25].Rep = LeadParamMinus
	t.Keys[26].Command = CmdUserParent
	t.Keys[30].Command = CmdInsertChar
	t.Keys[31].Command = CmdUserUndo
	t.Keys['"'].Command = CmdDittoUp
	t.Keys['\''].Command = CmdDittoDown
	t.Keys['B'].Command = CmdPrefixB
	t.Keys['E'].Command = CmdPrefixE
	t.Keys['F'].Command = CmdPrefixF
	t.Keys['G'].Command = CmdGet
	t.Keys['H'].Command = CmdHelp
	t.Keys['M'].Command = CmdMark
	t.Keys['Q'].Command = CmdQuit
	t.Keys['R'].Command = CmdReplace
	t.Keys['S'].Command = CmdPrefixS
	t.Keys['U'].Command = CmdPrefixU
	t.Keys['V'].Command = CmdVerify
	t.Keys['W'].Command = CmdPrefixW
	t.Keys['X'].Command = CmdPrefixX
	t.Keys['\\'].Command = CmdCommand
	t.Keys['{'].Command = CmdSetMarginLeft
	t.Keys['}'].Command = CmdSetMarginRight
	t.Keys['~'].Command = CmdPrefixTilde
	t.Keys[127].Command = CmdRubout

	if oldVersion {
		t.Keys[8].Command = CmdRubout
		t.Keys['*'].Command = CmdPrefixAst
		t.Keys['?'].Command = CmdInsertInvisible
		t.Keys['A'].Command = CmdAdvance
		t.Keys['C'].Command = CmdInsertChar
		t.Keys['D'].Command = CmdDeleteChar
		t.Keys['I'].Command = CmdInsertText
		t.Keys['J'].Command = CmdJump
		t.Keys['K'].Command = CmdDeleteLine
		t.Keys['L'].Command = CmdInsertLine
		t.Keys['N'].Command = CmdNext
		t.Keys['O'].Command = CmdOvertypeText
		t.Keys['Y'].Command = CmdPrefixY
		t.Keys['Z'].Command = CmdPrefixZ
		t.Keys['^'].Command = CmdExecuteString

		t.loadExpansions(oldExpansions)
	} else {
		t.Keys[8].Command = CmdLeft
		t.Keys['A'].Command = CmdPrefixA
		t.Keys['C'].Command = CmdPrefixC
		t.Keys['D'].Command = CmdPrefixD
		t.Keys['K'].Command = CmdPrefixK
		t.Keys['L'].Command = CmdPrefixL
		t.Keys['O'].Command = CmdPrefixO
		t.Keys['P'].Command = CmdPrefixP
		t.Keys['T'].Command = CmdPrefixT

		t.loadExpansions(newExpansions)
	}
}
