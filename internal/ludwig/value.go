// Initialization of global variables.

package ludwig

import (
	"bufio"
	"ludwig-go/internal/files"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
	"os"
)

// setupInitialValues initializes all global variables to their default values
func setupInitialValues() {
	LudwigAborted = false
	ExitAbort = false
	Hangup = false
	editMode = modeInsert
	previousMode = modeInsert

	spans.clear()
	terminal.LudwigMode = terminal.LudwigBatch
	CommandIntroducer = '\\'
	files.Stdin = bufio.NewReader(os.Stdin)
	Screen = ScreenState{MsgRow: maxInt}
	vduFreeFlag = false
	execLevel = 0

	// Screen mode overrides the size and right margin with the terminal's.
	Defaults = FrameDefaults{
		ScrHeight:   1,
		ScrWidth:    132,
		MarginLeft:  1,
		MarginRight: 132,
	}
	Defaults.SetRegularTabStops(text.DefaultTabWidth)

	// Initialize default prompts
	CmdTable.Prompts[NoPrompt] = "        "
	CmdTable.Prompts[CharPrompt] = "Charset:"
	CmdTable.Prompts[GetPrompt] = "Get    :"
	CmdTable.Prompts[EqualPrompt] = "Equal  :"
	CmdTable.Prompts[KeyPrompt] = "Key    :"
	CmdTable.Prompts[CmdPrompt] = "Command:"
	CmdTable.Prompts[SpanPrompt] = "Span   :"
	CmdTable.Prompts[TextPrompt] = "Text   :"
	CmdTable.Prompts[FramePrompt] = "Frame  :"
	CmdTable.Prompts[FilePrompt] = "File   :"
	CmdTable.Prompts[ColumnPrompt] = "Column :"
	CmdTable.Prompts[MarkPrompt] = "Mark   :"
	CmdTable.Prompts[ParamPrompt] = "Param  :"
	CmdTable.Prompts[TopicPrompt] = "Topic  :"
	CmdTable.Prompts[ReplacePrompt] = "Replace:"
	CmdTable.Prompts[ByPrompt] = "By     :"
	CmdTable.Prompts[VerifyPrompt] = "Verify ?"
	CmdTable.Prompts[PatternPrompt] = "Pattern:"
	CmdTable.Prompts[PatternSetPrompt] = "Pat Set:"
	CmdTable.Prompts[DirectoryPrompt] = "Dir    :"
	CmdTable.Prompts[PositionPrompt] = "Pos    :"
	CmdTable.Prompts[OptionsPrompt] = "Options:"

	FileData.OldCmds = true
	FileData.Highlighting = true
	FileData.Mouse = true
	FileData.Entab = files.EntabAuto
	FileData.Space = defaultSpace
	FileData.Initial = ""
	FileData.Purge = false
	FileData.Versions = 1
	FileData.Theme = os.Getenv("LUD_COLORSCHEME")
}

// ValueInitializations performs all value initializations
func ValueInitializations() {
	setupInitialValues()
	loadCommandSpecs()
}
