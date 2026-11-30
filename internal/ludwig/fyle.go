/**********************************************************************}
{                                                                      }
{            L      U   U   DDDD   W      W  IIIII   GGGG              }
{            L      U   U   D   D   W    W     I    G                  }
{            L      U   U   D   D   W ww W     I    G   GG             }
{            L      U   U   D   D    W  W      I    G    G             }
{            LLLLL   UUU    DDDD     W  W    IIIII   GGGG              }
{                                                                      }
{**********************************************************************/

// Name:         FYLE
//
// Description:  Open/Create, Read/Write, Close/Delete Input/Output files.

package ludwig

import (
	"ludwig-go/internal/files"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

var (
	errNoFileOpen         = files.MsgNoFileOpen
	errFileAlreadyOpen    = files.MsgFileAlreadyOpen
	errNotOutputFile      = files.MsgNotOutputFile
	errNotInputFile       = files.MsgNotInputFile
	errNoMoreFilesAllowed = files.MsgNoMoreFilesAllowed
	errNoOutput           = files.MsgNoOutput
	errEmpty              = text.ErrQuiet
)

const blankName = "                               "

// FileName returns a file's name, in the specified width.
func FileName(fp *files.File, maxLen int) string {
	if maxLen < 5 {
		maxLen = 5
	}
	var headLen, tailLen int
	if len(fp.Filename) <= maxLen {
		headLen = len(fp.Filename)
		tailLen = 0
	} else {
		// Cut chars out the middle of the file name, insert '---'
		tailLen = (maxLen - 3) / 2
		headLen = maxLen - 3 - tailLen
	}
	if tailLen == 0 {
		return fp.Filename[:headLen]
	} else {
		return fp.Filename[:headLen] + "---" + fp.Filename[len(fp.Filename)-tailLen:]
	}
}

// Table lists the current files.
func (fs *FileState) Table() {
	Screen.Unload()
	ScreenHome(true)
	ScreenWriteStrWidth(0, "Usage   Mod Frame  Filename", 27)
	ScreenWriteln()
	ScreenWriteStrWidth(0, "------- --- ------ --------", 27)
	ScreenWriteln()
	ScreenWriteln()
	for fileSlot := 1; fileSlot <= MaxFiles; fileSlot++ {
		if fs.Files[fileSlot] != nil {
			var frameName string
			if fs.Frames[fileSlot] != nil {
				frameName = fs.Frames[fileSlot].Span.Name
			} else {
				frameName = blankName[:6]
			}

			if fs.Frames[fileSlot] != nil {
				if fs.Files[fileSlot].OutputFlag {
					ScreenWriteStrWidth(0, "FO ", 3)
				} else {
					ScreenWriteStrWidth(0, "FI ", 3)
				}
			} else if fileSlot == fs.GlobalInput {
				ScreenWriteStrWidth(0, "FGI", 3)
			} else if fileSlot == fs.GlobalOutput {
				ScreenWriteStrWidth(0, "FGO", 3)
			} else if fs.Files[fileSlot].OutputFlag {
				ScreenWriteStrWidth(0, "FFO", 3)
			} else {
				ScreenWriteStrWidth(0, "FFI", 3)
			}

			if fs.Files[fileSlot].Eof {
				ScreenWriteStrWidth(1, "EOF", 3)
			} else {
				ScreenWriteStrWidth(1, "   ", 3)
			}

			if fs.Frames[fileSlot] != nil {
				if fs.Frames[fileSlot].TextModified {
					ScreenWriteStrWidth(1, " * ", 3)
				} else {
					ScreenWriteStrWidth(1, "   ", 3)
				}
			} else {
				ScreenWriteStrWidth(1, "   ", 3)
			}

			ScreenWriteNameStr(1, frameName, max(6, len(frameName)))
			if len(frameName) > 6 {
				ScreenWriteln()
				ScreenWriteStrWidth(0, "                  ", 18)
			}

			var room int
			if terminal.LudwigMode == terminal.LudwigScreen {
				room = terminal.TerminalInfo.Width - 18 - 1
			} else {
				room = files.FileNameLen
			}
			ScreenWriteFileNameStr(1, FileName(fs.Files[fileSlot], room))
			ScreenWriteln()
		}
	}
	Screen.Pause()
}

// FileFixEOP updates the end-of-page marker
func FileFixEOP(eof bool, eopLine *text.Line) {
	if eof {
		eopLine.Str.FillCopyBytes([]byte("<End of File>  "), 1, text.MaxStrLen, ' ')
	} else {
		eopLine.Str.FillCopyBytes([]byte("<Page Boundary>"), 1, text.MaxStrLen, ' ')
	}
	if eopLine.ScrRowNr != 0 {
		terminal.Dim()
		Screen.DrawLine(eopLine)
		terminal.Normal()
	}
}

// FileCreateOpen parses argv and creates I/O streams to files. It returns
// the input and output files, either of which is nil if not opened (or the
// value passed in, if the parse type does not use it), and whether parsing
// succeeded. The returned files should always be assigned back.
func FileCreateOpen(argv []string, parse files.ParseKind, inputfp *files.File, outputfp *files.File) (*files.File, *files.File, error) {
	switch parse {
	case files.ParseCommand, files.ParseInput, files.ParseEdit, files.ParseStdin, files.ParseExecute:
		if inputfp != nil {
			return inputfp, outputfp, files.MsgFileAlreadyInUse
		}
		inputfp = &files.File{}
		inputfp.Valid = false
		inputfp.FirstLine = nil
		inputfp.LastLine = nil
		inputfp.LineCount = 0
		inputfp.OutputFlag = false
		inputfp.Eof = false
	}

	switch parse {
	case files.ParseCommand, files.ParseOutput, files.ParseEdit:
		if outputfp != nil {
			return inputfp, outputfp, files.MsgFileAlreadyInUse
		}
		outputfp = &files.File{}
		outputfp.Valid = false
		outputfp.FirstLine = nil
		outputfp.LastLine = nil
		outputfp.LineCount = 0
		outputfp.OutputFlag = true
	}

	ok := files.Parse(argv, parse, &FileData, inputfp, outputfp)
	if inputfp != nil && !inputfp.Valid {
		inputfp = nil
	}
	if outputfp != nil && !outputfp.Valid {
		outputfp = nil
	}
	if !ok {
		// FilesysParse has already reported the reason.
		return inputfp, outputfp, text.ErrQuiet
	}
	return inputfp, outputfp, nil
}

// FileCloseDelete closes a file, if it is an output file it can optionally be
// deleted. It returns nil and true if the file was closed, or fp and false
// otherwise. The returned file should always be assigned back:
//
//	fs.Files[slot], ok = FileCloseDelete(fs.Files[slot], false, true)
func FileCloseDelete(fp *files.File, delet bool, msgs bool) (*files.File, bool) {
	if fp != nil {
		deletFlag := 0
		if delet {
			deletFlag = 1
		}
		if err := files.Close(fp, deletFlag, msgs); err == nil {
			return nil, true
		} else {
			Screen.Message(err)
		}
	}
	return fp, false
}

// FileRead reads a series of lines from input file.
func FileRead(fp *files.File, count int, bestTry bool) (*text.Line, *text.Line, int, error) {
	if fp.OutputFlag {
		return nil, nil, 0, files.MsgNotInputFile
	}

	var line *text.Line
	for count > fp.LineCount && !fp.Eof {
		buffer := text.NewBlankStr(text.MaxStrLen)
		if outlen, ok := files.Read(fp, buffer); ok {
			if outlen > 0 {
				outlen = buffer.TrimmedLen(' ', outlen)
			}
			line, _ = text.LinesCreate(1)
			line.ChangeLength(outlen)
			line.Str.FillCopy(buffer, 1, outlen, 1, line.Len(), ' ')
			line.Used = outlen
			line.BLink = fp.LastLine
			if fp.LastLine != nil {
				fp.LastLine.FLink = line
			} else {
				fp.FirstLine = line
			}
			fp.LastLine = line
			fp.LineCount++
		} else if !fp.Eof {
			// Something drastically wrong with the input!
			// As a TEMPORARY measure, ignore.
		}
	}

	// Check there are enough lines.
	if fp.LineCount < count {
		if !bestTry {
			return nil, nil, 0, files.MsgNotEnoughInputLeft
		}
		count = fp.LineCount
	}

	// Break off the required lines.
	var first, last *text.Line
	if count == 0 {
		first = nil
		last = nil
	} else if fp.LineCount == count {
		// Give caller the whole list.
		first = fp.FirstLine
		last = fp.LastLine
		fp.FirstLine = nil
		fp.LastLine = nil
		fp.LineCount = 0
	} else {
		// Give caller the first 'count' lines in the list.
		// Find last line to be removed.
		if count < fp.LineCount/2 {
			line = fp.FirstLine
			for i := 2; i <= count; i++ {
				line = line.FLink
			}
		} else {
			line = fp.LastLine
			for i := fp.LineCount; i > count; i-- {
				line = line.BLink
			}
		}

		// Remove lines from list.
		first = fp.FirstLine
		last = line
		fp.FirstLine = line.FLink
		line.FLink = nil
		fp.FirstLine.BLink = nil
		fp.LineCount -= count
	}

	return first, last, count, nil
}

// FileWrite writes a series of lines to an output file.
func FileWrite(firstLine *text.Line, lastLine *text.Line, fp *files.File) bool {
	for firstLine != nil {
		if !files.Write(fp, firstLine.Str, firstLine.Used) {
			return false
		}
		if firstLine == lastLine {
			return true
		}
		firstLine = firstLine.FLink
	}
	return true
}

// Windthru writes all the remaining input file to the output file.
func (fs *FileState) Windthru(current *Frame, fromSpan bool) bool {
	if current.OutputFile == 0 {
		return false
	}
	if fs.Files[current.OutputFile] == nil {
		return false
	}
	if current.TextModified && !fromSpan {
		Screen.Message(files.MsgWritingFile)
		if terminal.LudwigMode == terminal.LudwigScreen {
			terminal.Flush()
		}
	}
	defer func() {
		if current.TextModified && !fromSpan {
			Screen.ClearMsgs(false)
		}
	}()

	firstLine := current.FirstGroup.FirstLine
	lastLine := current.LastGroup.LastLine.BLink

	if firstLine != nil && lastLine != nil {
		if current.TextModified {
			if !FileWrite(firstLine, lastLine, fs.Files[current.OutputFile]) {
				return false
			}
		}
		text.MarksSqueeze(firstLine, 1, lastLine.FLink, 1)
		text.LinesExtract(firstLine, lastLine)
		if current.InputFile != 0 {
			if fs.Files[current.InputFile] != nil {
				fs.Files[current.InputFile].LineCount = 0
			}
		}
	}

	result := true
	if current.TextModified {
		if current.InputFile != 0 {
			if fs.Files[current.InputFile] != nil {
				if !fs.Files[current.InputFile].Eof {
					buffer := text.NewBlankStr(text.MaxStrLen)
					for {
						outlen, ok := files.Read(fs.Files[current.InputFile], buffer)
						if !ok {
							break
						}
						buflen := 0
						if outlen > 0 {
							buflen = buffer.TrimmedLen(' ', outlen)
						}
						if !files.Write(fs.Files[current.OutputFile], buffer, buflen) {
							return false
						}
					}
				}
				result = fs.Files[current.InputFile].Eof
			}
		}
	}
	return result
}

// FileRewind rewinds a file.
func FileRewind(fp *files.File) bool {
	if fp != nil {
		if fp.FirstLine != nil {
			fp.FirstLine = nil
			fp.LastLine = nil
			fp.LineCount = 0
		}
	}
	files.Rewind(fp)
	return true
}

// Page handles paging operations. If writing the paged-out lines fails it
// sets ExitAbort.
func (fs *FileState) Page(currentFrame *Frame) bool {
	firstLine, lastLine, ok := ExecComputeLineRange(currentFrame, LeadParamNIndef, 0)
	if !ok {
		Screen.Message(DbgInternalLogicError)
		return false
	}

	// Page out the stuff above the dot line.
	if firstLine != nil {
		if currentFrame.OutputFile != 0 &&
			!FileWrite(firstLine, lastLine, fs.Files[currentFrame.OutputFile]) {
			ExitAbort = true
			return false
		}
		if lastLine.FLink == nil {
			return false
		}
		text.MarksSqueeze(firstLine, 1, lastLine.FLink, 1)
		text.LinesExtract(firstLine, lastLine)
	}

	defer func() {
		SetupSyntaxHighlighting(currentFrame)
		if currentFrame.InputFile != 0 {
			FileFixEOP(fs.Files[currentFrame.InputFile].Eof, currentFrame.LastGroup.LastLine)
		}
	}()

	// Page in the new lines
	if currentFrame.InputFile == 0 {
		return true
	}
	for (currentFrame.SpaceLeft*10 > currentFrame.SpaceLimit) && !TtControlC {
		var i int
		var err error
		if firstLine, lastLine, i, err = FileRead(fs.Files[currentFrame.InputFile], 50, true); err != nil {
			Screen.Message(err)
			return false
		}
		currentFrame.InputCount += i

		if firstLine == nil {
			return true
		}
		text.LinesInject(firstLine, lastLine, currentFrame.LastGroup.LastLine)

		// If dot was on the null line, shift it onto the first line
		if currentFrame.Dot.Line.FLink == nil {
			currentFrame.Dot = text.MarkCreate(firstLine, currentFrame.Dot.Col, currentFrame.Dot)
		}
	}
	return true
}

func checkSlotAllocation(slot int, mustBeAllocated bool) error {
	if (slot == 0) == mustBeAllocated {
		if mustBeAllocated {
			return errNoFileOpen
		} else {
			return errFileAlreadyOpen
		}
	}
	return nil
}

func (fs *FileState) checkSlotUsage(slot int, mustBeInUse bool) error {
	if err := checkSlotAllocation(slot, true); err != nil {
		return err
	}
	if (fs.Files[slot] == nil) == mustBeInUse {
		if mustBeInUse {
			return errNoFileOpen
		} else {
			return errFileAlreadyOpen
		}
	}
	return nil
}

func (fs *FileState) checkSlotDirection(slot int, mustBeOutput bool) error {
	if err := fs.checkSlotUsage(slot, true); err != nil {
		return err
	}
	if fs.Files[slot].OutputFlag != mustBeOutput {
		if mustBeOutput {
			return errNotOutputFile
		} else {
			return errNotInputFile
		}
	}
	return nil
}

func (fs *FileState) freeFile(slot int) error {
	if err := checkSlotAllocation(slot, true); err != nil {
		return err
	}
	if frame := fs.Frames[slot]; frame != nil {
		if slot == frame.OutputFile {
			frame.DetachOutput()
		} else {
			FileFixEOP(true, frame.LastGroup.LastLine)
			frame.DetachInput()
		}
		fs.Frames[slot] = nil
	} else if slot == fs.GlobalInput {
		fs.GlobalInput = 0
	} else if slot == fs.GlobalOutput {
		fs.GlobalOutput = 0
	}
	return nil
}

func (fs *FileState) getFreeSlot(fileSlot int) (int, error) {
	slot := 1
	for slot <= MaxFiles && (fs.Files[slot] != nil || slot == fileSlot) {
		slot++
	}
	if slot > MaxFiles {
		return -1, errNoMoreFilesAllowed
	}
	return slot, nil
}

func getFileName(frame *Frame, tparam *text.TPar, command Commands) (string, error) {
	tpFileName := text.TPar{}
	if err := TparGet1(frame, tparam, command, &tpFileName); err != nil {
		return "", err
	}
	return tpFileName.Str.Slice(1, tpFileName.Len), nil
}

// Command executes file commands.
func (fs *FileState) Command(frame *Frame, command Commands, rept LeadParam, count int, tparam *text.TPar, fromSpan bool) bool {
	savedCmd := command
	if rept == LeadParamMinus && command != CmdFileWrite {
		savedCmd = command
		command = CmdFileClose
	}

	var err error
	fileSlot := 0

	defer func() {
		if err != nil && err != errEmpty {
			Screen.Message(err)
		}
	}()

	switch command {
	case CmdFileInput:
		if err = checkSlotAllocation(frame.InputFile, false); err != nil {
			return false
		}
		if fileSlot, err = fs.getFreeSlot(fileSlot); err != nil {
			return false
		}
		var fnm string
		if fnm, err = getFileName(frame, tparam, command); err != nil {
			return false
		}
		if fs.Files[fileSlot], _, err = FileCreateOpen([]string{fnm}, files.ParseInput, fs.Files[fileSlot], nil); err != nil {
			return false
		}
		fs.Attach(fileSlot, frame)
		if !fromSpan {
			Screen.Message(files.MsgLoadingFile)
			if terminal.LudwigMode == terminal.LudwigScreen {
				terminal.Flush()
			}
		}
		fs.Page(frame)
		if !fromSpan {
			Screen.ClearMsgs(false)
		}

	case CmdFileGlobalInput:
		if err = checkSlotAllocation(fs.GlobalInput, false); err != nil {
			return false
		}
		if fileSlot, err = fs.getFreeSlot(fileSlot); err != nil {
			return false
		}
		if fs.Files[fileSlot] == nil {
			var fnm string
			if fnm, err = getFileName(frame, tparam, command); err != nil {
				return false
			}
			if fs.Files[fileSlot], _, err = FileCreateOpen([]string{fnm}, files.ParseInput, fs.Files[fileSlot], nil); err != nil {
				return false
			}
		}
		fs.GlobalInput = fileSlot

	case CmdFileEdit:
		if err = checkSlotAllocation(frame.InputFile, false); err != nil {
			return false
		}
		if err = checkSlotAllocation(frame.OutputFile, false); err != nil {
			return false
		}
		if fileSlot, err = fs.getFreeSlot(fileSlot); err != nil {
			return false
		}
		var fileSlot2 int
		if fileSlot2, err = fs.getFreeSlot(fileSlot); err != nil {
			return false
		}
		var fnm string
		if fnm, err = getFileName(frame, tparam, command); err != nil {
			return false
		}
		if fs.Files[fileSlot], fs.Files[fileSlot2], err = FileCreateOpen([]string{fnm}, files.ParseEdit, fs.Files[fileSlot], fs.Files[fileSlot2]); err != nil {
			return false
		}
		fs.Attach(fileSlot, frame)
		fs.Attach(fileSlot2, frame)
		if !fromSpan {
			Screen.Message(files.MsgLoadingFile)
			if terminal.LudwigMode == terminal.LudwigScreen {
				terminal.Flush()
			}
		}
		fs.Page(frame)
		if !fromSpan {
			Screen.ClearMsgs(false)
		}

	case CmdFileExecute:
		if err = checkSlotAllocation(frame.InputFile, false); err != nil {
			return false
		}
		if fileSlot, err = fs.getFreeSlot(fileSlot); err != nil {
			return false
		}
		var fnm string
		if fnm, err = getFileName(frame, tparam, command); err != nil {
			return false
		}
		if fs.Files[fileSlot], _, err = FileCreateOpen([]string{fnm}, files.ParseExecute, fs.Files[fileSlot], nil); err != nil {
			return false
		}
		fs.Attach(fileSlot, frame)
		fs.Page(frame)
		if err = fs.freeFile(fileSlot); err != nil {
			return false
		}
		var ok bool
		if fs.Files[fileSlot], ok = FileCloseDelete(fs.Files[fileSlot], true, false); !ok {
			return false
		}

	case CmdFileClose:
		switch savedCmd {
		case CmdFileInput:
			fileSlot = frame.InputFile
		case CmdFileOutput:
			fileSlot = frame.OutputFile
		case CmdFileGlobalInput:
			fileSlot = fs.GlobalInput
		case CmdFileGlobalOutput:
			fileSlot = fs.GlobalOutput
		case CmdFileEdit:
			fileSlot = frame.InputFile
		}
		if savedCmd == CmdFileOutput || savedCmd == CmdFileEdit {
			if !fs.Windthru(frame, fromSpan) {
				return false
			}
			Screen.Fixup(frame)
		}
		if err = fs.freeFile(fileSlot); err != nil {
			return false
		}
		if savedCmd == CmdFileGlobalInput || savedCmd == CmdFileGlobalOutput {
			var ok bool
			if fs.Files[fileSlot], ok = FileCloseDelete(fs.Files[fileSlot], false, true); !ok {
				return false
			}
		} else {
			var ok bool
			if fs.Files[fileSlot], ok = FileCloseDelete(fs.Files[fileSlot], !frame.TextModified,
				frame.TextModified || !fs.Files[fileSlot].OutputFlag); !ok {
				return false
			}
		}
		if savedCmd == CmdFileEdit {
			fileSlot = frame.OutputFile
			if err = fs.freeFile(fileSlot); err != nil {
				return false
			}
			var ok bool
			if fs.Files[fileSlot], ok = FileCloseDelete(fs.Files[fileSlot], !frame.TextModified, frame.TextModified); !ok {
				return false
			}
		}
		if savedCmd == CmdFileOutput || savedCmd == CmdFileEdit {
			frame.TextModified = false
		}

	case CmdFileKill:
		fileSlot = frame.OutputFile
		if err = fs.freeFile(fileSlot); err != nil {
			return false
		}
		var ok bool
		if fs.Files[fileSlot], ok = FileCloseDelete(fs.Files[fileSlot], true, true); !ok {
			return false
		}

	case CmdFileGlobalKill:
		fileSlot = fs.GlobalOutput
		if err = fs.freeFile(fileSlot); err != nil {
			return false
		}
		var ok bool
		if fs.Files[fileSlot], ok = FileCloseDelete(fs.Files[fileSlot], true, true); !ok {
			return false
		}

	case CmdFileOutput:
		if err = checkSlotAllocation(frame.OutputFile, false); err != nil {
			return false
		}
		if fileSlot, err = fs.getFreeSlot(fileSlot); err != nil {
			return false
		}
		var fnm string
		if fnm, err = getFileName(frame, tparam, command); err != nil {
			return false
		}
		if frame.InputFile != 0 {
			if fs.Files[frame.InputFile], fs.Files[fileSlot], err = FileCreateOpen([]string{fnm}, files.ParseOutput, fs.Files[frame.InputFile], fs.Files[fileSlot]); err != nil {
				return false
			}
		} else {
			if _, fs.Files[fileSlot], err = FileCreateOpen([]string{fnm}, files.ParseOutput, nil, fs.Files[fileSlot]); err != nil {
				return false
			}
		}
		fs.Attach(fileSlot, frame)

	case CmdFileGlobalOutput:
		if err = checkSlotAllocation(fs.GlobalOutput, false); err != nil {
			return false
		}
		if fileSlot, err = fs.getFreeSlot(fileSlot); err != nil {
			return false
		}
		if fs.Files[fileSlot] == nil {
			var fnm string
			if fnm, err = getFileName(frame, tparam, command); err != nil {
				return false
			}
			if _, fs.Files[fileSlot], err = FileCreateOpen([]string{fnm}, files.ParseOutput, nil, fs.Files[fileSlot]); err != nil {
				return false
			}
		}
		fs.GlobalOutput = fileSlot

	case CmdFileRead:
		if err = checkSlotAllocation(fs.GlobalInput, true); err != nil {
			return false
		}
		linesToRead := count
		if rept == LeadParamPIndef {
			linesToRead = MaxInt
		}
		var first, last *text.Line
		if first, last, _, err = FileRead(fs.Files[fs.GlobalInput], linesToRead, rept == LeadParamPIndef); err != nil {
			return false
		}
		if first != nil {
			text.LinesInject(first, last, frame.Dot.Line)
			frame.Marks[text.MarkEquals] = text.MarkCreate(first, 1, frame.Marks[text.MarkEquals])
			frame.TextModified = true
			frame.Marks[text.MarkModified] = text.MarkCreate(last.FLink, 1, frame.Marks[text.MarkModified])
			frame.Dot = text.MarkCreate(last.FLink, 1, frame.Dot)
		}

	case CmdFileWrite:
		if err = checkSlotAllocation(fs.GlobalOutput, true); err != nil {
			return false
		}
		if !fromSpan {
			Screen.Message(files.MsgWritingFile)
			if terminal.LudwigMode == terminal.LudwigScreen {
				terminal.Flush()
			}
		}
		first, last, ok := ExecComputeLineRange(frame, rept, int(count))
		if !ok {
			return false
		}
		if first != nil {
			if !FileWrite(first, last, fs.Files[fs.GlobalOutput]) {
				return false
			}
		}
		if !fromSpan {
			Screen.ClearMsgs(false)
		}

	case CmdFileRewind:
		if err = fs.checkSlotDirection(frame.InputFile, false); err != nil {
			return false
		}
		if !FileRewind(fs.Files[frame.InputFile]) {
			return false
		}
		if !fromSpan {
			Screen.Message(files.MsgLoadingFile)
			if terminal.LudwigMode == terminal.LudwigScreen {
				terminal.Flush()
			}
		}
		fs.Page(frame)
		if !fromSpan {
			Screen.ClearMsgs(false)
		}

	case CmdFileGlobalRewind:
		if err = fs.checkSlotDirection(fs.GlobalInput, false); err != nil {
			return false
		}
		if !FileRewind(fs.Files[fs.GlobalInput]) {
			return false
		}

	case CmdFileSave:
		if frame.OutputFile == 0 {
			err = errNoOutput
			return false
		}
		if !frame.TextModified {
			if !fromSpan {
				Screen.Message(files.MsgNotModified)
				if terminal.LudwigMode == terminal.LudwigScreen {
					terminal.Flush()
				}
			}
			return true
		}
		if !fromSpan {
			Screen.Message(files.MsgSavingFile)
			if terminal.LudwigMode == terminal.LudwigScreen {
				terminal.Flush()
			}
		}
		linesWritten := fs.Files[frame.OutputFile].LCounter
		first := frame.FirstGroup.FirstLine
		last := frame.LastGroup.LastLine.BLink
		if last != nil {
			if !FileWrite(first, last, fs.Files[frame.OutputFile]) {
				return false
			}
		}
		var dummyFptr *files.File
		if frame.InputFile != 0 {
			dummyFptr = fs.Files[frame.InputFile]
		}
		if !files.Save(dummyFptr, fs.Files[frame.OutputFile], linesWritten) {
			return false
		}
		var nrLines int
		if last == nil {
			nrLines = 0
		} else {
			nrLines = last.Number()
		}
		frame.InputCount = fs.Files[frame.OutputFile].LCounter + nrLines
		if frame.InputFile != 0 {
			fs.Files[frame.InputFile].LCounter = frame.InputCount
		}
		frame.TextModified = false
	}

	return true
}
