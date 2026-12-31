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

	// TabWidth is how far apart the file's tab stops are, or 0 for
	// text.DefaultTabWidth.
	TabWidth           int
	tabWidthConfigured bool
	// Indent and IndentSize are what .editorconfig files say of the file's
	// indentation: what it is made of, or text.IndentAuto, and how many
	// columns each level is, or 0.
	Indent     text.Indentation
	IndentSize int
	// Settings is how an output file is written. Of an input file's, only
	// Entab counts.
	Settings

	// IgnoreEditorConfig keeps Configure from doing anything.
	IgnoreEditorConfig bool

	// Fields for controlling version backup
	Purge    bool
	Versions int

	// Encoding is how the file's bytes map to characters. For an input file
	// it is decided as the file is read. For an output file it is set when
	// WriteEncoding asks for one, when the first line above ASCII is written,
	// or when the file switches to UTF-8; until then it follows Source.
	Encoding Encoding
	// Source is the input file an output file replaces, if any.
	Source *File
	// LineBreak is the first LF or CRLF read from an input file, or until
	// there is one BreakCR if a CR has been, and otherwise BreakDefault. Lines
	// with no break of their own are saved with it.
	LineBreak text.LineBreak
	// lastBreak is what ended the line last read from an input file. It is
	// BreakDefault for one split because it was too long.
	lastBreak text.LineBreak
	ending    ending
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

// FileDefaults represents global file defaults
type FileDefaults struct {
	// Settings are for every file written without other options, but for
	// WriteEncoding, which is only for the file opened at start-up.
	Settings
	OldCmds      bool
	Highlighting bool
	Mouse        bool // whether clicks and the wheel are reported, in screen mode
	Space        int
	Initial      string
	Purge        bool
	Versions     int
	// TabWidth is the width that -w gives, or 0.
	TabWidth int
	// IgnoreEditorConfig has no file take settings from .editorconfig files.
	IgnoreEditorConfig bool
	// Theme names the theme for syntax highlighting, or is empty for the
	// default.
	Theme string
	// Shown is set by an option that asks for something to be shown rather
	// than an editing session, as -u does, once it has been. No files are
	// opened.
	Shown bool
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

// NoSession reports whether the command line asked for something to be shown
// rather than an editing session.
func (d *FileDefaults) NoSession() bool {
	return d.Shown || d.ListThemes || d.ListLanguages
}
