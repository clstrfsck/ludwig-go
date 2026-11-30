/**********************************************************************}
{                                                                      }
{            L      U   U   DDDD   W      W  IIIII   GGGG              }
{            L      U   U   D   D   W    W     I    G                  }
{            L      U   U   D   D   W ww W     I    G   GG             }
{            L      U   U   D   D    W  W      I    G    G             }
{            LLLLL   UUU    DDDD     W  W    IIIII   GGGG              }
{                                                                      }
{**********************************************************************/

// Name:         VALUE
//
// Description:  Initialization of global variables.

package ludwig

import (
	"bufio"
	"ludwig-go/internal/files"
	"ludwig-go/internal/terminal"
	"os"
)

// setupInitialValues initializes all global variables to their default values
func setupInitialValues() {
	LudwigAborted = false
	ExitAbort = false
	Hangup = false
	EditMode = ModeInsert
	PreviousMode = ModeInsert

	Spans.Clear()
	terminal.LudwigMode = terminal.LudwigBatch
	CommandIntroducer = '\\'
	files.Stdin = bufio.NewReader(os.Stdin)
	Screen = ScreenState{MsgRow: MaxInt}
	VduFreeFlag = false
	ExecLevel = 0

	// Screen mode overrides the size and right margin with the terminal's.
	Screen.Defaults = FrameDefaults{
		ScrHeight:   1,
		ScrWidth:    132,
		MarginLeft:  1,
		MarginRight: 132,
	}
	Screen.Defaults.SetRegularTabStops(8)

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

	FileData.OldCmds = true
	FileData.Highlighting = false
	FileData.Entab = false
	FileData.Space = 500000
	FileData.Initial = ""
	FileData.Purge = false
	FileData.Versions = 1
	FileData.TabWidth = 8
}

// ValueInitializations performs all value initializations
func ValueInitializations() {
	setupInitialValues()
	loadCommandSpecs()
}
