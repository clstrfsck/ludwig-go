// Package syntax holds micro's syntax files, from which the grammars of
// languages with no TextMate grammar are converted.
package syntax

import "embed"

// Files holds the syntax files, one for each file type, for micro's
// highlighter.
//
//go:embed *.yaml
var Files embed.FS
