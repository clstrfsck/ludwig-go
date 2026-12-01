/**********************************************************************}
{                                                                      }
{            L      U   U   DDDD   W      W  IIIII   GGGG              }
{            L      U   U   D   D   W    W     I    G                  }
{            L      U   U   D   D   W ww W     I    G   GG             }
{            L      U   U   D   D    W  W      I    G    G             }
{            LLLLL   UUU    DDDD     W  W    IIIII   GGGG              }
{                                                                      }
{**********************************************************************/

// Name:         HOOKS
//
// Description:  Wiring the lower packages to the editor at start-up.

package ludwig

import (
	"ludwig-go/internal/files"
	"ludwig-go/internal/text"
)

// init gives the text and file packages what they need from the editor:
// where to report file messages, the tab width, what shows the text, and how
// to tell whether the user has interrupted.
func init() {
	// Both go through ShowMessageText, so a test that replaces it catches
	// the editor's and the file package's messages alike.
	ShowMessageText = Screen.MessageText
	files.ShowMessage = func(message string) { ShowMessageText(message) }
	files.TabWidth = func() int { return FileData.TabWidth }
	text.SetDisplay(&Screen)
	text.Interrupted = func() bool { return TtControlC }
	Defaults.SetRegularTabStops(8)
	KeyIntroducers = make(map[int]struct{})
}
