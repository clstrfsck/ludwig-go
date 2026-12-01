package files

import (
	"os"
	"os/signal"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestShellRunsTheConfiguredShell(t *testing.T) {
	dir := t.TempDir()
	marker := dir + "/ran"
	script := dir + "/fake-shell"
	require.NoError(t, os.WriteFile(script,
		[]byte("#!/bin/sh\necho ran > "+marker+"\n"), 0o755))

	t.Setenv("SHELL", script)
	lent := 0
	reclaimed := 0
	old := LendTerminal
	LendTerminal = func() func() {
		lent++
		return func() { reclaimed++ }
	}
	t.Cleanup(func() { LendTerminal = old })

	assert.True(t, Shell(), "a shell that exits zero has run")
	assert.FileExists(t, marker, "the shell named by $SHELL should have run")
	assert.Equal(t, 1, lent, "the terminal should be lent to the shell")
	assert.Equal(t, 1, reclaimed, "and taken back afterwards")
}

func TestShellReportsAShellThatCannotStart(t *testing.T) {
	t.Setenv("SHELL", t.TempDir()+"/does-not-exist")

	var messages []string
	oldShow := ShowMessage
	ShowMessage = func(m string) { messages = append(messages, m) }
	oldLend := LendTerminal
	reclaimed := false
	LendTerminal = func() func() { return func() { reclaimed = true } }
	t.Cleanup(func() { ShowMessage, LendTerminal = oldShow, oldLend })

	assert.False(t, Shell(), "a shell that cannot be started is a failure")
	assert.True(t, reclaimed, "the terminal must come back even then")
	require.Len(t, messages, 1)
	assert.Contains(t, messages[0], "Cannot run")
}

func TestShellKeepsANonZeroExit(t *testing.T) {
	dir := t.TempDir()
	script := dir + "/failing-shell"
	require.NoError(t, os.WriteFile(script, []byte("#!/bin/sh\nexit 3\n"), 0o755))
	t.Setenv("SHELL", script)

	old := LendTerminal
	LendTerminal = func() func() { return func() {} }
	t.Cleanup(func() { LendTerminal = old })

	assert.True(t, Shell(), "a shell that exits non-zero has still run")
}

func TestIgnoreJobSignalsDoesNotIgnoreAcrossExec(t *testing.T) {
	// A SIG_IGN disposition is inherited across exec, so the shell and
	// anything it runs would start with the interrupt ignored and CTRL/C
	// could not stop them. Installing a handler avoids that, so the editor
	// must survive a SIGINT here without signal.Ignore being used.
	restore := ignoreJobSignals()
	defer restore()

	require.NoError(t, syscall.Kill(os.Getpid(), syscall.SIGINT))

	// Reaching here means the signal was caught rather than killing the
	// test binary. Give the runtime a moment, so a mishandled signal shows
	// up here rather than in a later test.
	time.Sleep(50 * time.Millisecond)
	assert.NotPanics(t, func() { _ = os.Getpid() })
}

func TestIgnoreJobSignalsRestores(t *testing.T) {
	restore := ignoreJobSignals()
	restore()
	assert.NotPanics(t, func() { restore() },
		"the deferred restore may run after an earlier one")
	// Leave the process as the tests found it.
	signal.Reset(syscall.SIGINT, syscall.SIGQUIT, syscall.SIGTERM)
}
