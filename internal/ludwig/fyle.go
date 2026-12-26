// Open/Create, Read/Write, Close/Delete Input/Output files.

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

// fileName returns a file's name, in the specified width.
func fileName(fp *files.File, maxLen int) string {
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
	}
	return fp.Filename[:headLen] + "---" + fp.Filename[len(fp.Filename)-tailLen:]
}

// table lists the current files.
func (fs *FileState) table() {
	Screen.unload()
	screenHome(true)
	screenWriteStrWidth(0, "Usage   Mod Frame  Filename", 27)
	screenWriteln()
	screenWriteStrWidth(0, "------- --- ------ --------", 27)
	screenWriteln()
	screenWriteln()
	for fileSlot := 1; fileSlot <= maxFiles; fileSlot++ {
		if fs.Files[fileSlot] != nil {
			var frameName string
			if fs.Frames[fileSlot] != nil {
				frameName = fs.Frames[fileSlot].Span.Name
			} else {
				frameName = blankName[:6]
			}

			if fs.Frames[fileSlot] != nil {
				if fs.Files[fileSlot].OutputFlag {
					screenWriteStrWidth(0, "FO ", 3)
				} else {
					screenWriteStrWidth(0, "FI ", 3)
				}
			} else if fileSlot == fs.GlobalInput {
				screenWriteStrWidth(0, "FGI", 3)
			} else if fileSlot == fs.GlobalOutput {
				screenWriteStrWidth(0, "FGO", 3)
			} else if fs.Files[fileSlot].OutputFlag {
				screenWriteStrWidth(0, "FFO", 3)
			} else {
				screenWriteStrWidth(0, "FFI", 3)
			}

			if fs.Files[fileSlot].EOF {
				screenWriteStrWidth(1, "EOF", 3)
			} else {
				screenWriteStrWidth(1, "   ", 3)
			}

			if fs.Frames[fileSlot] != nil {
				if fs.Frames[fileSlot].TextModified {
					screenWriteStrWidth(1, " * ", 3)
				} else {
					screenWriteStrWidth(1, "   ", 3)
				}
			} else {
				screenWriteStrWidth(1, "   ", 3)
			}

			screenWriteNameStr(1, frameName, max(6, len(frameName)))
			if len(frameName) > 6 {
				screenWriteln()
				screenWriteStrWidth(0, "                  ", 18)
			}

			var room int
			if terminal.LudwigMode == terminal.LudwigScreen {
				room = terminal.TerminalInfo.Width - 18 - 1
			} else {
				room = files.FileNameLen
			}
			screenWriteFileNameStr(1, fileName(fs.Files[fileSlot], room))
			screenWriteln()
		}
	}
	Screen.pause()
}

// fileFixEOP updates the end-of-page marker. Only the marker is rewritten:
// the frame's name follows it on the same line.
func fileFixEOP(eof bool, eopLine *text.Line) {
	marker := "<Page Boundary>"
	if eof {
		marker = "<End of File>  "
	}
	eopLine.Str.FillCopyString(marker, 1, len(marker), ' ')
	if eopLine.ScrRowNr() != 0 {
		terminal.Dim()
		Screen.drawLine(eopLine)
		terminal.Normal()
	}
}

