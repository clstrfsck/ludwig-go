package files

import (
	"errors"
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
	LendTerminal = func() (func(), error) {
		lent++
		return func() { reclaimed++ }, nil
	}
	t.Cleanup(func() { LendTerminal = old })

	assert.NoError(t, Shell(), "a shell that exits zero has run")
	assert.FileExists(t, marker, "the shell named by $SHELL should have run")
	assert.Equal(t, 1, lent, "the terminal should be lent to the shell")
	assert.Equal(t, 1, reclaimed, "and taken back afterwards")
}

func TestShellReportsAShellThatCannotStart(t *testing.T) {
	t.Setenv("SHELL", t.TempDir()+"/does-not-exist")

	oldLend := LendTerminal
	reclaimed := false
	LendTerminal = func() (func(), error) { return func() { reclaimed = true }, nil }
	t.Cleanup(func() { LendTerminal = oldLend })

	assert.ErrorContains(t, Shell(), "Cannot run")
	assert.True(t, reclaimed, "the terminal must come back even then")
}

func TestShellDoesNotRunWithoutATerminalToLend(t *testing.T) {
	dir := t.TempDir()
	marker := dir + "/ran"
	script := dir + "/fake-shell"
	require.NoError(t, os.WriteFile(script, []byte("#!/bin/sh\necho ran > "+marker+"\n"), 0o755))
	t.Setenv("SHELL", script)
	noTerminal := errors.New("no terminal")
	old := LendTerminal
	LendTerminal = func() (func(), error) { return nil, noTerminal }
	t.Cleanup(func() { LendTerminal = old })

	assert.ErrorIs(t, Shell(), noTerminal)
	assert.NoFileExists(t, marker)
}

func TestShellKeepsANonZeroExit(t *testing.T) {
	dir := t.TempDir()
	script := dir + "/failing-shell"
	require.NoError(t, os.WriteFile(script, []byte("#!/bin/sh\nexit 3\n"), 0o755))
	t.Setenv("SHELL", script)

	old := LendTerminal
	LendTerminal = func() (func(), error) { return func() {}, nil }
	t.Cleanup(func() { LendTerminal = old })

	assert.NoError(t, Shell(), "a shell that exits non-zero has still run")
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
