package pattern

import "ludwig-go/internal/text"

// Pattern matcher limits, NFA and DFA sentinel states, and the characters
// of the pattern syntax.
const (
	MaxNFAStateRange = 200 // no of states in NFA
	MaxDFAStateRange = 255 // no of states in DFA
	PatternNull      = 0   // acts as nil in array ptrs
	PatternNFAStart  = 1   // the first NFA state allocated
	PatternDFAKill   = 0   // the dfa killer state
	PatternDFAFail   = 0   // To keep old versions happy
	PatternDFAStart  = 2   // The DFA starting state
	PatternMaxDepth  = 20  // maximum recursion depth in parser

	// Symbols used in pattern specification
	PatternKStar       = '*' // Kleene star
	PatternComma       = ',' // The context Delimiter
	PatternRParen      = ')'
	PatternLParen      = '('
	PatternDefineSetU  = 'D' // These two used as a pair
	PatternDefineSetL  = 'd' // The define a char set symbol
	PatternMark        = '@' // match the numbered mark
	PatternEquals      = '=' // match the Equals mark
	PatternModified    = '%' // match the Modified mark
	PatternPlus        = '+' // Kleene Plus
	PatternNegate      = '-' // To negate a char set
	PatternBar         = '|' // Alternation ( OR )
	PatternLRangeDelim = '[' // For specification of a range of
	PatternRRangeDelim = ']' // repetitions
	PatternSpace       = ' '

	// set locations for line end specifiers
	PatternBegLine     = 0 // the < ( beg. of line ) specifier
	PatternEndLine     = 1 // the > ( end of line  ) specifier
	PatternLeftMargin  = 3 // the { ( left margin  ) specifier
	PatternRightMargin = 4 // the } ( right margin ) specifier
	PatternDotColumn   = 5 // the ^ ( dot's column ) specifier

	PatternMarksStart    = 19 // mark 1 = 20, 2 = 21, etc
	PatternMarksModified = 29 // marks_start + mark_modified
	PatternMarksEquals   = 19 // marks_start + mark_equals

	PatternAlphaStart = 32 // IE. ASCII
)

// Pattern matcher messages
const (
	MsgPatNoMatchingDelim     text.Error = "Pattern - No matching delimiter in pattern."
	MsgPatIllegalParameter    text.Error = "Pattern - Illegal parameter in pattern."
	MsgPatIllegalMarkNumber   text.Error = "Pattern - Illegal mark number in pattern."
	MsgPatPrematurePatternEnd text.Error = "Pattern - Premature pattern end."
	MsgPatSetNotDefined       text.Error = "Pattern - Set not defined."
	MsgPatIllegalSymbol       text.Error = "Pattern - Illegal symbol in pattern."
	MsgPatNullPattern         text.Error = "Pattern - Null pattern."
	MsgPatPatternTooComplex   text.Error = "Pattern - Pattern too complex."
	MsgPatErrorInSpan         text.Error = "Pattern - Error in dereferenced span."
	MsgPatErrorInRange        text.Error = "Pattern - Error in range specification."
	MsgPatSyntaxError         text.Error = "Pattern - Syntax error in pattern."
)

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

// Definition represents a pattern definition
type Definition struct {
	Strng  text.Str
	Length int
}

// Table is the compiled form of one search pattern.
type Table struct {
	States     [MaxDFAStateRange + 1]DFAState
	StatesUsed int
	Definition Definition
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
