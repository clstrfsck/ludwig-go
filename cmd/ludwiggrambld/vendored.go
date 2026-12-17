package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	textmate "github.com/eugenioenko/textmate-go"
	"github.com/eugenioenko/textmate-go/grammars"
)

// vendoredGrammar is a TextMate grammar kept in the repository, as
// tools/vendor_grammars.py fetched it.
type vendoredGrammar struct {
	// name is the file's name without ".json", which names the grammar's
	// language if no file type uses the grammar.
	name string
	raw  *textmate.RawGrammar
	// compact is the grammar's JSON without spaces.
	compact []byte
}

// vendoredGrammars are the grammars kept in the repository, by scope.
type vendoredGrammars map[string]*vendoredGrammar

// readVendoredGrammars reads the grammars in dir. Each must have a scope
// that no other grammar, here or in textmate-go's grammars package, has,
// and must say in its "information_for_contributors" where it came from
// and under what licence.
func readVendoredGrammars(dir string) (vendoredGrammars, []string) {
	names, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil || len(names) == 0 {
		return nil, []string{fmt.Sprintf("%s: no grammars", dir)}
	}
	vendored := vendoredGrammars{}
	var problems []string
	for _, name := range names {
		g, err := readVendoredGrammar(name)
		switch {
		case err != nil:
			problems = append(problems, fmt.Sprintf("%s: %v", name, err))
		case grammars.Has(g.raw.ScopeName):
			problems = append(problems, fmt.Sprintf("%s: textmate-go already has the grammar %s", name, g.raw.ScopeName))
		case vendored[g.raw.ScopeName] != nil:
			problems = append(problems, fmt.Sprintf("%s: %s.json has the same scope, %s", name,
				vendored[g.raw.ScopeName].name, g.raw.ScopeName))
		default:
			vendored[g.raw.ScopeName] = g
		}
	}
	return vendored, problems
}

func readVendoredGrammar(name string) (*vendoredGrammar, error) {
	data, err := os.ReadFile(name)
	if err != nil {
		return nil, err
	}
	if err := checkNotes(data); err != nil {
		return nil, err
	}
	raw, err := textmate.ParseRawGrammar(data)
	if err != nil {
		return nil, err
	}
	if raw.ScopeName == "" {
		return nil, fmt.Errorf("no scopeName")
	}
	var compact bytes.Buffer
	if err := json.Compact(&compact, data); err != nil {
		return nil, err
	}
	return &vendoredGrammar{
		name:    strings.TrimSuffix(filepath.Base(name), ".json"),
		raw:     raw,
		compact: compact.Bytes(),
	}, nil
}

// checkNotes fails unless the JSON of a vendored file says in its
// "information_for_contributors" where it came from and under what licence.
func checkNotes(data []byte) error {
	var notes struct {
		Info []string `json:"information_for_contributors"`
	}
	if err := json.Unmarshal(data, &notes); err != nil {
		return err
	}
	for _, field := range []string{"Source: ", "Licence: "} {
		if !slices.ContainsFunc(notes.Info, func(line string) bool { return strings.HasPrefix(line, field) }) {
			return fmt.Errorf("information_for_contributors has no %q line", field)
		}
	}
	return nil
}

func (v vendoredGrammars) has(scope string) bool {
	return v[scope] != nil || grammars.Has(scope)
}

// load returns the grammar whose scope is given, vendored or from
// textmate-go's grammars package.
func (v vendoredGrammars) load(scope string) (*textmate.RawGrammar, error) {
	if g := v[scope]; g != nil {
		return g.raw, nil
	}
	raw, err := grammars.Load(scope)
	if err == nil && raw == nil {
		err = fmt.Errorf("no grammar %s", scope)
	}
	return raw, err
}
