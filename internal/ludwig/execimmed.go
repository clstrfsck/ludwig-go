// Outermost level of command execution for LUDWIG.

package ludwig

import (
	"fmt"
	"time"
	"unicode"

	"ludwig-go/internal/files"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

const (
	// Editors Extraordinaire
	defaultSpanName = "L. Wittgenstein und Sohn."
)

// beginsCommand reports whether key, pressed in frame in command mode, is the
// start of a command. A paste is inserted there too, rather than run as
// commands; once a command has begun it is part of it. The mouse is ignored once
// a command has begun, so must not begin one.
func beginsCommand(frame *Frame, key int) bool {
	switch key {
	case terminal.PasteKey, terminal.CloseKey, terminal.OpenKey, terminal.MouseKey:
		return false
	}
	return frame.ownKey(key) == nil && !actsOnSelection(frame, key)
}

func executeImmedScreen(frame *Frame, ed *Editor) {
	cmdSpan := Span{
		Name: defaultSpanName,
	}
	jammed := false
	// wrapping is set when typing wraps onto a new line, and so carries on
	// the step the typing began.
	wrapping := false
	var previous *Frame
	var lastCommand time.Time
	for {
		cmdSuccess := true
		ed.stopped = nil
		if !wrapping {
			text.BeginStep(frame.Frame)
		}
		wrapping = false

		ed.Files().warnOfSplitLines()
		ed.Files().warnOfUnhighlightedFrames()
		warnOfLostSteps(frame)
		if frame != previous {
			frame.refreshListing(lastCommand)
		}
		previous, lastCommand = frame, time.Now()
		// Make sure Dot is on the screen.
		Screen.Fixup(frame)

		var key int
		if editMode == modeCommand {
			key = terminal.GetKey()
			if !terminal.Interrupted() && beginsCommand(frame, key) {
				terminal.TakeBackKey(key)
				key = CommandIntroducer
			}
		} else {
			var end typingEnd
			end, jammed = takeTyping(frame, jammed)
			// typingInterrupted needs no case, as the interrupt is still pending
			// and so stops a command from running below.
			switch end {
			case typingWrapped:
				wrapping = true
				continue
			case typingRefused:
				cmdSuccess = false
			case typingAtCommand:
				key = terminal.GetKey()
			}
		}

		if cmdSuccess && !terminal.Interrupted() {
			Screen.endTyping(frame, CmdTable.binding(key).Command)
			// The command is a step of its own, apart from what was typed
			// before it.
			text.BeginStep(frame.Frame)
			frame, cmdSuccess = runKey(frame, ed, &cmdSpan, key)
		}

		text.EndStep()

		if terminal.Interrupted() {
			terminal.ClearInterrupt()
			if frame.Dot.Line.ScrRowNr() != 0 {
				Screen.redraw()
			} else {
				Screen.unload()
			}
		} else if !cmdSuccess {
			terminal.Beep()  // Complain.
			terminal.Flush() // Make sure they hear the complaint.
			ed.reportStopped(frame)
		} else {
			jammed = false
		}
		ExitAbort = false
	}
}

// runKey runs what key does when it is not typed as text, and returns the frame to
// go on in and whether it succeeded. The command introducer reads a command line,
// which is compiled into cmdSpan.
func runKey(frame *Frame, ed *Editor, cmdSpan *Span, key int) (*Frame, bool) {
	switch {
	case key == terminal.PasteKey:
		return pasteCommand(frame, ed)
	case actsOnSelection(frame, key):
		return selectionCommand(frame, ed, key)
	case key == terminal.CloseKey:
		Screen.hideSelection()
		return closeCommand(frame, ed.Files())
	case key == terminal.OpenKey:
		Screen.hideSelection()
		return openFiles(frame, ed, terminal.FilesToOpen())
	case key == CommandIntroducer:
		frame, ok := codeCompile(frame, ed.codeStore(), cmdSpan, false)
		if !ok {
			return frame, false
		}
		frame, ok, _ = codeInterpret(frame, ed, LeadParamNone, 1, cmdSpan.Code, false)
		return frame, ok
	}
	if own := frame.ownKey(key); own != nil {
		Screen.hideSearch()
		Screen.hideSelection()
		return own(frame, ed)
	}
	return runBinding(frame, ed, CmdTable.binding(key))
}

// typingEnd is why takeTyping stopped.
type typingEnd int

const (
	// typingAtCommand is for a key that is not text, which is the next to read.
	typingAtCommand typingEnd = iota
	// typingRefused is for text that there was no room for, or that the frame
	// does not take, which has been dropped.
	typingRefused
	// typingInterrupted is for an interrupt, which is still pending.
	typingInterrupted
	// typingWrapped is for text that goes on, on a new line.
	typingWrapped
)

// takeTyping takes what is typed in overtype or insert mode into frame at Dot,
// until something else is to be done. Typing is handled here rather than as a
// command, because the text is drawn as it is typed. jammed is whether typing
// has stopped at the right margin, so that no more is taken until a command
// succeeds; takeTyping returns whether it now has.
func takeTyping(frame *Frame, jammed bool) (end typingEnd, nowJammed bool) {
	for {
		// Check for boundaries where text cannot be accepted.
		if jammed || frame.Dot.Col == text.MaxStrLenP || refusesEdits(frame) {
			return refuseTyping(frame), jammed
		}

		// Typing stops at the right margin and the edge of the screen.
		inputLen := text.MaxStrLenP - frame.Dot.Col
		if frame.Dot.Col <= frame.MarginRight {
			inputLen = frame.MarginRight - frame.Dot.Col + 1
		}
		inputLen = min(inputLen, textWidth(frame)+1-dotCell(frame))

		// A key about to be typed needs the null line past the end of
		// the frame made real, and any shown matches or selection
		// hidden. These redraw, so Fixup then puts the cursor back at
		// Dot, where typing is echoed.
		if frame.Dot.Line.Next() == nil || Screen.searchFrame != nil || Screen.selectionFrame != nil {
			key := terminal.GetKey()
			if terminal.Interrupted() {
				return typingInterrupted, false
			}
			terminal.TakeBackKey(key)
			if unicode.IsPrint(rune(key)) && key != CommandIntroducer {
				if frame.Dot.Line.Next() == nil {
					frame.Dot.Line.RealizeNull()
				}
				Screen.hideSearch()
				Screen.hideSelection()
			}
			Screen.Fixup(frame)
		}

		typed, ok := typeText(frame, inputLen)
		if terminal.Interrupted() {
			if terminal.WindingUp() && typed > 0 && ok {
				frame.ModifiedAtDot()
			}
			return typingInterrupted, false
		}
		if !ok {
			return typingRefused, false
		}
		if typed == 0 {
			return typingAtCommand, false
		}
		frame.ModifiedAtDot()
		frame.Marks[text.MarkEquals] = text.MarkCreate(frame.Dot.Line, frame.Dot.Col-typed, frame.Marks[text.MarkEquals])

		if frame.Dot.Col != frame.MarginRight+1 {
			Screen.position(frame.Dot.Line, frame.Dot.Col)
			Screen.showAtDot(frame)
			terminal.MoveCurs(
				dotScreenCol(frame),
				frame.Dot.Line.ScrRowNr(),
			)
			continue
		}

		if !frame.Options.Has(text.OptAutoWrap) {
			terminal.Beep()
			frame.Dot.Col--
			terminal.MoveCurs(
				dotScreenCol(frame),
				frame.Dot.Line.ScrRowNr(),
			)
			return refuseTyping(frame), true
		}

		key := terminal.GetKey()
		if terminal.Interrupted() {
			return typingInterrupted, false
		}
		if unicode.IsPrint(rune(key)) && key != CommandIntroducer {
			if wrapLine(frame, key) != nil {
				return typingRefused, true
			}
			return typingWrapped, false
		}
		terminal.TakeBackKey(key)
	}
}

// refuseTyping reads the next key, where frame can take no text at Dot.
func refuseTyping(frame *Frame) typingEnd {
	if discardTypedChar(frame) {
		if refusesEdits(frame) {
			ShowMessage(readOnlyError(frame))
		}
		return typingRefused
	}
	if terminal.Interrupted() {
		return typingInterrupted
	}
	return typingAtCommand
}

// wrapLine splits Dot's line, which is full to the right margin, for key, which
// is typed next. A space only ends the line; any other key is put back, to be
// typed on the new line after the part of its word that moves there. If the line
// cannot be split, key is dropped, and Dot and the text stay as they were.
func wrapLine(frame *Frame, key int) error {
	splitCol := frame.MarginRight
	if key != ' ' {
		splitCol = wrapCol(frame)
	}
	frame.Dot.Col = splitCol + 1
	// Auto-indent can start the new line to the right of the split, if only
	// blanks are before it, and so leave no room for the text after Dot.
	equals, err := text.SplitLine(frame.Dot, 0, frame.Marks[text.MarkEquals])
	frame.Marks[text.MarkEquals] = equals
	if err != nil {
		frame.Dot.Col = frame.MarginRight + 1
		return err
	}
	equals.Line.TrimBlanks()
	frame.Dot.Col += frame.MarginRight - splitCol
	text.FitTabs()
	if key != ' ' {
		terminal.TakeBackKey(key)
	}
	return nil
}

// wrapCol returns the last column to leave on Dot's line when a word typed past
// the right margin wraps. That is the right margin, which breaks the word, if
// there is nowhere to split before it, or if auto-indent would start the new line
// no further left than the word is, as the word would then still not fit.
func wrapCol(frame *Frame) int {
	line := frame.Dot.Line
	gap, _, ok := gapToSplitAt(frame, line, frame.MarginRight)
	if !ok || line.ReturnCol(gap+1, true) > gap {
		return frame.MarginRight
	}
	return gap
}

// discardTypedChar reads the next key when frame has no room at Dot for more
// text, or takes none. A typed character is dropped, and it reports that it
// dropped one; any other key is put back for the command loop.
func discardTypedChar(frame *Frame) bool {
	key := terminal.GetKey()
	if terminal.Interrupted() {
		return false
	}
	if unicode.IsPrint(rune(key)) && key != CommandIntroducer && frame.ownKey(key) == nil {
		return true
	}
	terminal.TakeBackKey(key)
	return false
}

// typeText reads a batch of typed text into the line at Dot, by whichever
// of typeTextEchoed and typeTextLive suits the line. The echo assumes each
// character takes one screen cell, and moves the text after it by one, so
// typing beside a wide character or a combining mark, or before a tab, which
// narrows, or on a line that ends in marked blanks, as well as typing that
// syntax highlighting or the matching bracket must follow, edits the line as it
// goes and redraws it.
func typeText(frame *Frame, maxLen int) (int, bool) {
	Screen.noteTyping(frame)
	// The frame is marked as modified only once the batch ends, which may be
	// long after its first character.
	if key := terminal.GetKey(); !terminal.Interrupted() {
		terminal.TakeBackKey(key)
		if !terminal.EndsText(key) {
			showDocument(frame, true)
		}
	}
	if frame.Highlighter != nil || frame.Options.Has(text.OptBracketMatch) || !allOneCell(frame.Dot.Line) || tabFrom(frame.Dot) || showsBlanks(frame, frame.Dot.Line) {
		return typeTextLive(frame, maxLen)
	}
	return typeTextEchoed(frame, maxLen)
}

// tabFrom reports whether there is a tab at Dot or after it on its line.
func tabFrom(dot *text.Mark) bool {
	if dot.Col > dot.Line.Used {
		return false
	}
	_, width := dot.Line.Str.NextTab(dot.Col, dot.Line.Used)
	return width > 0
}

// typeTextEchoed reads a batch of typed text into the line at Dot. The
// terminal echoes the keys as they arrive and the line is edited once, when a
// terminator ends the batch, so an interrupt discards the batch by simply not
// applying it; the interrupt of a windup keeps it, to be saved. It returns
// how many characters were typed and whether they were stored.
func typeTextEchoed(frame *Frame, maxLen int) (int, bool) {
	if editMode == modeInsert {
		terminal.InsertMode(true)
	}
	inputBuf, inputLen := terminal.GetText(maxLen)
	if editMode == modeInsert {
		terminal.InsertMode(false)
		terminal.Flush() // Make sure in mode IS off!
	}
	if inputLen == 0 || abandoned() {
		return inputLen, true
	}
	line, padding := frame.Dot.Line, text.PaddingAt(frame.Dot)
	var ok bool
	if editMode == modeOvertype {
		ok = text.Overtype(false, 1, inputBuf, inputLen, frame.Dot)
	} else {
		ok = text.Insert(false, 1, inputBuf, inputLen, frame.Dot)
	}
	if ok {
		padding.Indent(line)
	}
	// The echo has already drawn rejected text, and does not draw a
	// character that is not one cell wide, which GetText ends the run on.
	if !ok || !allOneCell(frame.Dot.Line) {
		Screen.drawLine(frame.Dot.Line)
	}
	return inputLen, ok
}

// typeTextLive reads a batch of typed text into the line at Dot, editing the
// line as each key arrives so that syntax highlighting keeps up with the
// typing. Highlighting is put off while further keys are already waiting. The
// batch still behaves as one edit: an interrupt, other than that of a
// windup, or a character that will not fit, puts the line back as it was
// before the batch began. It returns how many characters were typed and
// whether they were stored.
func typeTextLive(frame *Frame, maxLen int) (int, bool) {
	line := frame.Dot.Line
	saved := saveDotLine(frame)
	rollBack := func() {
		saved.restore(frame)
		syntaxApplyDirty(frame)
	}

	typed := 0
	ch := text.NewBlankStr(1)
	for typed < maxLen {
		key := terminal.GetKey()
		if terminal.Interrupted() {
			break
		}
		if terminal.EndsText(key) {
			terminal.TakeBackKey(key)
			break
		}
		ch.Set(1, rune(key))
		padding := text.PaddingAt(frame.Dot)
		var ok bool
		if editMode == modeOvertype {
			ok = text.Overtype(true, 1, ch, 1, frame.Dot)
		} else {
			ok = text.Insert(true, 1, ch, 1, frame.Dot)
		}
		if !ok {
			rollBack()
			return typed, false
		}
		padding.Indent(line)
		text.FitTabs()
		typed++
		// Highlighting can run to the end of the frame, so while more keys
		// are already waiting, as in a paste, leave it until they have been
		// read. The next GetKey will not block, and the line stays marked
		// dirty, so the colours are never stale while the editor waits.
		if !terminal.KeyPending() {
			syntaxApplyDirty(frame)
			Screen.showAtDot(frame)
			terminal.MoveCurs(dotScreenCol(frame), line.ScrRowNr())
		}
	}
	if abandoned() && typed > 0 {
		rollBack()
	}
	return typed, true
}

func executeImmedBatch(frame *Frame, ed *Editor) {
	cmdSpan := Span{
		Name: defaultSpanName,
	}
	// Allocate marks for the command span
	cmdSpan.MarkOne = &text.Mark{}
	cmdSpan.MarkOne.Line = nil
	cmdSpan.MarkOne.Col = 1
	cmdSpan.MarkTwo = &text.Mark{}
	cmdSpan.MarkTwo.Line = nil

	// Open standard input as Ludwig command input file.
	cmdFile, _, err := FileCreateOpen(nil, files.ParseStdin, nil, nil)
	ShowMessage(err)
	if err == nil {
		for {
			ed.Files().warnOfSplitLines()
			ed.Files().warnOfUnhighlightedFrames()
			// Destroy all of cmd_span's contents.
			if cmdSpan.MarkOne.Line != nil {
				cmdSpan.MarkOne.Line = nil
				cmdSpan.MarkTwo.Line = nil
			}

			// Read, compile, and execute the next lot of commands.
			if lines, readErr := fileRead(cmdFile, maxInt, true); readErr == nil {
				if len(lines) > 0 {
					// The commands are held in a frame of their own, which
					// nothing else sees, so that the span over them can be
					// walked as a span in a frame is.
					holder := newFrame()
					holder.CreateEOP()
					text.LinesInject(lines, holder.LastLine())
					cmdSpan.MarkOne.Line = lines[0]
					cmdSpan.MarkTwo.Line = lines[len(lines)-1]
					cmdSpan.MarkTwo.Col = cmdSpan.MarkTwo.Line.Used + 1
					var ok bool
					frame, ok = codeCompile(frame, ed.codeStore(), &cmdSpan, true)
					if ok {
						text.BeginStep(frame.Frame)
						frame, ok, _ = codeInterpret(frame, ed, LeadParamNone, 1, cmdSpan.Code, true)
						text.EndStep()
						if !ok {
							ed.reportStopped(frame)
							fmt.Println("\aCOMMAND FAILED")
						}
					}
					ExitAbort = false
					terminal.ClearInterrupt()
				}
			}
			if cmdFile.EOF {
				break
			}
		}
		LudwigAborted = false
		if !QuitCloseFiles(ed.Files()) {
			files.ExitFailure()
		}
	}
}

// ExecuteImmed is the main execution loop for Ludwig
func ExecuteImmed(frame *Frame, ed *Editor) {
	// Vector off to the appropriate main execution mode. Each mode behaves
	// slightly differently at this level.
	switch terminal.LudwigMode {
	case terminal.LudwigScreen:
		executeImmedScreen(frame, ed)

	case terminal.LudwigBatch:
		executeImmedBatch(frame, ed)
	}
}

// runBinding runs what a key pressed in screen mode is bound to: a single
// command as if typed, or compiled code as a span.
func runBinding(frame *Frame, ed *Editor, b *keyBinding) (*Frame, bool) {
	if b.Command == CmdExtended {
		oneCommand := b.Code.isOneCommand()
		frame, ok, _ := codeInterpret(frame, ed, LeadParamNone, 1, b.Code, true)
		if !oneCommand {
			// The key's commands are a procedure of their own, so one that they
			// ran was run from inside another.
			ed.stopped = nil
		}
		return frame, ok
	}
	if tabInserts(frame, b.Command) {
		Screen.hideSearch()
		Screen.hideSelection()
		Screen.noteTyping(frame)
		return frame, frame.insertToTabStop(b.count())
	}
	return ed.Execute(frame, b.Command, b.Rep, b.count(), b.Tpar, false)
}
