package ludwig

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/files"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// configuredTest is fileTest with Ludwig's own defaults for new frames.
func configuredTest(t *testing.T) (*Frame, *FileState, string) {
	t.Helper()
	_, fs, dir, _ := fileTest(t)
	oldDefaults := Defaults
	t.Cleanup(func() { Defaults = oldDefaults })
	Defaults.Indent, Defaults.indentFrom, Defaults.tabStopsFrom = text.IndentAuto, chosenByNobody, chosenByNobody
	Defaults.SetRegularTabStops(8)
	frame, ok := FrameEdit(nil, "CONFIGURED")
	require.True(t, ok)
	return frame, fs, dir
}

// configuredDir returns a directory with config, all of it for every file
// unless it has sections, as its .editorconfig file, which files follow until
// the test ends.
func configuredDir(t *testing.T, dir, config string) string {
	t.Helper()
	old := followsEditorConfig
	t.Cleanup(func() { followsEditorConfig = old })
	FollowEditorConfig()
	if !strings.Contains(config, "[") {
		config = "[*]\n" + config
	}
	writeFile(t, filepath.Join(dir, ".editorconfig"), "root = true\n"+config)
	return dir
}

func runFileCommand(t *testing.T, frame *Frame, fs *FileState, command Commands, param string) {
	t.Helper()
	require.True(t, fs.command(frame, command, LeadParamNone, 0, nil, literalTpar(param), true), param)
}

// closeFiles saves and closes frame's files. The fake terminal has no RETURN to
// type at the pause between messages, which leaves an interrupt behind.
func closeFiles(t *testing.T, frame *Frame, fs *FileState) {
	t.Helper()
	defer terminal.ClearInterrupt()
	require.True(t, fs.command(frame, CmdFileEdit, LeadParamMinus, 0, nil, nil, true))
}

const tidy = "end_of_line = crlf\ntrim_trailing_whitespace = true\ninsert_final_newline = true\ncharset = utf-8\n"

func TestAnEditedFileIsSavedAsEditorConfigSays(t *testing.T) {
	for _, tt := range []struct{ config, options, content, want string }{
		{tidy, "", "caf\xe9 \nb", "Xcaf\u00e9\r\nb\r\n"},
		{tidy, "-e lf", "a \nb", "Xa\nb\n"},
		{tidy, "-Z -N", "a \nb\n", "Xa \r\nb"},
		{tidy, "-E", "a \nb", "Xa \nb"},
		{"end_of_line = unset\n", "", "a\r\nb", "Xa\r\nb"},
		{"insert_final_newline = false\n", "", "a\n", "Xa"},
		{"[*.c]\n" + tidy, "", "a \nb", "Xa \nb"},
		{"charset = latin1\n", "", "caf\u00e9\n", "Xcaf\xe9\n"},
		{"charset = latin1\n", "", "caf\u00e9 \u0436\n", "Xcaf\u00e9 \u0436\n"},
		{"charset = latin1\n", "-U", "caf\u00e9\n", "Xcaf\u00e9\n"},
	} {
		t.Run(tt.options+" "+tt.config, func(t *testing.T) {
			frame, fs, dir, _ := fileTest(t)
			path := filepath.Join(configuredDir(t, dir, tt.config), "f.txt")
			writeFile(t, path, tt.content)

			runFileCommand(t, frame, fs, CmdFileEdit, tt.options+" "+path)
			assert.False(t, frame.TextModified, "%+v", tt)
			closeFiles(t, frame, fs)
			assertFile(t, path, tt.content)

			runFileCommand(t, frame, fs, CmdFileEdit, tt.options+" "+path)
			insertText(t, frame, "X")
			closeFiles(t, frame, fs)
			assertFile(t, path, tt.want)
		})
	}
}

func TestStartUpOptionsBeatEditorConfigAndFFBeatsBoth(t *testing.T) {
	frame, fs, dir, _ := fileTest(t)
	path := filepath.Join(configuredDir(t, dir, tidy), "f.txt")
	writeFile(t, path, "a \n")
	FileData.Settings = files.Settings{WriteBreak: text.BreakLF}
	FileData.Origins[files.SettingBreak] = files.OriginStartUp
	runFileCommand(t, frame, fs, CmdFileEdit, path)
	require.NoError(t, frame.changeFileSettings("-Z"))
	assert.False(t, frame.TextModified)

	out := frame.outputFileObj()
	for setting, want := range map[files.Setting][2]string{
		files.SettingBreak:      {"LF", "Start-up option"},
		files.SettingTrim:       {"Kept", "FE, FO or FF"},
		files.SettingFinalBreak: {"Yes", ".editorconfig"},
		files.SettingEntab:      {"As in frame", "Default"},
		files.SettingEncoding:   {"UTF-8", ".editorconfig"},
	} {
		value, origin := out.Describe(setting)
		assert.Equal(t, want, [2]string{value, origin})
	}
}

