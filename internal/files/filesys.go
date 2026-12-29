// The File interface for Go.

package files

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"ludwig-go/internal/text"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// removeBackupFiles removes backup files in the specified range
func removeBackupFiles(backupFile string, versions []int64, start, end int) {
	for i := start; i < end; i++ {
		fileName := backupFile + strconv.FormatInt(versions[i], 10)
		_ = os.Remove(fileName)
	}
}

// createOpen opens a file for input or creates a file for output
func createOpen(fyle *File, rfyle *File, ordinaryOpen bool) error {
	fyle.LCounter = 0
	if !fyle.OutputFlag { // open file for reading
		if fyle.Filename == "" {
			return text.ErrQuiet
		}
		if !ordinaryOpen { // really executing a command
			osFile := openCommand(fyle.Filename)
			if osFile == nil {
				return text.Error("Cannot create pipe")
			}
			fyle.OsFile = osFile
			fyle.Reader = bufio.NewReader(fyle.OsFile)
		} else {
			if !expandFilename(&fyle.Filename) {
				return fmt.Errorf("Error in filename (%s)", fyle.Filename)
			}
			fs := stat(fyle.Filename)
			if !fs.Valid || fs.IsDir {
				return text.ErrQuiet
			}
			f, err := os.Open(fyle.Filename)
			if err != nil || f == nil {
				return text.ErrQuiet
			}
			fyle.OsFile = f
			fyle.Reader = bufio.NewReader(fyle.OsFile)
			fyle.Mode = fs.Mode
			fyle.PreviousFileID = fs.Mtime
		}
		fyle.EOF = false
	} else { // otherwise open new file for output
		fyle.unended = false
		var related string
		if rfyle != nil {
			related = rfyle.Filename
			fyle.Source = rfyle
		}
		if fyle.Filename == "" { // default to related filename
			fyle.Filename = related
		}
		if fyle.Filename == "" {
			return text.ErrQuiet
		} else if !expandFilename(&fyle.Filename) {
			return fmt.Errorf("Error in filename (%s)", fyle.Filename)
		}
		// if the file given is a directory create a filename using the input
		// filename in the given directory
		fs := stat(fyle.Filename)
		if fs.Valid && fs.IsDir && related != "" {
			// Get the filename from the related name
			copyFilename(related, &fyle.Filename)
			fs = stat(fyle.Filename)
		}
		if fs.Valid {
			// if we wanted to create a new file then complain
			if fyle.Create {
				return fmt.Errorf("File (%s) already exists", fyle.Filename)
			}
			// check that the file we may overwrite is not a directory
			if fs.IsDir {
				return fmt.Errorf("File (%s) is a directory", fyle.Filename)
			}
			// check that we can write over the current version
			if !fileWriteable(fyle.Filename) {
				return fmt.Errorf("Write access to file (%s) is denied", fyle.Filename)
			}
			fyle.Mode = fs.Mode
			fyle.PreviousFileID = fs.Mtime
		} else {
			fyle.Mode = 0666 & fileMask()
			fyle.PreviousFileID = 0
		}
		// now create the temporary name
		uniq := 0
		target := linkTarget(fyle.Filename)
		fyle.Tnm = target + "-lw"
		for fileExists(fyle.Tnm) {
			uniq++
			fyle.Tnm = target + "-lw" + strconv.Itoa(uniq)
		}
		f, err := os.OpenFile(fyle.Tnm, os.O_RDWR|os.O_CREATE, 0600)
		if err != nil || f == nil {
			return fmt.Errorf("Error opening (%s) as output", fyle.Tnm)
		}
		fyle.OsFile = f
		fyle.writer = nil
	}
	return nil
}

func (fyle *File) output() *bufio.Writer {
	if fyle.writer == nil {
		fyle.writer = bufio.NewWriter(fyle.OsFile)
	}
	return fyle.writer
}

// Flush writes out the lines Write has buffered, for a reader of the file
// that does not go through it. Close flushes an output file itself.
func (fyle *File) Flush() error {
	if fyle.writer == nil {
		return nil
	}
	return fyle.writer.Flush()
}

