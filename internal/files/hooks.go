/**********************************************************************}
{                                                                      }
{            L      U   U   DDDD   W      W  IIIII   GGGG              }
{            L      U   U   D   D   W    W     I    G                  }
{            L      U   U   D   D   W ww W     I    G   GG             }
{            L      U   U   D   D    W  W      I    G    G             }
{            LLLLL   UUU    DDDD     W  W    IIIII   GGGG              }
{                                                                      }
{**********************************************************************/

// Name:         FILEHOOKS
//
// Description:  What the file layer needs from the editor, supplied by it
//               at start-up.

package files

import (
	"bufio"
	"os"

	"ludwig-go/internal/text"
)

// ShowMessage reports a message about file activity, such as a file being
// closed or an error opening one. The editor sets it to show the message to
// the user; until then messages are discarded.
var ShowMessage = func(message string) {}

// Stdin is where input from standard input is read, shared with the
// editor's own prompting so that neither buffers input the other needs.
var Stdin = bufio.NewReader(os.Stdin)

// TabWidth returns the tab stop width used when entabbing and detabbing
// files, clamped to 2..8 when used. The editor sets it to read the width
// the user chose.
var TabWidth = func() int { return 8 }

func showMessage(message string) {
	ShowMessage(message)
}

func showError(err error) {
	if err == nil || err == text.ErrQuiet {
		return
	}
	ShowMessage(err.Error())
}
