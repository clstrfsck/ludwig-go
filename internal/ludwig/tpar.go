/**********************************************************************}
{                                                                      }
{            L      U   U   DDDD   W      W  IIIII   GGGG              }
{            L      U   U   D   D   W    W     I    G                  }
{            L      U   U   D   D   W ww W     I    G   GG             }
{            L      U   U   D   D    W  W      I    G    G             }
{            LLLLL   UUU    DDDD     W  W    IIIII   GGGG              }
{                                                                      }
{**********************************************************************/

// Name:         TPAR
//
// Description:  Tpar (Trailing PARameter) maintenance.

package ludwig

import (
	"fmt"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
	"os"
	"strings"
	"unicode"
)

const (
	EnquiryNumLen = 20
	SystemName    = "Go/Linux"
)

type varKind int

const (
	varUnknown varKind = iota
	varTerminal
	varFrame
	varOpsys
	varLudwig
)

// tparDuplicateCon duplicates the con chain of a tpar
func tparDuplicateCon(tpar *text.TPar, tpO *text.TPar) {
	*tpO = *tpar
	tpO.Str = tpar.Str.Clone()
	tpO.Nxt = nil
	var tp2 *text.TPar
	for tpar.Con != nil {
		tpar = tpar.Con
		tp := &text.TPar{}
		*tp = *tpar
		tp.Str = tpar.Str.Clone()
		if tp2 == nil {
			tpO.Con = tp
		} else {
			tp2.Con = tp
		}
		tp2 = tp
	}
}

// TparDuplicate duplicates a trailing parameter list
func TparDuplicate(fromTp *text.TPar) *text.TPar {
	if fromTp != nil {
		toTp := &text.TPar{}
		tparDuplicateCon(fromTp, toTp)
		fromTp = fromTp.Nxt
		tmpTp := toTp
		for fromTp != nil {
			tmpTp.Nxt = &text.TPar{}
			tmpTp = tmpTp.Nxt
			tparDuplicateCon(fromTp, tmpTp)
			fromTp = fromTp.Nxt
		}
		return toTp
	} else {
		return nil
	}
}

// TparToMark converts a tpar string to a mark number
func TparToMark(strng *text.TPar) (int, error) {
	if strng.Len == 0 {
		return -1, MsgIllegalMarkNumber
	}
	mch := strng.Str.Get(1)
	if mch >= '0' && mch <= '9' {
		mark, i, err := TparToInt(strng, 1)
		if err != nil {
			return -1, err
		}
		if (i <= strng.Len) || ((mark < 1) || (mark > text.MaxUserMarkNumber)) {
			return -1, MsgIllegalMarkNumber
		}
		return mark, nil
	}
	if (strng.Len > 1) || (mch != '=' && mch != '%') {
		return -1, MsgIllegalMarkNumber
	}
	if mch == '=' {
		return text.MarkEquals, nil
	}
	return text.MarkModified, nil
}

// TparToInt converts the digits starting at chpos in a tpar string to an
// integer. It returns the number and the position of the first character
// after the digits.
func TparToInt(strng *text.TPar, chpos int) (number int, next int, err error) {
	var ch byte
	if chpos > strng.Len {
		ch = '\x00'
	} else {
		ch = strng.Str.Get(chpos)
	}
	if ch < '0' || ch > '9' {
		return 0, chpos, MsgInvalidInteger
	}
	for {
		digit := int(ch - '0')
		if number <= (MaxInt-digit)/10 {
			number *= 10
			number += digit
		} else {
			return 0, chpos, MsgInvalidInteger
		}
		chpos++
		if chpos > strng.Len {
			ch = '\x00'
		} else {
			ch = strng.Str.Get(chpos)
		}
		if !(ch >= '0' && ch <= '9') {
			break
		}
	}
	return number, chpos, nil
}

