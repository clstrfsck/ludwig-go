package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConvertNamesGroupsByTheirScopes(t *testing.T) {
	rules, err := parseMicroRules([]any{
		map[string]any{"statement": `\bif\b`},
		map[string]any{"default": `x`},
		map[string]any{"constant.string": map[string]any{
			"start": `"`, "end": `"`,
			"rules": []any{map[string]any{"constant.specialChar": `\\.`}},
		}},
	})
	require.NoError(t, err)
	c := &converter{files: map[string]microRules{"crontab": rules}}
	g, unscoped := c.convert("crontab")
	assert.Empty(t, unscoped)
	assert.Equal(t, "string.quoted.crontab", g.Patterns[0].ContentName)
	assert.Equal(t, "string.quoted.crontab", g.Patterns[0].BeginCaptures["0"].Name)
	var names []string
	for _, r := range g.Repository {
		if capture, ok := r.Captures["0"]; ok {
			names = append(names, capture.Name)
		}
	}
	assert.ElementsMatch(t, []string{"keyword.control.crontab", "", "constant.character.escape.crontab"}, names)
}

func TestConvertReportsGroupsWithNoScope(t *testing.T) {
	rules, err := parseMicroRules([]any{
		map[string]any{"special": `x`},
		map[string]any{"brightred": `y`},
		map[string]any{"special": `z`},
	})
	require.NoError(t, err)
	c := &converter{files: map[string]microRules{"tcl": rules}}
	_, unscoped := c.convert("tcl")
	assert.Equal(t, []string{"brightred", "special"}, unscoped)
}