// Close closes a file
// Action is an integer interpreted as follows:
//
//	0 : close
//	1 : close and delete
//	2 : process the file as if closing it, but do not close it
//
// The msgs parameter indicates whether we want to be told about what is going on
func Close(fyle *File, action int, msgs bool) error {
	if !fyle.OutputFlag {
		// reap any children
		reapChildren()
		// an ordinary input file, just close
		if err := fyle.OsFile.Close(); err != nil {
			return text.ErrQuiet
		}
		if msgs {
			plural := "s"
			if fyle.LCounter == 1 {
				plural = ""
			}
			split := ""
			if fyle.SplitLines > 0 {
				split = fmt.Sprintf("; %d over %d characters split", fyle.SplitLines, text.MaxStrLen)
			}
			showMessage(fmt.Sprintf("File %s closed (%d line%s read%s).",
				fyle.Filename, fyle.LCounter, plural, split))
		}
		return nil
	}

	// an output file to close
	if action != 1 {
		if err := fyle.Flush(); err != nil {
			return fmt.Errorf("Error writing (%s): %w", fyle.Tnm, err)
		}
	}
	if action != 2 && fyle.OsFile.Close() != nil {
		return text.ErrQuiet
	}
	if action == 1 {
		// remove the file
		if os.Remove(fyle.Tnm) == nil {
			if msgs {
				showMessage(fmt.Sprintf("Output file %s deleted.", fyle.Tnm))
			}
			return nil
		}
		return text.ErrQuiet
	}

	// check that another file hasn't been created while we were editing
	// with the name we are going to use as the output name
	fs := stat(fyle.Filename)
	if fs.Valid && fs.Mtime != fyle.PreviousFileID {
		showMessage(fmt.Sprintf("%s was modified by another process", fyle.Filename))
	}

	target := linkTarget(fyle.Filename)
	tname := target + "~"
	var maxVnum int64
	if fyle.Purge {
		versions := listBackups(tname)
		if fyle.Versions <= 0 {
			// Just remove all of them in this case
			removeBackupFiles(tname, versions, 0, len(versions))
		} else {
			// Work out how many to retain, and how many to remove
			toRetain := fyle.Versions - 1
			if len(versions) > toRetain {
				toRemove := len(versions) - toRetain
				removeBackupFiles(tname, versions, 0, toRemove)
			}
		}
		if len(versions) > 0 {
			maxVnum = versions[len(versions)-1]
		}
	} else {
		versions := listBackups(tname)
		if len(versions) > 0 && len(versions) >= fyle.Versions {
			// Remove just one file
			removeBackupFiles(tname, versions, 0, 1)
		}
		if len(versions) > 0 {
			maxVnum = versions[len(versions)-1]
		}
	}

	// Perform Backup on original file if -
	//    a. fyle->versions != 0
	// or b. doing single backup and backup already done at least once
	if fyle.Versions != 0 || (!fyle.Purge && maxVnum != 0) {
		// does the real file already exist?
		if fileExists(target) {
			// try to rename current file to backup
			temp := tname + strconv.FormatInt(maxVnum+1, 10)
			_ = os.Rename(target, temp)
		}
	}

	// now rename the temp file to the real thing
	chmod(fyle.Tnm, fyle.Mode&0777)
	if os.Rename(fyle.Tnm, target) != nil {
		return fmt.Errorf("Cannot rename %s to %s", fyle.Tnm, target)
	}
	if msgs {
		plural := "s"
		if fyle.LCounter == 1 {
			plural = ""
		}
		showMessage(fmt.Sprintf("File %s created (%d line%s written).",
			fyle.Filename, fyle.LCounter, plural))
	}
	// Time to set the memory, if it's required and we aren't writing in
	// one of the global tmp directories
	if !strings.HasPrefix(fyle.Filename, "/tmp/") &&
		!strings.HasPrefix(fyle.Filename, "/usr/tmp/") &&
		!strings.HasPrefix(fyle.Filename, "/var/tmp/") {
		writeFilename(fyle.Memory, fyle.Filename)
	}
	return nil
}

