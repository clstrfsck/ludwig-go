// How files are written.

package files

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"iter"
	"math"
	"os"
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
	// WriteEncoding is what the file is written in, whatever the encoding of
	// its input, or EncodingUndecided to keep that. Text that Latin-1 cannot
	// hold is written as UTF-8 even so.
	WriteEncoding Encoding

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
	OriginEditorConfig
	OriginStartUp
	OriginCommand
)

var originNames = [...]string{
	OriginNone:         "Default",
	OriginEditorConfig: ".editorconfig",
	OriginStartUp:      "Start-up option",
	OriginCommand:      "FE, FO or FF",
}

// FinalBreak says whether a file ends with a line break.
type FinalBreak uint8

// The final line break settings.
const (
	// FinalAsIs ends the file as its last line does.
	FinalAsIs FinalBreak = iota
	// FinalAlways is set by -n. It writes a single empty line as an empty
	// file, as only the line break it adds would be in the file.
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
		s.WriteEncoding = EncodingUTF8
		setting = SettingEncoding
	}
	s.Origins[setting] = origin
	return true
}

// MsgSettingsOnly is the error for a parameter that is not options for how a
// file is written.
const MsgSettingsOnly text.Error = "Only -e lf, -e crlf, -e cr, -n, -N, -t, -T, -U, -z and -Z can be given."

// ParseSettings returns the settings that param makes, a list of options as
// they are given before a file name.
func ParseSettings(param string) (Settings, error) {
	var s Settings
	words := strings.Fields(param)
	for len(words) > 0 {
		letters, isOption := strings.CutPrefix(words[0], "-")
		words = words[1:]
		if !isOption || letters == "" {
			return s, MsgSettingsOnly
		}
		for _, letter := range letters {
			value := ""
			if strings.ContainsRune(optionsWithValue, letter) && len(words) > 0 {
				value, words = words[0], words[1:]
			}
			if !strings.ContainsRune(settingLetters, letter) || !s.set(letter, value, OriginCommand) {
				return s, MsgSettingsOnly
			}
		}
	}
	return s, nil
}

// Describe returns what output file fyle has for setting, and where that came
// from, for the user to read.
func (fyle *File) Describe(setting Setting) (value, origin string) {
	origin = originNames[fyle.Origins[setting]]
	const fromInput = "File as read"
	switch setting {
	case SettingBreak:
		lineBreak := fyle.WriteBreak
		if lineBreak == text.BreakDefault && fyle.Source != nil && fyle.Source.LineBreak != text.BreakDefault {
			lineBreak, origin = fyle.Source.LineBreak, fromInput
		}
		value = "LF"
		for name, named := range lineBreakNames {
			if named == lineBreak {
				value = strings.ToUpper(name)
			}
		}
	case SettingTrim:
		value = "Kept"
		if fyle.Trim {
			value = "Trimmed"
		}
	case SettingFinalBreak:
		value = [...]string{FinalAsIs: "As in frame", FinalAlways: "Yes", FinalNever: "No"}[fyle.FinalBreak]
	case SettingEntab:
		value = [...]string{EntabAuto: "As in frame", EntabAlways: "In indentation", EntabNever: "None"}[fyle.Entab]
	case SettingEncoding:
		value = "UTF-8"
		if fyle.writeEncoding() == EncodingLatin1 {
			value = "Latin-1"
		}
		switch {
		case fyle.SwitchedFor != 0:
			origin = "Text that needs it"
		case fyle.WriteEncoding != EncodingUndecided:
		case fyle.Source != nil && fyle.Source.Encoding != EncodingUndecided:
			origin = fromInput
		}
	}
	return value, origin
}

// With returns s with the settings made in other in place of its own.
func (s Settings) With(other Settings) Settings {
	for setting, origin := range other.Origins {
		if origin == OriginNone {
			continue
		}
		s.Origins[setting] = origin
		switch Setting(setting) {
		case SettingBreak:
			s.WriteBreak = other.WriteBreak
		case SettingTrim:
			s.Trim = other.Trim
		case SettingFinalBreak:
			s.FinalBreak = other.FinalBreak
		case SettingEntab:
			s.Entab = other.Entab
		case SettingEncoding:
			s.WriteEncoding = other.WriteEncoding
		}
	}
	return s
}

// DescribeWith is Describe for once ChangeSettings has been given s.
func (fyle *File) DescribeWith(s Settings, setting Setting) (value, origin string) {
	changed := *fyle
	changed.useSettings(s)
	return changed.Describe(setting)
}

