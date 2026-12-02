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
	screenWriteln()
	reply := screenHelpPrompt(prompt)
	// Note that all characters not overwritten by the user will be spaces!
	screenWriteln()
	reply = toUpper(reply)
	return reply
}

// helpHelp displays the help system
// The argument selects a particular part of the help file to read e.g. SD
func helpHelp(selection string) {
	Screen.unload()
	screenHome(true)

	var topic string
	if selection == "" {
		topic = helpIndex
	} else {
		topic = selection
	}

	if !files.HelpOpen(FileData.OldCmds) {
		screenWriteStr(3, "Can't open HELP file")
		screenWriteln()
		Screen.pause()
		topic = ""
	}

	for topic != "" {
		screenHome(true)
		var buf files.HelpRecord
		continu := files.HelpRead(topic, &buf)
		if !continu {
			screenWriteStr(3, "Can't find Command or Section in HELP")
			screenWriteln()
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
				screenWriteStr(2, buf.Txt)
				screenWriteln()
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
