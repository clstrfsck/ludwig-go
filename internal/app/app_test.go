package app

import (
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ludwig-go/internal/files"
	"ludwig-go/internal/highlight"
	"ludwig-go/internal/ludwig"
)

const (
	contents    = "one\ntwo\n"
	endOfFile   = "<End of File>   LUDWIG"
	noneToKeep  = string(ludwig.MsgStoppedNoneToKeep) + "\n"
	editsKeptIn = string(ludwig.MsgStoppedEditsKept) + "\n" + string(ludwig.MsgEditsKeptIn) + "\n  a-lw\n" +
		string(ludwig.MsgCommandInterrupted) + "\n"
)

// sessionDir returns a directory with a file "a" of contents, and any others
// given as pairs of a name and what is in it.
func sessionDir(t *testing.T, others ...string) string {
	t.Helper()
	dir := t.TempDir()
	named := append([]string{"a", contents}, others...)
	for i := 0; i < len(named); i += 2 {
		require.NoError(t, os.WriteFile(filepath.Join(dir, named[i]), []byte(named[i+1]), 0o600))
	}
	return dir
}

func filesIn(t *testing.T, dir string) map[string]string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	found := map[string]string{}
	for _, entry := range entries {
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		require.NoError(t, err)
		found[entry.Name()] = string(data)
	}
	return found
}

// screen returns the rows of a screen that starts with top and ends with bottom.
func screen(top []string, bottom ...string) []string {
	rows := make([]string, screenHeight)
	copy(rows, top)
	copy(rows[screenHeight-len(bottom):], bottom)
	return rows
}

func TestBatchSessionEditsAFile(t *testing.T) {
	dir := sessionDir(t)

	result := runSession(t, dir, session{Args: []string{"a"}, Stdin: "i/new /\n"})

	assert.Equal(t, 0, result.Code, result.Stderr)
	assert.Equal(t, map[string]string{"a": "new " + contents, "a~1": contents}, filesIn(t, dir))
	assert.NotContains(t, result.Stdout, ludwig.MsgCopyrightAndLoadingFile)
}

func TestSessionsThatDoNotStart(t *testing.T) {
	longest := strings.Repeat("x", files.FileNameLen)
	for _, tc := range []struct {
		name string
		args []string
		want string // how the output starts
		code int
	}{
		{"ParameterTooLong", []string{"a", longest + "x"}, string(ludwig.MsgParameterTooLong) + "\n", 1},
		{"LongestParameter", []string{longest}, "Error opening (", 1},
		{"NoSuchFile", []string{"-r", "nosuch"}, "Error opening (", 1},
		{"UnknownOption", []string{"-Y"}, "usage: ludwig-test [options]", 1},
		{"ProgramsOwnOption", []string{"-Q", "word", "a"}, "Q was word\n", 1},
		{"ExistingFileToCreate", []string{"-c", "a"}, "File (", 1},
		{"Usage", []string{"-u", "a"}, "usage: ludwig-test [options]", 0},
		{"UsageWithAnUnknownOption", []string{"-u", "-Y"}, "usage: ludwig-test [options]", 1},
		{"ProgramsOwnList", []string{"-Q", "list", "a"}, "Q's list\n", 0},
		{"Themes", []string{"-C", "list", "a"}, strings.Join(highlight.ThemeNames(), "\n") + "\n", 0},
		{"Languages", []string{"-L", "list", "a"}, strings.Join(ludwig.SyntaxLanguages(), "\n") + "\n", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := sessionDir(t)

			result := runSession(t, dir, session{Args: tc.args, Screen: true})

			assert.Equal(t, tc.code, result.Code)
			assert.True(t, strings.HasPrefix(result.Stdout, tc.want), "output: %q", result.Stdout)
			assert.Empty(t, result.Stderr)
			assert.Empty(t, result.Screens)
			assert.Equal(t, map[string]string{"a": contents}, filesIn(t, dir))
		})
	}
}

func TestScreenThatCannotBeOpened(t *testing.T) {
	dir := sessionDir(t)

	result := runSession(t, dir, session{Args: []string{"a"}, Screen: true, OpenError: "no window", Stdin: "nonsense\n"})

	assert.Equal(t, 1, result.Code)
	assert.Equal(t, "no window\n", result.Stderr)
	assert.Empty(t, result.Stdout)
	assert.Equal(t, map[string]string{"a": contents}, filesIn(t, dir), "no temporary file is left")
}

