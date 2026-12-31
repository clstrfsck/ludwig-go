package text

// FrameOptionsElts represents frame option flags
type FrameOptionsElts int

// The frame options, set with EO: automatic indent, word wrap, new line on
// RETURN, line numbers in a gutter, showing the bracket that matches the one
// at Dot, showing the other matches of a G target, finding a G target as it is
// typed, syntax highlighting, having the Tab key insert white space,
// showing the blanks at the ends of lines, showing where tabs are, and the
// flags that mark the special frames and those whose text commands may not
// change.
const (
	OptAutoIndent FrameOptionsElts = iota
	OptAutoWrap
	OptNewLine
	OptLineNumbers
	OptBracketMatch
	OptSearchMatches
	OptFindAsTyped
	OptHighlight
	OptTabKeyInserts
	OptTrailingBlanks
	OptShowTabs
	OptSpecialFrame // OOPS,COMMAND,HEAP,FILEDIR
	OptReadOnly
)

// FrameOptions is a set of frame options (bitset)
type FrameOptions uint32

// Has reports whether opt is set.
func (f FrameOptions) Has(opt FrameOptionsElts) bool {
	return f&(1<<uint(opt)) != 0
}

// Set turns opt on.
func (f *FrameOptions) Set(opt FrameOptionsElts) {
	*f |= (1 << uint(opt))
}

// Clear turns opt off.
func (f *FrameOptions) Clear(opt FrameOptionsElts) {
	*f &^= (1 << uint(opt))
}

// Put turns opt on if on is true, and off if it is not.
func (f *FrameOptions) Put(opt FrameOptionsElts, on bool) {
	if on {
		f.Set(opt)
	} else {
		f.Clear(opt)
	}
}

// Toggle flips opt.
func (f *FrameOptions) Toggle(opt FrameOptionsElts) {
	*f ^= (1 << uint(opt))
}
