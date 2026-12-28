// What a listing of a directory holds, and its text.

package ludwig

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"ludwig-go/internal/files"
)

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

// listingPlace is the entry that Dot was on, with no name if it was on none,
// and its line.
type listingPlace struct {
	entry files.DirEntry
	line  int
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
	return l.entryAt(nr).Name
}

func (l *directoryListing) entryAt(nr int) files.DirEntry {
	if nr < 2 || nr-2 >= len(l.entries) {
		return files.DirEntry{}
	}
	return l.entries[nr-2]
}

// lineToReturnTo returns the number of the line for Dot to go back to: that of
// the entry it was on, or the one after that in order if it has gone, or that of
// the first entry if the directory has not been listed before.
func (l *directoryListing) lineToReturnTo() int {
	place, visited := l.places[l.dir]
	if !visited {
		return l.firstLine()
	}
	if nr := l.lineOf(place.entry.Name); nr != 0 {
		return nr
	}
	last := len(l.entries) + 1
	if place.entry.Name == "" {
		return min(place.line, last)
	}
	for i, entry := range l.entries {
		if entry.Name != parentEntry && files.CompareEntries(entry, place.entry) > 0 {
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

func readListing(dir string, hidden bool) (*directoryListing, error) {
	now := time.Now()
	entries, err := files.ReadDirectory(dir, hidden)
	if err != nil {
		return nil, err
	}
	if filepath.Dir(dir) != dir {
		entries = append([]files.DirEntry{{Name: parentEntry, IsDir: true}}, entries...)
	}
	listing := &directoryListing{dir: dir, entries: entries, hidden: hidden, readAt: now, places: map[string]listingPlace{}}
	listing.lines = listing.text(now)
	return listing, nil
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
