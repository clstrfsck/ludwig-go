package text

const (
	// OrdMaxChar is the highest character code.
	OrdMaxChar = 255

	// MaxSetRange is the highest element of a character or pattern set.
	MaxSetRange = OrdMaxChar

	// MaxStrLen is the longest a line or string can be.
	MaxStrLen = 32000

	// MaxStrLenP is one past MaxStrLen, the column just beyond the longest
	// line, which some text operations use as a sentinel.
	MaxStrLenP = MaxStrLen + 1
)

// Trailing parameter delimiters with a special meaning.
const (
	TpdLit         = '\'' // don't do fancy processing on this one
	TpdSmart       = '`'  // search target is a pattern
	TpdExact       = '"'  // use exact case during search
	TpdSpan        = '$'  // span substitution
	TpdPrompt      = '&'  // get parameter from user terminal
	TpdEnvironment = '?'  // environment enquiry
)

const (
	// MaxGroupLines is the maximum lines per group
	MaxGroupLines      = 64
	maxGroupLineOffset = MaxGroupLines - 1
)
