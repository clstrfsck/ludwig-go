// Ludwig HELP facility.

package ludwig

import (
	"strings"

	"ludwig-go/internal/files"
	"ludwig-go/internal/terminal"
)

const (
	helpIndex = "0" // The index key
)

// toUpper converts a string to uppercase
func toUpper(s string) string {
	return strings.ToUpper(s)
}

// askUser prompts the user for input and returns the reply in uppercase
func askUser(prompt string) string {
	ScreenWriteln()
	reply := ScreenHelpPrompt(prompt)
	// Note that all characters not overwritten by the user will be spaces!
	ScreenWriteln()
	reply = toUpper(reply)
	return reply
}

// HelpHelp displays the help system
// The argument selects a particular part of the help file to read e.g. SD
func HelpHelp(selection string) {
	Screen.Unload()
	ScreenHome(true)

	var topic string
	if selection == "" {
		topic = helpIndex
	} else {
		topic = selection
	}

	if !files.HelpOpen(FileData.OldCmds) {
		ScreenWriteStr(3, "Can't open HELP file")
		ScreenWriteln()
		Screen.Pause()
		topic = ""
	}

	for topic != "" {
		ScreenHome(true)
		var buf files.HelpRecord
		continu := files.HelpRead(topic, &buf)
		if !continu {
			ScreenWriteStr(3, "Can't find Command or Section in HELP")
			ScreenWriteln()
			topic = ""
		}

		for continu {
			if len(buf.Txt) >= 2 && buf.Txt[0] == '\\' && buf.Txt[1] == '%' {
				reply := askUser("<space> for more, <return> to exit : ")
				if terminal.Interrupted() {
					reply = ""
				}
				if reply == "" || reply[0] != ' ' {
					continu = false
					topic = reply
				}
			} else {
				ScreenWriteStr(2, buf.Txt)
				ScreenWriteln()
			}

			if continu {
				continu = files.HelpNext(&buf) && buf.Key == topic
				if !continu {
					topic = ""
				}
			}

			if terminal.Interrupted() {
				continu = false
			}
		}

		if topic == "" || (len(topic) > 0 && topic[0] == ' ') {
			topic = askUser("Command or Section or <return> to exit : ")
			if topic != "" && topic[0] == ' ' {
				topic = helpIndex
			}
			if terminal.Interrupted() {
				topic = ""
			}
		}
	}
}
