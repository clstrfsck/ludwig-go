package ludwig

import "ludwig-go/internal/text"

// Declarations for the command compiler and interpreter.

const (
	// MaxCode is the length of code array
	MaxCode          = 4000
	MaxTparRecursion = 100
	ExpandLim        = 130 // at least # of multi-letter commands + 1

	// Keyboard interface
	MaxSpecialKeys = 1000 // Taken from original XWin def
)

const (
	MsgCommentsIllegal      text.Error = "Immediate mode comments are not allowed."
	MsgCompilerCodeOverflow text.Error = "Compiler code overflow, too many compiled spans."
	MsgInvalidInteger       text.Error = "Trailing parameter integer is invalid."
	MsgPromptsAreOneLine    text.Error = "A prompt string must be on one line."
	MsgSpanMustBeOneLine    text.Error = "A span used as a trailing parameter for this command must be one line."
	MsgSpanNamesAreOneLine  text.Error = "A span name must be on one line."
	MsgUnknownItem          text.Error = "Unknown enquiry item."
	MsgTparTooDeep          text.Error = "Trailing parameter translation has gone too deep."
	MsgReservedTpd          text.Error = "Delimiter reserved for future use."
	DbgCodePtrIsNil         text.Error = "Code ptr is nil."
	DbgIllegalInstruction   text.Error = "Illegal Instruction."
	DbgPcOutOfRange         text.Error = "PC is out of Range."
)

// CodeHeader represents a code header structure
type CodeHeader struct {
	FLink *CodeHeader
	BLink *CodeHeader
	Ref   int
	Code  int
	Len   int
}

// VerifyArray represents an array of verify flags
type VerifyArray [MaxVerify + 1]bool

// Instruction represents a code instruction
type Instruction struct {
	Rep  LeadParam
	Cnt  int
	Op   Commands
	Tpar *text.TPar
	Code *CodeHeader
	Lbl  int
}

// KeyBinding represents a command
type KeyBinding struct {
	Command Commands
	Code    *CodeHeader
	Tpar    *text.TPar
}

// CmdAttributes represents command attributes
type CmdAttributes struct {
	LpAllowed uint32 // bitset of allowed LeadParam values
	EqAction  EqualAction
	TpCount   int
	TparInfo  [MaxTpCount + 1]TParAttribute
}

// TParAttribute represents trailing parameter attributes
type TParAttribute struct {
	PromptName Prompt
	TrimReply  bool
	MlAllowed  bool
}

const (
	// MaxVerify is the max nr of V commands in span
	MaxVerify = 256
)