// tparSubstitute substitutes span content into tpar
func tparSubstitute(tpar *text.TPar, cmd Commands, thisTp int) error {
	if tpar.Con != nil {
		return MsgSpanNamesAreOneLine
	}
	// Get the span name and uppercase it
	name := strings.ToUpper(string(tpar.Str.Slice(1, tpar.Len)))
	if span, ok := Spans.Find(name); ok {
		tpar.Dlm = '\x00'
		startMark := *span.MarkOne
		endMark := *span.MarkTwo
		if startMark.Line == endMark.Line {
			tpar.Len = endMark.Col - startMark.Col
			var srclen int
			if startMark.Col > startMark.Line.Used {
				srclen = 0
			} else if endMark.Col > endMark.Line.Used {
				srclen = endMark.Line.Used - startMark.Col + 1
			} else {
				srclen = tpar.Len
			}
			tpar.Str.FillCopy(startMark.Line.Str, startMark.Col, srclen, 1, tpar.Len, ' ')
		} else if !CmdTable.Attributes[cmd].TparInfo[thisTp].MlAllowed {
			return MsgSpanMustBeOneLine
		} else {
			// Copy entire span into a tpar
			if startMark.Col > startMark.Line.Used {
				tpar.Len = 0
			} else {
				tpar.Len = startMark.Line.Used - startMark.Col + 1
			}
			tpar.Str.Copy(startMark.Line.Str, startMark.Col, tpar.Len, 1)
			// Anything between the start and end marks?
			var tmpTp *text.TPar
			startMark.Line = startMark.Line.Next()
			for startMark.Line != endMark.Line {
				tmpTp2 := &text.TPar{
					Str: text.NewBlankStr(text.MaxStrLen),
				}
				if tmpTp == nil {
					tpar.Con = tmpTp2
				} else {
					tmpTp.Con = tmpTp2
				}
				tmpTp = tmpTp2
				tmpTp.Dlm = '\x00'
				tmpTp.Nxt = nil
				tmpTp.Con = nil
				tmpTp.Len = startMark.Line.Used
				tmpTp.Str.Copy(startMark.Line.Str, 1, tmpTp.Len, 1)
				startMark.Line = startMark.Line.Next()
			}
			// Create new tpar for last line
			tmpTp2 := &text.TPar{
				Str: text.NewBlankStr(text.MaxStrLen),
			}
			if tmpTp == nil {
				tpar.Con = tmpTp2
			} else {
				tmpTp.Con = tmpTp2
			}
			tmpTp = tmpTp2
			tmpTp.Dlm = '\x00'
			tmpTp.Nxt = nil
			tmpTp.Con = nil
			tmpTp.Len = endMark.Col - 1
			tmpTp.Str.FillCopy(endMark.Line.Str, 1, endMark.Line.Used, 1, tmpTp.Len, ' ')
		}
	} else {
		return MsgNoSuchSpan
	}
	return nil
}

// leftPadded returns a string padded on the left to the specified width
func leftPadded(width int, value int) string {
	return fmt.Sprintf("%*d", width, value)
}

