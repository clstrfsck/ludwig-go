// Wiring the lower packages to the editor at start-up.

package ludwig

import (
	"ludwig-go/internal/files"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// init gives the text and file packages what they need from the editor:
// where to report file messages, the tab width, the languages that can be
// highlighted and those indented with tabs, how to lend out the terminal, what
// shows the text, and how to tell whether the user has interrupted.
func init() {
	// Both go through ShowMessageText, so a test that replaces it catches
	// the editor's and the file package's messages alike.
	showMessageText = Screen.messageText
	files.ShowMessage = func(message string) { showMessageText(message) }
	files.TabWidth = func() int { return FileData.TabWidth }
	files.Language = syntaxLanguage
	files.LendTerminal = terminal.Lend
	text.TabWidth = files.TabStopWidth
	text.LanguageUsesTabs = languageUsesTabs
	text.SetDisplay(&Screen)
	text.Interrupted = terminal.Interrupted
	Defaults.SetRegularTabStops(8)
	keyIntroducers = make(map[int]struct{})
}