// Abandon closes fyle for an editor winding up without a normal quit, and
// reports whether it kept what was written to it. An output file is not put
// in place of the file it was to replace: what was written to it is kept
// under its temporary name, Tnm, beside the untouched original, and a
// temporary file with nothing written to it is removed. An input file is
// simply closed.
func Abandon(fyle *File) (kept bool, err error) {
	if !fyle.OutputFlag {
		return false, Close(fyle, 0, false)
	}
	if fyle.LCounter == 0 {
		return false, Close(fyle, 1, false)
	}
	flushErr := fyle.Flush()
	closeErr := fyle.OsFile.Close()
	if err := errors.Join(flushErr, closeErr); err != nil {
		return false, fmt.Errorf("Error writing (%s): %w", fyle.Tnm, err)
	}
	return true, nil
}

// entabs reports whether leading spaces are written to fyle as tabs. With
// EntabAuto that depends on how the input file is indented, which is only
// known once a line indented with a tab has been read; lines written before
// then keep their spaces, as the input lines they came from had.
func (fyle *File) entabs() bool {
	switch fyle.Entab {
	case EntabAlways:
		return true
	case EntabNever:
		return false
	}
	return fyle.Source != nil && fyle.Source.TabIndented
}

// TabStopWidth returns how far apart the tab stops of files are.
func TabStopWidth() int {
	return min(8, max(2, TabWidth()))
}

// entabIndent appends to dst the blanks that str's first used characters start
// with, up to the last tab stop among them, with spaces as tabs. It returns
// that and the column after them. The tabs must fit. Spaces that a tab follows before the next
// tab stop are kept, unless -t asks for tabs.
func (fyle *File) entabIndent(dst []byte, str *text.Str, used int) ([]byte, int) {
	tabWidth := TabStopWidth()
	blanks := 0
	for blanks < used && str.Get(blanks+1) == ' ' {
		blanks++
	}
	col := 1
	for ; col+tabWidth-1 <= blanks; col += tabWidth {
		if fyle.Entab != EntabAlways {
			if start, width := str.NextTab(col, col+tabWidth-1); width > 0 {
				for range start - col {
					dst = append(dst, ' ')
				}
			}
		}
		dst = append(dst, '\t')
	}
	return dst, col
}

// Read reads a line of at most MaxStrLen characters from a file. It returns
// the line, its length and whether a line was read. The line is held in a
// buffer of fyle's that the next Read overwrites.
// Tabs are kept as tabs, or expanded to spaces if fyle's Entab setting is
// EntabNever. Every other character, including control characters, is kept, so
// that writing the line puts back what was read. A CR and the LF after it are
// one line break.
// A longer line is split, the rest of it read as the next line, and counted
// in SplitLines.
func Read(fyle *File) (*text.Str, int, bool) {
	if fyle.decoded == nil {
		fyle.decoded = text.EmptyStr()
	}
	outlen, ok := readPhysicalLine(fyle, fyle.decoded, false)
	return fyle.decoded, outlen, ok
}

// CopyRest copies the unread rest of in to out, and reports whether every
// line was written. The editor never holds these lines, so a line too long
// for it is copied whole.
func CopyRest(in, out *File) bool {
	line := text.EmptyStr()
	for {
		outlen, ok := readPhysicalLine(in, line, true)
		if !ok {
			return true
		}
		if !Write(out, line, outlen, in.wholeLineForm()) {
			return false
		}
	}
}

// wholeLineForm returns the form of the line last read from fyle, if its
// trailing blanks are kept in its text.
func (fyle *File) wholeLineForm() text.LineForm {
	return text.LineForm{AsRead: true, Break: fyle.LastBreak}
}

// LineForm returns the form of the line last read from fyle, which had read
// characters, of which used are left once its trailing blanks are taken off. A
// line break that is the usual one for the file is left to be whichever is
// usual where the line is written.
func (fyle *File) LineForm(line *text.Str, used, read int) text.LineForm {
	form := text.LineForm{AsRead: true, Blanks: line.Blanks(used+1, read), Break: fyle.LastBreak}
	if form.Break == fyle.LineBreak {
		form.Break = text.BreakDefault
	}
	return form
}

