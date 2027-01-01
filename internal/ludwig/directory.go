// The frame that lists a directory.

package ludwig

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"ludwig-go/internal/files"
	"ludwig-go/internal/text"
)

// DirectoryFrameName is the name of the frame that FD lists directories in.
const DirectoryFrameName = "FILEDIR"

func execFileDirectory(s *execState) {
	var request text.TPar
	if s.cmdErr = tparGet1(s.currentFrame, s.tparam, s.command, &request); s.cmdErr != nil {
		return
	}
	param := request.Str.Slice(1, request.Len)
	if s.currentFrame, s.cmdErr = openDirectory(s.currentFrame, param); s.cmdErr == nil {
		s.cmdSuccess = true
	}
}

// openDirectory lists the directory param in the directory frame, and returns
// that frame. If param is blank it lists the directory of current's file, with
// Dot on the file, or reads the directory again if current is a listing. If the
// directory cannot be listed, it returns current and changes nothing.
func openDirectory(current *Frame, param string) (*Frame, error) {
	dir, file, err := directoryToList(current, param)
	if err != nil {
		return current, err
	}
	return listDirectory(current, dir, file)
}

// ListDirectory lists the directory dir, given by its full name, and returns the
// frame it is listed in and whether it could be. If not, it says why and returns
// current. Dot goes to the entry name if there is one, and hidden files are shown
// if it is one; otherwise Dot goes back to where it last was in the directory.
func ListDirectory(current *Frame, dir, name string) (*Frame, bool) {
	frame, err := listDirectory(current, dir, name)
	ShowMessage(err)
	return frame, err == nil
}

// listDirectory is ListDirectory, but returns what went wrong.
func listDirectory(current *Frame, dir, name string) (*Frame, error) {
	listed, err := directoryFrame()
	if err != nil {
		return current, err
	}
	hidden := files.IsLeftOut(name) || listed != nil && listed.listing.hidden
	return listDirectoryIn(listed, current, dir, name, hidden)
}

// listDirectoryIn is listDirectory with hidden files shown if hidden is set.
// listed is what directoryFrame returns.
func listDirectoryIn(listed, current *Frame, dir, name string, hidden bool) (*Frame, error) {
	listing, err := readListing(dir, hidden)
	if err != nil {
		return current, err
	}
	frame, ok := FrameEdit(current, DirectoryFrameName)
	if !ok {
		return current, text.ErrQuiet
	}
	if listed == nil {
		frame.MakeSpecial()
		frame.Options.Set(text.OptReadOnly)
	} else {
		listing.places = frame.listing.places
		dotLine := frame.Dot.Line.Number()
		listing.places[frame.listing.dir] = listingPlace{frame.listing.entryAt(dotLine), dotLine}
	}
	nr := listing.lineOf(name)
	if nr == 0 {
		nr = listing.lineToReturnTo()
	}
	frame.showListing(listing, nr)
	return frame, nil
}

// directoryFrame returns the frame that lists directories, or nil if there is
// none yet. It fails if something else has its name.
func directoryFrame() (*Frame, error) {
	span, found := spans.find(DirectoryFrameName)
	if !found {
		return nil, nil
	}
	if span.Frame == nil || span.Frame.listing == nil {
		return nil, text.Error(fmt.Sprintf("The name %s is already in use.", DirectoryFrameName))
	}
	return span.Frame, nil
}

// refreshListing brings the directory that the frame lists, if any, up to date
// unless it has been read since the time given. If it cannot be read, it says
// why, and the listing stays as it was.
func (frame *Frame) refreshListing(since time.Time) {
	if frame.listing == nil || !frame.listing.readAt.Before(since) {
		return
	}
	if _, err := listDirectory(frame, frame.listing.dir, ""); err != nil {
		// Showing the frame clears any messages.
		Screen.Fixup(frame)
		ShowMessage(err)
	}
}

// directoryToList returns the directory that param means in current, and the
// name of current's file if that is why.
func directoryToList(current *Frame, param string) (dir, file string, err error) {
	if strings.TrimSpace(param) == "" {
		if current.listing != nil {
			return current.listing.dir, "", nil
		}
		if f := current.editedFileObj(); f != nil {
			return filepath.Dir(f.Filename), filepath.Base(f.Filename), nil
		}
		param = "."
	}
	dir, err = files.NameIn(".", param)
	return dir, "", err
}

// showListing makes listing the frame's text, with Dot on line nr. The frame's
// marks were on lines that have gone, so they are removed, unless the text is
// the same as before.
func (frame *Frame) showListing(listing *directoryListing, nr int) {
	if frame.listing != nil && slices.Equal(frame.listing.lines, listing.lines) {
		frame.listing = listing
		if frame.Dot.Line.Number() != nr {
			frame.Dot = text.MarkCreate(frame.LineFromNumber(nr), listingNameCol, frame.Dot)
		}
		return
	}
	if Screen.Frame == frame {
		Screen.unload()
	}
	if frame.listing == nil || frame.listing.dir != listing.dir {
		// Show the listing from its top, if Dot is near enough to that.
		frame.ScrDotLine = max(1, min(nr, frame.ScrHeight-frame.MarginBottom))
		frame.ScrOffset = 0
	}
	for i := range frame.Marks {
		frame.Marks[i] = text.MarkDestroy(frame.Marks[i])
	}
	frame.removeLines()
	lines := newTextLines(listing.lines)
	text.LinesInject(lines, frame.LastLine())
	// Lines lose any colours when they are put in a frame.
	if styles, ok := newListingStyles(); ok {
		lines[0].SetHlRuns([]text.StyleRun{{Start: 0, Style: styles.directory}})
		for i, entry := range listing.entries {
			lines[i+1].SetHlRuns(styles.runs(entry))
		}
	}
	frame.listing = listing
	frame.Dot = text.MarkCreate(frame.LineFromNumber(nr), listingNameCol, frame.Dot)
}

func newTextLines(strs []string) []*text.Line {
	var lines []*text.Line
	for _, s := range strs {
		lines = append(lines, newTextLine(s))
	}
	return lines
}

// newTextLine returns a line holding s, in no frame.
func newTextLine(s string) *text.Line {
	str := text.NewStrFrom(s)
	line := text.NewLine()
	line.ChangeLength(str.Len())
	line.Str.Copy(str, 1, str.Len(), 1)
	line.Used = str.Len()
	return line
}
