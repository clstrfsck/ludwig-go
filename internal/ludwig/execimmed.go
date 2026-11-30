/**********************************************************************}
{                                                                      }
{            L      U   U   DDDD   W      W  IIIII   GGGG              }
{            L      U   U   D   D   W    W     I    G                  }
{            L      U   U   D   D   W ww W     I    G   GG             }
{            L      U   U   D   D    W  W      I    G    G             }
{            LLLLL   UUU    DDDD     W  W    IIIII   GGGG              }
{                                                                      }
{**********************************************************************/

// Name:         EXECIMMED
//
// Description:  Outermost level of command execution for LUDWIG.

package ludwig

import (
	"fmt"
	"ludwig-go/internal/files"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

const (
	// Editors Extraordinaire
	defaultSpanName = "L. Wittgenstein und Sohn."
)

func executeImmedScreen(frame *Frame, ed *Editor) {
	cmdSpan := Span{
		Name: defaultSpanName,
	}
	jammed := false
	var cmdSuccess bool
outerLoop:
	for {
		cmdSuccess = true
		skipExec := false

		// MAKE SURE THE USER CAN SEE THE CURRENT DOT POSITION.
		Screen.Fixup(frame)

		var key int
		if EditMode == ModeCommand {
			key = CommandIntroducer
		} else {
			// OVERTYPE/INSERTMODE IS DONE HERE AS A SPECIAL CASE.
			// THIS IS NECESSARY BECAUSE THE SCREEN IS UPDATED BY
			// VDU_GET_TEXT.
			for {
				// Check for boundaries where text cannot be accepted.
				if jammed || frame.Dot.Col == text.MaxStrLenP {
					key = terminal.GetKey()
					if TtControlC {
						skipExec = true
						break
					}
					if text.IsPrintable(rune(key)) && key != CommandIntroducer {
						cmdSuccess = false
						skipExec = true
						break
					}
					terminal.TakeBackKey(key)
					break
				}

				// DECIDE MAX CHARS THAT CAN BE READ.
				tmpScrCol := frame.Dot.Col - frame.ScrOffset
				inputLen := text.MaxStrLenP - frame.Dot.Col
				if frame.Dot.Col <= frame.MarginRight {
					inputLen = frame.MarginRight - frame.Dot.Col + 1
				}
				if inputLen > frame.ScrWidth+1-tmpScrCol {
					inputLen = frame.ScrWidth + 1 - tmpScrCol
				}

				// WATCH OUT FOR NULL LINE.
				if frame.Dot.Line.FLink == nil {
					key = terminal.GetKey()
					if TtControlC {
						skipExec = true
						break
					}
					terminal.TakeBackKey(key)
					if text.IsPrintable(rune(key)) && key != CommandIntroducer {
						// If printing char, realize NULL, re-fix cursor.
						frame.Dot.Line.RealizeNull()
					}

					// MAKE SURE THE USER CAN SEE THE CURRENT DOT POSITION.
					Screen.Fixup(frame)
				}

				// GET THE ECHOING TEXT
				if EditMode == ModeInsert {
					terminal.InsertMode(true)
				}
				inputBuf := text.NewBlankStr(text.MaxStrLen)
				inputLen = terminal.GetText(inputLen, inputBuf)
				if EditMode == ModeInsert {
					terminal.InsertMode(false)
					terminal.Flush() // Make sure in mode IS off!
				}
				if TtControlC {
					skipExec = true
					break
				}
				if inputLen == 0 {
					break // Simulate a continue
				}

				if EditMode == ModeOvertype {
					cmdSuccess = text.Overtype(false, 1, inputBuf, inputLen, frame.Dot)
				} else {
					cmdSuccess = text.Insert(false, 1, inputBuf, inputLen, frame.Dot)
				}
				if cmdSuccess {
					frame.TextModified = true
					frame.Marks[text.MarkModified] = text.MarkCreate(frame.Dot.Line, frame.Dot.Col, frame.Marks[text.MarkModified])
					frame.Marks[text.MarkEquals] = text.MarkCreate(frame.Dot.Line, frame.Dot.Col-inputLen, frame.Marks[text.MarkEquals])
				} else {
					// IF, FOR SOME REASON, THAT FAILED, CORRECT THE VDU IMAGE OF
					// THE LINE. THIS IS BECAUSE VDU_GET_TEXT HAS CORRUPTED IT.
					Screen.DrawLine(frame.Dot.Line)
					skipExec = true
					break
				}
				if frame.Dot.Col != frame.MarginRight+1 {
					// FOLLOW THE DOT.
					Screen.Position(frame.Dot.Line, frame.Dot.Col)
					terminal.MoveCurs(
						frame.Dot.Col-frame.ScrOffset,
						frame.Dot.Line.ScrRowNr,
					)
				} else {
					// AT THE RIGHT MARGIN.
					if frame.Options.Has(text.OptAutoWrap) {
						// Take care of Wrap Option.
						key = terminal.GetKey()
						if TtControlC {
							skipExec = true
							break
						}
						if text.IsPrintable(rune(key)) && key != CommandIntroducer {
							col1 := frame.MarginRight
							if key != ' ' {
								for frame.Dot.Line.Str.Get(col1) != ' ' &&
									col1 > frame.MarginLeft {
									col1--
								}
								col2 := col1
								for frame.Dot.Line.Str.Get(col2) == ' ' &&
									col2 > frame.MarginLeft {
									col2--
								}
								if col2 == frame.MarginLeft { // Line has only one word
									col1 = frame.MarginRight // Split at right margin
								}
								terminal.TakeBackKey(key)
							}
							frame.Dot.Col = col1 + 1
							frame.Marks[text.MarkEquals], _ = text.SplitLine(frame.Dot, 0, frame.Marks[text.MarkEquals])
							frame.Dot.Col += frame.MarginRight - col1
							continue outerLoop
						}
						terminal.TakeBackKey(key)
					} else {
						terminal.Beep()
						frame.Dot.Col--
						terminal.MoveCurs(
							frame.Dot.Col-frame.ScrOffset,
							frame.Dot.Line.ScrRowNr,
						)
						jammed = true
					}
				}
			} // of overtyping loop

			if !skipExec {
				key = terminal.GetKey() // key is a terminator
				if TtControlC {
					skipExec = true
				}
			}

			// DEBUG code removed - would check for printable characters
		}

		if !skipExec {
			if key == CommandIntroducer {
				var ok bool
				frame, ok = CodeCompile(frame, ed.Compiler(), &cmdSpan, false)
				if ok {
					frame, cmdSuccess = CodeInterpret(
						frame,
						ed,
						LeadParamNone,
						1,
						cmdSpan.Code,
						false,
					)
				} else {
					cmdSuccess = false
				}
			} else {
				if CmdTable.Keys[key].Command == CmdExtended {
					frame, cmdSuccess = CodeInterpret(
						frame,
						ed,
						LeadParamNone,
						1,
						CmdTable.Keys[key].Code,
						true,
					)
				} else {
					frame, cmdSuccess = Execute(
						frame,
						ed,
						CmdTable.Keys[key].Command,
						LeadParamNone,
						1,
						CmdTable.Keys[key].Tpar,
						false,
					)
				}
			}
		}

		if TtControlC {
			TtControlC = false
			if frame.Dot.Line.ScrRowNr != 0 {
				Screen.Redraw()
			} else {
				Screen.Unload()
			}
		} else if !cmdSuccess {
			terminal.Beep()  // Complain.
			terminal.Flush() // Make sure they hear the complaint.
		} else {
			jammed = false
		}
		ExitAbort = false
	}
}

func executeImmedBatchHardcopy(frame *Frame, ed *Editor) {
	cmdSpan := Span{
		Name: defaultSpanName,
	}
	// Allocate marks for the command span
	cmdSpan.MarkOne = &text.Mark{}
	cmdSpan.MarkOne.Line = nil
	cmdSpan.MarkOne.Col = 1
	cmdSpan.MarkTwo = &text.Mark{}
	cmdSpan.MarkTwo.Line = nil
	var cmdCount int
	if terminal.LudwigMode == terminal.LudwigHardcopy {
		cmdCount = 1
	} else {
		cmdCount = MaxInt
	}

	// Open standard input as Ludwig command input file.
	cmdFile, _, err := FileCreateOpen(nil, files.ParseStdin, nil, nil)
	Screen.Message(err)
	if err == nil {
		for {
			// Destroy all of cmd_span's contents.
			if cmdSpan.MarkOne.Line != nil {
				cmdSpan.MarkOne.Line = nil
				cmdSpan.MarkTwo.Line = nil
			}

			// If necessary, prompt.
			if terminal.LudwigMode == terminal.LudwigHardcopy {
				Screen.Load(frame.Dot.Line)
				fmt.Println("COMMAND: ")
			}

			// Read, compile, and execute the next lot of commands.
			var readErr error
			if cmdSpan.MarkOne.Line, cmdSpan.MarkTwo.Line, _, readErr = FileRead(
				cmdFile,
				cmdCount,
				true,
			); readErr == nil {
				if cmdSpan.MarkOne.Line != nil {
					cmdSpan.MarkTwo.Col = cmdSpan.MarkTwo.Line.Used + 1
					var ok bool
					frame, ok = CodeCompile(frame, ed.Compiler(), &cmdSpan, true)
					if ok {
						frame, ok = CodeInterpret(frame, ed, LeadParamNone, 1, cmdSpan.Code, true)
						if !ok {
							fmt.Println("\aCOMMAND FAILED")
						}
					}
					ExitAbort = false
					TtControlC = false
				}
			}
			if cmdFile.Eof {
				break
			}
		}
		LudwigAborted = false
		QuitCloseFiles(ed.Files())
	}
}

// ExecuteImmed is the main execution loop for Ludwig
func ExecuteImmed(frame *Frame, ed *Editor) {
	// Vector off to the appropriate main execution mode. Each mode behaves
	// slightly differently at this level.
	switch terminal.LudwigMode {
	case terminal.LudwigScreen:
		executeImmedScreen(frame, ed)

	case terminal.LudwigHardcopy, terminal.LudwigBatch:
		executeImmedBatchHardcopy(frame, ed)
	}
}
