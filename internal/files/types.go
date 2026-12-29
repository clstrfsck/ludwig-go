package files

import (
	"bufio"
	"ludwig-go/internal/text"
	"os"
)

// File limits and messages
const (
	FileNameLen                      = 1024 // Default length of file name (FILENAME_MAX varies by OS)
	MsgFileAlreadyInUse   text.Error = "File already in use."
	MsgFileAlreadyOpen    text.Error = "File already open."
	MsgNoFileOpen         text.Error = "No file open."
	MsgNoMoreFilesAllowed text.Error = "No more files are allowed."
	MsgNotEnoughInputLeft text.Error = "Not enough input left to satisfy request."
	MsgNotInputFile       text.Error = "File is not an input file."
	MsgNotOutputFile      text.Error = "File is not an output file."
	MsgWritingFile        text.Error = "Writing file."
	MsgLoadingFile        text.Error = "Loading file."
	MsgSavingFile         text.Error = "Saving file."
	MsgNoOutput           text.Error = "This frame has no output file attached."
	MsgNotModified        text.Error = "This frame has not been modified."
)

// ParseKind represents different parsing contexts
type ParseKind int

// The command-line parse kinds, naming how a file argument is to be opened.
const (
	ParseCommand ParseKind = iota
	ParseInput
	ParseOutput
	ParseEdit
	ParseStdin
	ParseExecute
	// ParseGlobalInput opens the global input file, as ParseInput opens a
	// frame's, but without -L, since no frame shows the file.
	ParseGlobalInput
)

// File represents a file object
type File struct {
	// Fields for "FILE.PAS" only
	Valid bool
	// Pending holds lines read ahead from an input file that have not yet
	// been taken into a frame.
	Pending []*text.Line

	// Fields set by "FILESYS", read by "FILE"
	OutputFlag bool
	EOF        bool
	Filename   string
	LCounter   int

	// Fields for "FILESYS" only
	Memory         string
	Tnm            string
	Entab          Entab
	Create         bool
	OsFile         *os.File
	Reader         *bufio.Reader
	Mode           int
	PreviousFileID int64

	// writer buffers an output file's lines. It is made on the first write
	// and dropped whenever OsFile is replaced, so anything that uses OsFile
	// directly must flush it first.
	writer *bufio.Writer
	// encoded is Write's buffer for a line's bytes, kept between lines.
	encoded []byte
	// decoded is Read's buffer for a line's characters, kept between lines.
	decoded *text.Str
	// Blocks holds the text of the lines read from the file.
	Blocks text.Blocks

	// Fields for controlling version backup
	Purge    bool
	Versions int

	// Encoding is how the file's bytes map to characters. For an input file
	// it is decided as the file is read. For an output file it is set when
	// -U asks for UTF-8, when the first line above ASCII is written, or when
	// the file switches to UTF-8; until then it follows Source.
	Encoding Encoding
	// Source is the input file an output file replaces, if any.
	Source *File
	// TabIndented records that an input file has had a line whose leading
	// whitespace includes a tab.
	TabIndented bool
	// LineBreak is the first LF or CRLF read from an input file, or
	// BreakDefault until there is one. Lines with no break of their own are
	// saved with it.
	LineBreak text.LineBreak
	// lastBreak is what ended the line last read from an input file. It is
	// BreakDefault for one split because it was too long.
	lastBreak text.LineBreak
	// unended records that the line last written to an output file has no
	// line break, so that one must go before any other line.
	unended bool
	// SwitchedFor is the character that made a Latin-1 output switch to
	// UTF-8, or 0 if it has not switched.
	SwitchedFor rune
	// Language is the language -L gave for highlighting the file, or empty
	// for one chosen from the file's name and contents.
	Language string
	// SplitLines counts the lines of an input file too long for the editor,
	// each of which Read splits into lines of text.MaxStrLen characters.
	// FirstSplitLine is the number of the first, and SplitWarned records
	// that the user has been told.
	SplitLines     int
	FirstSplitLine int
	SplitWarned    bool
}

// Entab says when leading spaces in an output file are written as tabs, and
// whether files have tabs at all.
type Entab int

// The entab settings.
const (
	// EntabAuto entabs an output file whose input file is indented with
	// tabs, so that editing a file keeps its style of indentation.
	EntabAuto Entab = iota
	// EntabAlways is set by -t.
	EntabAlways
	// EntabNever is set by -T. Tabs become spaces, both as an input file is
	// read and as an output file is written.
	EntabNever
)

// FileDefaults represents global file defaults
type FileDefaults struct {
	OldCmds      bool
	Highlighting bool
	Mouse        bool // whether clicks and the wheel are reported, in screen mode
	Entab        Entab
	Space        int
	Initial      string
	Purge        bool
	Versions     int
	TabWidth     int
	// Theme names the theme for syntax highlighting, or is empty for the
	// default.
	Theme string
	// ListThemes is set by "-C list", which asks for the names of the
	// themes rather than an editing session. No files are opened.
	ListThemes bool
	// ListLanguages is set by "-L list", which asks for the names of the
	// languages -L takes, in the same way.
	ListLanguages bool
	// Directory is the full name of the directory given on the command line
	// in place of a file, to be listed, or empty.
	Directory string
}
