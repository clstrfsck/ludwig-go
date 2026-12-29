// How files are written.

package files

import (
	"strings"

	"ludwig-go/internal/text"
)

// Settings says how what is in a frame, or not yet read into one, is changed
// as it is written to a file. The zero value changes nothing.
type Settings struct {
	// WriteBreak ends every line that has a line break, or is BreakDefault
	// for each line to keep its own.
	WriteBreak text.LineBreak
	// Trim takes the spaces and tabs off the ends of lines.
	Trim       bool
	FinalBreak FinalBreak
	Entab      Entab
	// UTF8 writes the file as UTF-8, whatever the encoding of its input.
	UTF8 bool

	// Origins says where each setting came from.
	Origins [settingCount]Origin
}

// Setting is one of the Settings.
type Setting int

// The settings.
const (
	SettingBreak Setting = iota
	SettingTrim
	SettingFinalBreak
	SettingEntab
	SettingEncoding
	settingCount
)

// Origin is where a setting came from.
type Origin uint8

// The origins. OriginNone is that of a setting nobody has made.
const (
	OriginNone Origin = iota
	OriginStartUp
	OriginCommand
)

// FinalBreak says whether a file ends with a line break.
type FinalBreak uint8

// The final line break settings.
const (
	// FinalAsIs ends the file as its last line does.
	FinalAsIs FinalBreak = iota
	// FinalAlways is set by -n.
	FinalAlways
	// FinalNever is set by -N. A file with empty lines at its end loses them,
	// as each is a line break.
	FinalNever
)

// Entab says whether files are written with the tabs and spaces they are edited
// with, or all converted.
type Entab int

// The entab settings.
const (
	// EntabAuto converts nothing.
	EntabAuto Entab = iota
	// EntabAlways is set by -t. The indentation of every line is written as
	// tabs.
	EntabAlways
	// EntabNever is set by -T. Tabs become spaces, both as an input file is
	// read and as an output file is written.
	EntabNever
)

// settingLetters are the options that make settings.
const settingLetters = "eznNtTUZ"

// onlyWritten are those of settingLetters that mean nothing for a file that is
// only read.
const onlyWritten = "eznNUZ"

var lineBreakNames = map[string]text.LineBreak{
	"lf":   text.BreakLF,
	"crlf": text.BreakCRLF,
	"cr":   text.BreakCR,
}

// ChangeText reports whether what is written can differ from what is in the
// frame.
func (s *Settings) ChangeText() bool {
	return s.WriteBreak != text.BreakDefault || s.Trim || s.FinalBreak != FinalAsIs || s.Entab != EntabAuto
}

// set makes the setting that option, one of settingLetters, asks for. It
// reports whether value, which only -e takes, is right.
func (s *Settings) set(option rune, value string, origin Origin) bool {
	var setting Setting
	switch option {
	case 'e':
		lineBreak, ok := lineBreakNames[strings.ToLower(value)]
		if !ok {
			return false
		}
		s.WriteBreak = lineBreak
		setting = SettingBreak
	case 'z', 'Z':
		s.Trim = option == 'z'
		setting = SettingTrim
	case 'n':
		s.FinalBreak = FinalAlways
		setting = SettingFinalBreak
	case 'N':
		s.FinalBreak = FinalNever
		setting = SettingFinalBreak
	case 't':
		s.Entab = EntabAlways
		setting = SettingEntab
	case 'T':
		s.Entab = EntabNever
		setting = SettingEntab
	case 'U':
		s.UTF8 = true
		setting = SettingEncoding
	}
	s.Origins[setting] = origin
	return true
}

// useSettings has output file fyle, which nothing has been written to yet,
// written as s says.
func (fyle *File) useSettings(s Settings) {
	fyle.Settings = s
	if s.UTF8 {
		fyle.Encoding = EncodingUTF8
	}
}
