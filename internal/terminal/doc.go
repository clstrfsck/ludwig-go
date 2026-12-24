// Package terminal is Ludwig's low-level screen and keyboard: drawing
// characters, moving the cursor, inserting and deleting lines and
// characters, and reading keys.
//
// The operations are package functions ([DisplayStr], [GetKey] and the
// rest) that drive whichever [Terminal] is installed. The real one draws
// with tcell; [Use] installs another, which is how the tests run the screen
// against an in-memory fake. [Init] opens the terminal and records its name
// and size in [TerminalInfo].
//
// This package knows nothing of frames or lines. Deciding what to draw is
// the screen handler's job, in the editor; this package only does the
// drawing it is asked to.
package terminal
