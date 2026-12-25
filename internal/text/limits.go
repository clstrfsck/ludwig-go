package text

import "unicode"

const (
	// MaxBindableChar is the highest character that can be bound to a
	// command, be the command introducer or delimit a trailing parameter.
	// Characters beyond it can only be text.
	MaxBindableChar = unicode.MaxLatin1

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
