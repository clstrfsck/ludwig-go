/**********************************************************************}
{                                                                      }
{            L      U   U   DDDD   W      W  IIIII   GGGG              }
{            L      U   U   D   D   W    W     I    G                  }
{            L      U   U   D   D   W ww W     I    G   GG             }
{            L      U   U   D   D    W  W      I    G    G             }
{            LLLLL   UUU    DDDD     W  W    IIIII   GGGG              }
{                                                                      }
{**********************************************************************/

// Type declarations used throughout the Ludwig code base.

package ludwig

import (
	"ludwig-go/internal/highlight"
	"ludwig-go/internal/pattern"
	"ludwig-go/internal/text"
)

// VerifyResponse represents user's response to a verify prompt
type VerifyResponse int

const (
	VerifyReplyYes VerifyResponse = iota
	VerifyReplyNo
	VerifyReplyAlways
	VerifyReplyQuit
)

// Commands represents all available Ludwig commands
//
//go:generate go tool -modfile=../../tools/stringer/go.mod stringer -type=Commands -output=commands_string.go .
type Commands int

// IsPrefix reports whether c is a prefix key, one that waits for a further
// key to complete the command.
func (c Commands) IsPrefix() bool {
	return c >= CmdPrefixAst && c <= CmdPrefixTilde
}

const (
	CmdNoop Commands = iota

	// Cursor movement
	CmdUp
	CmdDown
	CmdLeft
	CmdRight
	CmdHome
	CmdReturn
	CmdTab
	CmdBacktab

	CmdRubout
	CmdJump
	CmdAdvance
	CmdPositionColumn
	CmdPositionLine
	CmdOpSysCommand

	// Window control
	CmdWindowForward
	CmdWindowBackward
	CmdWindowLeft
	CmdWindowRight
	CmdWindowScroll
	CmdWindowTop
	CmdWindowEnd
	CmdWindowNew
	CmdWindowMiddle
	CmdWindowSetHeight
	CmdWindowUpdate

	// Search and comparison
	CmdGet
	CmdNext
	CmdBridge
	CmdReplace
	CmdEqualString
	CmdEqualColumn
	CmdEqualMark
	CmdEqualEol
	CmdEqualEop
	CmdEqualEof

	CmdOvertypeMode
	CmdInsertMode

	// Text insertion/deletion
	CmdOvertypeText
	CmdInsertText
	CmdTypeText
	CmdInsertLine
	CmdInsertChar
	CmdInsertInvisible
	CmdDeleteLine
	CmdDeleteChar

	// Text manipulation
	CmdSwapLine
	CmdSplitLine
	CmdDittoUp
	CmdDittoDown
	CmdCaseUp
	CmdCaseLow
	CmdCaseEdit
	CmdSetMarginLeft
	CmdSetMarginRight

	// Word processing
	CmdLineFill
	CmdLineJustify
	CmdLineSquash
	CmdLineCentre
	CmdLineLeft
	CmdLineRight
	CmdWordAdvance
	CmdWordDelete
	CmdAdvanceParagraph
	CmdDeleteParagraph

	// Span commands
	CmdSpanDefine
	CmdSpanTransfer
	CmdSpanCopy
	CmdSpanCompile
	CmdSpanJump
	CmdSpanIndex
	CmdSpanAssign

	// Block commands
	CmdBlockDefine
	CmdBlockTransfer
	CmdBlockCopy

	// Frame commands
	CmdFrameKill
	CmdFrameEdit
	CmdFrameReturn
	CmdSpanExecute
	CmdSpanExecuteNoRecompile
	CmdFrameParameters

	// File commands
	CmdFileInput
	CmdFileOutput
	CmdFileEdit
	CmdFileRead
	CmdFileWrite
	CmdFileClose
	CmdFileRewind
	CmdFileKill
	CmdFileExecute
	CmdFileSave
	CmdFileTable
	CmdFileGlobalInput
	CmdFileGlobalOutput
	CmdFileGlobalRewind
	CmdFileGlobalKill

	CmdUserCommandIntroducer
	CmdUserKey
	CmdUserParent
	CmdUserSubprocess
	CmdUserUndo
	CmdUserLearn
	CmdUserRecall

	CmdResizeWindow

	// Miscellaneous
	CmdHelp
	CmdVerify
	CmdCommand
	CmdMark
	CmdPage
	CmdQuit
	CmdDump
	CmdValidate
	CmdExecuteString
	CmdDoLastCommand

	CmdExtended

	CmdExitAbort
	CmdExitFail
	CmdExitSuccess

	// End of user commands

	// Dummy commands for pattern matcher
	CmdPatternDummyPattern
	CmdPatternDummyText

	// Compiler commands
	CmdPcJump
	CmdExitTo
	CmdFailTo
	CmdIterate

	// Prefix commands
	CmdPrefixAst
	CmdPrefixA
	CmdPrefixB
	CmdPrefixC
	CmdPrefixD
	CmdPrefixE
	CmdPrefixEo
	CmdPrefixEq
	CmdPrefixF
	CmdPrefixFg
	CmdPrefixI
	CmdPrefixK
	CmdPrefixL
	CmdPrefixO
	CmdPrefixP
	CmdPrefixS
	CmdPrefixT
	CmdPrefixTc
	CmdPrefixTf
	CmdPrefixU
	CmdPrefixW
	CmdPrefixX
	CmdPrefixY
	CmdPrefixZ
	CmdPrefixTilde

	CmdNoSuch
)

