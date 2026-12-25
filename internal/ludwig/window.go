// Implement the window commands.

package ludwig

import (
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// windowCommand implements all window-related commands
func windowCommand(frame *Frame, command Commands, rept LeadParam, count int, fromSpan bool) bool {
	cmdSuccess := false

	switch command {
	case CmdWindowBackward:
		lineNr := frame.Dot.Line.Number()
		if lineNr <= frame.ScrHeight*count {
			frame.Dot = text.MarkCreate(
				frame.FirstGroup.FirstLine, frame.Dot.Col, frame.Dot,
			)
		} else {
			newLine := frame.Dot.Line
			for i := 1; i <= frame.ScrHeight*count; i++ {
				newLine = newLine.Prev()
			}
			if count == 1 {
				line := frame.Dot.Line
				if line.ScrRowNr != 0 {
					if line.ScrRowNr > frame.ScrHeight-frame.MarginBottom {
						Screen.scroll(
							-2*frame.ScrHeight+line.ScrRowNr+frame.MarginBottom,
							true,
						)
					} else {
						Screen.scroll(-frame.ScrHeight, true)
					}
				}
			} else {
				Screen.unload()
			}
			frame.Dot = text.MarkCreate(newLine, frame.Dot.Col, frame.Dot)
		}
		cmdSuccess = true

	case CmdWindowEnd:
		frame.Dot = text.MarkCreate(frame.LastGroup.LastLine, frame.Dot.Col, frame.Dot)
		cmdSuccess = true

	case CmdWindowForward:
		lineNr := frame.Dot.Line.Number()
		lastGroup := frame.LastGroup
		dot := frame.Dot
		if lineNr+frame.ScrHeight*count >
			lastGroup.FirstLineNr+lastGroup.LastLine.OffsetNr {
			frame.Dot = text.MarkCreate(lastGroup.LastLine, dot.Col, frame.Dot)
		} else {
			newLine := dot.Line
			for i := 1; i <= frame.ScrHeight*count; i++ {
				newLine = newLine.Next()
			}
			if count == 1 {
				line := dot.Line
				if line.ScrRowNr != 0 {
					if line.ScrRowNr <= frame.MarginTop {
						Screen.scroll(
							frame.ScrHeight+line.ScrRowNr-frame.MarginTop-1,
							true,
						)
					} else {
						Screen.scroll(frame.ScrHeight, true)
					}
				}
			} else {
				Screen.unload()
			}
			frame.Dot = text.MarkCreate(newLine, dot.Col, frame.Dot)
		}
		cmdSuccess = true

	case CmdWindowLeft:
		cmdSuccess = true
		if Screen.Frame == frame {
			if rept == LeadParamNone {
				count = textWidth(frame) / 2
			}
			if frame.ScrOffset < count {
				count = frame.ScrOffset
			}
			Screen.slide(-count)
			if frame.Dot.Col > frame.ScrOffset && !onScreen(frame.Dot.Line, frame.ScrOffset, textWidth(frame), frame.Dot.Col) {
				frame.Dot.Col = lastOnScreen(frame.Dot.Line, frame.ScrOffset, textWidth(frame))
			}
		}

	case CmdWindowMiddle:
		cmdSuccess = true
		if Screen.Frame == frame {
			lineNr := frame.Dot.Line.Number()
			line2Nr := Screen.TopLine.Number()
			line3Nr := Screen.BotLine.Number()
			Screen.scroll(lineNr-((line2Nr+line3Nr)/2), true)
		}

	case CmdWindowNew:
		cmdSuccess = true
		Screen.redraw()

	case CmdWindowRight:
		cmdSuccess = true
		if Screen.Frame == frame {
			if rept == LeadParamNone {
				count = textWidth(frame) / 2
			}
			// The window goes no further right than shows the last column a
			// line can have, which wide characters on Dot's line put
			// further right than the screen width alone would.
			limit := offsetToShow(frame.Dot.Line, 0, textWidth(frame), text.MaxStrLenP)
			count = min(count, max(limit-frame.ScrOffset, 0))
			Screen.slide(count)
			if frame.Dot.Col <= frame.ScrOffset {
				frame.Dot.Col = frame.ScrOffset + 1
			}
		}

	case CmdWindowScroll:
		cmdSuccess = true
		if frame == Screen.Frame {
			var key int
			for {
				switch rept {
				case LeadParamPIndef:
					count = max(frame.Dot.Line.ScrRowNr-1, 0)
				case LeadParamNIndef:
					count = frame.Dot.Line.ScrRowNr - frame.ScrHeight
				}
				if rept != LeadParamNone {
					Screen.scroll(count, true)
				}
				key = 0

				// If the dot is still visible and the command is interactive
				// then support stay-behind mode
				if !fromSpan && (frame.Dot.Line.ScrRowNr != 0) &&
					onScreen(frame.Dot.Line, frame.ScrOffset, textWidth(frame), frame.Dot.Col) {
					if !cmdSuccess {
						terminal.Beep()
						cmdSuccess = true
					}
					terminal.MoveCurs(
						dotScreenCol(frame),
						frame.Dot.Line.ScrRowNr,
					)
					key = terminal.GetKey()
					if terminal.Interrupted() {
						key = 0
					} else if CmdTable.binding(key).Command == CmdUp {
						rept = LeadParamPInt
						count = 1
					} else if CmdTable.binding(key).Command == CmdDown {
						rept = LeadParamNInt
						count = -1
					} else {
						terminal.TakeBackKey(key)
						key = 0
					}
				}
				if key == 0 {
					break
				}
			}
		}

	case CmdWindowSetHeight:
		if rept == LeadParamNone {
			count = terminal.TerminalInfo.Height
		}
		err := frame.SetHeight(count, false)
		ShowMessage(err)
		cmdSuccess = err == nil

	case CmdWindowTop:
		frame.Dot = text.MarkCreate(frame.FirstGroup.FirstLine, frame.Dot.Col, frame.Dot)
		cmdSuccess = true

	case CmdWindowUpdate:
		cmdSuccess = true
		if terminal.LudwigMode == terminal.LudwigScreen {
			Screen.Fixup(frame)
		}

	default:
		// All other commands ignored
	}

	return cmdSuccess
}
