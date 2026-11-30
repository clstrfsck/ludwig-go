/**********************************************************************}
{                                                                      }
{            L      U   U   DDDD   W      W  IIIII   GGGG              }
{            L      U   U   D   D   W    W     I    G                  }
{            L      U   U   D   D   W ww W     I    G   GG             }
{            L      U   U   D   D    W  W      I    G    G             }
{            LLLLL   UUU    DDDD     W  W    IIIII   GGGG              }
{                                                                      }
{**********************************************************************/

// Name:         OPSYS
//
// Description:  This routine executes a command in a subprocess and
//               transfers the result into the current frame.

package ludwig

// OpsysCommand executes a command in a subprocess and returns the output as lines
func OpsysCommand(command *TParObject) (*LineHdrObject, *LineHdrObject, int, bool) {
	var first *LineHdrObject
	var last *LineHdrObject
	var actualCnt int

	var mbx FileObject
	mbx.Valid = false
	mbx.FirstLine = nil
	mbx.LastLine = nil
	mbx.LineCount = 0
	mbx.OutputFlag = false
	if command.Len <= FileNameLen {
		mbx.Filename = command.Str.Slice(1, command.Len)
	} else {
		mbx.Filename = ""
	}

	if err := FilesysCreateOpen(&mbx, nil, false); err != nil {
		Screen.Message(err)
		return nil, nil, 0, false
	}

	defer func() {
		FilesysClose(&mbx, 0, false)
	}()

	for !mbx.Eof {
		result := NewBlankStrObject(MaxStrLen)
		if outlen, ok := FilesysRead(&mbx, result); ok {
			line, _ := LinesCreate(1)
			LineChangeLength(line, outlen)
			line.Str.FillCopy(result, 1, outlen, 1, line.Len(), ' ')
			line.Used = outlen
			line.BLink = last
			if last != nil {
				(*last).FLink = line
			} else {
				first = line
			}
			last = line
			actualCnt += 1
		} else if !mbx.Eof { // Something terrible has happened!
			return nil, nil, 0, false
		}
	}
	return first, last, actualCnt, true
}
