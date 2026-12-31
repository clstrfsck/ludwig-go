package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/gdamore/tcell/v3"
	"github.com/stretchr/testify/require"

	"ludwig-go/internal/files"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// sessionEnv holds the session for a test process to run in place of its tests,
// as a session ends by exiting, and recordEnv the file for its sessionRecord.
const (
	sessionEnv = "LUDWIG_TEST_SESSION"
	recordEnv  = "LUDWIG_TEST_RECORD"
)

const screenWidth, screenHeight = 60, 30

// panicCode is what a session ended by a panic exits with.
const panicCode = 3

// Steps of a session other than text to type.
const (
	stepPanic     = "<panic>"
	stepTerminate = "<terminate>"
	stepHangUp    = "<hangup>"
	stepDownArrow = "<down>"
)

// session is a session of the editor to run. Without a Screen it is in batch
// mode, with Stdin as its commands.
type session struct {
	Args  []string
	Stdin string   `json:"-"`
	Env   []string `json:"-"`

	Screen bool
	// Steps are taken one each time the editor waits for a key.
	Steps []string
	// OpenError, if not empty, is why the screen cannot be opened.
	OpenError string

	Theme   string
	Notices []string
}

// sessionResult is what a session did.
type sessionResult struct {
	Code           int
	Stdout, Stderr string
	sessionRecord
}

// sessionRecord is what the process running a session notes for the test.
type sessionRecord struct {
	// Opening are the rows shown each time the screen was brought up to date
	// before the first wait for a key.
	Opening [][]string
	// Screens are the rows shown at each wait for a key.
	Screens [][]string
	MouseOn bool
	Beeps   int
	Closed  int
}

func TestMain(m *testing.M) {
	if encoded := os.Getenv(sessionEnv); encoded != "" {
		var s session
		if err := json.Unmarshal([]byte(encoded), &s); err != nil {
			panic(err)
		}
		s.run()
	}
	os.Exit(m.Run())
}

func (s *session) run() {
	if s.Screen {
		terminal.Use(newScriptedTerminal(s))
	}
	program := Program{Name: "ludwig-test", Theme: s.Theme, Options: []files.ProgramOption{
		{Letter: 'Q', Usage: "word", Description: "a test option", Set: func(value string) error {
			if value == "list" {
				fmt.Println("Q's list")
				return text.ErrQuiet
			}
			return errors.New("Q was " + value)
		}},
	}}
	if s.Notices != nil {
		program.Notices = func() (notices []error) {
			for _, notice := range s.Notices {
				notices = append(notices, errors.New(notice))
			}
			return notices
		}
	}
	// A process that a panic ends does not record its coverage.
	defer func() {
		if r := recover(); r != nil {
			fmt.Fprintln(os.Stderr, "panicked again:", r)
			os.Exit(panicCode)
		}
	}()
	Run(append([]string{"ludwig-test"}, s.Args...), program)
}

// runSession runs s in a process of its own, in dir and with no configuration.
func runSession(t *testing.T, dir string, s session) sessionResult {
	t.Helper()
	encoded, err := json.Marshal(s)
	require.NoError(t, err)
	home := t.TempDir()
	record := filepath.Join(home, "record")

	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0])
	cmd.Dir = dir
	for _, setting := range os.Environ() {
		if !strings.HasPrefix(setting, "LUD") {
			cmd.Env = append(cmd.Env, setting)
		}
	}
	cmd.Env = append(cmd.Env, "HOME="+home, "XDG_CONFIG_HOME="+home, sessionEnv+"="+string(encoded), recordEnv+"="+record,
		"GORACE=atexit_sleep_ms=0") // The race detector would have each session take a second to exit.
	cmd.Env = append(cmd.Env, s.Env...)
	cmd.Stdin = strings.NewReader(s.Stdin)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr

	if err := cmd.Run(); err != nil {
		var exit *exec.ExitError
		require.ErrorAs(t, err, &exit)
	}
	result := sessionResult{Code: cmd.ProcessState.ExitCode(), Stdout: stdout.String(), Stderr: stderr.String()}
	if noted, err := os.ReadFile(record); err == nil {
		require.NoError(t, json.Unmarshal(noted, &result.sessionRecord))
	}
	return result
}

// scriptedTerminal is a window's terminal, with no window, that takes the steps
// of a session.
type scriptedTerminal struct {
	*terminal.GridTerminal
	session *session
	steps   []string
	sessionRecord
}

func newScriptedTerminal(s *session) *scriptedTerminal {
	t := &scriptedTerminal{session: s, steps: s.Steps}
	t.GridTerminal = terminal.NewGridTerminal(scriptedWindow{t}, screenWidth, screenHeight)
	return t
}

func (t *scriptedTerminal) ReadKey() int {
	if !t.KeyPending() {
		t.Screens = append(t.Screens, t.rows())
		t.save()
		if len(t.steps) == 0 {
			panic("the session has no more steps")
		}
		step := t.steps[0]
		t.steps = t.steps[1:]
		switch step {
		case stepPanic:
			panic("a test panic")
		case stepTerminate:
			t.HangUp()
		case stepHangUp:
			_ = syscall.Kill(os.Getpid(), syscall.SIGHUP)
		case stepDownArrow:
			t.PressKey(tcell.KeyDown, 0, tcell.ModNone)
		default:
			for _, char := range step {
				t.PressKey(tcell.KeyRune, char, tcell.ModNone)
			}
		}
	}
	return t.GridTerminal.ReadKey()
}

func (t *scriptedTerminal) SetMouse(on bool) {
	t.MouseOn = on
	t.GridTerminal.SetMouse(on)
}

func (t *scriptedTerminal) rows() []string {
	var rows []string
	for _, cells := range t.View().Cells {
		var row strings.Builder
		for _, cell := range cells {
			row.WriteString(cell.Text)
		}
		rows = append(rows, strings.TrimRight(row.String(), " "))
	}
	return rows
}

func (t *scriptedTerminal) save() {
	noted, err := json.Marshal(t.sessionRecord)
	if err == nil {
		err = os.WriteFile(os.Getenv(recordEnv), noted, 0o600)
	}
	if err != nil {
		panic(err)
	}
}

// scriptedWindow is what the terminal takes for its window.
type scriptedWindow struct{ t *scriptedTerminal }

func (w scriptedWindow) Open() error {
	if w.t.session.OpenError != "" {
		return errors.New(w.t.session.OpenError)
	}
	return nil
}

func (w scriptedWindow) Beep() { w.t.Beeps++ }

func (w scriptedWindow) Close() {
	w.t.Closed++
	w.t.save()
}

func (w scriptedWindow) Redraw() {
	if len(w.t.Screens) == 0 {
		w.t.Opening = append(w.t.Opening, w.t.rows())
	}
}

func (w scriptedWindow) SetDocument(string, bool)  {}
func (w scriptedWindow) SetClipboard(string)       {}
func (w scriptedWindow) Clipboard() (string, bool) { return "", false }
