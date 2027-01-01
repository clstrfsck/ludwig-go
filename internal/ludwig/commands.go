// What each command accepts and the function that runs it.

package ludwig

// commandSpec defines one command: the leading parameters it accepts, what
// it does to the Equals mark when it succeeds, its trailing parameters, and
// the handler Execute calls. Commands that the interpreter carries out
// itself, such as XA and VERIFY, have no handler. noTparsWithMinus marks a
// command that takes no trailing parameters when its leading parameter is
// "-", as -FO closes the output file rather than naming one. edits says when
// the command changes the text of the frame it is run in, or gives the frame
// a file, and is nil if it never does.
type commandSpec struct {
	lead             []LeadParam
	equals           equalAction
	tpars            []tparSpec
	noTparsWithMinus bool
	edits            editsWhen
	run              func(*execState)
}

// tparSpec describes one trailing parameter: the prompt used when it is
// asked for, what it names, if anything, whether the reply has its trailing
// spaces removed, and whether it may span several lines.
type tparSpec struct {
	prompt    Prompt
	names     nameKind
	trim      bool
	multiLine bool
}

// allLeadParams is every leading parameter, for commands that accept any.
var allLeadParams = []LeadParam{
	LeadParamNone,
	LeadParamPlus,
	LeadParamMinus,
	LeadParamPInt,
	LeadParamNInt,
	LeadParamPIndef,
	LeadParamNIndef,
	LeadParamMarker,
}

// The leading parameter sets most commands accept.
var (
	noLead       = []LeadParam{LeadParamNone}                                                                                                // no leading parameter
	forwardCount = []LeadParam{LeadParamNone, LeadParamPlus, LeadParamPInt}                                                                  // a count forwards
	forwardOrAll = []LeadParam{LeadParamNone, LeadParamPlus, LeadParamPInt, LeadParamPIndef}                                                 // a count forwards, or > for as far as possible
	plusOrMinus  = []LeadParam{LeadParamNone, LeadParamPlus, LeadParamMinus}                                                                 // + or - only, with no count
	signedCount  = []LeadParam{LeadParamNone, LeadParamPlus, LeadParamMinus, LeadParamPInt, LeadParamNInt}                                   // a count in either direction
	signedOrAll  = []LeadParam{LeadParamNone, LeadParamPlus, LeadParamMinus, LeadParamPInt, LeadParamNInt, LeadParamPIndef, LeadParamNIndef} // a count in either direction, or > or < for as far as possible
	signedOrEnd  = []LeadParam{LeadParamNone, LeadParamPlus, LeadParamMinus, LeadParamPIndef, LeadParamNIndef}                               // + or -, or > or <, with no count
)

