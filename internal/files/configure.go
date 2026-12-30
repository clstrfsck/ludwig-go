package files

import (
	"strconv"

	"ludwig-go/internal/editorconfig"
	"ludwig-go/internal/text"
)

// Configure gives fyle its tab width and indentation, and an output file its
// settings, from what .editorconfig files say of its name, but for what options
// have set. Nothing may have been read from it or written to it yet.
func (fyle *File) Configure() {
	if fyle.IgnoreEditorConfig {
		return
	}
	properties := editorconfig.For(fyle.Filename)
	if fyle.OutputFlag {
		fyle.useSettings(configuredSettings(properties).With(fyle.Settings))
	}
	if width := number(properties["tab_width"]); fyle.TabWidth == 0 && width >= text.MinTabWidth && width <= text.MaxTabWidth {
		fyle.TabWidth = width
		fyle.tabWidthConfigured = true
	}
	switch properties["indent_style"] {
	case "tab":
		fyle.Indent = text.IndentTabs
	case "space":
		fyle.Indent = text.IndentSpaces
	}
	if size := properties["indent_size"]; size == "tab" {
		fyle.IndentSize = fyle.tabWidth()
	} else {
		fyle.IndentSize = number(size)
	}
}

// number returns the number that value is, or 0 if it is not a positive one.
func number(value string) int {
	n, err := strconv.Atoi(value)
	if err != nil {
		return 0
	}
	return max(n, 0)
}

// UseTabWidthOf gives fyle the tab width of other, wherever that came from.
func (fyle *File) UseTabWidthOf(other *File) {
	fyle.TabWidth, fyle.tabWidthConfigured = other.TabWidth, other.tabWidthConfigured
}

// DescribeTabWidth returns how far apart the file's tab stops are, and where that
// came from, for the user to read.
func (fyle *File) DescribeTabWidth() (value, origin string) {
	switch {
	case fyle.tabWidthConfigured:
		origin = originNames[OriginEditorConfig]
	case fyle.TabWidth != 0:
		origin = originNames[OriginStartUp]
	default:
		origin = originNames[OriginNone]
	}
	return strconv.Itoa(fyle.tabWidth()), origin
}

// configuredSettings returns the settings that properties make. One with a
// value that Ludwig cannot follow makes none.
func configuredSettings(properties editorconfig.Properties) Settings {
	var s Settings
	s.set('e', properties["end_of_line"], OriginEditorConfig)
	for _, made := range propertyOptions {
		if properties[made.property] == made.value {
			s.set(made.option, "", OriginEditorConfig)
		}
	}
	if properties["charset"] == "latin1" {
		s.WriteEncoding = EncodingLatin1
		s.Origins[SettingEncoding] = OriginEditorConfig
	}
	return s
}

// propertyOptions are the options that do what a property with a value asks.
var propertyOptions = []struct {
	property, value string
	option          rune
}{
	{"trim_trailing_whitespace", "true", 'z'},
	{"trim_trailing_whitespace", "false", 'Z'},
	{"insert_final_newline", "true", 'n'},
	{"insert_final_newline", "false", 'N'},
	{"charset", "utf-8", 'U'},
}
