package text

const (
	textBlockSize = 64 << 10
	// A line this long gets a buffer of its own, so that a block never
	// wastes more than this much at its end.
	textBlockMaxPiece = textBlockSize / 8
)

// Blocks holds the text of lines read from a file in large blocks, so
// that loading makes one allocation a block rather than one a line. Each
// line has its own piece of a block, exactly its length, so an edit in place
// never touches a neighbour, and one that lengthens the line gives it a
// buffer of its own. A block stays in memory while any of its lines is
// unedited. The zero value is ready to use.
type Blocks struct {
	free []byte
}

func (b *Blocks) take(n int) []byte {
	if n >= textBlockMaxPiece {
		return make([]byte, n)
	}
	if len(b.free) < n {
		b.free = make([]byte, textBlockSize)
	}
	piece := b.free[:n:n]
	b.free = b.free[n:]
	return piece
}

// LoadText gives a new line the first n characters of src as its text, in
// a buffer of exactly that length, taken from blocks unless a character
// needs a rune. The line must have no text yet.
func (line *Line) LoadText(src *Str, n int, blocks *Blocks) {
	if line.Len() != 0 {
		panic("LoadText on a line with text")
	}
	if n > 0 {
		if src.isWide() {
			line.Str = *NewStrCopy(src, 1, n, n)
		} else {
			piece := blocks.take(n)
			copy(piece, src.narrow()[:n])
			line.Str = narrowStr(piece)
		}
	}
	if frame := line.Frame(); frame != nil {
		frame.SpaceLeft -= n
	}
	line.Used = n
}
