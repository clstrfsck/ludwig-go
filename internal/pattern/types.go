package pattern

import "ludwig-go/internal/text"

// Pattern matcher limits, NFA and DFA sentinel states, and the characters
// of the pattern syntax.
const (
	maxNFAStateRange = 200 // no of states in NFA
	maxDFAStateRange = 255 // no of states in DFA
	patternNull      = 0   // acts as nil in array ptrs
	patternNFAStart  = 1   // the first NFA state allocated
	patternDFAKill   = 0   // the dfa killer state
	patternDFAFail   = 0   // To keep old versions happy
	patternDFAStart  = 2   // The DFA starting state
	patternMaxDepth  = 20  // maximum recursion depth in parser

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
	msgPatSyntaxError         text.Error = "Pattern - Syntax error in pattern."
)

// transition represents a DFA transition
type transition struct {
	TransitionAcceptSet charSet
	AcceptNextState     int
	NextTransition      *transition
	StartFlag           bool
}

// nfaAttributes represents NFA attributes
type nfaAttributes struct {
	GeneratorSet [maxNFAStateRange + 1]bool // bitset
	EquivList    *stateElt
	EquivSet     [maxNFAStateRange + 1]bool // bitset
}

// stateElt represents a state element
type stateElt struct {
	StateElt int
	NextElt  *stateElt
}

// dfaState represents a DFA state
type dfaState struct {
	Transitions      *transition
	Marked           bool
	NFAAttributes    nfaAttributes
	PatternStart     bool
	FinalAccept      bool
	LeftTransition   bool
	RightTransition  bool
	LeftContextCheck bool
}

// Definition represents a pattern definition
type Definition struct {
	Strng  text.Str
	Length int
}

// Table is the compiled form of one search pattern. States is sized to the
// states actually used once conversion finishes; during conversion it holds
// the full maxDFAStateRange+1 capacity so that scratch pointers into it stay
// valid.
type Table struct {
	States     []dfaState
	StatesUsed int
	Definition Definition
}

// nfaTransition represents NFA transition
type nfaTransition struct {
	Indefinite bool
	Fail       bool
	EpsilonOut bool
	// Union-like structure - only one set is valid at a time
	FirstOut  int // for epsilon transitions
	SecondOut int // for epsilon transitions
	NextState int // for non-epsilon transitions
	AcceptSet charSet
}

// NFATable represents an NFA table
type NFATable [maxNFAStateRange + 1]nfaTransition