// LeadParam represents leading parameter types
//
//go:generate go tool -modfile=../../tools/stringer/go.mod stringer -type=LeadParam -output=leadparam_string.go .
type LeadParam int

const (
	LeadParamNone LeadParam = iota
	LeadParamPlus
	LeadParamMinus
	LeadParamPInt
	LeadParamNInt
	LeadParamPIndef
	LeadParamNIndef
	LeadParamMarker
)

// EqualAction is a command attribute type used to control the behaviour of mark Equals
type EqualAction int

const (
	EqNil EqualAction = iota // leave mark alone
	EqDel                    // delete mark e.g. delete and kill
	EqOld                    // set mark to cursor posn. before cmd
)

// Prompt represents different prompt types
//
//go:generate go tool -modfile=../../tools/stringer/go.mod stringer -type=Prompt -output=prompt_string.go .
type Prompt int

const (
	NoPrompt Prompt = iota
	CharPrompt
	GetPrompt
	EqualPrompt
	KeyPrompt
	CmdPrompt
	SpanPrompt
	TextPrompt
	FramePrompt
	FilePrompt
	ColumnPrompt
	MarkPrompt
	ParamPrompt
	TopicPrompt
	ReplacePrompt
	ByPrompt
	VerifyPrompt
	PatternPrompt
	PatternSetPrompt
)

// Data structures

// TabArray represents an array of tab stops
type TabArray [text.MaxStrLenP + 1]bool

// Frame represents a frame in the editor
type Frame struct {
	*text.Frame
	ScrHeight    int
	ScrDotLine   int
	Span         *Span
	ReturnFrame  *Frame
	InputCount   int
	MarginTop    int
	MarginBottom int
	TabStops     TabArray
	// InputFile and OutputFile are slots in FileState, 0 for no file.
	// inputFile and outputFile are the files in those slots, kept in step
	// by FileState.Attach and FileState.Detach.
	InputFile     int
	OutputFile    int
	inputFile     *File
	outputFile    *File
	GetTpar       text.TPar
	GetPatternPtr *pattern.Table
	EqsTpar       text.TPar
	EqsPatternPtr *pattern.Table
	Rep1Tpar      text.TPar
	RepPatternPtr *pattern.Table
	Rep2Tpar      text.TPar
	VerifyTpar    text.TPar
	Highlighter   *highlight.Highlighter
	DirtyLine     int
}

// frameOf returns the editor frame that owns a text frame, which is how
// code holding a line reaches the rest of the frame.
func frameOf(tf *text.Frame) *Frame {
	if tf == nil {
		return nil
	}
	return tf.Owner.(*Frame)
}

// NewFrame returns an empty frame with its text part attached.
func NewFrame() *Frame {
	f := &Frame{Frame: &text.Frame{}}
	f.Owner = f
	return f
}

// Span represents a span
type Span struct {
	FLink   *Span
	BLink   *Span
	Frame   *Frame
	MarkOne *text.Mark
	MarkTwo *text.Mark
	Name    string
	Code    *CodeHeader
}

// HelpRecord represents a help record
type HelpRecord struct {
	Key string
	Txt string
}
