package files

import (
	"ludwig-go/internal/editorconfig"
)

// Configure gives output file fyle the settings that .editorconfig files make
// for its name, but for those that options have made. Nothing may have been
// written to it yet.
func (fyle *File) Configure() {
	if fyle.IgnoreEditorConfig || !fyle.OutputFlag {
		return
	}
	fyle.useSettings(configuredSettings(editorconfig.For(fyle.Filename)).With(fyle.Settings))
}

// configuredSettings returns the settings that properties make. One with a
// value that Ludwig cannot follow makes none.
func configuredSettings(properties editorconfig.Properties) Settings {
	var s Settings
	made := func(setting Setting) { s.Origins[setting] = OriginEditorConfig }

	if lineBreak, ok := lineBreakNames[properties["end_of_line"]]; ok {
		s.WriteBreak = lineBreak
		made(SettingBreak)
	}
	switch properties["trim_trailing_whitespace"] {
	case "true":
		s.Trim = true
		made(SettingTrim)
	case "false":
		made(SettingTrim)
	}
	switch properties["insert_final_newline"] {
	case "true":
		s.FinalBreak = FinalAlways
		made(SettingFinalBreak)
	case "false":
		s.FinalBreak = FinalNever
		made(SettingFinalBreak)
	}
	switch properties["charset"] {
	case "utf-8":
		s.WriteEncoding = EncodingUTF8
		made(SettingEncoding)
	case "latin1":
		s.WriteEncoding = EncodingLatin1
		made(SettingEncoding)
	}
	return s
}
