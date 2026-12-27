// Tpar (Trailing PARameter) maintenance.

package ludwig

import (
	"fmt"
	"os"
	"strings"
	"unicode"
	"unicode/utf8"

	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

const (
	enquiryNumLen = 20
	systemName    = "Go/Linux"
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

// tparDuplicate duplicates a trailing parameter list
func tparDuplicate(fromTp *text.TPar) *text.TPar {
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
	}
	return nil
}

// tparToMark converts a tpar string to a mark number
func tparToMark(strng *text.TPar) (int, error) {
	if strng.Len == 0 {
		return -1, MsgIllegalMarkNumber
	}
	mch := strng.Str.Get(1)
	if mch >= '0' && mch <= '9' {
		mark, i, err := tparToInt(strng, 1)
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

// tparToInt converts the digits starting at chpos in a tpar string to an
// integer. It returns the number and the position of the first character
// after the digits.
func tparToInt(strng *text.TPar, chpos int) (number int, next int, err error) {
	var ch rune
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
		if number <= (maxInt-digit)/10 {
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
	if span, ok := spans.find(name); ok {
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
			tpar.Str.FillCopy(&startMark.Line.Str, startMark.Col, srclen, 1, tpar.Len, ' ')
		} else if !CmdTable.Attributes[cmd].TparInfo[thisTp].MlAllowed {
			return MsgSpanMustBeOneLine
		} else {
			// Copy entire span into a tpar
			if startMark.Col > startMark.Line.Used {
				tpar.Len = 0
			} else {
				tpar.Len = startMark.Line.Used - startMark.Col + 1
			}
			tpar.Str.Copy(&startMark.Line.Str, startMark.Col, tpar.Len, 1)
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
				tmpTp.Str.Copy(&startMark.Line.Str, 1, tmpTp.Len, 1)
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
			tmpTp.Str.FillCopy(&endMark.Line.Str, 1, endMark.Line.Used, 1, tmpTp.Len, ' ')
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
				return leftPadded(enquiryNumLen, terminal.TerminalInfo.Height), true
			case "WIDTH":
				return leftPadded(enquiryNumLen, terminal.TerminalInfo.Width), true
			case "SPEED":
				return leftPadded(enquiryNumLen, 0), true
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
				}
				return frame.inputFileObj().Filename, true
			case "OUTPUTFILE":
				if frame.OutputFile == 0 {
					return "", true
				}
				return frame.outputFileObj().Filename, true
			case "MODIFIED":
				if frame.TextModified {
					return "Y", true
				}
				return "N", true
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
				return ludwigVersion, true
			case "OPSYS":
				return systemName, true
			case "COMMAND_INTRODUCER":
				if !unicode.IsPrint(rune(CommandIntroducer)) {
					ShowMessage(MsgNonprintableIntroducer)
					return "", true
				}
				return string(rune(CommandIntroducer)), true
			case "INSERT_MODE":
				if (editMode == modeInsert) || ((editMode == modeCommand) && (previousMode == modeInsert)) {
					return "Y", true
				}
				return "N", true
			case "OVERTYPE_MODE":
				if (editMode == modeOvertype) ||
					((editMode == modeCommand) && (previousMode == modeOvertype)) {
					return "Y", true
				}
				return "N", true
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
		tpar.Len = utf8.RuneCountInString(result)
		return nil
	}
	ExitAbort = true
	return MsgUnknownItem
}

// asksForWithin returns what a prompt asks for when it is nested in a
// parameter that is delimited by delim and asks for asksFor.
func asksForWithin(delim rune, asksFor Prompt) Prompt {
	switch delim {
	case text.TpdSpan:
		return SpanPrompt
	case text.TpdEnvironment, text.TpdPrompt:
		return NoPrompt
	}
	return asksFor
}

// tparAnalyse analyses and processes trailing parameters. asksFor says what
// a prompt in the parameter asks for, so that the reply can be completed.
func tparAnalyse(frame *Frame, cmd Commands, tran *text.TPar, depth int, thisTp int, asksFor Prompt) error {
	if depth > maxTparRecursion {
		return MsgTparTooDeep
	}
	if tran.Dlm != text.TpdSmart && tran.Dlm != text.TpdExact && tran.Dlm != text.TpdLit {
		ended := false
		for !ended && !terminal.Interrupted() {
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
						if err := tparAnalyse(frame, cmd, tran, depth+1, thisTp, asksForWithin(delim, asksFor)); err != nil {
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
						if err := tparAnalyse(frame, cmd, tran, depth+1, thisTp, asksForWithin(delim, asksFor)); err != nil {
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
						var verifyReply verifyResponse
						if tran.Len == 0 {
							prompt := CmdTable.Prompts[CmdTable.Attributes[cmd].TparInfo[thisTp].PromptName]
							verifyReply = Screen.verify(frame, prompt)
						} else {
							prompt := tran.Str.Slice(1, tran.Len)
							verifyReply = Screen.verify(frame, prompt)
						}
						switch verifyReply {
						case verifyReplyYes:
							tran.Str = text.NewStrFrom("Y")
						case verifyReplyNo:
							tran.Str = text.NewStrFrom("N")
						case verifyReplyAlways:
							tran.Str = text.NewStrFrom("A")
						case verifyReplyQuit:
							tran.Str = text.NewStrFrom("Q")
						}
						tran.Len = 1
					} else if tran.Len == 0 {
						prompt := CmdTable.Prompts[CmdTable.Attributes[cmd].TparInfo[thisTp].PromptName]
						tran.Str, tran.Len = Screen.getLineP(frame, prompt, CmdTable.Attributes[cmd].TpCount, thisTp, completerFor(asksFor))
					} else {
						if tran.Con != nil {
							return MsgPromptsAreOneLine
						}
						prompt := tran.Str.Slice(1, tran.Len)
						tran.Str, tran.Len = Screen.getLineP(frame, prompt, CmdTable.Attributes[cmd].TpCount, thisTp, completerFor(asksFor))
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
	if terminal.Interrupted() {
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
			i++
		}
		request.Len -= i - 1
		if request.Len > 0 {
			// Erase leading spaces
			request.Str.Erase(i-1, 1)
			request.Str.ApplyN(unicode.ToUpper, request.Len, 1)
		}
		if request.Len < originalLen {
			request.Str.Fill(' ', request.Len+1, originalLen)
		}
	}
}

// tparGet1 gets and processes the first trailing parameter
func tparGet1(frame *Frame, tpar *text.TPar, cmd Commands, tran *text.TPar) error {
	if tpar == nil {
		return text.ErrQuiet
	}
	tparDuplicateCon(tpar, tran)

	if err := tparAnalyse(frame, cmd, tran, 1, 1, CmdTable.Attributes[cmd].TparInfo[1].PromptName); err != nil {
		return err
	}
	if CmdTable.Attributes[cmd].TparInfo[1].TrimReply {
		trim(tran)
	}
	return nil
}

// tparGet2 gets and processes two trailing parameters
func tparGet2(frame *Frame, tpar *text.TPar, cmd Commands, trn1 *text.TPar, trn2 *text.TPar) error {
	if tpar == nil || tpar.Nxt == nil {
		return text.ErrQuiet
	}

	tparDuplicateCon(tpar, trn1)
	tparDuplicateCon(tpar.Nxt, trn2)

	if err := tparAnalyse(frame, cmd, trn1, 1, 1, CmdTable.Attributes[cmd].TparInfo[1].PromptName); err != nil {
		return err
	}
	if trn1.Len != 0 {
		if err := tparAnalyse(frame, cmd, trn2, 1, 2, CmdTable.Attributes[cmd].TparInfo[2].PromptName); err != nil {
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