func TestTheOutputFilesNameChoosesItsSettings(t *testing.T) {
	frame, fs, dir, _ := fileTest(t)
	configuredDir(t, dir, "[*.in]\nend_of_line = crlf\n[*.out]\ntrim_trailing_whitespace = true\n")
	in, out := filepath.Join(dir, "f.in"), filepath.Join(dir, "f.out")
	writeFile(t, in, "a \nb \n")
	runFileCommand(t, frame, fs, CmdFileInput, in)
	runFileCommand(t, frame, fs, CmdFileOutput, out)
	insertText(t, frame, "X")
	closeFiles(t, frame, fs)
	assertFile(t, out, "Xa\nb\n")

	runFileCommand(t, frame, fs, CmdFileGlobalOutput, out)
	insertText(t, frame, "c \n")
	frame.Dot = text.MarkCreate(frame.FirstLine(), 1, frame.Dot)
	require.True(t, fs.command(frame, CmdFileWrite, LeadParamPIndef, 0, nil, nil, true))
	require.True(t, fs.command(frame, CmdFileGlobalOutput, LeadParamMinus, 0, nil, nil, true))
	assertFile(t, out, "c\n")
}

// TestSavingWhenTheUnreadTextNeedsUTF8 saves a file as Latin-1 when only the
// part not read yet has a character that Latin-1 cannot hold.
func TestSavingWhenTheUnreadTextNeedsUTF8(t *testing.T) {
	frame, fs, dir, _ := fileTest(t)
	path := filepath.Join(configuredDir(t, dir, "charset = latin1\n"), "f.txt")
	content := strings.Repeat("caf\u00e9\n", 200) + "\u0436\n"
	writeFile(t, path, content)
	frame.SpaceLimit, frame.SpaceLeft = 200, 200
	runFileCommand(t, frame, fs, CmdFileEdit, path)
	require.False(t, frame.inputFileObj().EOF)

	insertText(t, frame, "X")
	require.True(t, fs.command(frame, CmdFileSave, LeadParamNone, 0, nil, nil, true))
	assertFile(t, path, "X"+content)

	insertText(t, frame, "Y")
	closeFiles(t, frame, fs)
	contents, err := os.ReadFile(path)
	require.NoError(t, err)
	saved := string(contents)
	assert.Len(t, saved, len("XY"+content))
	assert.Equal(t, strings.Count(content, "\n"), strings.Count(saved, "\n"))
	assert.Equal(t, 200, strings.Count(saved, "\u00e9"))
}

func TestBatchModeIgnoresEditorConfig(t *testing.T) {
	frame, fs, dir, _ := fileTest(t)
	path := filepath.Join(configuredDir(t, dir, tidy), "f.txt")
	followsEditorConfig = false
	writeFile(t, path, "a \n")
	runFileCommand(t, frame, fs, CmdFileEdit, path)
	insertText(t, frame, "X")
	closeFiles(t, frame, fs)
	assertFile(t, path, "Xa \n")
}

// indentation is what .editorconfig files can set of a frame.
type indentation struct {
	indent   text.Indentation
	stop     int // the first after column 1
	tabWidth int
}

func indentationOf(frame *Frame) indentation {
	return indentation{frame.Indent, frame.TabStops.next(1, 1), frame.FileTabWidth()}
}

func TestAFrameIsIndentedAsEditorConfigSays(t *testing.T) {
	for _, tt := range []struct {
		config string
		want   indentation
	}{
		{"indent_style = space\nindent_size = 2\n", indentation{text.IndentSpaces, 3, 2}},
		{"indent_style = tab\n", indentation{text.IndentTabs, 9, 8}},
		{"indent_style = tab\nindent_size = 4\n", indentation{text.IndentTabs, 5, 4}},
		{"indent_style = tab\nindent_size = 4\ntab_width = 8\n", indentation{text.IndentTabs, 5, 8}},
		{"indent_size = tab\ntab_width = 4\n", indentation{text.IndentAuto, 5, 4}},
		{"indent_style = tab\ntab_width = 16\n", indentation{text.IndentTabs, 9, 8}},
		{"indent_size = tab\ntab_width = 16\n", indentation{text.IndentAuto, 9, 8}},
		{"indent_size = 12\n", indentation{text.IndentAuto, 13, 8}},
		{"tab_width = 1\n", indentation{text.IndentAuto, 9, 8}},
		{"indent_style = unset\nindent_size = -3\ntab_width = big\n", indentation{text.IndentAuto, 9, 8}},
		{"indent_size = 1\n", indentation{text.IndentAuto, 2, 8}},
	} {
		t.Run(tt.config, func(t *testing.T) {
			frame, fs, dir := configuredTest(t)
			path := filepath.Join(configuredDir(t, dir, tt.config), "f.txt")
			writeFile(t, path, "a\tb\n")
			runFileCommand(t, frame, fs, CmdFileEdit, path)
			assert.Equal(t, tt.want, indentationOf(frame))
			assert.Equal(t, tt.want.tabWidth+1, frame.FirstLine().Used, "the tab reaches to the next stop")
			assert.False(t, frame.TextModified)
			insertText(t, frame, "X")
			closeFiles(t, frame, fs)
			assertFile(t, path, "Xa\tb\n")
		})
	}
}

