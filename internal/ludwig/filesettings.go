// The file settings (FF) command.

package ludwig

import (
	"fmt"
	"iter"
	"strings"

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
	if request.Len > 0 {
		return frame.changeFileSettings(request.Str.Slice(1, request.Len))
	}

	Screen.unload()
	screenHome(true)
	help := helpWithSettings(frame.readFileSettings)
	help.keptAs = OptionsPrompt
	for {
		screenHome(false)
		frame.showFileSettings()
		request.Str, request.Len = Screen.getLineP(frame, newSettings, 1, 1, help)
		help.ShowLast = false
		if request.Len > 0 {
			if err := frame.changeFileSettings(request.Str.Slice(1, request.Len)); err != nil {
				ShowMessage(err)
				ScreenBeep()
				help.ShowLast = true
			}
		}
		if terminal.Interrupted() || request.Len == 0 {
			return nil
		}
	}
}

const newSettings = "  New Settings: "

// showFileSettings writes the FF display: each setting of the file that frame
// is written to, with the options that change it and where it came from.
func (frame *Frame) showFileSettings() {
	version := "Ludwig " + ludwigVersion
	out := frame.outputFileObj()
	lines := []string{
		fmt.Sprintf(" %s     File Settings   Frame: %.*s", version, nameLen, frame.Span.Name),
		fmt.Sprintf(" %s     =============   =====", strings.Repeat("=", len(version))),
		"   How this frame's file is written.  EP shows how the frame behaves.",
		"",
		"   " + fileName(out, terminal.TerminalInfo.Width-4),
		"",
		fmt.Sprintf("%9s%-20s%-18s%-15s%s", "", "Setting", "Options", "Now", "From"),
		fmt.Sprintf("%9s%-20s%-18s%-15s%s", "", "-------", "-------", "---", "----"),
	}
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
}

// settingNames are the file settings, in the order FF displays them.
var settingNames = []settingName{
	{files.SettingBreak, "Line breaks", "-e lf, crlf, cr"},
	{files.SettingTrim, "Blanks at ends of lines", "-z trim, -Z keep"},
	{files.SettingFinalBreak, "Line break at the end", "-n yes, -N no"},
	{files.SettingEntab, "Tabs", "-t, -T"},
	{files.SettingEncoding, "Encoding", "-U UTF-8"},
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
// settings have been changed so that saving it would change the file.
func (frame *Frame) noteSettingsToSave() error {
	out := frame.outputFileObj()
	if frame.TextModified || !frame.settingsChanged || out == nil {
		return nil
	}
	in := frame.inputFileObj()
	if in != nil && (!in.EOF || len(in.Pending) > 0) {
		frame.TextModified = true
		return nil
	}
	changes, err := files.WouldChange(in, out, frame.textLines())
	frame.TextModified = changes
	return err
}
