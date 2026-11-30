package text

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
