package ludwig

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/files"
	"ludwig-go/internal/text"
)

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

func closeFiles(t *testing.T, frame *Frame, fs *FileState) {
	t.Helper()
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