// findEnquiry handles environment and system enquiries
func findEnquiry(frame *Frame, name string) (string, bool) {
	kind := varUnknown
	var item strings.Builder
	length := len(name)

	i := 0
	var r rune
	for i, r = range name {
		if r == '-' {
			break
		}
		item.WriteRune(unicode.ToUpper(r))
	}
	if i < length && r == '-' {
		i++
		itemStr := item.String()
		switch itemStr {
		case "TERMINAL":
			kind = varTerminal
		case "FRAME":
			kind = varFrame
		case "ENV":
			kind = varOpsys
		case "LUDWIG":
			kind = varLudwig
		}
		item.Reset()
		for _, r = range name[i:] {
			if kind == varOpsys {
				item.WriteRune(r)
			} else {
				item.WriteRune(unicode.ToUpper(r))
			}
		}
		itemStr = item.String()

		switch kind {
		case varTerminal:
			switch itemStr {
			case "NAME":
				return terminal.TerminalInfo.Name, true
			case "HEIGHT":
				return leftPadded(EnquiryNumLen, terminal.TerminalInfo.Height), true
			case "WIDTH":
				return leftPadded(EnquiryNumLen, terminal.TerminalInfo.Width), true
			case "SPEED":
				return leftPadded(EnquiryNumLen, 0), true
			}

		case varFrame:
			if frame == nil {
				return "", false
			}
			switch itemStr {
			case "NAME":
				return frame.Span.Name, true
			case "INPUTFILE":
				if frame.InputFile == 0 {
					return "", true
				} else {
					return frame.InputFileObj().Filename, true
				}
			case "OUTPUTFILE":
				if frame.OutputFile == 0 {
					return "", true
				} else {
					return frame.OutputFileObj().Filename, true
				}
			case "MODIFIED":
				if frame.TextModified {
					return "Y", true
				} else {
					return "N", true
				}
			}

		case varOpsys:
			val, ok := os.LookupEnv(itemStr)
			if len(val) > text.MaxStrLen {
				val = val[:text.MaxStrLen]
			}
			return val, ok

		case varLudwig:
			switch itemStr {
			case "VERSION":
				return LudwigVersion, true
			case "OPSYS":
				return SystemName, true
			case "COMMAND_INTRODUCER":
				if !text.IsPrintable(rune(CommandIntroducer)) {
					Screen.Message(MsgNonprintableIntroducer)
					return "", true
				} else {
					return string(rune(CommandIntroducer)), true
				}
			case "INSERT_MODE":
				if (EditMode == ModeInsert) || ((EditMode == ModeCommand) && (PreviousMode == ModeInsert)) {
					return "Y", true
				} else {
					return "N", true
				}
			case "OVERTYPE_MODE":
				if (EditMode == ModeOvertype) ||
					((EditMode == ModeCommand) && (PreviousMode == ModeOvertype)) {
					return "Y", true
				} else {
					return "N", true
				}
			}

		case varUnknown:
			// Nothing to do
		}
	}
	return "", false
}

// tparEnquire performs environment enquiries
func tparEnquire(frame *Frame, tpar *text.TPar) error {
	tpar.Dlm = '\x00'
	name := tpar.Str.Slice(1, tpar.Len)
	if result, found := findEnquiry(frame, name); found {
		tpar.Str.Assign(result)
		tpar.Len = len(result)
		return nil
	}
	ExitAbort = true
	return MsgUnknownItem
}

