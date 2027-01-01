package ludwig

import "ludwig-go/internal/text"

// Declarations for the command compiler and interpreter.

const (
	// maxCode is the length of code array
	maxCode          = 4000
	maxTparRecursion = 100
	expandLim        = 130 // at least # of multi-letter commands + 1

	// Keyboard interface
	maxSpecialKeys = 1000 // Taken from original XWin def
)

// Messages from the command compiler and interpreter.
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
	DbgIllegalInstruction   text.Error = "Illegal instruction."
	DbgPcOutOfRange         text.Error = "PC is out of range."
)

// codeHeader represents a code header structure
type codeHeader struct {
	FLink *codeHeader
	BLink *codeHeader
	Ref   int
	Code  int
	Len   int
	End   commandsEnd
}

// commandsEnd is where in the text of a span its commands end, which is before
// any <> there. The line is counted from 1 at the start of the span.
type commandsEnd struct {
	line, col int
	// inComment is set if anything added there would be part of a comment.
	inComment bool
}

// isOneCommand reports whether the code is a single command, which the end of
// the code follows.
func (h *codeHeader) isOneCommand() bool {
	return h.Len == 2
}

// verifyArray represents an array of verify flags
type verifyArray [maxVerify + 1]bool

// instruction represents a code instruction
type instruction struct {
	Rep  LeadParam
	Cnt  int
	Op   Commands
	Tpar *text.TPar
	Code *codeHeader
	Lbl  int
	// Source is set only for a command from the text of a span.
	Source sourceCommand
}

// keyBinding is what a key runs: a command with its leading parameter, none
// or a bare minus, and its text, or compiled code if Command is CmdExtended.
type keyBinding struct {
	Command Commands
	Rep     LeadParam
	Code    *codeHeader
	Tpar    *text.TPar
	// Procedure is the text that Code was compiled from, in brackets so that it
	// is one command wherever it is written.
	Procedure string
}

// count is the count a typed command with the binding's leading parameter
// would have.
func (b *keyBinding) count() int {
	if b.Rep == LeadParamMinus {
		return -1
	}
	return 1
}

// CmdAttributes represents command attributes
type CmdAttributes struct {
	LpAllowed uint32 // bitset of allowed LeadParam values
	EqAction  equalAction
	TpCount   int // negative if the command takes none with a "-" leading parameter
	TparInfo  [maxTpCount + 1]tParAttribute
}

// tParAttribute represents trailing parameter attributes
type tParAttribute struct {
	PromptName Prompt
	Names      nameKind
	TrimReply  bool
	MlAllowed  bool
}

const (
	// maxVerify is the max nr of V commands in span
	maxVerify = 256
)