// readPhysicalLine reads a line into buf, which grows to hold it, and returns
// its length and whether there was one. It is split as Read says, except that
// with whole it can be of any length.
func readPhysicalLine(fyle *File, buf *text.Str, whole bool) (int, bool) {
	tabWidth := TabStopWidth()
	keepTabs := fyle.Entab != EntabNever

	outlen := 0
	indenting := true
	for {
		if run := bufferedText(fyle.Reader); len(run) > 0 {
			if !whole {
				run = run[:min(len(run), text.MaxStrLen-outlen-1)]
			}
			indenting = indenting && len(bytes.TrimLeft(run, " ")) == 0
			buf.SetASCIIGrowing(outlen+1, run)
			outlen += len(run)
			_, _ = fyle.Reader.Discard(len(run))
		}
		r, err := readChar(fyle)
		if err != nil {
			fyle.EOF = true
			if outlen > 0 {
				fyle.LastBreak = text.BreakNone
				break
			}
			return outlen, false
		}
		if isLineBreak(r) {
			fyle.finishLineBreak(r)
			break
		}
		if r == '\t' {
			if indenting {
				fyle.TabIndented = true
			}
			width := tabWidth - (outlen % tabWidth)
			if !whole {
				width = min(width, text.MaxStrLen-outlen)
			}
			buf.SetGrowing(outlen+width, ' ')
			if keepTabs {
				buf.SetTab(outlen+1, width)
			} else {
				buf.FillN(' ', width, outlen+1)
			}
			outlen += width
		} else {
			if r != ' ' {
				indenting = false
			}
			outlen++
			buf.SetGrowing(outlen, r)
		}
		if !whole && outlen >= text.MaxStrLen {
			if !endLine(fyle) {
				if fyle.SplitLines == 0 {
					fyle.FirstSplitLine = fyle.LCounter + 1
				}
				fyle.SplitLines++
			}
			break
		}
	}
	fyle.LCounter++
	return outlen, true
}

// bufferedText returns the printable ASCII that reader has already read ahead,
// up to the first other byte. It is the same in every encoding.
func bufferedText(reader *bufio.Reader) []byte {
	ahead, _ := reader.Peek(reader.Buffered())
	for i, b := range ahead {
		if b < ' ' || b >= utf8.RuneSelf {
			return ahead[:i]
		}
	}
	return ahead
}

// endLine reads the line break that follows a line as long as a line can be,
// and reports whether there was one, or the file ended. A line that goes on
// is too long, and the rest of it is read as the next line.
func endLine(fyle *File) bool {
	next, err := fyle.Reader.Peek(1)
	if err != nil {
		fyle.LastBreak = text.BreakNone
		return true
	}
	r := rune(next[0])
	if !isLineBreak(r) {
		fyle.LastBreak = text.BreakDefault
		return false
	}
	_, _ = fyle.Reader.Discard(1)
	fyle.finishLineBreak(r)
	return true
}

func isLineBreak(r rune) bool {
	return r == '\n' || r == '\r' || r == '\v' || r == '\f'
}

// finishLineBreak reads the LF of a CRLF whose CR, r, has just been read, and
// notes what ended the line, and which line break the file uses. The others a
// line can end with, such as a CR alone, say nothing about that.
func (fyle *File) finishLineBreak(r rune) {
	fyle.LastBreak = text.BreakLF
	switch r {
	case '\r':
		if next, err := fyle.Reader.Peek(1); err != nil || next[0] != '\n' {
			fyle.LastBreak = text.BreakCR
			return
		}
		_, _ = fyle.Reader.Discard(1)
		fyle.LastBreak = text.BreakCRLF
	case '\v':
		fyle.LastBreak = text.BreakVT
		return
	case '\f':
		fyle.LastBreak = text.BreakFF
		return
	}
	if fyle.LineBreak == text.BreakDefault {
		fyle.LineBreak = fyle.LastBreak
	}
}

