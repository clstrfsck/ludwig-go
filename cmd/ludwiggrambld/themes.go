package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// themeEditorColors are the only "colors" of a theme that the editor reads.
var themeEditorColors = []string{
	"editor.foreground", "editor.background",
	"editorLineNumber.foreground", "editorGutter.background",
	"editorCursor.foreground",
}

// shippedTheme is what the editor keeps of a theme: its notes, its name and
// type, its editor colours and its rules. The rules are kept as they are, in
// their order.
type shippedTheme struct {
	Info        json.RawMessage            `json:"information_for_contributors"`
	Name        json.RawMessage            `json:"name,omitempty"`
	Type        json.RawMessage            `json:"type,omitempty"`
	Colors      map[string]json.RawMessage `json:"colors,omitempty"`
	TokenColors json.RawMessage            `json:"tokenColors"`
}

// buildThemes reads the themes in dir and returns each one trimmed to what
// the editor reads and gzipped, by output name, or the problems that stop
// it. Each theme must give its source and licence, and be self-contained:
// its rules a list, and no base theme included.
func buildThemes(dir string) (map[string][]byte, []string) {
	names, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil || len(names) == 0 {
		return nil, []string{fmt.Sprintf("%s: no themes", dir)}
	}
	outputs := map[string][]byte{}
	var problems []string
	for _, name := range names {
		data, err := readTheme(name)
		if err == nil {
			data, err = gzipBytes(data)
		}
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s: %v", name, err))
			continue
		}
		outputs[strings.TrimSuffix(filepath.Base(name), ".json")+".json.gz"] = data
	}
	return outputs, problems
}

// readTheme returns the compact JSON of the theme in the file name, trimmed
// to what the editor reads.
func readTheme(name string) ([]byte, error) {
	data, err := os.ReadFile(name)
	if err != nil {
		return nil, err
	}
	if err := checkNotes(data); err != nil {
		return nil, err
	}
	var full struct {
		shippedTheme
		Include json.RawMessage `json:"include"`
	}
	if err := json.Unmarshal(data, &full); err != nil {
		return nil, err
	}
	if full.Include != nil {
		return nil, fmt.Errorf("includes another theme")
	}
	if trimmed := bytes.TrimSpace(full.TokenColors); len(trimmed) == 0 || trimmed[0] != '[' {
		return nil, fmt.Errorf("tokenColors is not a list of rules")
	}
	theme := full.shippedTheme
	theme.Colors = map[string]json.RawMessage{}
	for _, key := range themeEditorColors {
		if c, ok := full.Colors[key]; ok {
			theme.Colors[key] = c
		}
	}
	return json.Marshal(theme)
}
