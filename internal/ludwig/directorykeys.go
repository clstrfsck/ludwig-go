// The keys with meanings of their own in the frame that lists a directory.

package ludwig

import (
	"os"
	"path/filepath"
	"strings"

	"ludwig-go/internal/files"
	"ludwig-go/internal/terminal"
)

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
	return openFile(frame, ed, filepath.Join(listing.dir, name))
}

// listParent lists the parent of the directory that frame lists, with Dot on
// that directory. It fails if there is no parent.
func listParent(frame *Frame, _ *Editor) (*Frame, bool) {
	dir := frame.listing.dir
	parent := filepath.Dir(dir)
	if parent == dir {
		return frame, false
	}
	return ListDirectory(frame, parent, filepath.Base(dir))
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
		return openFile(frame, ed, path)
	}
	return startFile(frame, ed, path)
}

// helpWithNameIn says what a name given for a file in dir would do.
func helpWithNameIn(dir string) promptHelp {
	return promptHelp{
		ReplyHelp: terminal.ReplyHelp{Check: func(reply string) string {
			_, problem := effectOfNameIn(dir, reply)
			return problem
		}},
		matches: func(_, reply string) replyMatches {
			effect, _ := effectOfNameIn(dir, reply)
			return replyMatches{effect: effect}
		},
	}
}

// effectOfNameIn returns what opening or starting the file that name gives in
// dir would do, or else what is wrong with it. A blank name does nothing.
func effectOfNameIn(dir, name string) (effect, problem string) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", ""
	}
	path, err := files.NameIn(dir, name)
	if err != nil {
		return "", strings.TrimSuffix(err.Error(), ".")
	}
	info, err := os.Stat(path)
	switch {
	case err == nil && info.IsDir():
		return "Lists this directory", ""
	case err == nil:
		return "Opens this file", ""
	case strings.HasSuffix(name, "/") || !files.IsDirectory(filepath.Dir(path)):
		return "", files.NoSuchDirectory
	}
	return "New file", ""
}

func reloadListing(frame *Frame, _ *Editor) (*Frame, bool) {
	return ListDirectory(frame, frame.listing.dir, "")
}

// toggleHidden lists hidden files as well, or leaves them out again.
func toggleHidden(frame *Frame, _ *Editor) (*Frame, bool) {
	_, err := listDirectoryIn(frame, frame, frame.listing.dir, "", !frame.listing.hidden)
	ShowMessage(err)
	return frame, err == nil
}