// breakChars returns the characters of lineBreak in fyle, whose usual line
// break is that of the input file it replaces, if any.
func (fyle *File) breakChars(lineBreak text.LineBreak) string {
	if lineBreak == text.BreakDefault && fyle.Source != nil {
		lineBreak = fyle.Source.LineBreak
	}
	switch lineBreak {
	case text.BreakCRLF:
		return "\r\n"
	case text.BreakCR:
		return "\r"
	case text.BreakVT:
		return "\v"
	case text.BreakFF:
		return "\f"
	case text.BreakNone:
		return ""
	}
	return "\n"
}

// SplitMessage warns that lines of fyle were too long and have been split,
// which saving the file would make permanent.
func SplitMessage(fyle *File) string {
	return fmt.Sprintf("Lines of (%s) over %d characters are split, the first at line %d.",
		DisplayPath(fyle.Filename), text.MaxStrLen, fyle.FirstSplitLine)
}

// Rewind rewinds file described by the fyle pointer
func Rewind(fyle *File) bool {
	if !seek(fyle.OsFile, 0) {
		return false
	}
	fyle.Reader = bufio.NewReader(fyle.OsFile)
	fyle.EOF = false
	fyle.LCounter = 0
	fyle.SplitLines, fyle.FirstSplitLine, fyle.SplitWarned = 0, 0, false
	return true
}

// Write writes a line to a file
// Attempts to write bufsiz characters from buffer to the file, in the file's
// encoding. A Latin-1 file is switched to UTF-8, with a message, if it is
// given a character Latin-1 cannot hold. Leading spaces are written as tabs,
// and tabs as spaces, as the file's Entab setting says. A line can be written
// while the command that edited it is still running, so its tabs are fitted to
// the tab stops first. The line is buffered, so a failure to write it may be
// reported by a later Write or by Close instead.
//
// form is the line's. One as it was read keeps the spaces it is indented with,
// unless -t asks for tabs.
func Write(fyle *File, buffer *text.Str, bufsiz int, form text.LineForm) bool {
	buffer, bufsiz = buffer.WithTabsFitted(bufsiz, TabStopWidth())
	line := fyle.encoded[:0]
	if fyle.unended {
		line = append(line, fyle.breakChars(text.BreakDefault)...)
	}
	from := 1
	if fyle.entabs() && !(form.AsRead && fyle.Entab == EntabAuto) {
		line, from = fyle.entabIndent(line, buffer, bufsiz)
	}
	line, err := encode(fyle, line, buffer, from, bufsiz)
	if err != nil {
		showError(err)
		return false
	}
	line = text.AppendBlanks(line, form.Blanks, fyle.Entab != EntabNever)
	line = append(line, fyle.breakChars(form.Break)...)
	fyle.encoded = line
	fyle.unended = form.Break == text.BreakNone
	if _, err := fyle.output().Write(line); err != nil {
		return false
	}
	fyle.LCounter++
	return true
}

// Save implements part of the File Save command
func Save(iFyle *File, oFyle *File, copyLines int) bool {
	var fyle File

	var inputEOF bool
	var inputPosition int64

	if iFyle != nil {
		// remember things to be restored
		inputEOF = iFyle.EOF
		// Copying the rest of the input cannot switch the output to UTF-8,
		// which would move this position: every character of a Latin-1
		// input fits a Latin-1 output.
		if oFyle.Flush() != nil {
			return false
		}
		inputPosition = tell(oFyle.OsFile)

		if !CopyRest(iFyle, oFyle) {
			return false
		}

		// close input file
		Close(iFyle, 0, true)
	}

	// rename temporary file to output file
	// process backup options, but do not close the file
	// The output becomes the new input, so if it could not all be written,
	// stop rather than read back an incomplete file and later write it
	// over the original.
	if err := Close(oFyle, 2, true); err != nil {
		showError(err)
		return false
	}
	written := oFyle.writeEncoding()

	// make the old output file the new input file
	if iFyle == nil {
		iFyle = &fyle
		iFyle.OutputFlag = false
		iFyle.Pending = nil
	}
	iFyle.Filename = oFyle.Filename
	iFyle.OsFile = oFyle.OsFile
	// The file is read back in the encoding it was just written in, which
	// differs from the old input's when a Latin-1 file was written as UTF-8.
	iFyle.Encoding = written

	// rewind the input file
	Rewind(iFyle)

	// open a new output file
	oFyle.Create = false
	if createOpen(oFyle, nil, true) != nil {
		return false
	}

	// copy lines from the input file to the output file
	for range copyLines {
		line, lineLen, ok := Read(iFyle)
		if !ok {
			return false
		}
		if !Write(oFyle, line, lineLen, iFyle.wholeLineForm()) {
			return false
		}
	}

	// reposition or close the input file
	if iFyle == &fyle {
		_ = iFyle.OsFile.Close()
	} else {
		iFyle.EOF = inputEOF
		seek(iFyle.OsFile, inputPosition)
		iFyle.Reader = bufio.NewReader(iFyle.OsFile)
	}
	return true
}

