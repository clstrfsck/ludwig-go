// Opening files that the user chooses outside the editor.

package ludwig

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"ludwig-go/internal/text"
)

// openFiles edits each of the files names, given by their full names, and
// returns the frame of the last, or the current frame if none could be opened.
// It reports whether all of them were opened.
func openFiles(frame *Frame, ed *Editor, names []string) (*Frame, bool) {
	var failed []string
	for _, name := range names {
		opened, ok := openFile(frame, ed, name)
		if !ok {
			failed = append(failed, filepath.Base(name))
			continue
		}
		frame = opened
	}
	if len(failed) > 0 && len(names) > 1 {
		// Showing the frame clears the reasons given for the others.
		Screen.Fixup(frame)
		ShowMessage(text.Error(fmt.Sprintf("Could not open %s.", strings.Join(failed, ", "))))
	}
	return frame, len(failed) == 0
}

// openFile edits a file in the frame that has it already, in the current frame
// if that is empty, or in a new one named after the file.
func openFile(current *Frame, ed *Editor, name string) (*Frame, bool) {
	fs := ed.Files()
	if info, err := os.Stat(name); err == nil && info.IsDir() {
		ShowMessage(text.Error(fmt.Sprintf("(%s) is a directory", name)))
		return current, false
	}
	if frame := fs.frameEditing(name); frame != nil {
		if frame == current {
			return current, true
		}
		return FrameEdit(current, frame.Span.Name)
	}
	target := current
	if !isBlank(current) {
		var ok bool
		if target, ok = FrameEdit(current, unusedFrameName(filepath.Base(name))); !ok {
			return current, false
		}
	}
	if err := fs.editFile(target, func() ([]string, error) { return []string{name}, nil }, true); err != nil {
		ShowMessage(err)
		if target != current {
			ShowMessage(frameKill(current, ed.codeStore(), target.Span.Name))
		}
		return current, false
	}
	return target, true
}

// isBlank reports whether frame has nothing in it and no files, so that a file
// can be edited there.
func isBlank(frame *Frame) bool {
	return frame.InputFile == 0 && frame.OutputFile == 0 &&
		!frame.Options.Has(text.OptSpecialFrame) && !refusesEdits(frame) && frame.FirstLine().Next() == nil
}

// frameEditing returns the frame that reads or writes the file name, or nil.
func (fs *FileState) frameEditing(name string) *Frame {
	wanted, err := os.Stat(name)
	if err != nil {
		return nil
	}
	for span := range spans.frames() {
		for _, slot := range []int{span.Frame.OutputFile, span.Frame.InputFile} {
			if slot == 0 || fs.Files[slot] == nil {
				continue
			}
			if info, err := os.Stat(fs.Files[slot].Filename); err == nil && os.SameFile(info, wanted) {
				return span.Frame
			}
		}
	}
	return nil
}

// unusedFrameName returns the name for a new frame for a file, numbered if a
// frame or span has it.
func unusedFrameName(file string) string {
	base := []rune(strings.TrimSpace(strings.ToUpper(file)))
	suffix := ""
	for n := 2; ; n++ {
		name := string(base[:min(len(base), nameLen-len(suffix))]) + suffix
		if _, found := spans.find(name); !found {
			return name
		}
		suffix = fmt.Sprintf("-%d", n)
	}
}
