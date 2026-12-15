package main

import (
	"fmt"
	"io"
	"os"
	"time"

	"ludwig-go/internal/terminal"
)

// keyLogEnv names a file to which the editor appends a line each time it
// waits for a key and each time it reads one, so that the interactive tests
// can tell when it has finished what it was given.
const keyLogEnv = "LUDWIG_KEY_LOG"

// keyLogTime has a fixed width, with microseconds, so the lines line up and
// Python's datetime.fromisoformat reads it.
const keyLogTime = "2006-01-02T15:04:05.000000Z07:00"

func startKeyLog(path string) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o644)
	if err != nil {
		return fmt.Errorf("%s: %w", keyLogEnv, err)
	}
	terminal.SetKeyHooks(keyLogHooks(f, time.Now))
	return nil
}

// keyLogHooks writes each line with a single Write, so that a reader never
// sees two lines interleaved.
func keyLogHooks(w io.Writer, now func() time.Time) terminal.KeyHooks {
	log := func(event string) {
		fmt.Fprintf(w, "%s %s\n", now().UTC().Format(keyLogTime), event)
	}
	return terminal.KeyHooks{
		BeforeWait: func() { log("wait") },
		AfterRead:  func(key int) { log(fmt.Sprintf("key %d", key)) },
	}
}
