package ludwig

import (
	"bufio"
	"os"
)

// File limits and messages
const (
	FileNameLen                 = 1024 // Default length of file name (FILENAME_MAX varies by OS)
	MsgFileAlreadyInUse   Error = "File already in use."
	MsgFileAlreadyOpen    Error = "File already open."
	MsgNoFileOpen         Error = "No file open."
	MsgNoMoreFilesAllowed Error = "No more files are allowed."
	MsgNotEnoughInputLeft Error = "Not enough input left to satisfy request."
	MsgNotInputFile       Error = "File is not an input file."
	MsgNotOutputFile      Error = "File is not an output file."
	MsgWritingFile        Error = "Writing File."
	MsgLoadingFile        Error = "Loading File."
	MsgSavingFile         Error = "Saving File."
	MsgNoOutput           Error = "This Frame has no Output File attached."
	MsgNotModified        Error = "This Frame has not been modified."
)

// ParseKind represents different parsing contexts
type ParseKind int

const (
	ParseCommand ParseKind = iota
	ParseInput
	ParseOutput
	ParseEdit
	ParseStdin
	ParseExecute
)

// File represents a file object
type File struct {
	// Fields for "FILE.PAS" only
	Valid     bool
	FirstLine *Line
	LastLine  *Line
	LineCount int

	// Fields set by "FILESYS", read by "FILE"
	OutputFlag bool
	Eof        bool
	Filename   string
	LCounter   int

	// Fields for "FILESYS" only
	Memory         string
	Tnm            string
	Entab          bool
	Create         bool
	OsFile         *os.File
	Reader         *bufio.Reader
	Mode           int
	PreviousFileId int64

	// Fields for controlling version backup
	Purge    bool
	Versions int
}

// FileDefaults represents global file defaults
type FileDefaults struct {
	OldCmds      bool
	Highlighting bool
	Entab        bool
	Space        int
	Initial      string
	Purge        bool
	Versions     int
	TabWidth     int
}