// openInputErr reports the failure to open name as input: the specific error
// if FilesysCreateOpen gave one, otherwise a generic message, since it fails
// silently for a file that does not exist.
func openInputErr(err error, name string) {
	if err != nil && err != text.ErrQuiet {
		showError(err)
		return
	}
	showMessage(fmt.Sprintf("Error opening (%s) as input", name))
}

// optionsWithValue are the options that Parse reads a value for, from the
// argument after the option.
const optionsWithValue = "bBCLimsw"

// FileParamArgs splits the parameter of a file command into the arguments
// Parse takes. Leading words that start with "-" are options, each followed
// by the value of any option that takes one, and the rest of the parameter,
// spaces included, is a single file name. "--" ends the options, for a name
// that starts with "-".
func FileParamArgs(param string) []string {
	split := splitFileParam(strings.TrimSpace(param))
	args := split.options
	if split.name != "" || len(args) == 0 {
		args = append(args, split.name)
	}
	return args
}

// fileParam is the parameter of a file command, split up.
type fileParam struct {
	options    []string // with their values
	name       string
	valueFor   rune // the option that the last of options is a value for, or that needs one
	needsValue bool // valueFor has no value
}

// splitFileParam splits the parameter of a file command, which has no leading
// spaces.
func splitFileParam(param string) fileParam {
	split := fileParam{name: param}
	nextWord := func() string {
		word, after, _ := strings.Cut(split.name, " ")
		split.name = strings.TrimLeft(after, " ")
		return word
	}
	for strings.HasPrefix(split.name, "-") {
		option := nextWord()
		split.options = append(split.options, option)
		split.valueFor = 0
		if option == "--" {
			break
		}
		for _, c := range option[1:] {
			if !strings.ContainsRune(optionsWithValue, c) {
				continue
			}
			split.valueFor = c
			if split.name == "" {
				split.needsValue = true
			} else {
				split.options = append(split.options, nextWord())
			}
		}
	}
	return split
}