// ChangeSettings has output file fyle written as s says, and changes what has
// been written to it already. If it cannot, fyle is as it was.
func (fyle *File) ChangeSettings(s Settings) error {
	if fyle.LCounter == 0 {
		fyle.useSettings(s)
		return nil
	}
	written, err := fyle.writtenSoFar()
	if err != nil {
		return err
	}
	in := &File{
		Reader:   bufio.NewReader(io.MultiReader(written, strings.NewReader(fyle.ending.held))),
		Encoding: fyle.Encoding,
		TabWidth: fyle.TabWidth,
	}
	changed := *fyle
	changed.useSettings(s)
	changed.LCounter = 0
	changed.ending = ending{}
	changed.OsFile, err = replaceOutput(fyle, func(writer *bufio.Writer) error {
		changed.writer = writer
		if !CopyRest(in, &changed) {
			return errors.New("the text could not be written")
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("Cannot change (%s): %w", fyle.Filename, err)
	}
	changed.writer = nil
	if last := fyle.ending; last.unended && last.empty {
		changed.endLine([]byte(changed.breaksBeforeNext()), text.BreakNone, true)
		changed.LCounter++
	}
	*fyle = changed
	return nil
}

// WouldChange reports whether out, once lines are written to it after what has
// been already, would differ from the file they came from. That is in, which
// has all been read, or if in is nil the file that out replaces. It also returns
// the line with the first difference, or nil if that is not in one of lines.
func WouldChange(in, out *File, lines iter.Seq[*text.Line]) (bool, *text.Line, error) {
	original := io.Reader(bytes.NewReader(nil))
	if in != nil {
		original = io.NewSectionReader(in.OsFile, 0, math.MaxInt64)
	} else if existing, err := os.Open(out.Filename); err == nil {
		defer existing.Close()
		original = existing
	}
	compared := &comparer{original: bufio.NewReader(original)}
	written, err := out.writtenSoFar()
	if err != nil {
		return false, nil, err
	}
	if _, err := io.Copy(compared, written); err != nil {
		return compared.result(nil, err)
	}

	trial := &File{
		OutputFlag: true,
		TabWidth:   out.TabWidth,
		Settings:   out.Settings,
		Encoding:   out.Encoding,
		Source:     out.Source,
		LCounter:   out.LCounter,
		ending:     out.ending,
		writer:     bufio.NewWriter(compared),
	}
	ends := &lineEnds{written: compared.same}
	if held := len(out.ending.held); held > 0 {
		ends.pending = []lineEnd{{nil, compared.same + int64(held)}}
	}
	for line := range lines {
		if trial.cannotHold(&line.Str, line.Used) != 0 {
			if err := trial.Flush(); err != nil {
				return compared.result(ends, err)
			}
			return true, line, nil
		}
		ok := Write(trial, &line.Str, line.Used, line.Break())
		ends.add(line, trial, compared.same)
		if !ok {
			return compared.result(ends, io.ErrShortWrite)
		}
	}
	if err := trial.finish(); err != nil {
		return compared.result(ends, err)
	}
	if _, err := compared.original.ReadByte(); err == io.EOF {
		return false, nil, nil
	}
	return true, ends.lineAt(compared.same), nil
}

// lineEnds says which line each byte of a file came from, for those not
// compared yet. The writer holds some back in a buffer, and the last line breaks
// until it knows whether another line follows. A nil line stands for those
// written before the first of them.
type lineEnds struct {
	written int64
	pending []lineEnd
	last    *text.Line
}

type lineEnd struct {
	line *text.Line
	end  int64
}

// add notes that line has just been written to fyle, of which the first same
// bytes have been compared.
func (e *lineEnds) add(line *text.Line, fyle *File, same int64) {
	for len(e.pending) > 0 && e.pending[0].end <= same {
		e.pending = e.pending[1:]
	}
	e.written += int64(len(fyle.encoded))
	e.pending = append(e.pending, lineEnd{line, e.written + int64(len(fyle.ending.held))})
	e.last = line
}

// lineAt returns the line that the byte at offset came from. One past the end
// is from the last line, and one before the first is from none.
func (e *lineEnds) lineAt(offset int64) *text.Line {
	for _, p := range e.pending {
		if offset < p.end {
			return p.line
		}
	}
	return e.last
}

// comparer fails once what is written to it differs from original. The first
// same bytes do not.
type comparer struct {
	original *bufio.Reader
	differs  bool
	same     int64
	expected []byte
}

var errDiffers = errors.New("not as in the original")

func (c *comparer) Write(p []byte) (int, error) {
	if len(c.expected) < len(p) {
		c.expected = make([]byte, len(p))
	}
	expected := c.expected[:len(p)]
	n, err := io.ReadFull(c.original, expected)
	if err != nil || !bytes.Equal(expected, p) {
		c.differs = true
		for i := 0; i < n && expected[i] == p[i]; i++ {
			c.same++
		}
		return 0, errDiffers
	}
	c.same += int64(len(p))
	return len(p), nil
}

// result is WouldChange's once err has stopped it. ends is nil if no line had
// been written.
func (c *comparer) result(ends *lineEnds, err error) (bool, *text.Line, error) {
	if !c.differs {
		return false, nil, err
	}
	if ends == nil {
		return true, nil, nil
	}
	return true, ends.lineAt(c.same), nil
}

// useSettings has output file fyle, which holds nothing written yet,
// written as s says. One that has switched to UTF-8 stays in it: ChangeSettings
// copies the text that needed that, and a second switch would replace the file
// that the copy is being written to.
func (fyle *File) useSettings(s Settings) {
	fyle.Settings = s
	if s.WriteEncoding != EncodingUndecided && fyle.SwitchedFor == 0 {
		fyle.Encoding = s.WriteEncoding
	}
}