// TparAnalyse analyses and processes trailing parameters
func TparAnalyse(frame *Frame, cmd Commands, tran *text.TPar, depth int, thisTp int) error {
	if depth > MaxTparRecursion {
		return MsgTparTooDeep
	}
	if tran.Dlm != text.TpdSmart && tran.Dlm != text.TpdExact && tran.Dlm != text.TpdLit {
		ended := false
		for !ended && !TtControlC {
			delim := tran.Dlm // Save copy of delimiter
			if tran.Con == nil {
				if tran.Len > 1 {
					ts1 := tran.Str.Get(1)
					if (ts1 == tran.Str.Get(tran.Len)) &&
						(ts1 == text.TpdSpan || ts1 == text.TpdPrompt || ts1 == text.TpdEnvironment ||
							ts1 == text.TpdSmart || ts1 == text.TpdExact || ts1 == text.TpdLit) {
						// Nested delimiters
						tran.Dlm = ts1
						tran.Len -= 2
						// Erase first char
						tran.Str.Erase(1, 1)
						if err := TparAnalyse(frame, cmd, tran, depth+1, thisTp); err != nil {
							return err
						}
					}
				}
			} else {
				tmpTp := tran.Con
				for tmpTp.Con != nil {
					tmpTp = tmpTp.Con
				}
				if (tran.Len != 0) && (tmpTp.Len != 0) {
					ts1 := tran.Str.Get(1)
					if (ts1 == tmpTp.Str.Get(tmpTp.Len)) &&
						(ts1 == text.TpdSpan || ts1 == text.TpdPrompt || ts1 == text.TpdEnvironment ||
							ts1 == text.TpdSmart || ts1 == text.TpdExact || ts1 == text.TpdLit) {
						// Nested delimiters
						tran.Dlm = ts1
						tran.Len--
						tran.Str.Erase(1, 1)
						tmpTp.Len--
						if err := TparAnalyse(frame, cmd, tran, depth+1, thisTp); err != nil {
							return err
						}
					}
				}
			}
			switch delim {
			case text.TpdSpan:
				if err := tparSubstitute(tran, cmd, thisTp); err != nil {
					return err
				}
			case text.TpdEnvironment:
				if FileData.OldCmds {
					return MsgReservedTpd
				}
				if err := tparEnquire(frame, tran); err != nil {
					return err
				}
			case text.TpdPrompt:
				if terminal.LudwigMode != terminal.LudwigBatch {
					if cmd == CmdVerify {
						var verifyReply VerifyResponse
						if tran.Len == 0 {
							prompt := CmdTable.Prompts[CmdTable.Attributes[cmd].TparInfo[thisTp].PromptName]
							verifyReply = Screen.Verify(frame, prompt)
						} else {
							prompt := tran.Str.Slice(1, tran.Len)
							verifyReply = Screen.Verify(frame, prompt)
						}
						switch verifyReply {
						case VerifyReplyYes:
							tran.Str = text.NewStrFrom("Y")
						case VerifyReplyNo:
							tran.Str = text.NewStrFrom("N")
						case VerifyReplyAlways:
							tran.Str = text.NewStrFrom("A")
						case VerifyReplyQuit:
							tran.Str = text.NewStrFrom("Q")
						}
						tran.Len = 1
					} else if tran.Len == 0 {
						prompt := CmdTable.Prompts[CmdTable.Attributes[cmd].TparInfo[thisTp].PromptName]
						tran.Str, tran.Len = Screen.GetLineP(frame, prompt, CmdTable.Attributes[cmd].TpCount, thisTp)
					} else {
						if tran.Con != nil {
							return MsgPromptsAreOneLine
						} else {
							prompt := tran.Str.Slice(1, tran.Len)
							tran.Str, tran.Len = Screen.GetLineP(frame, prompt, CmdTable.Attributes[cmd].TpCount, thisTp)
						}
					}
					tran.Dlm = '\x00'
				} else {
					return MsgInteractiveModeOnly
				}
			default:
				ended = true
			}
		}
	}
	if TtControlC {
		return text.ErrQuiet
	}
	return nil
}

// trim trims leading spaces and uppercases a tpar
func trim(request *text.TPar) {
	if request.Len > 0 {
		originalLen := request.Len
		// Find first non-blank character
		i := 1
		for {
			if i > request.Len || request.Str.Get(i) != ' ' {
				break
			}
			i += 1
		}
		request.Len -= i - 1
		if request.Len > 0 {
			// Erase leading spaces
			request.Str.Erase(i-1, 1)
			request.Str.ApplyN(text.ToUpper, request.Len, 1)
		}
		if request.Len < originalLen {
			request.Str.Fill(' ', request.Len+1, originalLen)
		}
	}
}

// TparGet1 gets and processes the first trailing parameter
func TparGet1(frame *Frame, tpar *text.TPar, cmd Commands, tran *text.TPar) error {
	if tpar == nil {
		return text.ErrQuiet
	}
	tparDuplicateCon(tpar, tran)

	if err := TparAnalyse(frame, cmd, tran, 1, 1); err != nil {
		return err
	}
	if CmdTable.Attributes[cmd].TparInfo[1].TrimReply {
		trim(tran)
	}
	return nil
}

// TparGet2 gets and processes two trailing parameters
func TparGet2(frame *Frame, tpar *text.TPar, cmd Commands, trn1 *text.TPar, trn2 *text.TPar) error {
	if tpar == nil || tpar.Nxt == nil {
		return text.ErrQuiet
	}

	tparDuplicateCon(tpar, trn1)
	tparDuplicateCon(tpar.Nxt, trn2)

	if err := TparAnalyse(frame, cmd, trn1, 1, 1); err != nil {
		return err
	}
	if trn1.Len != 0 {
		if err := TparAnalyse(frame, cmd, trn2, 1, 2); err != nil {
			return err
		}
	}
	if CmdTable.Attributes[cmd].TparInfo[1].TrimReply {
		trim(trn1)
	}
	if CmdTable.Attributes[cmd].TparInfo[2].TrimReply {
		trim(trn2)
	}
	return nil
}
