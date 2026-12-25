// Package text holds Ludwig's text storage and the operations on it.
//
// It is the base of the editor: every other package passes its types
// around, and it imports none of them.
//
// A [Frame]'s [Line]s are linked in order, and held, private to this
// package, in a B-tree whose bottom nodes hold up to [MaxGroupLines] lines
// each and whose nodes count the lines under them, so a line's number, and
// the line with a number, are found in time that grows with the tree's
// depth rather than with the frame's length. Walk the lines with [Line.Next] and
// [Line.Prev], or with the [Frame.Lines], [LinesFrom] and [LinesBetween]
// iterators; [Line.Number] and [Frame.LineFromNumber] go between a line and
// its number. A [LineChain] is a run of lines belonging to no frame, such as
// lines read ahead from a file. The last line of a frame is its end-of-page
// sentinel, which [Frame.CreateEOP] gives a new frame.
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
