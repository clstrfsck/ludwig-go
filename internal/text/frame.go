package text

import (
	"ludwig-go/internal/highlight"
)

// MarkArray represents an array of mark pointers
type MarkArray [MaxMarkNumber + 1]*Mark

// Frame is the part of a frame that the text operations work on: its
// lines, marks and the layout they need to report changes to the display.
// Owner is the Frame that embeds it, so code holding a line can find the
// editor's frame through line.Group.Frame.Owner.
type Frame struct {
	FirstGroup   *Group
	LastGroup    *Group
	Dot          *Mark
	Marks        MarkArray
	ScrWidth     int
	ScrOffset    int
	SpaceLimit   int
	SpaceLeft    int
	TextModified bool
	MarginLeft   int
	MarginRight  int
	Options      FrameOptions
	Owner        any
}

// Group represents a group of lines
type Group struct {
	FLink       *Group
	BLink       *Group
	Frame       *Frame
	FirstLine   *Line
	LastLine    *Line
	FirstLineNr int
	NrLines     int
}

// Line represents a line header
type Line struct {
	FLink    *Line
	BLink    *Line
	Group    *Group
	OffsetNr int
	Marks    []*Mark
	Str      *Str
	Used     int
	ScrRowNr int
	HlState  highlight.State        // nil = unset
	HlMatch  highlight.MatchEntries // nil = unset
}

// Len returns the length of the line's buffer, 0 if it has none.
func (l *Line) Len() int {
	if l.Str == nil {
		return 0
	}
	return l.Str.Len()
}
