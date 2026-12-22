// Package grammar holds what cmd/ludwiggrambld builds from micro's syntax
// files and the grammars vendored into the repository: the TextMate
// grammars, converted or vendored, and the table that detects each language
// and names the grammar that highlights it. The build-grammars task writes
// them to data, which is not kept in git.
package grammar

import (
	"bytes"
	"compress/gzip"
	"embed"
	"encoding/json"
	"io"
	"io/fs"
	"sync"
)

//go:embed data/*.json.gz data/languages.json
var data embed.FS

// Language is how to detect a file of a language, by regular expressions
// in Go's syntax, and how to highlight it.
type Language struct {
	// FileType is the language's name, as -L takes it.
	FileType string `json:"fileType"`
	// Filename matches the names of files in the language.
	Filename string `json:"filename,omitempty"`
	// Header matches the first line of a file in the language.
	Header string `json:"header,omitempty"`
	// Signature matches lines that tell the language apart from others
	// whose file names are the same.
	Signature string `json:"signature,omitempty"`
	// Grammar is the scope of the grammar that highlights the language, or
	// empty if it has none.
	Grammar string `json:"grammar,omitempty"`
	// Converted reports whether Grammar was converted from the language's
	// syntax file, naming micro's groups by the scopes microgroups gives
	// them.
	Converted bool `json:"converted,omitempty"`
	// FirstLine is the grammar's firstLineMatch, in Oniguruma's syntax,
	// which matches the first line of a file in the language.
	FirstLine string `json:"firstLine,omitempty"`
}

// Table lists the languages that can be detected.
type Table struct {
	// Default is for a file of no known language.
	Default Language `json:"default"`
	// Languages are in the order of their syntax files' names.
	Languages []Language `json:"languages"`
	// TextMateOnly are the languages of the real grammars that no syntax
	// file's language uses. Few have rules for detecting them by Filename,
	// Header or Signature.
	TextMateOnly []Language `json:"textMateOnly"`
}

// Languages returns the table of languages.
var Languages = sync.OnceValues(func() (*Table, error) {
	raw, err := data.ReadFile("data/languages.json")
	if err != nil {
		return nil, err
	}
	var table Table
	if err := json.Unmarshal(raw, &table); err != nil {
		return nil, err
	}
	return &table, nil
})

func grammarPath(scope string) string {
	return "data/" + scope + ".json.gz"
}

// Has reports whether Load has the grammar whose scope is given.
func Has(scope string) bool {
	_, err := fs.Stat(data, grammarPath(scope))
	return err == nil
}

// Load returns the JSON of the converted or vendored grammar whose scope
// is given, or an error if there is none. The other grammars languages use
// are in textmate-go's grammars package.
func Load(scope string) ([]byte, error) {
	compressed, err := data.ReadFile(grammarPath(scope))
	if err != nil {
		return nil, err
	}
	r, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return nil, err
	}
	defer r.Close()
	return io.ReadAll(r)
}
