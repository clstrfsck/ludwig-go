package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRepositoryThemesBuild(t *testing.T) {
	outputs, problems := buildThemes("../../themes")
	require.Empty(t, problems)
	assert.Contains(t, outputs, "catppuccin-mocha.json.gz")
	assert.NotContains(t, outputs, "aurora-x.json.gz", "GPL-3.0")
}

func TestThemesAreTrimmedToWhatTheEditorReads(t *testing.T) {
	dir := t.TempDir()
	theme := `{
		"information_for_contributors": ["Source: x", "Licence: MIT"],
		"name": "X", "type": "dark", "displayName": "X Theme",
		"colors": {"editor.foreground": "#ffffff", "editor.background": "#000000", "statusBar.background": "#ff0000",
			"editorLineNumber.foreground": "#808080", "editorGutter.background": "#101010"},
		"semanticTokenColors": {"variable": "#00ff00"},
		"tokenColors": [{"scope": "string", "settings": {"foreground": "#00ff00"}}, {"scope": "comment", "settings": {}}]
	}`
	require.NoError(t, os.WriteFile(filepath.Join(dir, "x.json"), []byte(theme), 0o644))
	outputs, problems := buildThemes(dir)
	require.Empty(t, problems)

	r, err := gzip.NewReader(bytes.NewReader(outputs["x.json.gz"]))
	require.NoError(t, err)
	data, err := io.ReadAll(r)
	require.NoError(t, err)
	var got map[string]any
	require.NoError(t, json.Unmarshal(data, &got))
	assert.ElementsMatch(t, []string{"information_for_contributors", "name", "type", "colors", "tokenColors"},
		slices.Collect(maps.Keys(got)))
	assert.Equal(t, map[string]any{
		"editor.foreground": "#ffffff", "editor.background": "#000000",
		"editorLineNumber.foreground": "#808080", "editorGutter.background": "#101010",
	}, got["colors"])
	rules := got["tokenColors"].([]any)
	require.Len(t, rules, 2)
	assert.Equal(t, "string", rules[0].(map[string]any)["scope"])
}

func TestThemesMustGiveTheirSourceAndLicenceAndStandAlone(t *testing.T) {
	dir := t.TempDir()
	const info = `"information_for_contributors": ["Source: x", "Licence: MIT"], `
	for name, theme := range map[string]string{
		"no-notes.json":   `{"tokenColors": []}`,
		"includes.json":   `{` + info + `"include": "./base.json", "tokenColors": []}`,
		"separate.json":   `{` + info + `"tokenColors": "./x.tmTheme"}`,
		"no-rules.json":   `{` + info + `"name": "x"}`,
		"good.json":       `{` + info + `"tokenColors": []}`,
		"not-json.json":   `{`,
		"rules-null.json": `{` + info + `"tokenColors": null}`,
	} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(theme), 0o644))
	}
	outputs, problems := buildThemes(dir)
	assert.Len(t, problems, 6)
	assert.Equal(t, []string{"good.json.gz"}, slices.Collect(maps.Keys(outputs)))
}
