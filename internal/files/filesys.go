// The File interface for Go.

package files

import (
	"bufio"
	"cmp"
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
		fyle.ending = ending{}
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

// writeError says that err stopped output file fyle being written.
func (fyle *File) writeError(err error) error {
	return fmt.Errorf("Error writing (%s): %w", fyle.Tnm, err)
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
		if err := fyle.finish(); err != nil {
			return fyle.writeError(err)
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
	flushErr := fyle.finish()
	closeErr := fyle.OsFile.Close()
	if err := errors.Join(flushErr, closeErr); err != nil {
		return false, fyle.writeError(err)
	}
	return true, nil
}

// tabWidth returns how far apart the file's tab stops are.
func (fyle *File) tabWidth() int {
	return cmp.Or(fyle.TabWidth, text.DefaultTabWidth)
}

// entabIndent appends to dst the blanks that str's first used characters start
// with, up to the last tab stop among them, as tabs. Tab stops are tabWidth
// columns apart. It returns that and the column after them. The tabs must fit.
func entabIndent(dst []byte, str *text.Str, used, tabWidth int) ([]byte, int) {
	blanks := str.LeadingBlanks(used)
	col := 1
	for ; col+tabWidth-1 <= blanks; col += tabWidth {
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

// CopyRest copies the unread rest of in to out, stopping at the first line that
// cannot be written. The editor never holds these lines, so a line too long for
// it is copied whole.
func CopyRest(in, out *File) error {
	line := text.EmptyStr()
	for {
		outlen, ok := readPhysicalLine(in, line, true)
		if !ok {
			return nil
		}
		if err := out.write(line, outlen, in.lastBreak); err != nil {
			return err
		}
	}
}

// BreakToKeep returns what ended the line last read from fyle, to be saved with
// it. A line break that is the usual one for the file is left to be whichever is
// usual where the line is written, but for a CR, as the usual one may yet turn
// out to be another.
func (fyle *File) BreakToKeep() text.LineBreak {
	if fyle.lastBreak == fyle.LineBreak && fyle.lastBreak != text.BreakCR {
		return text.BreakDefault
	}
	return fyle.lastBreak
}

// readPhysicalLine reads a line into buf, which grows to hold it, and returns
// its length and whether there was one. It is split as Read says, except that
// with whole it can be of any length.
func readPhysicalLine(fyle *File, buf *text.Str, whole bool) (int, bool) {
	tabWidth := fyle.tabWidth()
	keepTabs := fyle.Entab != EntabNever

	outlen := 0
	for {
		if run := bufferedText(fyle.Reader); len(run) > 0 {
			if !whole {
				run = run[:min(len(run), text.MaxStrLen-outlen-1)]
			}
			buf.SetASCIIGrowing(outlen+1, run)
			outlen += len(run)
			_, _ = fyle.Reader.Discard(len(run))
		}
		r, err := readChar(fyle)
		if err != nil {
			fyle.EOF = true
			if outlen > 0 {
				fyle.lastBreak = text.BreakNone
				break
			}
			return outlen, false
		}
		if isLineBreak(r) {
			fyle.finishLineBreak(r)
			break
		}
		if r == '\t' {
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
			outlen++
			buf.SetGrowing(outlen, r)
		}
		if !whole && outlen >= text.MaxStrLen {
			if !endLongLine(fyle) {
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

// endLongLine reads the line break that follows a line as long as a line can be,
// and reports whether there was one, or the file ended. A line that goes on
// is too long, and the rest of it is read as the next line.
func endLongLine(fyle *File) bool {
	next, err := fyle.Reader.Peek(1)
	if err != nil {
		fyle.lastBreak = text.BreakNone
		return true
	}
	r := rune(next[0])
	if !isLineBreak(r) {
		fyle.lastBreak = text.BreakDefault
		return false
	}
	_, _ = fyle.Reader.Discard(1)
	fyle.finishLineBreak(r)
	return true
}

func isLineBreak(r rune) bool {
	return r == '\n' || r == '\r'
}

// finishLineBreak reads the LF of a CRLF whose CR, r, has just been read, and
// notes what ended the line, and which line break the file uses. That is CR only
// until there is another, as a file that uses LF or CRLF can have a stray CR.
func (fyle *File) finishLineBreak(r rune) {
	fyle.lastBreak = text.BreakLF
	if r == '\r' {
		fyle.lastBreak = text.BreakCR
		if next, err := fyle.Reader.Peek(1); err == nil && next[0] == '\n' {
			_, _ = fyle.Reader.Discard(1)
			fyle.lastBreak = text.BreakCRLF
		}
	}
	if fyle.LineBreak == text.BreakDefault || fyle.LineBreak == text.BreakCR {
		fyle.LineBreak = fyle.lastBreak
	}
}

// breakChars returns the characters of lineBreak in fyle, whose usual line
// break is that of the input file it replaces, if any, unless a setting gives
// it another.
func (fyle *File) breakChars(lineBreak text.LineBreak) string {
	if fyle.WriteBreak != text.BreakDefault && lineBreak != text.BreakNone {
		lineBreak = fyle.WriteBreak
	}
	if lineBreak == text.BreakDefault && fyle.Source != nil {
		lineBreak = fyle.Source.LineBreak
	}
	switch lineBreak {
	case text.BreakCRLF:
		return "\r\n"
	case text.BreakCR:
		return "\r"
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

// ending is what an output file has yet to be given after the line last
// written to it, which depends on whether another follows.
type ending struct {
	// held is the line breaks since the last text, for FinalNever, or all
	// there is so far, for FinalAlways, if that is at most one line break.
	held string
	// heldLines is how many empty lines held stands for.
	heldLines int
	// unended is whether the line last written has no line break, so that one
	// must go before any other line.
	unended bool
	// empty is whether that line has no text, so that the file already ends
	// with the line break before it.
	empty bool
	// cr is whether that line ends with a CR on its own.
	cr bool
}

// breaksBeforeNext returns the line breaks to write before another line.
func (fyle *File) breaksBeforeNext() string {
	if fyle.ending.unended {
		return fyle.ending.held + fyle.breakChars(text.BreakDefault)
	}
	return fyle.ending.held
}

// endLine adds lineBreak to line, which is what breaksBeforeNext returned and
// then a line's text, and is empty of text if empty. It returns what of it to
// write now, and holds the rest.
func (fyle *File) endLine(line []byte, lineBreak text.LineBreak, empty bool) []byte {
	breakChars := fyle.breakChars(lineBreak)
	if empty && fyle.ending.cr && breakChars == "\n" {
		// An LF here would be read as part of the CR's line break.
		breakChars = "\r"
	}
	next := ending{unended: lineBreak == text.BreakNone, empty: empty, cr: breakChars == "\r"}
	atMostOneBreak := empty && (fyle.LCounter == 0 ||
		fyle.LCounter == 1 && fyle.ending.heldLines == 1 && lineBreak == text.BreakNone)
	mayBeLeftOut := fyle.FinalBreak == FinalNever || fyle.FinalBreak == FinalAlways && atMostOneBreak
	switch {
	case !mayBeLeftOut:
		line = append(line, breakChars...)
	case empty:
		next.held = string(line) + breakChars
		next.heldLines = fyle.ending.heldLines + 1
		line = line[:0]
	default:
		next.held = breakChars
	}
	fyle.ending = next
	return line
}

// finish writes how the file ends, as its settings say, after its last line.
func (fyle *File) finish() error {
	last := fyle.ending
	fyle.ending = ending{}
	if fyle.FinalBreak == FinalNever {
		fyle.LCounter -= last.heldLines
		return fyle.Flush()
	}
	if fyle.FinalBreak == FinalAlways && last.heldLines == fyle.LCounter {
		fyle.LCounter = 0
		return fyle.Flush()
	}
	breaks := last.held
	switch {
	case last.unended && last.empty:
		fyle.LCounter--
	case last.unended && fyle.FinalBreak == FinalAlways:
		breaks += fyle.breakChars(text.BreakDefault)
	}
	if _, err := fyle.output().WriteString(breaks); err != nil {
		return err
	}
	return fyle.Flush()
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
// given a character Latin-1 cannot hold. The file's settings are applied to
// the line, which ends with lineBreak unless they say otherwise. A line can be
// written while the command that edited it is still running, so its tabs are
// fitted to the tab stops first. If it cannot be written, Write shows why and
// returns false. The line is buffered, so that may be left to a later Write or
// to Close.
func Write(fyle *File, buffer *text.Str, bufsiz int, lineBreak text.LineBreak) bool {
	if err := fyle.write(buffer, bufsiz, lineBreak); err != nil {
		showError(err)
		return false
	}
	return true
}

func (fyle *File) write(buffer *text.Str, bufsiz int, lineBreak text.LineBreak) error {
	buffer, bufsiz = buffer.WithTabsFitted(bufsiz, fyle.tabWidth())
	if fyle.Trim {
		bufsiz = buffer.TrimmedLen(' ', bufsiz)
	}
	line := append(fyle.encoded[:0], fyle.breaksBeforeNext()...)
	from := 1
	if fyle.Entab == EntabAlways {
		line, from = entabIndent(line, buffer, bufsiz, fyle.tabWidth())
	}
	line, err := encode(fyle, line, buffer, from, bufsiz)
	if err != nil {
		return err
	}
	line = fyle.endLine(line, lineBreak, bufsiz == 0)
	fyle.encoded = line
	if _, err := fyle.output().Write(line); err != nil {
		return fyle.writeError(err)
	}
	fyle.LCounter++
	return nil
}

// Save implements part of the File Save command
func Save(iFyle *File, oFyle *File, copyLines int) bool {
	var fyle File

	var inputEOF bool
	var inputPosition int64

	if iFyle != nil {
		// remember things to be restored
		inputEOF = iFyle.EOF
		if err := oFyle.Flush(); err != nil {
			showError(oFyle.writeError(err))
			return false
		}
		wasLatin1 := oFyle.writeEncoding() == EncodingLatin1
		inputPosition = tell(oFyle.OsFile) + int64(len(oFyle.breaksBeforeNext()))

		if err := CopyRest(iFyle, oFyle); err != nil {
			showError(err)
			return false
		}
		// What is copied can switch the output to UTF-8, which moves what was
		// written before it.
		if wasLatin1 && oFyle.writeEncoding() != EncodingLatin1 {
			var err error
			if inputPosition, err = oFyle.offsetOf(inputPosition); err != nil {
				showError(err)
				return false
			}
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
	copyLines = min(copyLines, oFyle.LCounter)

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
	if oFyle.WriteBreak != text.BreakDefault {
		iFyle.LineBreak = oFyle.WriteBreak
	}

	// rewind the input file
	Rewind(iFyle)

	// open a new output file
	oFyle.Create = false
	if err := createOpen(oFyle, nil, true); err != nil {
		showError(err)
		return false
	}

	// copy lines from the input file to the output file
	for range copyLines {
		line, lineLen, ok := Read(iFyle)
		if !ok {
			return false
		}
		if !Write(oFyle, line, lineLen, iFyle.lastBreak) {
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
const optionsWithValue = "bBCeLimsw"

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

// PlainFileParam returns the full name of the file that the parameter of a file command
// names, or reports that it has options too, or no name.
func PlainFileParam(param string) (string, bool) {
	split := splitFileParam(strings.TrimSpace(param))
	if split.name == "" || len(split.options) > 0 || !expandFilename(&split.name) {
		return "", false
	}
	return split.name, true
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

// Parse parses command line arguments for file operations. It opens no files if
// fileData.NoSession then reports that none are wanted. If it returns false,
// it has shown the reason, unless no file was named or a file of commands to
// execute could not be read.
func Parse(
	argv []string,
	parseKind ParseKind,
	fileData *FileDefaults,
	input *File,
	output *File,
) bool {
	if parseKind == ParseStdin {
		input.TabWidth = fileData.TabWidth
		input.Valid = true
		input.OsFile = os.Stdin
		input.Reader = Stdin
		input.EOF = false
		input.LCounter = 0
		return true
	}

	settings := fileData.Settings
	settingOrigin := OriginCommand
	if parseKind == ParseCommand {
		settingOrigin = OriginStartUp
	}
	highlighting := fileData.Highlighting
	mouse := fileData.Mouse
	theme := fileData.Theme
	space := fileData.Space
	purge := fileData.Purge
	versions := fileData.Versions
	tabWidth := fileData.TabWidth
	ignoreEditorConfig := fileData.IgnoreEditorConfig || parseKind == ParseExecute

	createFlag := false
	readOnlyFlag := false
	onlyWrittenFlag := false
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

			if strings.ContainsRune(settingLetters, c) {
				onlyWrittenFlag = onlyWrittenFlag || strings.ContainsRune(onlyWritten, c)
				switch {
				case !settings.set(c, optarg, settingOrigin):
					errors++
				case strings.ContainsRune(optionsWithValue, c):
					optind++
				}
				continue
			}

			// These take the next argument whatever it starts with.
			fileValue := func() string {
				if optind >= len(argv) {
					errors++
					return ""
				}
				name := argv[optind]
				optind++
				if !expandFilename(&name) {
					errors++
				}
				return name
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
			case 'E':
				ignoreEditorConfig = true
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
				initialize = fileValue()
			case 'I':
				initialize = ""
			case 'm':
				memory = fileValue()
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
			case 'w':
				if val, err := strconv.Atoi(optarg); err != nil || val < text.MinTabWidth || val > text.MaxTabWidth {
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
				case i < 0 || optarg == "":
					errors++
				case parseKind != ParseCommand:
					startupOnlyFlag = true
					optind++
				default:
					switch err := ProgramOptions[i].Set(optarg); err {
					case nil:
					case text.ErrQuiet:
						fileData.Shown = true
						return true
					default:
						showError(err)
						return false
					}
					optind++
				}
			}
		}
	}

	if onlyWrittenFlag && (parseKind == ParseInput || parseKind == ParseGlobalInput || parseKind == ParseExecute) {
		errors++
	}
	if language != "" && (parseKind == ParseOutput || parseKind == ParseGlobalInput || parseKind == ParseExecute) {
		errors++
	}

	if usageFlag || errors > 0 {
		if parseKind == ParseCommand {
			showMessage(commandUsage())
			fileData.Shown = errors == 0
			return fileData.Shown
		}
		showMessage(fileUsage)
		return false
	}

	if parseKind == ParseCommand {
		fileData.Highlighting = highlighting
		fileData.Mouse = mouse
		fileData.Theme = theme
		fileData.Settings = settings
		fileData.WriteEncoding = EncodingUndecided
		fileData.Origins[SettingEncoding] = OriginNone
		fileData.Space = space
		fileData.Initial = initialize
		fileData.Purge = purge
		fileData.Versions = versions
		fileData.TabWidth = tabWidth
		fileData.IgnoreEditorConfig = ignoreEditorConfig
		if listThemes || listLanguages {
			fileData.ListThemes = listThemes
			fileData.ListLanguages = listLanguages
			return true
		}
	} else if createFlag || readOnlyFlag || initialize != "" || spaceFlag || versionFlag || startupOnlyFlag {
		showMessage(fileUsage)
		return false
	}

	for _, fyle := range []*File{input, output} {
		if fyle != nil {
			fyle.TabWidth = tabWidth
			fyle.IgnoreEditorConfig = ignoreEditorConfig
		}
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
		input.Settings = settings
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
		output.useSettings(settings)
		output.Purge = purge
		output.Versions = versions

		if readOnlyFlag {
			input.Create = false
			if err := createOpen(input, nil, true); err != nil {
				openInputErr(err, input.Filename)
				return false
			}
			input.Valid = true
		} else if createFlag {
			output.Create = true
			if err := createOpen(output, nil, true); err != nil {
				showError(err)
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
		if err := createOpen(input, nil, true); err != nil {
			showError(err)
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
		output.useSettings(settings)
		output.Purge = purge
		output.Versions = versions
		output.Create = false
		if err := createOpen(output, input, true); err != nil {
			showError(err)
			return false
		}
		output.Valid = true

	case ParseStdin:
		// Handled at the top of this function
		return false
	}

	return true
}
