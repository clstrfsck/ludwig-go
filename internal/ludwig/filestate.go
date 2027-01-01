package ludwig

import (
	"cmp"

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
// the file's own direction. The frame is indented as its main file is. If the
// file is to have all tabs or no tabs, from -t or -T, so is new indentation in
// the frame.
func (fs *FileState) Attach(slot int, frame *Frame) {
	fs.Frames[slot] = frame
	frame.hadFile = true
	configure(fs.Files[slot])
	if fs.Files[slot].OutputFlag {
		frame.OutputFile = slot
		frame.outputFile = fs.Files[slot]
	} else {
		frame.InputFile = slot
		frame.inputFile = fs.Files[slot]
	}
	frame.followFile(frame.mainFile())
	frame.indentAs(fs.Files[slot].Entab)
}

// mainFile returns the file that decides the frame's language and indentation:
// its input file, or for a new file, its output file, or nil if it has neither.
func (frame *Frame) mainFile() *files.File {
	return cmp.Or(frame.inputFile, frame.outputFile)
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

// followFile gives frame the tab width of fyle, one of its files, and the
// indentation and tab stops that .editorconfig files say fyle has, unless the
// user has chosen others. Indentation that -t or -T set for a file the frame no
// longer has goes back to what it was.
func (frame *Frame) followFile(fyle *files.File) {
	frame.SetTabWidth(fyle.TabWidth)
	if out := frame.outputFile; out != nil {
		out.UseTabWidthOf(fyle)
	}

	if frame.indentFrom == chosenByOption && !frame.hasEntabOption() {
		frame.Indent, frame.indentFrom = frame.indentBeforeOption, frame.indentBeforeOptionFrom
	}
	if frame.indentFrom == chosenByEditorConfig {
		frame.Indent, frame.indentFrom = Defaults.Indent, Defaults.indentFrom
	}
	if fyle.Indent != text.IndentAuto && frame.indentFrom < chosenByOption {
		frame.Indent, frame.indentFrom = fyle.Indent, chosenByEditorConfig
	}
	if frame.tabStopsFrom == chosenByEditorConfig {
		frame.TabStops, frame.tabStopsFrom = Defaults.TabStops, Defaults.tabStopsFrom
	}
	if fyle.IndentSize != 0 && frame.tabStopsFrom != chosenByUser {
		frame.TabStops, frame.tabStopsFrom = regularTabStops(fyle.IndentSize), chosenByEditorConfig
	}
}

// indentAs has new indentation match a file converted as entab says.
func (frame *Frame) indentAs(entab files.Entab) {
	if entab == files.EntabAuto {
		return
	}
	if frame.indentFrom != chosenByOption {
		frame.indentBeforeOption, frame.indentBeforeOptionFrom = frame.Indent, frame.indentFrom
	}
	frame.Indent, frame.indentFrom = text.IndentTabs, chosenByOption
	if entab == files.EntabNever {
		frame.Indent = text.IndentSpaces
	}
}

// hasEntabOption reports whether either of the frame's files has -t or -T.
func (frame *Frame) hasEntabOption() bool {
	in, out := frame.inputFile, frame.outputFile
	return in != nil && in.Entab != files.EntabAuto || out != nil && out.Entab != files.EntabAuto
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
