// The file settings (FF) command.

package ludwig

import (
	"fmt"
	"iter"

	"ludwig-go/internal/files"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// fileSettings handles the FF command.
func (frame *Frame) fileSettings(tpar *text.TPar) error {
	if frame.outputFileObj() == nil {
		return files.MsgNoOutput
	}
	request := text.TPar{}
	if err := tparGet1(frame, tpar, CmdFileSettings, &request); err != nil {
		return err
	}
	set := func(request *text.TPar) error {
		return frame.changeFileSettings(request.Str.Slice(1, request.Len))
	}
	if request.Len > 0 {
		return set(&request)
	}
	frame.promptForSettings(newSettings, OptionsPrompt, frame.readFileSettings, frame.showFileSettings, set)
	return nil
}

const newSettings = "  New Settings: "

// showFileSettings writes the FF display: each setting of the file that frame
// is written to, with the options that change it and where it came from.
func (frame *Frame) showFileSettings() {
	out := frame.outputFileObj()
	lines := append(frame.displayHeading("File Settings"),
		"   How this frame's file is written.  EP shows how the frame behaves.",
		"",
		"   "+fileName(out, terminal.TerminalInfo.Width-4),
		"",
		fmt.Sprintf("%9s%-20s%-18s%-15s%s", "", "Setting", "Options", "Now", "From"),
		fmt.Sprintf("%9s%-20s%-18s%-15s%s", "", "-------", "-------", "---", "----"),
	)
	for _, s := range settingNames {
		value, origin := out.Describe(s.setting)
		lines = append(lines, fmt.Sprintf("   %-26s%-18s%-15s%s", s.name, s.options, value, origin))
	}
	tabWidth, origin := out.DescribeTabWidth()
	lines = append(lines, fmt.Sprintf("   %-26s%-18s%-15s%s", "Columns to a tab", "-w at start-up", tabWidth, origin))
	screenWriteLines(append(lines, "")...)
}

type settingName struct {
	setting       files.Setting
	name, options string
	// choices are the options that make the setting. One that ends with a space
	// takes a value.
	choices []matchingName
}

// settingNames are the file settings, in the order FF displays them.
var settingNames = []settingName{
	{files.SettingBreak, "Line breaks", "-e lf, crlf, cr", []matchingName{{name: "-e "}}},
	{files.SettingTrim, "Blanks at ends of lines", "-z trim, -Z keep",
		[]matchingName{{name: "-z", detail: "trim"}, {name: "-Z", detail: "keep"}}},
	{files.SettingFinalBreak, "Line break at the end", "-n yes, -N no",
		[]matchingName{{name: "-n", detail: "yes"}, {name: "-N", detail: "no"}}},
	{files.SettingEntab, "Tabs", "-t, -T",
		[]matchingName{{name: "-t", detail: "tabs"}, {name: "-T", detail: "spaces"}}},
	{files.SettingEncoding, "Encoding", "-U UTF-8", []matchingName{{name: "-U", detail: "UTF-8"}}},
}

// changeFileSettings gives the file that frame is written to the settings that
// param makes. The frame then needs saving if that would change the file.
func (frame *Frame) changeFileSettings(param string) error {
	given, err := files.ParseSettings(param)
	if err != nil {
		return err
	}
	out := frame.outputFileObj()
	if err := out.ChangeSettings(out.Settings.With(given)); err != nil {
		return err
	}
	if in := frame.inputFileObj(); in != nil && given.Entab != files.EntabAuto {
		in.Entab = given.Entab
	}
	frame.indentAs(given.Entab)
	frame.settingsChanged = true
	return frame.noteSettingsToSave()
}

// textLines iterates over the lines of the frame, as Lines does, but for the
// end-of-page sentinel.
func (frame *Frame) textLines() iter.Seq[*text.Line] {
	return func(yield func(*text.Line) bool) {
		for line := range frame.Lines() {
			if line == frame.LastLine() || !yield(line) {
				return
			}
		}
	}
}

// noteSettingsToSave marks the frame as modified if it is not, but its file
// settings have been changed so that saving it would change the file. The
// Modified mark goes at the end of the first line to change, or at Dot if that
// is not in the frame or not known.
func (frame *Frame) noteSettingsToSave() error {
	out := frame.outputFileObj()
	if frame.TextModified || !frame.settingsChanged || out == nil {
		return nil
	}
	in := frame.inputFileObj()
	if in != nil && (!in.EOF || len(in.Pending) > 0) {
		frame.ModifiedAtDot()
		return nil
	}
	changes, line, err := files.WouldChange(in, out, frame.textLines())
	switch {
	case line != nil:
		frame.ModifiedAt(line, line.Used+1)
	case changes:
		frame.ModifiedAtDot()
	}
	return err
}
