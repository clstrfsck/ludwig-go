// Package ludwig is the editor itself: the commands, the command compiler
// and interpreter, the dispatcher and the screen handler.
//
// It sits above [ludwig-go/internal/text], [ludwig-go/internal/pattern],
// [ludwig-go/internal/terminal] and [ludwig-go/internal/files], and holds
// what Phase 5 of MIGRATION.md has not split out yet.
//
// A [Frame] is a window onto text: it embeds a [text.Frame] for the text
// and adds what the commands need, such as its files, its compiled search
// patterns and its screen height. Frames and spans are named positions in
// the one list [Spans]. [Editor] owns the session's state, reached as
// ed.Cmd, ed.Oops, ed.Heap, ed.Files and ed.Compiler.
//
// Running a command goes through [Editor.Execute], which looks the command
// up in a table of handlers and calls one. A command can run others:
// [CodeCompile] compiles a span into instructions and [CodeInterpret] runs
// them, calling back into Execute. [CmdTable] holds what each command
// accepts and which key is bound to it.
//
// [ScreenState], as the package-level Screen, decides what to draw and
// calls internal/terminal to draw it. It also implements [text.Display], so
// the text operations report their edits to it without knowing about it.
// Messages go through [ShowMessage] and [ShowMessageText], which start-up
// points at the screen, so the commands do not name it. New frames start
// from [Defaults].
package ludwig
