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
	"bufio"
	"ludwig-go/internal/highlight"
	"os"
)

// VerifyResponse represents user's response to a verify prompt
type VerifyResponse int

const (
	VerifyReplyYes VerifyResponse = iota
	VerifyReplyNo
	VerifyReplyAlways
	VerifyReplyQuit
)

// ParseKind represents different parsing contexts
type ParseKind int

const (
	ParseCommand ParseKind = iota
	ParseInput
	ParseOutput
	ParseEdit
	ParseStdin
	ParseExecute
)

// FrameOptionsElts represents frame option flags
type FrameOptionsElts int

const (
	OptAutoIndent FrameOptionsElts = iota
	OptAutoWrap
	OptNewLine
	OptSpecialFrame // OOPS,COMMAND,HEAP
)

// FrameOptions is a set of frame options (bitset)
type FrameOptions uint32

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

// PatternParamKind represents pattern parameter types
type PatternParamKind int

const (
	PatternFail PatternParamKind = iota
	PatternRange
	NullParam
)

// Data structures

// TPar represents trailing parameter for command
type TPar struct {
	Len int // strlen_range
	Dlm byte
	Str *Str
	Nxt *TPar
	Con *TPar
}

// CodeHeader represents a code header structure
type CodeHeader struct {
	FLink *CodeHeader
	BLink *CodeHeader
	Ref   int
	Code  int
	Len   int
}

// File represents a file object
type File struct {
	// Fields for "FILE.PAS" only
	Valid     bool
	FirstLine *Line
	LastLine  *Line
	LineCount int

	// Fields set by "FILESYS", read by "FILE"
	OutputFlag bool
	Eof        bool
	Filename   string
	LCounter   int

	// Fields for "FILESYS" only
	Memory         string
	Tnm            string
	Entab          bool
	Create         bool
	OsFile         *os.File
	Reader         *bufio.Reader
	Mode           int
	PreviousFileId int64

	// Fields for controlling version backup
	Purge    bool
	Versions int
}

// MarkArray represents an array of mark pointers
type MarkArray [MaxMarkNumber + 1]*Mark

// TabArray represents an array of tab stops
type TabArray [MaxStrLenP + 1]bool

// VerifyArray represents an array of verify flags
type VerifyArray [MaxVerify + 1]bool

// Frame represents a frame in the editor
type Frame struct {
	FirstGroup   *Group
	LastGroup    *Group
	Dot          *Mark
	Marks        MarkArray
	ScrHeight    int
	ScrWidth     int
	ScrOffset    int
	ScrDotLine   int
	Span         *Span
	ReturnFrame  *Frame
	InputCount   int
	SpaceLimit   int
	SpaceLeft    int
	TextModified bool
	MarginLeft   int
	MarginRight  int
	MarginTop    int
	MarginBottom int
	TabStops     TabArray
	Options      FrameOptions
	// InputFile and OutputFile are slots in FileState, 0 for no file.
	// inputFile and outputFile are the files in those slots, kept in step
	// by FileState.Attach and FileState.Detach.
	InputFile     int
	OutputFile    int
	inputFile     *File
	outputFile    *File
	GetTpar       TPar
	GetPatternPtr *DFATable
	EqsTpar       TPar
	EqsPatternPtr *DFATable
	Rep1Tpar      TPar
	RepPatternPtr *DFATable
	Rep2Tpar      TPar
	VerifyTpar    TPar
	Highlighter   *highlight.Highlighter
	DirtyLine     int
}

// Group represents a group of lines
type Group struct {
	FLink       *Group
	BLink       *Group
	Frame       *Frame
	FirstLine   *Line
	LastLine    *Line
	FirstLineNr int
	NrLines     int
}

// Line represents a line header
type Line struct {
	FLink    *Line
	BLink    *Line
	Group    *Group
	OffsetNr int
	Marks    []*Mark
	Str      *Str
	Used     int
	ScrRowNr int
	HlState  highlight.State        // nil = unset
	HlMatch  highlight.MatchEntries // nil = unset
}