// FileCreateOpen parses argv and creates I/O streams to files. It returns
// the input and output files, either of which is nil if not opened (or the
// value passed in, if the parse type does not use it), and whether parsing
// succeeded. The returned files should always be assigned back.
func FileCreateOpen(argv []string, parse files.ParseKind, inputfp *files.File, outputfp *files.File) (*files.File, *files.File, error) {
	switch parse {
	case files.ParseCommand, files.ParseInput, files.ParseGlobalInput, files.ParseEdit, files.ParseStdin, files.ParseExecute:
		if inputfp != nil {
			return inputfp, outputfp, files.MsgFileAlreadyInUse
		}
		inputfp = &files.File{}
		inputfp.Valid = false
		inputfp.OutputFlag = false
		inputfp.EOF = false
	}

	switch parse {
	case files.ParseCommand, files.ParseOutput, files.ParseEdit:
		if outputfp != nil {
			return inputfp, outputfp, files.MsgFileAlreadyInUse
		}
		outputfp = &files.File{}
		outputfp.Valid = false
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

// fileCloseDelete closes a file, if it is an output file it can optionally be
// deleted. It returns nil and true if the file was closed, or fp and false
// otherwise. The returned file should always be assigned back:
//
//	fs.Files[slot], ok = fileCloseDelete(fs.Files[slot], false, true)
func fileCloseDelete(fp *files.File, delet bool, msgs bool) (*files.File, bool) {
	if fp != nil {
		deletFlag := 0
		if delet {
			deletFlag = 1
		}
		err := files.Close(fp, deletFlag, msgs)
		if err == nil {
			return nil, true
		}
		ShowMessage(err)
	}
	return fp, false
}

// fileRead reads a series of lines from input file.
func fileRead(fp *files.File, count int, bestTry bool) (*text.Line, *text.Line, int, error) {
	if fp.OutputFlag {
		return nil, nil, 0, files.MsgNotInputFile
	}

	for count > fp.Pending.Count && !fp.EOF {
		if buffer, outlen, ok := files.Read(fp); ok {
			if outlen > 0 {
				outlen = buffer.TrimmedLen(' ', outlen)
			}
			line, _ := text.LinesCreate(1)
			line.ChangeLength(outlen)
			line.Str.FillCopy(buffer, 1, outlen, 1, line.Len(), ' ')
			line.Used = outlen
			fp.Pending.Append(line)
		} else if !fp.EOF { //revive:disable-line:empty-block
			// Unreachable in practice: files.Read sets EOF on every failure.
			// The Pascal original ignored a failed read here, and this keeps
			// that, rather than inventing an error path nothing exercises.
		}
	}

	if fp.Pending.Count < count {
		if !bestTry {
			return nil, nil, 0, files.MsgNotEnoughInputLeft
		}
		count = fp.Pending.Count
	}

	taken := fp.Pending.TakeFirst(count)
	return taken.First, taken.Last, taken.Count, nil
}

// fileWrite writes a series of lines to an output file. If the file must
// switch to UTF-8 to hold them, it does so before writing any, so a switch
// that fails leaves none of them written and they can be written again.
func fileWrite(firstLine *text.Line, lastLine *text.Line, fp *files.File) bool {
	for line := range text.LinesBetween(firstLine, lastLine) {
		if err := files.PrepareFor(fp, &line.Str, line.Used); err != nil {
			ShowMessage(err)
			return false
		}
	}
	for line := range text.LinesBetween(firstLine, lastLine) {
		if !files.Write(fp, &line.Str, line.Used) {
			return false
		}
	}
	return true
}

// windthru writes all the remaining input file to the output file.
func (fs *FileState) windthru(current *Frame, fromSpan bool) bool {
	if current.OutputFile == 0 {
		return false
	}
	if fs.Files[current.OutputFile] == nil {
		return false
	}
	if current.TextModified && !fromSpan {
		ShowMessage(files.MsgWritingFile)
		if terminal.LudwigMode == terminal.LudwigScreen {
			terminal.Flush()
		}
	}
	defer func() {
		if current.TextModified && !fromSpan {
			Screen.ClearMsgs(false)
		}
	}()

	firstLine := current.FirstLine()
	lastLine := current.LastLine().Prev()

	if firstLine != nil && lastLine != nil {
		if current.TextModified {
			if !fileWrite(firstLine, lastLine, fs.Files[current.OutputFile]) {
				return false
			}
		}
		current.dropLines(firstLine, lastLine)
		if current.InputFile != 0 {
			if fs.Files[current.InputFile] != nil {
				fs.Files[current.InputFile].Pending.Count = 0
			}
		}
	}

	result := true
	if current.TextModified {
		if current.InputFile != 0 {
			if fs.Files[current.InputFile] != nil {
				if !fs.Files[current.InputFile].EOF &&
					!files.CopyRest(fs.Files[current.InputFile], fs.Files[current.OutputFile], true) {
					return false
				}
				result = fs.Files[current.InputFile].EOF
			}
		}
	}
	return result
}

// dropLines takes the lines from first to last out of the frame as they
// are written to its file, which renumbers the lines after, so the frame's
// history no longer holds.
func (frame *Frame) dropLines(first, last *text.Line) {
	text.WithoutHistory(func() {
		text.MarksSqueeze(first, 1, last.Next(), 1)
		text.LinesExtract(first, last)
	})
	frame.ClearHistory()
}

// fileRewind rewinds a file.
func fileRewind(fp *files.File) bool {
	if fp != nil {
		if fp.Pending.First != nil {
			fp.Pending = text.LineChain{}
		}
	}
	files.Rewind(fp)
	return true
}

// Page handles paging operations. If writing the paged-out lines fails it
// sets ExitAbort.
func (fs *FileState) Page(currentFrame *Frame) bool {
	firstLine, lastLine, ok := computeLineRange(currentFrame, LeadParamNIndef, 0, nil)
	if !ok {
		ShowMessage(DbgInternalLogicError)
		return false
	}

	// Page out the stuff above the dot line.
	if firstLine != nil {
		if currentFrame.OutputFile != 0 &&
			!fileWrite(firstLine, lastLine, fs.Files[currentFrame.OutputFile]) {
			ExitAbort = true
			return false
		}
		if lastLine.Next() == nil {
			return false
		}
		currentFrame.dropLines(firstLine, lastLine)
	}

	defer func() {
		setupSyntaxHighlighting(currentFrame)
		if currentFrame.InputFile != 0 {
			fileFixEOP(fs.Files[currentFrame.InputFile].EOF, currentFrame.LastLine())
		}
	}()

	// Page in the new lines
	if currentFrame.InputFile == 0 {
		return true
	}
	for (currentFrame.SpaceLeft*10 > currentFrame.SpaceLimit) && !terminal.Interrupted() {
		var i int
		var err error
		if firstLine, lastLine, i, err = fileRead(fs.Files[currentFrame.InputFile], 50, true); err != nil {
			ShowMessage(err)
			return false
		}
		currentFrame.InputCount += i

		if firstLine == nil {
			return true
		}
		// Lines read in at the end leave the numbers of those before as
		// they were, so the history still holds.
		text.WithoutHistory(func() {
			text.LinesInject(firstLine, lastLine, currentFrame.LastLine())
		})

		// If dot was on the null line, shift it onto the first line
		if currentFrame.Dot.Line.Next() == nil {
			currentFrame.Dot = text.MarkCreate(firstLine, currentFrame.Dot.Col, currentFrame.Dot)
		}
	}
	return true
}

func checkSlotAllocation(slot int, mustBeAllocated bool) error {
	if (slot == 0) == mustBeAllocated {
		if mustBeAllocated {
			return errNoFileOpen
		}
		return errFileAlreadyOpen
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
		}
		return errFileAlreadyOpen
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
		}
		return errNotInputFile
	}
	return nil
}