// Parse parses command line arguments for file operations
func Parse(
	argv []string,
	parseKind ParseKind,
	fileData *FileDefaults,
	input *File,
	output *File,
) bool {
	if parseKind == ParseStdin {
		input.Valid = true
		input.OsFile = os.Stdin
		input.Reader = Stdin
		input.EOF = false
		input.LCounter = 0
		return true
	}

	entab := fileData.Entab
	highlighting := fileData.Highlighting
	mouse := fileData.Mouse
	theme := fileData.Theme
	space := fileData.Space
	purge := fileData.Purge
	versions := fileData.Versions
	tabWidth := fileData.TabWidth

	createFlag := false
	readOnlyFlag := false
	utf8Flag := false
	spaceFlag := false
	startupOnlyFlag := false
	listThemes := false
	listLanguages := false
	language := ""
	usageFlag := false
	versionFlag := false

	errors := 0
	checkInput := false

	var initialize string
	var memory string

	if parseKind == ParseCommand {
		home, err := os.UserHomeDir()
		if err != nil {
			if envHome, found := getEnv("HOME"); found {
				home = envHome
			} else {
				home = "."
			}
		}
		initialize = filepath.Join(home, ".ludwigrc")
		memory = filepath.Join(home, ".lud_memory")
	} else {
		initialize = ""
		memory = ""
	}

	// Parse command line options using a simple parser
	optind := 0
	for optind < len(argv) {
		arg := argv[optind]
		if !strings.HasPrefix(arg, "-") {
			break
		}
		optind++
		if arg == "--" {
			break
		}

		for _, c := range arg[1:] {
			optarg := ""
			if optind < len(argv) && !strings.HasPrefix(argv[optind], "-") {
				optarg = argv[optind]
			}

			switch c {
			case 'b':
				val, err := strconv.Atoi(optarg)
				if err != nil {
					errors++
				} else {
					versions = val
					purge = false
					optind++
				}
			case 'B':
				if val, err := strconv.Atoi(optarg); err != nil {
					errors++
				} else {
					versions = val
					purge = true
					optind++
				}
			case 'c':
				if readOnlyFlag {
					errors++
				} else {
					createFlag = true
				}
			case 'h':
				highlighting = true
				startupOnlyFlag = true
			case 'H':
				highlighting = false
				startupOnlyFlag = true
			case 'p':
				mouse = true
				startupOnlyFlag = true
			case 'P':
				mouse = false
				startupOnlyFlag = true
			case 'C':
				if optarg == "" {
					errors++
				} else {
					if optarg == "list" {
						listThemes = true
					} else {
						theme = optarg
					}
					startupOnlyFlag = true
					optind++
				}
			case 'L':
				switch {
				case optarg == "":
					errors++
				case optarg == "list" && parseKind == ParseCommand:
					listLanguages = true
					optind++
				default:
					name, ok := Language(optarg)
					if !ok {
						showMessage(fmt.Sprintf("Unknown language (%s)", optarg))
						return false
					}
					language = name
					optind++
				}
			case 'i':
				initialize = optarg
				optind++
			case 'I':
				initialize = ""
			case 'm':
				memory = optarg
				if !expandFilename(&memory) {
					errors++
				}
				optind++
			case 'M':
				memory = ""
			case 'o':
				versionFlag = true
				fileData.OldCmds = true
			case 'O':
				versionFlag = true
				fileData.OldCmds = false
			case 'r':
				if createFlag {
					errors++
				} else {
					readOnlyFlag = true
				}
			case 's':
				if val, err := strconv.Atoi(optarg); err != nil {
					errors++
				} else {
					space = val
					spaceFlag = true
					optind++
				}
			case 't':
				entab = EntabAlways
			case 'T':
				entab = EntabNever
			case 'U':
				utf8Flag = true
			case 'w':
				if val, err := strconv.Atoi(optarg); err != nil || val < 2 || val > 8 {
					errors++
				} else {
					tabWidth = val
					startupOnlyFlag = true
					optind++
				}
			case '?', 'u':
				usageFlag = true
			default:
				i := slices.IndexFunc(ProgramOptions, func(o ProgramOption) bool { return o.Letter == c })
				switch {
				case i < 0:
				case optarg == "":
					errors++
				case parseKind != ParseCommand:
					startupOnlyFlag = true
					optind++
				default:
					if err := ProgramOptions[i].Set(optarg); err != nil {
						showError(err)
						return false
					}
					optind++
				}
			}
		}
	}

	if utf8Flag && (parseKind == ParseInput || parseKind == ParseGlobalInput || parseKind == ParseExecute) {
		errors++
	}
	if language != "" && (parseKind == ParseOutput || parseKind == ParseGlobalInput || parseKind == ParseExecute) {
		errors++
	}

	if usageFlag || errors > 0 {
		if parseKind == ParseCommand {
			showMessage(commandUsage())
		} else {
			showMessage(fileUsage)
		}
		return false
	}

	if parseKind == ParseCommand {
		fileData.Highlighting = highlighting
		fileData.Mouse = mouse
		fileData.Theme = theme
		fileData.Entab = entab
		fileData.Space = space
		fileData.Initial = initialize
		fileData.Purge = purge
		fileData.Versions = versions
		fileData.TabWidth = tabWidth
		if listThemes || listLanguages {
			fileData.ListThemes = listThemes
			fileData.ListLanguages = listLanguages
			return true
		}
	} else if createFlag || readOnlyFlag || initialize != "" || spaceFlag || versionFlag || startupOnlyFlag {
		showMessage(fileUsage)
		return false
	}

	var file []string
	for filesCount := 0; optind < len(argv); filesCount++ {
		if filesCount >= 2 {
			showMessage("More than two files specified")
			return false
		}
		file = append(file, argv[optind])
		optind++
	}

	if len(file) == 2 {
		checkInput = true
		if parseKind == ParseInput || parseKind == ParseGlobalInput || parseKind == ParseOutput ||
			parseKind == ParseExecute || createFlag || readOnlyFlag {
			showMessage("Only one file name can be specified")
			return false
		}
	}

	if language != "" {
		if input != nil {
			input.Language = language
		}
		if output != nil {
			output.Language = language
		}
	}

	if parseKind != ParseOutput {
		input.Entab = entab
	}

	switch parseKind {
	case ParseCommand, ParseEdit:
		if parseKind == ParseCommand && len(file) == 1 {
			if dir := file[0]; expandFilename(&dir) && IsDirectory(dir) {
				fileData.Directory = dir
				return true
			}
		}
		if len(file) > 0 {
			input.Filename = file[0]
		} else if memory != "" {
			filename, found := readFilename(memory)
			if found && fileExists(filename) {
				input.Filename = filename
				checkInput = true
			} else {
				if parseKind == ParseCommand {
					input.Filename = ""
					return true
				}
				showMessage(fmt.Sprintf("Error opening memory file (%s)", memory))
				return false
			}
		} else if parseKind == ParseCommand {
			input.Filename = ""
			return true
		} else {
			input.Filename = ""
			return false
		}

		if len(file) > 1 {
			output.Filename = file[1]
		} else {
			output.Filename = input.Filename
		}
		output.Memory = memory
		output.Entab = entab
		output.Purge = purge
		output.Versions = versions
		if utf8Flag {
			output.Encoding = EncodingUTF8
		}

		if readOnlyFlag {
			input.Create = false
			if err := createOpen(input, nil, true); err != nil {
				openInputErr(err, input.Filename)
				return false
			}
			input.Valid = true
		} else if createFlag {
			output.Create = true
			if createOpen(output, nil, true) != nil {
				return false
			}
			output.Valid = true
		} else {
			input.Create = false
			output.Create = false
			if err := createOpen(input, nil, true); err == nil {
				input.Valid = true
			} else if checkInput || parseKind == ParseEdit {
				openInputErr(err, input.Filename)
				return false
			}
			if err := createOpen(output, input, true); err != nil {
				showError(err)
				return false
			}
			output.Valid = true
		}

	case ParseInput, ParseGlobalInput:
		switch {
		case len(file) == 1:
			input.Filename = file[0]
		case memory != "":
			if filename, found := readFilename(memory); found {
				input.Filename = filename
			} else {
				showMessage(fmt.Sprintf("Error opening (%s) as input", memory))
				return false
			}
		default:
			return false
		}
		input.Create = false
		if input.Filename == "" {
			openInputErr(nil, input.Filename)
			return false
		}
		if err := createOpen(input, nil, true); err != nil {
			openInputErr(err, input.Filename)
			return false
		}
		input.Valid = true

	case ParseExecute:
		if len(file) == 1 {
			input.Filename = file[0]
		} else {
			input.Filename = ""
		}
		input.Create = false
		if input.Filename == "" || createOpen(input, nil, true) != nil {
			return false
		}
		input.Valid = true

	case ParseOutput:
		if len(file) == 1 {
			output.Filename = file[0]
		} else if input != nil {
			output.Filename = input.Filename
		} else {
			output.Filename = ""
		}
		output.Memory = memory
		output.Entab = entab
		output.Purge = purge
		output.Versions = versions
		if utf8Flag {
			output.Encoding = EncodingUTF8
		}
		output.Create = false
		if output.Filename == "" || createOpen(output, input, true) != nil {
			return false
		}
		output.Valid = true

	case ParseStdin:
		// Handled at the top of this function
		return false
	}

	return true
}
