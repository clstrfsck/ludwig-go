// The frame that lists a directory.

package ludwig

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"

	"ludwig-go/internal/files"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// DirectoryFrameName is the name of the frame that FD lists directories in.
const DirectoryFrameName = "FILEDIR"

// MsgNotAnOrdinaryFile is shown for an entry that is neither a file with text
// to edit nor a directory, such as a pipe.
const MsgNotAnOrdinaryFile text.Error = "That is not an ordinary file."

const (
	parentEntry = ".."

	// Each entry in a listing has its size, its date and its name, which start
	// at the same columns on every line.
	listingSizeCells = 7
	listingDateCells = 12
	listingNameCol   = listingSizeCells + 2 + listingDateCells + 2 + 1
)

// directoryListing is the directory a frame lists. Its entries are on the
// lines after the first, in order.
type directoryListing struct {
	dir     string
	entries []files.DirEntry
	lines   []string // the frame's text
	readAt  time.Time
	hidden  bool // whether hidden files are listed
	// places is where Dot was in each directory the frame has listed, by the
	// directory's full name.
	places map[string]listingPlace
}

// listingPlace is the entry that Dot was on, or "" for none, and its line.
type listingPlace struct {
	name string
	line int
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

// lineToReturnTo returns the number of the line for Dot to go back to: that of
// the entry it was on, or the one after that in order if it has gone, or that of
// the first entry if the directory has not been listed before.
func (l *directoryListing) lineToReturnTo() int {
	place, visited := l.places[l.dir]
	if !visited {
		return l.firstLine()
	}
	if nr := l.lineOf(place.name); nr != 0 {
		return nr
	}
	last := len(l.entries) + 1
	if place.name == "" {
		return min(place.line, last)
	}
	for i, entry := range l.entries {
		if entry.Name != parentEntry && files.CompareNames(entry.Name, place.name) > 0 {
			return i + 2
		}
	}
	return last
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
	return listDirectory(current, dir, file)
}

// ListDirectory lists the directory dir, given by its full name, and returns
// the frame it is listed in. If it cannot be listed, it says why and returns
// current.
func ListDirectory(current *Frame, dir string) *Frame {
	frame, _ := showListingOf(current, dir, "")
	return frame
}

// listDirectory is openDirectory for the full name of a directory. Dot goes to
// the entry name if there is one, and otherwise back to where it last was in
// the directory.
func listDirectory(current *Frame, dir, name string) (*Frame, error) {
	hidden := false
	if span, found := spans.find(DirectoryFrameName); found && span.Frame != nil && span.Frame.listing != nil {
		hidden = span.Frame.listing.hidden
	}
	listing, err := readListing(dir, hidden)
	if err != nil {
		return current, err
	}
	frame, err := directoryFrame(current)
	if err != nil {
		return current, err
	}
	listing.places = map[string]listingPlace{}
	if old := frame.listing; old != nil {
		dotLine := frame.Dot.Line.Number()
		listing.places = old.places
		listing.places[old.dir] = listingPlace{old.nameAt(dotLine), dotLine}
	}
	nr := listing.lineOf(name)
	if nr == 0 {
		nr = listing.lineToReturnTo()
	}
	frame.showListing(listing, nr)
	return frame, nil
}

// frameKey is what a key does in a frame that gives it a meaning of its own.
// It returns the frame the editor is left in and whether it succeeded.
type frameKey func(frame *Frame, ed *Editor) (*Frame, bool)

// directoryKeys are the keys with meanings of their own in a frame that lists
// a directory. A terminal's Backspace key sends DEL.
var directoryKeys = map[int]frameKey{
	terminal.CR:  openEntryAtDot,
	terminal.BS:  listParent,
	terminal.DEL: listParent,
	'n':          startFileInListing,
	'g':          reloadListing,
	'.':          toggleHidden,
}

// ownKey returns what key does in frame, or nil if it does what it is bound to
// as in any other.
func (frame *Frame) ownKey(key int) frameKey {
	if frame.listing == nil {
		return nil
	}
	return directoryKeys[key]
}

// openEntryAtDot edits the file on Dot's line, or lists the directory.
func openEntryAtDot(frame *Frame, ed *Editor) (*Frame, bool) {
	listing := frame.listing
	name := listing.nameAt(frame.Dot.Line.Number())
	switch name {
	case "":
		return frame, false
	case parentEntry:
		return listParent(frame, ed)
	}
	return openPath(frame, ed, filepath.Join(listing.dir, name))
}

// openPath edits the file path, or lists it in frame if it is a directory.
func openPath(frame *Frame, ed *Editor, path string) (*Frame, bool) {
	info, err := os.Stat(path)
	if err == nil && info.IsDir() {
		return showListingOf(frame, path, "")
	}
	if err == nil && !info.Mode().IsRegular() {
		// Opening a pipe would wait for something to write to it.
		ShowMessage(MsgNotAnOrdinaryFile)
		return frame, false
	}
	return openFile(frame, ed, path)
}

// listParent lists the parent of the directory that frame lists, with Dot on
// that directory. It fails if there is no parent.
func listParent(frame *Frame, _ *Editor) (*Frame, bool) {
	dir := frame.listing.dir
	parent := filepath.Dir(dir)
	if parent == dir {
		return frame, false
	}
	return showListingOf(frame, parent, filepath.Base(dir))
}

// startFileInListing prompts for the name of a new file in the directory that
// frame lists, and edits it. If there is one already, it opens that.
func startFileInListing(frame *Frame, ed *Editor) (*Frame, bool) {
	dir := frame.listing.dir
	str, length := Screen.getLineP(frame, CmdTable.Prompts[FilePrompt], 1, 1, helpWithNameIn(dir))
	if terminal.Interrupted() {
		return frame, false
	}
	reply := strings.TrimSpace(str.Slice(1, length))
	if reply == "" {
		return frame, true
	}
	path, err := files.NameIn(dir, reply)
	if err != nil {
		ShowMessage(err)
		return frame, false
	}
	if _, err := os.Stat(path); err == nil {
		return openPath(frame, ed, path)
	}
	return startFile(frame, ed, path)
}

// helpWithNameIn says what a name given for a file in dir would do.
func helpWithNameIn(dir string) promptHelp {
	return promptHelp{
		ReplyHelp: terminal.ReplyHelp{Check: func(reply string) string {
			if strings.TrimSpace(reply) == "" {
				return ""
			}
			return files.CheckNameIn(dir, reply)
		}},
		matches: func(_, reply string) replyMatches {
			path, err := files.NameIn(dir, reply)
			if err != nil || strings.TrimSpace(reply) == "" || files.CheckNameIn(dir, reply) != "" {
				return replyMatches{}
			}
			info, err := os.Stat(path)
			switch {
			case err != nil:
				return replyMatches{effect: "New file"}
			case info.IsDir():
				return replyMatches{effect: "Lists this directory"}
			}
			return replyMatches{effect: "Opens this file"}
		},
	}
}

func reloadListing(frame *Frame, _ *Editor) (*Frame, bool) {
	err := frame.readListingAgain()
	ShowMessage(err)
	return frame, err == nil
}

// toggleHidden lists hidden files as well, or leaves them out again.
func toggleHidden(frame *Frame, ed *Editor) (*Frame, bool) {
	listing := frame.listing
	listing.hidden = !listing.hidden
	_, ok := reloadListing(frame, ed)
	if !ok {
		listing.hidden = !listing.hidden
	}
	return frame, ok
}

// readListingAgain brings the frame's listing up to date. If the directory
// cannot be read, the listing stays as it was.
func (frame *Frame) readListingAgain() error {
	_, err := listDirectory(frame, frame.listing.dir, "")
	return err
}

func showListingOf(frame *Frame, dir, name string) (*Frame, bool) {
	frame, err := listDirectory(frame, dir, name)
	ShowMessage(err)
	return frame, err == nil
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

func readListing(dir string, hidden bool) (*directoryListing, error) {
	now := time.Now()
	entries, err := files.ReadDirectory(dir, hidden)
	if err != nil {
		return nil, err
	}
	if filepath.Dir(dir) != dir {
		entries = append([]files.DirEntry{{Name: parentEntry, IsDir: true}}, entries...)
	}
	listing := &directoryListing{dir: dir, entries: entries, hidden: hidden, readAt: now}
	listing.lines = listing.text(now)
	return listing, nil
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
	if last := frame.LastLine().Prev(); last != nil {
		text.MarksSqueeze(frame.FirstLine(), 1, frame.LastLine(), 1)
		text.LinesExtract(frame.FirstLine(), last)
	}
	var lines []*text.Line
	for _, s := range listing.lines {
		lines = append(lines, listingLine(s))
	}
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
	lines := []string{printable(l.dir)}
	for _, entry := range l.entries {
		size, date := "", ""
		if entry.Known {
			date = shownDate(entry.ModTime, now)
		}
		if entry.Regular {
			size = shownSize(entry.Size)
		}
		lines = append(lines, fmt.Sprintf("%*s  %*s  %s", listingSizeCells, size, listingDateCells, date, shownName(entry)+shownTarget(entry)))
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

func shownTarget(entry files.DirEntry) string {
	if entry.Target == "" {
		return ""
	}
	return " -> " + printable(entry.Target)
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