const twoSpaces = "indent_style = space\nindent_size = 2\n"

func TestWhatTheUserChoseBeatsEditorConfig(t *testing.T) {
	configured := indentation{text.IndentSpaces, 3, 2}
	for _, tt := range []struct {
		name     string
		options  string
		tabWidth int
		before   string
		after    string
		want     indentation
	}{
		{"nothing", "", 0, "", "", configured},
		{"-E", "-E", 0, "", "", indentation{text.IndentAuto, 9, 8}},
		{"-w", "", 4, "", "", indentation{text.IndentSpaces, 5, 4}},
		{"-t", "-t", 0, "", "", indentation{text.IndentTabs, 3, 2}},
		{"EP before", "", 0, "I=T,T=W5", "", indentation{text.IndentTabs, 6, 2}},
		{"automatic before", "", 0, "I=A", "", indentation{text.IndentAuto, 3, 2}},
		{"EP after", "", 0, "", "I=T,T=W5", indentation{text.IndentTabs, 6, 2}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, fs, dir := configuredTest(t)
			if tt.tabWidth != 0 {
				FileData.TabWidth = tt.tabWidth
				Defaults.ChooseRegularTabStops(tt.tabWidth)
			}
			frame, ok := FrameEdit(nil, "OTHER")
			require.True(t, ok)
			path := filepath.Join(configuredDir(t, dir, twoSpaces), "f.txt")
			writeFile(t, path, "a\n")
			if tt.before != "" {
				require.NoError(t, setParams(frame, tt.before))
			}
			runFileCommand(t, frame, fs, CmdFileEdit, tt.options+" "+path)
			if tt.after != "" {
				require.NoError(t, setParams(frame, tt.after))
			}
			assert.Equal(t, tt.want, indentationOf(frame))
		})
	}
}

func TestDefaultsTheUserChoseBeatEditorConfig(t *testing.T) {
	first, fs, dir := configuredTest(t)
	require.NoError(t, setParams(first, "$I=T"))
	frame, ok := FrameEdit(nil, "OTHER")
	require.True(t, ok)
	path := filepath.Join(configuredDir(t, dir, twoSpaces), "f.txt")
	writeFile(t, path, "a\n")

	runFileCommand(t, frame, fs, CmdFileEdit, path)

	assert.Equal(t, indentation{text.IndentTabs, 3, 2}, indentationOf(frame))
}

func TestTheNextFileInAFrameHasItsOwnIndentation(t *testing.T) {
	frame, fs, dir := configuredTest(t)
	configuredDir(t, dir, "[*.a]\n"+twoSpaces+"[*.b]\nindent_style = tab\n")
	for _, tt := range []struct {
		name string
		want indentation
	}{
		{"f.a", indentation{text.IndentSpaces, 3, 2}},
		{"f.b", indentation{text.IndentTabs, 9, 8}},
		{"f.a", indentation{text.IndentSpaces, 3, 2}},
		{"f.c", indentation{text.IndentAuto, 9, 8}},
	} {
		path := filepath.Join(dir, tt.name)
		writeFile(t, path, "a\n")
		runFileCommand(t, frame, fs, CmdFileEdit, path)
		assert.Equal(t, tt.want, indentationOf(frame), tt.name)
		closeFiles(t, frame, fs)
	}
}

