// Package files is Ludwig's file and operating-system layer: opening,
// reading, writing and closing files, making backups, parsing the command
// line, reading the help index, and running a shell or suspending.
//
// A [File] is one open input or output file. [Parse] reads the command line
// and the file arguments to commands, [Read] and [Write] move one line at a
// time, and [Close] closes a file, optionally deleting it. Lines read ahead
// but not yet taken into a frame wait in [File.Pending]. [Command] runs a
// subprocess and returns its output as lines.
//
// The package does not show anything itself. It reports through hooks the
// editor sets at start-up: [ShowMessage] for messages about file activity,
// [TabWidth] for the tab width used when entabbing and detabbing, and
// [Stdin] for standard input, shared with the editor's own prompting. Each
// has a default that does nothing harmful, so the package works in tests
// without the editor.
//
// It depends only on [ludwig-go/internal/text]. Attaching files to frames,
// and the file commands themselves, live in the editor.
package files
