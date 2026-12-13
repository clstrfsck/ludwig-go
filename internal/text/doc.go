// Package text holds Ludwig's text storage and the operations on it.
//
// It is the base of the editor: every other package passes its types
// around. Of the editor's own packages it imports only
// [ludwig-go/internal/highlight], because a [Line] caches that package's
// per-line highlighting state.
//
// A frame's text is a skip list. A [Frame] holds a chain of [Group]s, each
// holding up to [MaxGroupLines] [Line]s, so a line can be found by number
// without walking every line before it. The links are private; walk them
// with [Line.Next] and [Line.Prev], or with the [Frame.Lines],
// [LinesFrom], [LinesBetween] and [Frame.Groups] iterators. A [LineChain]
// is a run of lines belonging to no frame, such as lines read ahead from a
// file. The last line of a frame is its end-of-page sentinel.
//
// A [Mark] is a remembered position that the text operations keep up to
// date as text moves around it, which is why insert, delete and move live
// here rather than with the commands.
//
// [Str] is a string of characters indexed from 1, as Ludwig's columns are;
// a column is one character, whatever its encoding. Its Len is the buffer
// it has allocated, not the text in it; a line's text length is
// [Line.Used].
//
// The package draws nothing. [Insert], [Remove] and the rest report what
// changed through a [Display], which the screen handler installs with
// [SetDisplay]; until then the reports go nowhere, which is what the tests
// and the batch modes want. [Interrupted] likewise reports whether the user
// has interrupted a long operation.
package text
