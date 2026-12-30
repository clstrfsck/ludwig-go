package files

import (
	"errors"
	"os"
	"os/exec"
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
	marker := dir + "/ran"
	script := dir + "/failing-shell"
	require.NoError(t, os.WriteFile(script, []byte("#!/bin/sh\necho ran > "+marker+"\nexit 3\n"), 0o755))
	t.Setenv("SHELL", script)

	old := LendTerminal
	LendTerminal = func() (func(), error) { return func() {}, nil }
	t.Cleanup(func() { LendTerminal = old })

	assert.NoError(t, Shell(), "a shell that exits non-zero has still run")
	assert.FileExists(t, marker)
}

// A signal that is ignored stays ignored across exec, so CTRL/C could not stop
// the shell or anything it runs. A handler does not have that effect.
func TestIgnoreJobSignalsDoesNotIgnoreAcrossExec(t *testing.T) {
	restore := ignoreJobSignals()
	defer restore()

	require.NoError(t, syscall.Kill(os.Getpid(), syscall.SIGINT), "this process survives it")
	// A signal that is not caught ends the process a moment later.
	time.Sleep(50 * time.Millisecond)

	err := exec.Command("/bin/sh", "-c", "kill -INT $$; exit 0").Run()
	assert.Equal(t, syscall.SIGINT, endedBy(err), "but a command it runs does not: %v", err)
}

// TestIgnoreJobSignalsRestores runs itself in a process of its own, which should
// be ended by a signal once the handler is gone. It uses SIGTERM, as a process
// run in the background can start with SIGINT ignored.
func TestIgnoreJobSignalsRestores(t *testing.T) {
	const inChild = "LUDWIG_TEST_RESTORED_SIGNALS"
	if os.Getenv(inChild) != "" {
		restore := ignoreJobSignals()
		restore()
		restore() // The deferred restore may run after an earlier one.
		_ = syscall.Kill(os.Getpid(), syscall.SIGTERM)
		time.Sleep(5 * time.Second)
		return
	}
	child := exec.Command(os.Args[0], "-test.run=^TestIgnoreJobSignalsRestores$")
	child.Env = append(os.Environ(), inChild+"=1")

	err := child.Run()

	assert.Equal(t, syscall.SIGTERM, endedBy(err), "the signal ends the process again: %v", err)
}

// endedBy returns the signal that ended the process that gave err, or -1 if it
// was not ended by one.
func endedBy(err error) syscall.Signal {
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		if status, ok := exit.Sys().(syscall.WaitStatus); ok && status.Signaled() {
			return status.Signal()
		}
	}
	return -1
}
