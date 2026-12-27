// The frame that lists a directory.

package ludwig

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"ludwig-go/internal/files"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// DirectoryFrameName is the name of the frame that FD lists directories in.
const DirectoryFrameName = "FILEDIR"

const (
	parentEntry = ".."

	// listingNameCol is the column that the names in a listing start at.
	listingNameCol = 3
	// The names in a listing are given a column this wide, in screen cells,
	// or as wide as the widest of them if that is between the two.
	minNameCells = 24
	maxNameCells = 40
)

// directoryListing is the directory a frame lists. Its entries are on the
// lines after the first, in order.
type directoryListing struct {
	dir     string
	entries []files.DirEntry
}

// lineOf returns the number of the line that lists name, or 0 if none does.
func (l *directoryListing) lineOf(name string) int {
	for i, entry := range l.entries {
		if entry.Name == name {
			return i + 2
		}
	}
	return 0
}

// nameAt returns the name of the entry on line nr, or "" if there is none.
func (l *directoryListing) nameAt(nr int) string {
	if nr < 2 || nr-2 >= len(l.entries) {
		return ""
	}
	return l.entries[nr-2].Name
}

// firstLine returns the number of the line to start at: that of the first
// entry other than the parent, if there is one.
func (l *directoryListing) firstLine() int {
	nr := 1
	for nr <= len(l.entries) && (nr == 1 || l.nameAt(nr) == parentEntry) {
		nr++
	}
	return nr
}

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
	listing, err := readListing(dir)
	if err != nil {
		return current, err
	}
	frame, err := directoryFrame(current)
	if err != nil {
		return current, err
	}
	nr := listing.lineOf(file)
	if nr == 0 && frame.listing != nil && frame.listing.dir == dir {
		dotLine := frame.Dot.Line.Number()
		if nr = listing.lineOf(frame.listing.nameAt(dotLine)); nr == 0 {
			nr = min(dotLine, len(listing.entries)+1)
		}
	}
	if nr == 0 {
		nr = listing.firstLine()
	}
	frame.showListing(listing, nr)
	return frame, nil
}

// directoryToList returns the directory that param means in current, and the
// name of current's file if that is why.
func directoryToList(current *Frame, param string) (dir, file string, err error) {
	if strings.TrimSpace(param) == "" {
		if current.listing != nil {
			return current.listing.dir, "", nil
		}
		f := current.outputFileObj()
		if f == nil {
			f = current.inputFileObj()
		}
		if f != nil {
			return filepath.Dir(f.Filename), filepath.Base(f.Filename), nil
		}
		param = "."
	}
	dir, err = files.DirectoryNamed(param)
	return dir, "", err
}

func readListing(dir string) (*directoryListing, error) {
	entries, err := files.ReadDirectory(dir)
	if err != nil {
		return nil, err
	}
	if filepath.Dir(dir) != dir {
		entries = append([]files.DirEntry{{Name: parentEntry, IsDir: true}}, entries...)
	}
	return &directoryListing{dir: dir, entries: entries}, nil
}

// directoryFrame returns the frame that lists directories, creating it the
// first time, for current to be returned to from it.
func directoryFrame(current *Frame) (*Frame, error) {
	span, _, found := spans.locatePosition(DirectoryFrameName)
	if found && (span.Frame == nil || span.Frame.listing == nil) {
		return nil, text.Error(fmt.Sprintf("The name %s is already in use.", DirectoryFrameName))
	}
	frame, ok := FrameEdit(current, DirectoryFrameName)
	if !ok {
		return nil, text.ErrQuiet
	}
	if !found {
		frame.MakeSpecial()
		frame.Options.Set(text.OptReadOnly)
	}
	return frame, nil
}

// showListing makes listing the frame's text, with Dot on line nr. The frame's
// marks were on lines that have gone, so they are removed.
func (frame *Frame) showListing(listing *directoryListing, nr int) {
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
	if last := frame.LastLine().Prev(); last != nil {
		text.MarksSqueeze(frame.FirstLine(), 1, frame.LastLine(), 1)
		text.LinesExtract(frame.FirstLine(), last)
	}
	var lines []*text.Line
	for _, s := range listing.text(time.Now()) {
		lines = append(lines, listingLine(s))
	}
	text.LinesInject(lines, frame.LastLine())
	frame.listing = listing
	frame.Dot = text.MarkCreate(frame.LineFromNumber(nr), listingNameCol, frame.Dot)
}

func listingLine(s string) *text.Line {
	str := text.NewStrFrom(s)
	line := text.NewLine()
	line.ChangeLength(str.Len())
	line.Str.Copy(str, 1, str.Len(), 1)
	line.Used = str.Len()
	return line
}

// text returns the lines of the listing, with dates as they look at now.
func (l *directoryListing) text(now time.Time) []string {
	width := minNameCells
	for _, entry := range l.entries {
		width = max(width, min(maxNameCells, terminal.StringWidth(shownName(entry))))
	}
	lines := []string{printable(l.dir)}
	for _, entry := range l.entries {
		name := shownName(entry)
		size, date := "", ""
		if entry.Known {
			date = shownDate(entry.ModTime, now)
		}
		if entry.Regular {
			size = shownSize(entry.Size)
		}
		padding := strings.Repeat(" ", max(0, width-terminal.StringWidth(name)))
		line := fmt.Sprintf("%*s%s%s  %5s   %s", listingNameCol-1, "", name, padding, size, date)
		lines = append(lines, strings.TrimRight(line, " "))
	}
	return lines
}

func shownName(entry files.DirEntry) string {
	name := printable(entry.Name)
	if entry.IsDir {
		name += "/"
	}
	return name
}

// printable returns name with anything that a line of text cannot show, such
// as a line break, replaced by "?".
func printable(name string) string {
	return strings.Map(func(r rune) rune {
		if !unicode.IsPrint(r) {
			return '?'
		}
		return r
	}, name)
}

// shownSize gives size in no more than five characters, in bytes or in units
// of 1024 times as many.
func shownSize(size int64) string {
	if size < 1024 {
		return fmt.Sprint(size)
	}
	value := float64(size)
	unit := -1
	for value >= 1023.5 {
		value /= 1024
		unit++
	}
	if value < 9.95 {
		return fmt.Sprintf("%.1f%c", value, "KMGTPE"[unit])
	}
	return fmt.Sprintf("%.0f%c", value, "KMGTPE"[unit])
}

// shownDate gives the time of day of a date in the six months before now, and
// the year of any other.
func shownDate(date, now time.Time) string {
	date = date.Local()
	if date.After(now) || date.Before(now.AddDate(0, -6, 0)) {
		return date.Format("_2 Jan  2006")
	}
	return date.Format("_2 Jan 15:04")
}