func (fs *FileState) freeFile(slot int) error {
	if err := checkSlotAllocation(slot, true); err != nil {
		return err
	}
	if frame := fs.Frames[slot]; frame != nil {
		if slot == frame.OutputFile {
			frame.detachOutput()
		} else {
			fileFixEOP(true, frame.LastLine())
			frame.detachInput()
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
	for slot <= maxFiles && (fs.Files[slot] != nil || slot == fileSlot) {
		slot++
	}
	if slot > maxFiles {
		return -1, errNoMoreFilesAllowed
	}
	return slot, nil
}

func getFileArgs(frame *Frame, tparam *text.TPar, command Commands) ([]string, error) {
	tpFileName := text.TPar{}
	if err := tparGet1(frame, tparam, command, &tpFileName); err != nil {
		return nil, err
	}
	return files.FileParamArgs(tpFileName.Str.Slice(1, tpFileName.Len)), nil
}

// command executes file commands.
func (fs *FileState) command(frame *Frame, command Commands, rept LeadParam, count int, mark *text.Mark, tparam *text.TPar, fromSpan bool) bool {
	savedCmd := command
	if rept == LeadParamMinus && command != CmdFileWrite {
		savedCmd = command
		command = CmdFileClose
	}

	var err error
	fileSlot := 0

	defer func() {
		if err != nil && err != errEmpty {
			ShowMessage(err)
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
		var fileArgs []string
		if fileArgs, err = getFileArgs(frame, tparam, command); err != nil {
			return false
		}
		if fs.Files[fileSlot], _, err = FileCreateOpen(fileArgs, files.ParseInput, fs.Files[fileSlot], nil); err != nil {
			return false
		}
		fs.Attach(fileSlot, frame)
		if !fromSpan {
			ShowMessage(files.MsgLoadingFile)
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
			var fileArgs []string
			if fileArgs, err = getFileArgs(frame, tparam, command); err != nil {
				return false
			}
			if fs.Files[fileSlot], _, err = FileCreateOpen(fileArgs, files.ParseGlobalInput, fs.Files[fileSlot], nil); err != nil {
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
		var fileArgs []string
		if fileArgs, err = getFileArgs(frame, tparam, command); err != nil {
			return false
		}
		if fs.Files[fileSlot], fs.Files[fileSlot2], err = FileCreateOpen(fileArgs, files.ParseEdit, fs.Files[fileSlot], fs.Files[fileSlot2]); err != nil {
			return false
		}
		fs.Attach(fileSlot, frame)
		fs.Attach(fileSlot2, frame)
		if !fromSpan {
			ShowMessage(files.MsgLoadingFile)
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
		var fileArgs []string
		if fileArgs, err = getFileArgs(frame, tparam, command); err != nil {
			return false
		}
		if fs.Files[fileSlot], _, err = FileCreateOpen(fileArgs, files.ParseExecute, fs.Files[fileSlot], nil); err != nil {
			return false
		}
		fs.Attach(fileSlot, frame)
		fs.Page(frame)
		if err = fs.freeFile(fileSlot); err != nil {
			return false
		}
		var ok bool
		if fs.Files[fileSlot], ok = fileCloseDelete(fs.Files[fileSlot], true, false); !ok {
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
			out := fs.Files[frame.OutputFile]
			alreadySwitched := out != nil && out.SwitchedFor != 0
			if !fs.windthru(frame, fromSpan) {
				return false
			}
			if terminal.LudwigMode == terminal.LudwigScreen {
				Screen.Fixup(frame)
				// Fixup clears the messages shown while the frame was
				// written, and a switch to UTF-8 must outlast them.
				if out.SwitchedFor != 0 && !alreadySwitched {
					showMessageText(files.SwitchMessage(out))
				}
			}
		}
		if err = fs.freeFile(fileSlot); err != nil {
			return false
		}
		if savedCmd == CmdFileGlobalInput || savedCmd == CmdFileGlobalOutput {
			var ok bool
			if fs.Files[fileSlot], ok = fileCloseDelete(fs.Files[fileSlot], false, true); !ok {
				return false
			}
		} else {
			var ok bool
			if fs.Files[fileSlot], ok = fileCloseDelete(fs.Files[fileSlot], !frame.TextModified,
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
			if fs.Files[fileSlot], ok = fileCloseDelete(fs.Files[fileSlot], !frame.TextModified, frame.TextModified); !ok {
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
		if fs.Files[fileSlot], ok = fileCloseDelete(fs.Files[fileSlot], true, true); !ok {
			return false
		}

	case CmdFileGlobalKill:
		fileSlot = fs.GlobalOutput
		if err = fs.freeFile(fileSlot); err != nil {
			return false
		}
		var ok bool
		if fs.Files[fileSlot], ok = fileCloseDelete(fs.Files[fileSlot], true, true); !ok {
			return false
		}

	case CmdFileOutput:
		if err = checkSlotAllocation(frame.OutputFile, false); err != nil {
			return false
		}
		if fileSlot, err = fs.getFreeSlot(fileSlot); err != nil {
			return false
		}
		var fileArgs []string
		if fileArgs, err = getFileArgs(frame, tparam, command); err != nil {
			return false
		}
		if frame.InputFile != 0 {
			if fs.Files[frame.InputFile], fs.Files[fileSlot], err = FileCreateOpen(fileArgs, files.ParseOutput, fs.Files[frame.InputFile], fs.Files[fileSlot]); err != nil {
				return false
			}
		} else {
			if _, fs.Files[fileSlot], err = FileCreateOpen(fileArgs, files.ParseOutput, nil, fs.Files[fileSlot]); err != nil {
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
			var fileArgs []string
			if fileArgs, err = getFileArgs(frame, tparam, command); err != nil {
				return false
			}
			if _, fs.Files[fileSlot], err = FileCreateOpen(fileArgs, files.ParseOutput, nil, fs.Files[fileSlot]); err != nil {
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
			linesToRead = maxInt
		}
		var first, last *text.Line
		if first, last, _, err = fileRead(fs.Files[fs.GlobalInput], linesToRead, rept == LeadParamPIndef); err != nil {
			return false
		}
		if first != nil {
			text.LinesInject(first, last, frame.Dot.Line)
			frame.Marks[text.MarkEquals] = text.MarkCreate(first, 1, frame.Marks[text.MarkEquals])
			frame.TextModified = true
			frame.Marks[text.MarkModified] = text.MarkCreate(last.Next(), 1, frame.Marks[text.MarkModified])
			frame.Dot = text.MarkCreate(last.Next(), 1, frame.Dot)
		}

	case CmdFileWrite:
		if err = checkSlotAllocation(fs.GlobalOutput, true); err != nil {
			return false
		}
		if !fromSpan {
			ShowMessage(files.MsgWritingFile)
			if terminal.LudwigMode == terminal.LudwigScreen {
				terminal.Flush()
			}
		}
		first, last, ok := computeLineRange(frame, rept, int(count), mark)
		if !ok {
			return false
		}
		if first != nil {
			if !fileWrite(first, last, fs.Files[fs.GlobalOutput]) {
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
		if !fileRewind(fs.Files[frame.InputFile]) {
			return false
		}
		if !fromSpan {
			ShowMessage(files.MsgLoadingFile)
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
		if !fileRewind(fs.Files[fs.GlobalInput]) {
			return false
		}

	case CmdFileSave:
		if frame.OutputFile == 0 {
			err = errNoOutput
			return false
		}
		if !frame.TextModified {
			if !fromSpan {
				ShowMessage(files.MsgNotModified)
				if terminal.LudwigMode == terminal.LudwigScreen {
					terminal.Flush()
				}
			}
			return true
		}
		if !fromSpan {
			ShowMessage(files.MsgSavingFile)
			if terminal.LudwigMode == terminal.LudwigScreen {
				terminal.Flush()
			}
		}
		linesWritten := fs.Files[frame.OutputFile].LCounter
		first := frame.FirstLine()
		last := frame.LastLine().Prev()
		if last != nil {
			if !fileWrite(first, last, fs.Files[frame.OutputFile]) {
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
