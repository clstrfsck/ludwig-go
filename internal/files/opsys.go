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

package files

import "ludwig-go/internal/text"

// Command executes a command in a subprocess and returns the output as lines
func Command(command *text.TPar) (*text.Line, *text.Line, int, bool) {
	var output text.LineChain

	var mbx File
	mbx.Valid = false
	mbx.OutputFlag = false
	if command.Len <= FileNameLen {
		mbx.Filename = command.Str.Slice(1, command.Len)
	} else {
		mbx.Filename = ""
	}

	if err := createOpen(&mbx, nil, false); err != nil {
		showError(err)
		return nil, nil, 0, false
	}

	defer func() {
		Close(&mbx, 0, false)
	}()

	for !mbx.Eof {
		result := text.NewBlankStr(text.MaxStrLen)
		if outlen, ok := Read(&mbx, result); ok {
			line, _ := text.LinesCreate(1)
			line.ChangeLength(outlen)
			line.Str.FillCopy(result, 1, outlen, 1, line.Len(), ' ')
			line.Used = outlen
			output.Append(line)
		} else if !mbx.Eof { // Something terrible has happened!
			return nil, nil, 0, false
		}
	}
	return output.First, output.Last, output.Count, true
}
