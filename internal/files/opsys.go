// This routine executes a command in a subprocess and transfers the result
// into the current frame.

package files

import "ludwig-go/internal/text"

// Command executes a command in a subprocess and returns its output as
// lines in no frame, and whether it ran.
func Command(command *text.TPar) ([]*text.Line, bool) {
	var output []*text.Line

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
		return nil, false
	}

	defer func() {
		Close(&mbx, 0, false)
	}()

	for !mbx.EOF {
		if result, outlen, ok := Read(&mbx); ok {
			line := text.NewLine()
			line.ChangeLength(outlen)
			line.Str.FillCopy(result, 1, outlen, 1, line.Len(), ' ')
			line.Used = outlen
			output = append(output, line)
		} else if !mbx.EOF { // Something terrible has happened!
			return nil, false
		}
	}
	return output, true
}
