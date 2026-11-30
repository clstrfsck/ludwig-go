/**********************************************************************}
{                                                                      }
{            L      U   U   DDDD   W      W  IIIII   GGGG              }
{            L      U   U   D   D   W    W     I    G                  }
{            L      U   U   D   D   W ww W     I    G   GG             }
{            L      U   U   D   D    W  W      I    G    G             }
{            LLLLL   UUU    DDDD     W  W    IIIII   GGGG              }
{                                                                      }
{**********************************************************************/

// Name:         DISPLAY
//
// Description:  What the text operations tell the screen about the changes
//               they make.

package text

// Display is how the text operations report their changes to whatever is
// showing the text. The text code calls these as it edits; what they draw
// is the display's business. Columns are 1-based.
//
// The text code calls the line-level methods only for lines it finds on
// screen (ScrRowNr != 0), after the line's contents and Used have been
// updated.
type Display interface {
	// CharsInserted says that count characters were inserted at col,
	// shifting the rest of the line right.
	CharsInserted(line *Line, col, count int)
	// LineChanged says that columns firstCol to lastCol were overwritten.
	LineChanged(line *Line, firstCol, lastCol int)
	// CharsDeleted says that count characters were removed at col,
	// shifting the rest of the line left. oldUsed is the line's length
	// before the removal.
	CharsDeleted(line *Line, col, count, oldUsed int)
	// LineTruncated says that line has been cut short at its Used length.
	LineTruncated(line *Line)
	// LineRedrawn says that the whole of line should be drawn again.
	LineRedrawn(line *Line)
	// LinesInserted says that count lines starting at firstLine were
	// linked in before beforeLine.
	LinesInserted(firstLine *Line, count int, beforeLine *Line)
	// LinesRemoved says that firstLine to lastLine of frame, which are still
	// linked, are about to be unlinked.
	LinesRemoved(frame *Frame, firstLine, lastLine *Line)
	// TextDirtied says that line's contents changed, for syntax
	// highlighting, whether or not the line is on screen.
	TextDirtied(frame *Frame, line *Line)
}

// display receives the text operations' reports. SetDisplay installs the
// screen at start-up; until then the reports go nowhere, which is what the
// tests and the batch modes want.
var display Display = noDisplay{}

// SetDisplay makes d the destination for the text operations' reports.
func SetDisplay(d Display) {
	display = d
}

// noDisplay discards every report.
type noDisplay struct{}

func (noDisplay) CharsInserted(*Line, int, int)     {}
func (noDisplay) LineChanged(*Line, int, int)       {}
func (noDisplay) CharsDeleted(*Line, int, int, int) {}
func (noDisplay) LineTruncated(*Line)               {}
func (noDisplay) LineRedrawn(*Line)                 {}
func (noDisplay) LinesInserted(*Line, int, *Line)   {}
func (noDisplay) LinesRemoved(*Frame, *Line, *Line) {}
func (noDisplay) TextDirtied(*Frame, *Line)         {}

// Interrupted reports whether the user has asked for the current operation
// to stop. The long text operations poll it and give up when it is true.
// The editor sets it to its own interrupt check at start-up.
var Interrupted = func() bool { return false }

// blankString is a line's worth of spaces, for padding.
var blankString = NewBlankStr(MaxStrLen)
