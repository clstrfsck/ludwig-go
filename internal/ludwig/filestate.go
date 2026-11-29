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
