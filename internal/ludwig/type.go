// Type declarations used throughout the Ludwig code base.

package ludwig

import (
	"ludwig-go/internal/files"
	"ludwig-go/internal/pattern"
	"ludwig-go/internal/text"
)

// verifyResponse represents user's response to a verify prompt
type verifyResponse int

const (
	verifyReplyYes verifyResponse = iota
	verifyReplyNo
	verifyReplyAlways
	verifyReplyQuit
)

// Commands represents all available Ludwig commands
//
//go:generate go tool -modfile=../../tools/stringer/go.mod stringer -type=Commands -output=commands_string.go .
type Commands int

// isPrefix reports whether c is a prefix key, one that waits for a further
// key to complete the command.
func (c Commands) isPrefix() bool {
	return c >= CmdPrefixAst && c <= CmdPrefixTilde
}

// The command codes. Each names one Ludwig command or prefix key; the
// groupings below follow the command areas in the help file.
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
	CmdFrameStatus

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
	CmdFileSettings
	CmdFileTable
	CmdFileDirectory
	CmdFileGlobalInput
	CmdFileGlobalOutput
	CmdFileGlobalRewind
	CmdFileGlobalKill

	CmdUserTrimBlanks
	CmdUserCommandIntroducer
	CmdUserInsertTab
	CmdUserKey
	CmdUserMoveDot
	CmdUserParent
	CmdUserSubprocess
	CmdUserUndo
	CmdUserLearn
	CmdUserRecall
	CmdUserTerminalCopy

	CmdResizeWindow
	CmdMouse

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

// The leading-parameter kinds, the count or sign a user types before a
// command, such as 5 or + or the indefinite form.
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

// equalAction is a command attribute type used to control the behaviour of mark Equals
type equalAction int

const (
	eqNil equalAction = iota // leave mark alone
	eqDel                    // delete mark e.g. delete and kill
	eqOld                    // set mark to cursor posn. before cmd
)

// Prompt represents different prompt types
//
//go:generate go tool -modfile=../../tools/stringer/go.mod stringer -type=Prompt -output=prompt_string.go .
type Prompt int

// The prompt kinds, naming which prompt string a command shows when it asks
// for a trailing parameter.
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
	DirectoryPrompt
	PositionPrompt
	OptionsPrompt
)

// Data structures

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
	TabStops     tabStops
	tabStopsFrom chooser
	indentFrom   chooser
	// indentBeforeOption and indentBeforeOptionFrom are what Indent and
	// indentFrom were before -t or -T set them, while indentFrom is
	// chosenByOption.
	indentBeforeOption     text.Indentation
	indentBeforeOptionFrom chooser
	// InputFile and OutputFile are slots in FileState, 0 for no file.
	// inputFile and outputFile are the files in those slots, kept in step
	// by FileState.Attach and FileState.Detach.
	InputFile  int
	OutputFile int
	inputFile  *files.File
	outputFile *files.File
	// hadFile records that the frame has had an input or output file, even if
	// it has none now.
	hadFile       bool
	GetTpar       text.TPar
	GetPatternPtr *pattern.Table
	EqsTpar       text.TPar
	EqsPatternPtr *pattern.Table
	Rep1Tpar      text.TPar
	RepPatternPtr *pattern.Table
	Rep2Tpar      text.TPar
	VerifyTpar    text.TPar
	// settingsChanged records that FF has been used since the frame was
	// opened or saved, so that it can need saving with no edits to its text.
	settingsChanged bool
	Highlighter     *textMateEngine
	highlighted     highlightProgress
	// highlightedFile is the file Highlighter was chosen for.
	highlightedFile *files.File
	// listing is the directory that the frame lists, or nil.
	listing *directoryListing
	// tooLargeToHighlight records that the frame was left unhighlighted for
	// its size, until the user has been told.
	tooLargeToHighlight bool
}

// frameOf returns the editor frame that owns a text frame, which is how
// code holding a line reaches the rest of the frame.
func frameOf(tf *text.Frame) *Frame {
	if tf == nil {
		return nil
	}
	return tf.Owner.(*Frame)
}

// newFrame returns an empty frame with its text part attached.
func newFrame() *Frame {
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
	Code    *codeHeader
}
