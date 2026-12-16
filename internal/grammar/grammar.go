// Package grammar holds what cmd/ludwiggrambld builds from micro's syntax
// files: the TextMate grammars converted from them, and the table that
// detects each language. The build-grammars task writes them to data,
// which is not kept in git.
package grammar

import (
	"bytes"
	"compress/gzip"
	"embed"
	"encoding/json"
	"io"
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
	// Grammar is the scope of the grammar converted from the language's
	// syntax file, or empty if it has none.
	Grammar string `json:"grammar,omitempty"`
}

// Table lists the languages that can be detected.
type Table struct {
	// Default is for a file of no known language.
	Default Language `json:"default"`
	// Languages are in the order of their syntax files' names.
	Languages []Language `json:"languages"`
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

// Converted returns the JSON of the converted grammar whose scope is given,
// or an error if there is none.
func Converted(scope string) ([]byte, error) {
	compressed, err := data.ReadFile("data/" + scope + ".json.gz")
	if err != nil {
		return nil, err
	}
	r, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return nil, err
	}
	return io.ReadAll(r)
}