func TestAnOptionForOneFileDoesNotIndentTheNext(t *testing.T) {
	for _, tt := range []struct {
		name, before, during, settings string
		want                           text.Indentation
	}{
		{"FE", "", "", "", text.IndentSpaces},
		{"FF", "", "", "-t", text.IndentSpaces},
		{"EP before", "I=A", "", "", text.IndentAuto},
		{"EP during", "", "I=A", "", text.IndentAuto},
	} {
		t.Run(tt.name, func(t *testing.T) {
			frame, fs, dir := configuredTest(t)
			configuredDir(t, dir, "[*.c]\nindent_style = space\n")
			for _, name := range []string{"a.c", "b.c", "b.txt"} {
				writeFile(t, filepath.Join(dir, name), "x\n")
			}
			if tt.before != "" {
				require.NoError(t, setParams(frame, tt.before))
			}
			options := "-t "
			if tt.settings != "" {
				options = ""
			}
			runFileCommand(t, frame, fs, CmdFileEdit, options+filepath.Join(dir, "a.c"))
			require.NoError(t, frame.changeFileSettings(tt.settings))
			assert.Equal(t, text.IndentTabs, frame.Indent)
			if tt.during != "" {
				require.NoError(t, setParams(frame, tt.during))
			}
			closeFiles(t, frame, fs)

			runFileCommand(t, frame, fs, CmdFileEdit, filepath.Join(dir, "b.c"))
			assert.Equal(t, tt.want, frame.Indent)
			closeFiles(t, frame, fs)
			runFileCommand(t, frame, fs, CmdFileEdit, filepath.Join(dir, "b.txt"))
			assert.Equal(t, text.IndentAuto, frame.Indent)
		})
	}
}

func TestGlobalInputHasTheTabWidthEditorConfigSays(t *testing.T) {
	frame, fs, dir, _ := fileTest(t)
	path := filepath.Join(configuredDir(t, dir, "tab_width = 4\n"), "f.txt")
	writeFile(t, path, "\tx\n")
	runFileCommand(t, frame, fs, CmdFileGlobalInput, "-T "+path)
	require.True(t, fs.command(frame, CmdFileRead, LeadParamPIndef, 0, nil, nil, true))
	assert.Equal(t, "    x", frameText(frame)[0])
}

func TestFFKeepsWhatWasWrittenBeforeASwitchToUTF8(t *testing.T) {
	frame, fs, dir, _ := fileTest(t)
	path := filepath.Join(configuredDir(t, dir, "charset = latin1\n"), "f.txt")
	writeFile(t, path, "one \u20ac \ntwo\nthree\nfour\n")
	runFileCommand(t, frame, fs, CmdFileEdit, path)
	frame.Dot = text.MarkCreate(frame.LastLine().Prev(), 1, frame.Dot)
	require.True(t, fs.Page(frame))
	out := frame.outputFileObj()
	require.Equal(t, 3, out.LCounter)
	require.Equal(t, '\u20ac', out.SwitchedFor)

	require.NoError(t, frame.changeFileSettings("-z"))
	value, _ := out.Describe(files.SettingEncoding)
	assert.Equal(t, "UTF-8", value)
	closeFiles(t, frame, fs)
	assertFile(t, path, "one \u20ac\ntwo\nthree\nfour\n")
}

func TestTheInputFileDecidesTheIndentation(t *testing.T) {
	frame, fs, dir := configuredTest(t)
	configuredDir(t, dir, "[*.in]\nindent_size = 4\n[*.out]\nindent_size = 2\n")
	in, out := filepath.Join(dir, "f.in"), filepath.Join(dir, "f.out")
	writeFile(t, in, "a\tb\n")

	runFileCommand(t, frame, fs, CmdFileOutput, "-T "+out)
	assert.Equal(t, indentation{text.IndentSpaces, 3, 2}, indentationOf(frame), "there is no input file yet")
	runFileCommand(t, frame, fs, CmdFileInput, in)
	assert.Equal(t, indentation{text.IndentSpaces, 5, 4}, indentationOf(frame))

	insertText(t, frame, "X")
	closeFiles(t, frame, fs)
	assertFile(t, out, "Xa  b\n")
}

func TestTabsFitTheFrameTheyAreIn(t *testing.T) {
	other, fs, dir := configuredTest(t)
	configuredDir(t, dir, "[*.c]\ntab_width = 4\n")
	path := filepath.Join(dir, "f.c")
	writeFile(t, path, "a\tb\n")
	frame, ok := FrameEdit(nil, "OTHER")
	require.True(t, ok)
	runFileCommand(t, frame, fs, CmdFileEdit, path)
	require.Equal(t, 5, frame.FirstLine().Used)

	start := text.MarkCreate(frame.FirstLine(), 1, nil)
	end := text.MarkCreate(frame.LastLine(), 1, nil)
	other.Dot = text.MarkCreate(other.FirstLine(), 1, other.Dot)
	text.Move(true, 1, start, end, other.Dot, nil, nil)
	text.FitTabs()
	assert.Equal(t, 9, other.FirstLine().Used, "a tab copied to a frame with other stops")

	runFileCommand(t, other, fs, CmdFileOutput, filepath.Join(dir, "g.c"))
	assert.Equal(t, 5, other.FirstLine().Used, "a tab in a frame given a file with other stops")
}
