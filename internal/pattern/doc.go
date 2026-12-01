// Package pattern compiles and matches Ludwig's search patterns, used by
// the EQS, GET and REPLACE commands.
//
// Matching runs in three steps. [Parse] reads a pattern's text into an NFA
// ([NFATable], located by the returned [NFA]); [Convert] turns that into a
// DFA ([Table]), sized to the states the pattern needs; and [Recognize]
// runs the DFA over one line, returning where it matched as a [Match].
// [NewTable] allocates or reuses a table and [Release] frees one.
//
// The package depends only on [ludwig-go/internal/text]. It is given what
// it needs from the editor rather than reaching for it: [Recognize] takes a
// [Line], which is a line's text and the columns of its positional marks,
// not a frame; [Parse] takes a [Dereference] callback to expand $span$ and
// &prompt& references; and [Convert] takes an interrupted callback, because
// converting a complex pattern can take a while.
package pattern