// commands is the definition of every command.
var commands = map[Commands]commandSpec{
	CmdNoop:                   {lead: allLeadParams, run: execNoop},
	CmdUp:                     {lead: forwardOrAll, run: execArrowCommand},
	CmdDown:                   {lead: forwardOrAll, run: execArrowCommand},
	CmdRight:                  {lead: forwardOrAll, run: execArrowCommand},
	CmdLeft:                   {lead: forwardOrAll, run: execArrowCommand},
	CmdHome:                   {lead: noLead, run: execArrowCommand},
	CmdReturn:                 {lead: forwardCount, edits: returnEdits, run: execArrowCommand},
	CmdTab:                    {lead: forwardCount, run: execArrowCommand},
	CmdBacktab:                {lead: forwardCount, run: execArrowCommand},
	CmdRubout:                 {lead: forwardOrAll, edits: always, run: execRubout},
	CmdJump:                   {lead: allLeadParams, equals: eqOld, run: execJump},
	CmdAdvance:                {lead: allLeadParams, run: execAdvance},
	CmdPositionColumn:         {lead: forwardCount, equals: eqOld, run: execPositionColumn},
	CmdPositionLine:           {lead: forwardCount, run: execPositionLine},
	CmdOpSysCommand:           {lead: noLead, tpars: []tparSpec{{prompt: CmdPrompt}}, edits: always, run: execOpSysCommand},
	CmdWindowForward:          {lead: forwardCount, equals: eqOld, run: execWindowCommand},
	CmdWindowBackward:         {lead: forwardCount, equals: eqOld, run: execWindowCommand},
	CmdWindowRight:            {lead: forwardCount, equals: eqOld, run: execWindowCommand},
	CmdWindowLeft:             {lead: forwardCount, equals: eqOld, run: execWindowCommand},
	CmdWindowScroll:           {lead: signedOrAll, equals: eqOld, run: execWindowCommand},
	CmdWindowTop:              {lead: noLead, equals: eqOld, run: execWindowCommand},
	CmdWindowEnd:              {lead: noLead, equals: eqOld, run: execWindowCommand},
	CmdWindowNew:              {lead: noLead, run: execWindowCommand},
	CmdWindowMiddle:           {lead: noLead, run: execWindowCommand},
	CmdWindowSetHeight:        {lead: forwardCount, run: execWindowCommand},
	CmdWindowUpdate:           {lead: noLead, run: execWindowCommand},
	CmdGet:                    {lead: signedCount, tpars: []tparSpec{{prompt: GetPrompt}}, run: execGet},
	CmdNext:                   {lead: signedCount, tpars: []tparSpec{{prompt: CharPrompt}}, run: execNextBridge},
	CmdBridge:                 {lead: plusOrMinus, tpars: []tparSpec{{prompt: CharPrompt}}, run: execNextBridge},
	CmdReplace:                {lead: signedOrAll, tpars: []tparSpec{{prompt: ReplacePrompt}, {prompt: ByPrompt, multiLine: true}}, edits: always, run: execReplace},
	CmdEqualString:            {lead: signedOrEnd, tpars: []tparSpec{{prompt: EqualPrompt}}, run: execEqualString},
	CmdEqualColumn:            {lead: signedOrEnd, tpars: []tparSpec{{prompt: ColumnPrompt, trim: true}}, run: execEqualColumn},
	CmdEqualMark:              {lead: signedOrEnd, tpars: []tparSpec{{prompt: MarkPrompt, trim: true}}, run: execEqualMark},
	CmdEqualEol:               {lead: signedOrEnd, run: execEqualEol},
	CmdEqualEop:               {lead: plusOrMinus, run: execEqualEopEof},
	CmdEqualEof:               {lead: plusOrMinus, run: execEqualEopEof},
	CmdOvertypeMode:           {lead: noLead, equals: eqOld, run: execOvertypeMode},
	CmdInsertMode:             {lead: noLead, equals: eqOld, run: execInsertMode},
	CmdOvertypeText:           {lead: forwardCount, equals: eqOld, tpars: []tparSpec{{prompt: TextPrompt}}, edits: textEdits, run: execOvertypeText},
	CmdInsertText:             {lead: forwardCount, equals: eqOld, tpars: []tparSpec{{prompt: TextPrompt, multiLine: true}}, edits: textEdits, run: execInsertText},
	CmdTypeText:               {lead: forwardCount, equals: eqOld, tpars: []tparSpec{{prompt: TextPrompt, multiLine: true}}, edits: always},
	CmdInsertLine:             {lead: signedCount, edits: always, run: execInsertLine},
	CmdInsertChar:             {lead: signedCount, edits: always, run: execInsertChar},
	CmdInsertInvisible:        {lead: forwardOrAll, equals: eqOld, edits: always, run: execInsertInvisible},
	CmdDeleteLine:             {lead: allLeadParams, equals: eqDel, edits: always, run: execDeleteLine},
	CmdDeleteChar:             {lead: allLeadParams, edits: always, run: execDeleteChar},
	CmdSwapLine:               {lead: allLeadParams, equals: eqDel, edits: always, run: execSwapLine},
	CmdSplitLine:              {lead: noLead, edits: always, run: execSplitLine},
	CmdDittoUp:                {lead: signedOrAll, edits: always, run: execCaseDittoCommand},
	CmdDittoDown:              {lead: signedOrAll, edits: always, run: execCaseDittoCommand},
	CmdCaseUp:                 {lead: allLeadParams, edits: always, run: execCaseDittoCommand},
	CmdCaseLow:                {lead: allLeadParams, edits: always, run: execCaseDittoCommand},
	CmdCaseEdit:               {lead: allLeadParams, edits: always, run: execCaseDittoCommand},
	CmdSetMarginLeft:          {lead: plusOrMinus, run: execSetMarginLeft},
	CmdSetMarginRight:         {lead: plusOrMinus, run: execSetMarginRight},
	CmdLineFill:               {lead: forwardOrAll, equals: eqOld, edits: always, run: execLineFill},
	CmdLineJustify:            {lead: forwardOrAll, equals: eqOld, edits: always, run: execLineJustify},
	CmdLineSquash:             {lead: forwardOrAll, equals: eqOld, edits: always, run: execLineSquash},
	CmdLineCentre:             {lead: forwardOrAll, equals: eqOld, edits: always, run: execLineCentre},
	CmdLineLeft:               {lead: forwardOrAll, equals: eqOld, edits: always, run: execLineLeft},
	CmdLineRight:              {lead: forwardOrAll, equals: eqOld, edits: always, run: execLineRight},
	CmdWordAdvance:            {lead: allLeadParams, equals: eqOld, run: execWordAdvance},
	CmdWordDelete:             {lead: allLeadParams, edits: always, run: execWordDelete},
	CmdAdvanceParagraph:       {lead: allLeadParams, equals: eqOld, run: execAdvanceParagraph},
	CmdDeleteParagraph:        {lead: allLeadParams, edits: always, run: execDeleteParagraph},
	CmdSpanDefine:             {lead: []LeadParam{LeadParamNone, LeadParamPlus, LeadParamMinus, LeadParamPInt, LeadParamMarker}, tpars: []tparSpec{{prompt: SpanPrompt, names: spanToDefine, trim: true}}, run: execSpanCommand},
	CmdSpanTransfer:           {lead: noLead, tpars: []tparSpec{{prompt: SpanPrompt, names: spanToUse, trim: true}}, edits: always, run: execSpanCommand},
	CmdSpanCopy:               {lead: forwardCount, tpars: []tparSpec{{prompt: SpanPrompt, names: spanToUse, trim: true}}, edits: always, run: execSpanCommand},
	CmdSpanCompile:            {lead: noLead, tpars: []tparSpec{{prompt: SpanPrompt, names: spanToUse, trim: true}}, run: execSpanCommand},
	CmdSpanJump:               {lead: plusOrMinus, tpars: []tparSpec{{prompt: SpanPrompt, names: spanToUse, trim: true}}, run: execSpanCommand},
	CmdSpanIndex:              {lead: noLead, run: execSpanIndex},
	CmdSpanAssign:             {lead: []LeadParam{LeadParamNone, LeadParamPlus, LeadParamMinus, LeadParamPInt, LeadParamNInt, LeadParamPIndef}, tpars: []tparSpec{{prompt: SpanPrompt, names: spanToSet, trim: true}, {prompt: TextPrompt, multiLine: true}}, run: execSpanAssign},
	CmdBlockDefine:            {lead: []LeadParam{LeadParamNone, LeadParamPlus, LeadParamMinus, LeadParamPInt, LeadParamMarker}, tpars: []tparSpec{{prompt: NoPrompt}}, run: execBlockCommand},
	CmdBlockTransfer:          {lead: noLead, tpars: []tparSpec{{prompt: NoPrompt}}, run: execBlockCommand},
	CmdBlockCopy:              {lead: forwardCount, tpars: []tparSpec{{prompt: NoPrompt}}, run: execBlockCommand},
	CmdFrameKill:              {lead: noLead, tpars: []tparSpec{{prompt: FramePrompt, names: frameToKill, trim: true}}, run: execFrameKill},
	CmdFrameEdit:              {lead: noLead, tpars: []tparSpec{{prompt: FramePrompt, names: frameToEdit, trim: true}}, run: execFrameEdit},
	CmdFrameReturn:            {lead: forwardCount, run: execFrameReturn},
	CmdSpanExecute:            {lead: forwardOrAll, tpars: []tparSpec{{prompt: SpanPrompt, names: spanToUse, trim: true}}, run: execSpanCommand},
	CmdSpanExecuteNoRecompile: {lead: forwardOrAll, tpars: []tparSpec{{prompt: SpanPrompt, names: spanToUse, trim: true}}, run: execSpanCommand},
	CmdFrameParameters:        {lead: noLead, tpars: []tparSpec{{prompt: ParamPrompt, names: parametersToSet, trim: true}}, run: execFrameParameters},
	CmdFrameStatus:            {lead: noLead, run: execFrameStatus},
	CmdFileInput:              {lead: plusOrMinus, tpars: []tparSpec{{prompt: FilePrompt, names: fileToEdit}}, noTparsWithMinus: true, edits: unlessMinus, run: execFileCommand},
	CmdFileOutput:             {lead: plusOrMinus, tpars: []tparSpec{{prompt: FilePrompt, names: fileToWrite}}, noTparsWithMinus: true, edits: unlessMinus, run: execFileCommand},
	CmdFileEdit:               {lead: plusOrMinus, tpars: []tparSpec{{prompt: FilePrompt, names: fileToEdit}}, edits: unlessMinus, run: execFileCommand},
	CmdFileRead:               {lead: forwardOrAll, edits: always, run: execFileCommand},
	CmdFileWrite:              {lead: allLeadParams, run: execFileCommand},
	CmdFileClose:              {lead: noLead},
	CmdFileRewind:             {lead: noLead, edits: always, run: execFileCommand},
	CmdFileKill:               {lead: noLead, run: execFileCommand},
	CmdFileExecute:            {lead: forwardOrAll, tpars: []tparSpec{{prompt: FilePrompt, names: fileToRead}}, run: execFileExecute},
	CmdFileSave:               {lead: noLead, run: execFileCommand},
	CmdFileSettings:           {lead: noLead, tpars: []tparSpec{{prompt: OptionsPrompt, names: fileSettingsToMake}}, run: execFileSettings},
	CmdFileTable:              {lead: noLead, run: execFileTable},
	CmdFileDirectory:          {lead: noLead, tpars: []tparSpec{{prompt: DirectoryPrompt, names: directory}}, run: execFileDirectory},
	CmdFileGlobalInput:        {lead: plusOrMinus, tpars: []tparSpec{{prompt: FilePrompt, names: fileToRead}}, noTparsWithMinus: true, run: execFileCommand},
	CmdFileGlobalOutput:       {lead: plusOrMinus, tpars: []tparSpec{{prompt: FilePrompt, names: fileToWrite}}, noTparsWithMinus: true, run: execFileCommand},
	CmdFileGlobalRewind:       {lead: noLead, run: execFileCommand},
	CmdFileGlobalKill:         {lead: noLead, run: execFileCommand},
	CmdUserCommandIntroducer:  {lead: noLead, equals: eqOld, edits: always, run: execUserCommandIntroducer},
	CmdUserTrimBlanks:         {lead: allLeadParams, equals: eqOld, edits: always, run: execUserTrimBlanks},
	CmdUserInsertTab:          {lead: forwardCount, equals: eqOld, edits: always, run: execUserInsertTab},
	CmdUserKey:                {lead: noLead, tpars: []tparSpec{{prompt: KeyPrompt, names: keyToBind, trim: true}, {prompt: CmdPrompt, multiLine: true}}, run: execUserKey},
	CmdUserLearn:              {lead: []LeadParam{LeadParamNone, LeadParamMinus}, tpars: []tparSpec{{prompt: FramePrompt, names: frameToMake, trim: true}}, noTparsWithMinus: true, run: execUserLearn},
	CmdUserMoveDot:            {lead: noLead, tpars: []tparSpec{{prompt: PositionPrompt}}, run: execUserMoveDot},
	CmdUserParent:             {lead: noLead, run: execUserParent},
	CmdUserSubprocess:         {lead: noLead, run: execUserSubprocess},
	CmdUserUndo:               {lead: signedOrAll, edits: always, run: execUserUndo},
	CmdUserTerminalCopy:       {lead: allLeadParams, run: execUserTerminalCopy},
	CmdHelp:                   {lead: noLead, tpars: []tparSpec{{prompt: TopicPrompt, names: helpTopic, trim: true}}, run: execHelp},
	CmdVerify:                 {lead: noLead, tpars: []tparSpec{{prompt: VerifyPrompt, trim: true}}},
	CmdCommand:                {lead: plusOrMinus, edits: commandModeEdits, run: execCommand},
	CmdMark:                   {lead: signedCount, run: execMark},
	CmdPage:                   {lead: noLead, edits: always, run: execPage},
	CmdQuit:                   {lead: noLead, run: execQuit},
	CmdDump:                   {lead: noLead, run: execDump},
	CmdValidate:               {lead: noLead, run: execValidate},
	CmdExecuteString:          {lead: forwardOrAll, tpars: []tparSpec{{prompt: CmdPrompt, multiLine: true}}, run: execStringCommand},
	CmdDoLastCommand:          {lead: forwardOrAll, run: execStringCommand},
	CmdExtended:               {lead: forwardOrAll},
	CmdExitAbort:              {lead: noLead},
	CmdExitFail:               {lead: forwardOrAll},
	CmdExitSuccess:            {lead: forwardOrAll},
	CmdPatternDummyPattern:    {lead: []LeadParam{}, tpars: []tparSpec{{prompt: PatternPrompt}}},
	CmdPatternDummyText:       {lead: []LeadParam{}, tpars: []tparSpec{{prompt: TextPrompt}}},
	CmdResizeWindow:           {lead: noLead, run: execResizeWindow},
	CmdMouse:                  {lead: noLead, run: execMouse},
}

// loadCommandSpecs fills in the command attributes from commands. The
// handler table is filled in at package initialization, since it never
// changes.
func loadCommandSpecs() {
	for cmd, spec := range commands {
		attr := &CmdTable.Attributes[cmd]
		attr.LpAllowed = 0
		for _, lp := range spec.lead {
			attr.LpAllowed |= 1 << uint(lp)
		}
		attr.EqAction = spec.equals
		attr.TpCount = len(spec.tpars)
		if spec.noTparsWithMinus {
			attr.TpCount = -attr.TpCount
		}
		for i, tp := range spec.tpars {
			attr.TparInfo[i+1] = tParAttribute{
				PromptName: tp.prompt,
				Names:      tp.names,
				TrimReply:  tp.trim,
				MlAllowed:  tp.multiLine,
			}
		}
	}
}