func TestScreenSessions(t *testing.T) {
	unedited := []string{"one", "two", endOfFile}
	for _, tc := range []struct {
		name    string
		session session
		// screens are what is shown before each step.
		screens [][]string
		want    string // what the file has in it afterwards
		beeps   int
	}{
		{"Edit", session{Args: []string{"a"}, Steps: []string{"new ", `\q`}},
			[][]string{screen(unedited), screen([]string{"new one", "two", endOfFile})}, "new " + contents, 0},
		{"Notices", session{Args: []string{"a"}, Notices: []string{"first", "second"}, Steps: []string{`\q`}},
			[][]string{screen(unedited, "first", "second")}, contents, 0},
		{"UnknownTheme", session{Args: []string{"a"}, Theme: "nosuch", Steps: []string{`\q`}},
			[][]string{screen(unedited, "Unknown theme (nosuch); using the default.")}, contents, 0},
		{"UnknownThemeWithoutHighlighting", session{Args: []string{"-H", "a"}, Theme: "nosuch", Steps: []string{`\q`}},
			[][]string{screen(unedited)}, contents, 0},
		{"StartUpFile", session{Args: []string{"-i", "init", "a"}, Steps: []string{`\q`}},
			[][]string{screen([]string{"first one", "two", endOfFile})}, "first " + contents, 0},
		{"StartUpFileThatFails", session{Args: []string{"-i", "fails", "a"}, Steps: []string{"x", `\q`}},
			[][]string{screen([]string{"first one", "two", endOfFile}), screen([]string{"first xone", "two", endOfFile})}, "first x" + contents, 1},
		{"BoundKey", session{Args: []string{"a"}, Steps: []string{stepDownArrow, "x", `\q`}},
			[][]string{screen(unedited), screen(unedited), screen([]string{"one", "xtwo", endOfFile})}, "one\nxtwo\n", 0},
		{"DefaultTabWidth", session{Args: []string{"-M"}, Steps: []string{"\tx", `\q`}},
			[][]string{screen([]string{endOfFile}), screen([]string{"        x", endOfFile})}, contents, 0},
		{"TabWidth", session{Args: []string{"-M", "-w", "3"}, Steps: []string{"\tx", `\q`}},
			[][]string{screen([]string{endOfFile}), screen([]string{"   x", endOfFile})}, contents, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := sessionDir(t, "init", "i/first /\n", "fails", "i/first /\nxa\n")
			tc.session.Screen = true

			result := runSession(t, dir, tc.session)

			assert.Equal(t, 0, result.Code, result.Stderr)
			assert.Equal(t, tc.screens, result.Screens)
			assert.True(t, result.MouseOn)
			assert.Equal(t, tc.beeps, result.Beeps)
			assert.Equal(t, tc.want, filesIn(t, dir)["a"])
		})
	}
}

func TestScreenBeforeTheFirstKey(t *testing.T) {
	dir := sessionDir(t, "init", "i/first /\n")

	result := runSession(t, dir, session{Args: []string{"-i", "init", "a"}, Screen: true, Steps: []string{`\q`}})

	assert.Equal(t, [][]string{
		screen([]string{endOfFile}, string(ludwig.MsgCopyrightAndLoadingFile)),
		screen([]string{"one", "two", endOfFile}),
		screen([]string{"first one", "two", endOfFile}),
	}, result.Opening)
}

func TestStartUpFramesSettings(t *testing.T) {
	result := runSession(t, sessionDir(t), session{Args: []string{"-M"}, Screen: true,
		Steps: []string{`\ep`, "\r", "\r", `\ed`, "OOPS\r", `\ep`, "\r", stepTerminate}})
	require.Len(t, result.Screens, 8)

	for _, tc := range []struct {
		frame   string
		display []string
		want    []string
	}{
		{"LUDWIG", result.Screens[2], []string{
			"   Screen height  (lines displayed)  H =        30",
			"   Screen width   (characters)       W =        60",
			"   Editing options                   O = (B,F,G,H,I,N,T,V)",
			"   Horizontal margins                M = (1,60)",
		}},
		{"OOPS", result.Screens[7], []string{
			"   Unused  memory available in frame   = 999999950",
			"   Maximum memory available in frame S =1000000000",
		}},
	} {
		t.Run(tc.frame, func(t *testing.T) {
			assert.Contains(t, tc.display[0], "Frame: "+tc.frame)
			assert.Subset(t, tc.display, tc.want)
			assert.NotContains(t, strings.Join(tc.display, "\n"), "To keep in", "nothing has been changed since start-up")
		})
	}
}

func TestEditorConfigIsFollowedOnlyOnAScreen(t *testing.T) {
	for _, tc := range []struct {
		name    string
		session session
		want    string
	}{
		{"Screen", session{Args: []string{"a"}, Screen: true, Steps: []string{"x", `\q`}}, "xone\r\ntwo\r\n"},
		{"Batch", session{Args: []string{"a"}, Stdin: "i/x/\n"}, "xone\ntwo\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := sessionDir(t, ".editorconfig", "root = true\n[*]\nend_of_line = crlf\n")

			result := runSession(t, dir, tc.session)

			assert.Equal(t, 0, result.Code, result.Stderr)
			assert.Equal(t, tc.want, filesIn(t, dir)["a"])
		})
	}
}

func TestEditorsOwnFramesCannotBeKilled(t *testing.T) {
	for _, name := range []string{"OOPS", "COMMAND", "HEAP"} {
		t.Run(name, func(t *testing.T) {
			result := runSession(t, sessionDir(t), session{Args: []string{"-M"}, Stdin: "ek/" + name + "/\n"})

			assert.Equal(t, string(ludwig.MsgCantKillFrame)+"\n\aCOMMAND FAILED\n", result.Stdout)
		})
	}
}

