// Opening files that the user chooses outside the editor.

package ludwig

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"ludwig-go/internal/files"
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

// MsgNotAnOrdinaryFile is shown for something that is neither a file with text
// to edit nor a directory, such as a pipe.
const MsgNotAnOrdinaryFile text.Error = "That is not an ordinary file."

// openFile edits a file in the frame that has it already, in the current frame
// if that is empty, or in a new one named after the file. If name is that of a
// directory, it lists that.
func openFile(current *Frame, ed *Editor, name string) (*Frame, bool) {
	if info, err := os.Stat(name); err == nil {
		if info.IsDir() {
			listed, ok := ListDirectory(current, name, "")
			if ok {
				recorder.openedDirectory(name)
			}
			return listed, ok
		}
		if !info.Mode().IsRegular() {
			// Opening a pipe would wait for something to write to it.
			ShowMessage(MsgNotAnOrdinaryFile)
			return current, false
		}
	}
	return openWith(current, ed, name, false, func(target *Frame) error {
		return ed.Files().editFile(target, func() ([]string, error) { return []string{name}, nil }, true)
	})
}

// startFile is openFile for a file that does not exist yet.
func startFile(current *Frame, ed *Editor, name string) (*Frame, bool) {
	return openWith(current, ed, name, true, func(target *Frame) error {
		return ed.Files().openOutput(target, func() ([]string, error) { return []string{name}, nil })
	})
}

// openWith chooses the frame for a file as openFile does, and calls open to
// give the file to a frame that does not have it. isNew is whether the file is yet to be made.
func openWith(current *Frame, ed *Editor, name string, isNew bool, open func(*Frame) error) (*Frame, bool) {
	if frame := ed.Files().frameEditing(name); frame != nil {
		if frame == current {
			return current, true
		}
		moved, ok := FrameEdit(current, frame.Span.Name)
		if ok {
			if ed.Files().editsOnly(moved, name) {
				recorder.openedFile(moved, name, true, isNew)
			} else {
				recorder.openedFrame(moved)
			}
		}
		return moved, ok
	}
	target := current
	if !isBlank(current) {
		var ok bool
		if target, ok = FrameEdit(current, unusedFrameName(filepath.Base(name))); !ok {
			return current, false
		}
	}
	if err := open(target); err != nil {
		ShowMessage(err)
		if target != current {
			ShowMessage(frameKill(current, ed.codeStore(), target.Span.Name))
		}
		return current, false
	}
	recorder.openedFile(target, name, target != current, isNew)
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
	for span := range spans.frames() {
		for _, slot := range []int{span.Frame.OutputFile, span.Frame.InputFile} {
			if slot != 0 && isFileNamed(fs.Files[slot], name) {
				return span.Frame
			}
		}
	}
	return nil
}

// isFileNamed reports whether file, which may be nil, is the file name. A new file is not on
// the disk until it is saved, so it is known by its name.
func isFileNamed(file *files.File, name string) bool {
	if file == nil {
		return false
	}
	wanted, err := os.Stat(name)
	if err != nil {
		return file.Filename == name
	}
	info, err := os.Stat(file.Filename)
	return err == nil && os.SameFile(info, wanted)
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
