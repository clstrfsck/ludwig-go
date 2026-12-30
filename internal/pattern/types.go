package pattern

import "ludwig-go/internal/text"

// Pattern matcher limits, NFA and DFA sentinel states, and the characters
// of the pattern syntax.
const (
	// maxNFAStates and maxDFAStates bound the work one pattern can make:
	// repeat counts multiply its NFA states, and converting the NFA can
	// make a DFA state for each set of NFA states.
	maxNFAStates = 100_000
	maxDFAStates = 10_000

	patternNull     = 0  // acts as nil in array ptrs
	patternNFAStart = 1  // the first NFA state allocated
	patternDFAKill  = 0  // the dfa killer state
	patternDFAFail  = 0  // To keep old versions happy
	patternDFAStart = 2  // The DFA starting state
	patternMaxDepth = 20 // maximum recursion depth in parser

	// Symbols used in pattern specification
	patternKStar       = '*' // Kleene star
	patternComma       = ',' // The context Delimiter
	patternRParen      = ')'
	patternLParen      = '('
	patternDefineSetU  = 'D' // These two used as a pair
	patternDefineSetL  = 'd' // The define a char set symbol
	patternMark        = '@' // match the numbered mark
	patternEquals      = '=' // match the Equals mark
	patternModified    = '%' // match the Modified mark
	patternPlus        = '+' // Kleene Plus
	patternNegate      = '-' // To negate a char set
	patternBar         = '|' // Alternation ( OR )
	patternLRangeDelim = '[' // For specification of a range of
	patternRRangeDelim = ']' // repetitions
	patternSpace       = ' '

	// set locations for line end specifiers
	patternBegLine     = 0 // the < ( beg. of line ) specifier
	patternEndLine     = 1 // the > ( end of line  ) specifier
	patternLeftMargin  = 3 // the { ( left margin  ) specifier
	patternRightMargin = 4 // the } ( right margin ) specifier
	patternDotColumn   = 5 // the ^ ( dot's column ) specifier

	patternMarksStart    = 19 // mark 1 = 20, 2 = 21, etc
	patternMarksModified = 29 // marks_start + mark_modified
	patternMarksEquals   = 19 // marks_start + mark_equals

	patternAlphaStart = 32 // IE. ASCII
)

// Pattern matcher messages
const (
	msgPatNoMatchingDelim     text.Error = "Pattern - No matching delimiter in pattern."
	msgPatIllegalParameter    text.Error = "Pattern - Illegal parameter in pattern."
	msgPatIllegalMarkNumber   text.Error = "Pattern - Illegal mark number in pattern."
	msgPatPrematurePatternEnd text.Error = "Pattern - Premature pattern end."
	msgPatSetNotDefined       text.Error = "Pattern - Set not defined."
	msgPatIllegalSymbol       text.Error = "Pattern - Illegal symbol in pattern."
	msgPatNullPattern         text.Error = "Pattern - Null pattern."
	msgPatPatternTooComplex   text.Error = "Pattern - Pattern too complex."
	msgPatErrorInSpan         text.Error = "Pattern - Error in dereferenced span."
	msgPatErrorInRange        text.Error = "Pattern - Error in range specification."
)

// transition represents a DFA transition
type transition struct {
	TransitionAcceptSet charSet
	AcceptNextState     int
	NextTransition      *transition
}

// positionalTransition is where a positional leads to. That stands for the ways
// to match that used it and for those that did not, so the order that the
// positionals of a gap are taken in makes no difference.
type positionalTransition struct {
	positional charSet
	next       int
}

// dfaState represents a DFA state
type dfaState struct {
	Transitions *transition // on characters
	positionals []positionalTransition
	Marked      bool
	// nfaStates are the NFA states this state stands for, in ascending
	// order.
	nfaStates   []int
	FinalAccept bool
	// next holds the state that each character up to lowLimit leads to. It is
	// made when it is first needed.
	next *[lowLimit + 1]int16
}

// This does not compile if there can be too many states for dfaState.next.
const _ = int16(maxDFAStates + 1)

// Definition represents a pattern definition
type Definition struct {
	Strng  text.Str
	Length int
}

// Table is the compiled form of one search pattern. States holds the states
// the pattern needs, StatesUsed+1 of them.
type Table struct {
	States     []dfaState
	StatesUsed int
	Definition Definition
	contexts   *contexts // nil if the pattern is all middle context
	attempts   attempts
	starts     charSet // the characters that a match can start with
}

// nfaTransition represents NFA transition
type nfaTransition struct {
	Fail       bool
	EpsilonOut bool
	// Union-like structure - only one set is valid at a time
	FirstOut  int // for epsilon transitions
	SecondOut int // for epsilon transitions
	NextState int // for non-epsilon transitions
	AcceptSet charSet
	// Positional says that AcceptSet is a positional, not characters.
	Positional bool
}

func (nta *nfaTransition) reads(ch rune) bool {
	return !nta.EpsilonOut && !nta.Positional && nta.AcceptSet.Has(int(ch))
}

func (nta *nfaTransition) testFor(positional int) {
	nta.EpsilonOut = false
	nta.Positional = true
	nta.AcceptSet = singletonCharSet(positional)
}

// NFATable holds the NFA states Parse builds, indexed by state number.
// State patternNull, 0, is the null state.
type NFATable []nfaTransition
