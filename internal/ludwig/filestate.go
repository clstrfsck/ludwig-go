package ludwig

import (
	"ludwig-go/internal/files"
	"ludwig-go/internal/text"
)

// FileState is the table of open files. Slot 0 is unused, so a slot number
// of 0 means "no file", as in Frame.InputFile and OutputFile.
type FileState struct {
	Files [maxFiles + 1]*files.File

	// Frames records the frame each slot is attached to, or nil for the
	// global input and output files, which belong to no frame.
	Frames [maxFiles + 1]*Frame

	// GlobalInput and GlobalOutput are the slots of the files opened with
	// FGI and FGO, or 0 if there are none.
	GlobalInput  int
	GlobalOutput int
}

// warnOfSplitLines tells the user, once for each file, that lines of it too
// long for the editor have been split, before saving makes that permanent.
// The command loop calls it before it settles the screen, which keeps a
// message there until the next key.
func (fs *FileState) warnOfSplitLines() {
	for _, f := range fs.Files {
		if f != nil && f.FirstSplitLine != 0 && !f.SplitWarned {
			showMessageText(files.SplitMessage(f))
			f.SplitWarned = true
		}
	}
}

// warnOfUnhighlightedFrames tells the user, once for each frame, that it
// was too large to highlight. The command loop calls it with
// warnOfSplitLines, since the frame may have been read before the screen
// could show a message.
func (fs *FileState) warnOfUnhighlightedFrames() {
	for _, frame := range fs.Frames {
		if frame != nil && frame.tooLargeToHighlight {
			ShowMessage(MsgTooLargeToHighlight)
			frame.tooLargeToHighlight = false
		}
	}
}

// Attach records that slot holds frame's input or output file, according to
// the file's own direction. If the file is to have all tabs or no tabs, from -t
// or -T, so is new indentation in the frame.
func (fs *FileState) Attach(slot int, frame *Frame) {
	fs.Frames[slot] = frame
	configure(fs.Files[slot])
	frame.indentAs(fs.Files[slot].Entab)
	if fs.Files[slot].OutputFlag {
		frame.OutputFile = slot
		frame.outputFile = fs.Files[slot]
	} else {
		frame.InputFile = slot
		frame.inputFile = fs.Files[slot]
	}
}

// followsEditorConfig is set by FollowEditorConfig.
var followsEditorConfig bool

// FollowEditorConfig has files that are opened from then on take settings from
// .editorconfig files. It is not for batch mode, where a procedure is to do the
// same whatever is in the directories above.
func FollowEditorConfig() {
	followsEditorConfig = true
}

func configure(fyle *files.File) {
	if followsEditorConfig {
		fyle.Configure()
	}
}

// indentAs has new indentation match a file converted as entab says.
func (frame *Frame) indentAs(entab files.Entab) {
	switch entab {
	case files.EntabAlways:
		frame.Indent = text.IndentTabs
	case files.EntabNever:
		frame.Indent = text.IndentSpaces
	}
}

// detachInput and DetachOutput clear a frame's input or output file.
func (frame *Frame) detachInput() {
	frame.InputFile = 0
	frame.inputFile = nil
}

func (frame *Frame) detachOutput() {
	frame.OutputFile = 0
	frame.outputFile = nil
	frame.settingsChanged = false
}

// inputFileObj and OutputFileObj return the files attached to the frame, or
// nil if it has none.
func (frame *Frame) inputFileObj() *files.File {
	return frame.inputFile
}

func (frame *Frame) outputFileObj() *files.File {
	return frame.outputFile
}

// editedFileObj returns the file that frame is said to edit: the one it is
// written to, or else the one it is read from, or nil if it has neither.
func (frame *Frame) editedFileObj() *files.File {
	if f := frame.outputFileObj(); f != nil {
		return f
	}
	return frame.inputFileObj()
}