func (l *Line) Len() int {
	if l.Str == nil {
		return 0
	}
	return l.Str.Len()
}

// Span represents a span
type Span struct {
	FLink   *Span
	BLink   *Span
	Frame   *Frame
	MarkOne *Mark
	MarkTwo *Mark
	Name    string
	Code    *CodeHeader
}

// PromptRegionAttrib represents prompt region attributes
type PromptRegionAttrib struct {
	LineNr int
	Redraw *Line
}

// Transition represents a DFA transition
type Transition struct {
	TransitionAcceptSet CharSet
	AcceptNextState     int
	NextTransition      *Transition
	StartFlag           bool
}

// NFAAttributes represents NFA attributes
type NFAAttributes struct {
	GeneratorSet [MaxNFAStateRange + 1]bool // bitset
	EquivList    *StateElt
	EquivSet     [MaxNFAStateRange + 1]bool // bitset
}

// StateElt represents a state element
type StateElt struct {
	StateElt int
	NextElt  *StateElt
}

// DFAState represents a DFA state
type DFAState struct {
	Transitions      *Transition
	Marked           bool
	NFAAttributes    NFAAttributes
	PatternStart     bool
	FinalAccept      bool
	LeftTransition   bool
	RightTransition  bool
	LeftContextCheck bool
}

// PatternDef represents a pattern definition
type PatternDef struct {
	Strng  Str
	Length int
}

// DFATable is the compiled form of one search pattern.
type DFATable struct {
	States     [MaxDFAStateRange + 1]DFAState
	StatesUsed int
	Definition PatternDef
}

// NFATransition represents NFA transition
type NFATransition struct {
	Indefinite bool
	Fail       bool
	EpsilonOut bool
	// Union-like structure - only one set is valid at a time
	FirstOut  int // for epsilon transitions
	SecondOut int // for epsilon transitions
	NextState int // for non-epsilon transitions
	AcceptSet CharSet
}

// NFATable represents an NFA table
type NFATable [MaxNFAStateRange + 1]NFATransition

// FileDefaults represents global file defaults
type FileDefaults struct {
	OldCmds      bool
	Highlighting bool
	Entab        bool
	Space        int
	Initial      string
	Purge        bool
	Versions     int
	TabWidth     int
}

// Instruction represents a code instruction
type Instruction struct {
	Rep  LeadParam
	Cnt  int
	Op   Commands
	Tpar *TPar
	Code *CodeHeader
	Lbl  int
}

// KeyBinding represents a command
type KeyBinding struct {
	Command Commands
	Code    *CodeHeader
	Tpar    *TPar
}

// TermInfo represents terminal information
type TermInfo struct {
	Name   string
	Width  int
	Height int
}

// KeyNameRecord represents a key name mapping
type KeyNameRecord struct {
	KeyName string
	KeyCode int
}

// TParAttribute represents trailing parameter attributes
type TParAttribute struct {
	PromptName Prompt
	TrimReply  bool
	MlAllowed  bool
}

// CmdAttributes represents command attributes
type CmdAttributes struct {
	LpAllowed uint32 // bitset of allowed LeadParam values
	EqAction  EqualAction
	TpCount   int
	TparInfo  [MaxTpCount + 1]TParAttribute
}

// HelpRecord represents a help record
type HelpRecord struct {
	Key string
	Txt string
}

// Helper functions for FrameOptions bitset operations
func (f FrameOptions) Has(opt FrameOptionsElts) bool {
	return f&(1<<uint(opt)) != 0
}

func (f *FrameOptions) Set(opt FrameOptionsElts) {
	*f |= (1 << uint(opt))
}

func (f *FrameOptions) Clear(opt FrameOptionsElts) {
	*f &^= (1 << uint(opt))
}

func (f *FrameOptions) Toggle(opt FrameOptionsElts) {
	*f ^= (1 << uint(opt))
}