func TestDirectoryIsListed(t *testing.T) {
	dir := sessionDir(t)

	result := runSession(t, dir, session{Args: []string{"-P", "."}, Screen: true, Steps: []string{`\q`}})

	require.Len(t, result.Screens, 1)
	assert.Regexp(t, ` a$`, result.Screens[0][2])
	assert.False(t, result.MouseOn, "-P leaves the mouse to the terminal")
}

// TestSessionsCutShortBeforeAnEditIsFinished ends the session while a command
// that has changed the text waits to see whether the next key goes on with it.
func TestSessionsCutShortBeforeAnEditIsFinished(t *testing.T) {
	for _, tc := range []struct{ name, keys, want string }{
		{"Typing", "new ", "new " + contents},
		{"InsertCharacter", `\c`, " " + contents},
		{"DeleteCharacter", `\d`, "ne\ntwo\n"},
		{"Rubout", `\zr\o\zz`, " ne\ntwo\n"},
		{"ChangeCase", `\*u`, "One\ntwo\n"},
		{"Ditto", `\'`, "tone\ntwo\n"},
		{"Replace", "\\2ro\rX\ry", "Xne\ntwo\n"},
	} {
		for _, end := range []struct {
			name, step string
			code       int
		}{{"Panic", stepPanic, panicCode}, {"Terminated", stepTerminate, 1}} {
			t.Run(tc.name+end.name, func(t *testing.T) {
				dir := sessionDir(t)

				result := runSession(t, dir, session{Args: []string{"a"}, Screen: true, Steps: []string{tc.keys, end.step}})

				assert.Equal(t, end.code, result.Code, result.Stderr)
				assert.Equal(t, editsKeptIn, result.Stdout)
				assert.Equal(t, map[string]string{"a": contents, "a-lw": tc.want}, filesIn(t, dir))
			})
		}
	}
}

// TestSessionsCutShort checks that a session which cannot go on leaves the file
// alone, and keeps the edits beside it.
func TestSessionsCutShort(t *testing.T) {
	for _, tc := range []struct {
		name  string
		args  []string
		steps []string
		code  int
		out   string
		kept  bool
	}{
		{"Terminated", []string{"a"}, []string{"new ", stepTerminate}, 1, editsKeptIn, true},
		{"TerminatedUnedited", []string{"a"}, []string{stepTerminate}, 1, noneToKeep, false},
		{"TerminatedInTheStartUpFile", []string{"-i", "asks", "a"}, []string{stepTerminate}, 1, editsKeptIn, true},
		{"TerminalLost", []string{"a"}, []string{"new ", stepHangUp}, 1, "", true},
		{"PanicUnedited", []string{"a"}, []string{stepPanic}, panicCode, noneToKeep, false},
		{"Panic", []string{"a"}, []string{"new ", `\a`, stepPanic}, panicCode, editsKeptIn, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.steps[len(tc.steps)-1] == stepHangUp && signal.Ignored(syscall.SIGHUP) {
				t.Skip("the tests were started ignoring SIGHUP")
			}
			const asks = "i/new /\ni&Text:&\n"
			dir := sessionDir(t, "asks", asks)

			result := runSession(t, dir, session{Args: tc.args, Screen: true, Steps: tc.steps})

			assert.Equal(t, tc.code, result.Code, result.Stderr)
			assert.Equal(t, tc.out, result.Stdout)
			if tc.code == panicCode {
				assert.Contains(t, result.Stderr, "panicked again: a test panic")
			}
			assert.Positive(t, result.Closed, "the terminal is given back")
			want := map[string]string{"a": contents, "asks": asks}
			if tc.kept {
				want["a-lw"] = "new " + contents
			}
			assert.Equal(t, want, filesIn(t, dir))
		})
	}
}

func TestKeyLog(t *testing.T) {
	t.Run("Written", func(t *testing.T) {
		dir := sessionDir(t)
		log := filepath.Join(t.TempDir(), "keys")

		result := runSession(t, dir, session{Args: []string{"a"}, Env: []string{keyLogEnv + "=" + log}, Screen: true, Steps: []string{`\q`}})

		assert.Equal(t, 0, result.Code, result.Stderr)
		data, err := os.ReadFile(log)
		require.NoError(t, err)
		assert.Regexp(t, `(?s)^\S+Z wait\n\S+Z key 92\n.*\S+Z key 113\n$`, string(data))
	})

	t.Run("CannotBeWritten", func(t *testing.T) {
		dir := sessionDir(t)

		result := runSession(t, dir, session{Args: []string{"a"}, Env: []string{keyLogEnv + "=nosuch/keys"}})

		assert.Equal(t, 1, result.Code)
		assert.Contains(t, result.Stderr, keyLogEnv+": open nosuch/keys")
		assert.Empty(t, result.Stdout)
	})
}
