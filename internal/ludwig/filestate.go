package ludwig

// FileState is the table of open files. Slot 0 is unused, so a slot number
// of 0 means "no file", as in FrameObject.InputFile and OutputFile.
type FileState struct {
	Files [MaxFiles + 1]*FileObject

	// Frames records the frame each slot is attached to, or nil for the
	// global input and output files, which belong to no frame.
	Frames [MaxFiles + 1]*FrameObject

	// GlobalInput and GlobalOutput are the slots of the files opened with
	// FGI and FGO, or 0 if there are none.
	GlobalInput  int
	GlobalOutput int
}

// Attach records that slot holds frame's input or output file, according to
// the file's own direction.
func (fs *FileState) Attach(slot int, frame *FrameObject) {
	fs.Frames[slot] = frame
	if fs.Files[slot].OutputFlag {
		frame.OutputFile = slot
		frame.outputFile = fs.Files[slot]
	} else {
		frame.InputFile = slot
		frame.inputFile = fs.Files[slot]
	}
}

// DetachInput and DetachOutput clear a frame's input or output file.
func (frame *FrameObject) DetachInput() {
	frame.InputFile = 0
	frame.inputFile = nil
}

func (frame *FrameObject) DetachOutput() {
	frame.OutputFile = 0
	frame.outputFile = nil
}

// InputFileObj and OutputFileObj return the files attached to the frame, or
// nil if it has none.
func (frame *FrameObject) InputFileObj() *FileObject {
	return frame.inputFile
}

func (frame *FrameObject) OutputFileObj() *FileObject {
	return frame.outputFile
}
