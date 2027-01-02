// The colours of a listing of a directory.

package ludwig

import (
	"ludwig-go/internal/files"
	"ludwig-go/internal/highlight"
	"ludwig-go/internal/text"
)

// listingStyles are the terminal styles of the parts of a listing.
type listingStyles struct {
	plain, directory, quiet, broken int
}

// newListingStyles returns the styles for a listing in the theme, or false if
// there is no theme.
func newListingStyles() (listingStyles, bool) {
	if syntaxTheme == nil {
		return listingStyles{}, false
	}
	plain := syntaxTheme.DefaultStyle().FG
	return listingStyles{
		plain:     defaultStyle,
		directory: readableStyle(themeColor(plain, "entity.name.function", "entity.name.type"), highlight.Style{Bold: true}),
		quiet:     readableStyle(themeColor(plain, "comment"), highlight.Style{}),
		broken:    readableStyle(themeRed(), highlight.Style{}),
	}, true
}

// runs returns the coloured runs of the line that lists entry.
func (s listingStyles) runs(entry files.DirEntry) []text.StyleRun {
	broken := entry.Target != "" && !entry.Known
	name := s.plain
	switch {
	case entry.IsDir:
		name = s.directory
	case broken:
		name = s.broken
	case files.IsHidden(entry.Name) || files.IsLeftover(entry.Name):
		name = s.quiet
	}
	runs := []text.StyleRun{{Start: 0, Style: s.quiet}, {Start: listingNameCol - 1, Style: name}}
	if entry.Target != "" && !broken {
		nameEnd := listingNameCol - 1 + len([]rune(shownName(entry)))
		runs = append(runs, text.StyleRun{Start: nameEnd, Style: s.quiet})
	}
	return runs
}
