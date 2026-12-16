package highlight

import (
	"maps"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ludwig-go/syntax"
)

// schemeGaps are the groups the syntax files draw text in that a scheme
// gives no style, so that the text looks plain; each stands for the groups
// within it too. No scheme styles those under "": micro draws "bold default"
// in bold, reading the whole name as a style, where Ludwig reads only a
// colour's name that way. basic has only eight colours to share out.
var schemeGaps = map[string][]string{
	"":             {"bold default"},
	"basic":        {"diff-modified", "gutter-error", "identifier", "indent-char", "symbol"},
	"cmc-16":       {"underlined"},
	"cmc-tc":       {"underlined"},
	"geany":        {"underlined"},
	"gruvbox":      {"gutter-error"},
	"monokai":      {"symbol"},
	"monokai-dark": {"symbol"},
	"simple":       {"underlined"},
}

func addDrawnGroups(r *rules, names map[string]bool) {
	if r == nil {
		return
	}
	for _, p := range r.patterns {
		names[p.group.String()] = true
	}
	for _, reg := range r.regions {
		names[reg.group.String()] = true
		addDrawnGroups(reg.rules, names)
	}
}

// syntaxGroupUsers returns each group the syntax files draw text in, with
// the file types that do.
func syntaxGroupUsers(t *testing.T) map[string][]string {
	t.Helper()
	entries, err := syntax.Files.ReadDir(".")
	require.NoError(t, err)
	users := map[string][]string{}
	for _, entry := range entries {
		data, err := syntax.Files.ReadFile(entry.Name())
		require.NoError(t, err)
		header, err := MakeHeaderYaml(data)
		require.NoError(t, err, entry.Name())
		f, err := ParseFile(data)
		require.NoError(t, err, entry.Name())
		def, err := ParseDef(f, header)
		require.NoError(t, err, entry.Name())
		names := map[string]bool{}
		addDrawnGroups(def.rules, names)
		for name := range names {
			users[name] = append(users[name], header.FileType)
		}
	}
	return users
}

func TestEverySyntaxGroupHasAStyle(t *testing.T) {
	users := syntaxGroupUsers(t)
	require.Contains(t, users, "comment")
	for _, name := range SchemeNames() {
		scheme, err := LoadScheme(name)
		require.NoError(t, err)
		styles := scheme.Styles()
		gaps := map[string]bool{}
		var used []string
		for group, fileTypes := range users {
			if _, ok := GroupStyle(styles, group); !ok && group != "default" {
				top, _, _ := strings.Cut(group, ".")
				gaps[top] = true
				used = append(used, group+" in "+strings.Join(fileTypes, ", "))
			}
		}
		sort.Strings(used)
		want := append(slices.Clone(schemeGaps[""]), schemeGaps[name]...)
		assert.ElementsMatch(t, want, slices.Collect(maps.Keys(gaps)), "%s: plain text for\n%s", name, strings.Join(used, "\n"))
	}
}

func TestGroupNamedForAColourIsDrawnInIt(t *testing.T) {
	styles := Scheme{"default": "#ffffff,#000010", "red": "blue"}.Styles()
	assert.Equal(t, Color{Index: 9}, styles["brightred"].FG)
	assert.Equal(t, rgb(0, 0, 16), styles["brightred"].BG, "on the scheme's own background")
	assert.Equal(t, Color{Index: 4}, styles["red"].FG, "a scheme's own style for the group wins")
}

func TestGroupStyleFallsBackToTheEnclosingGroup(t *testing.T) {
	styles := map[string]int{"constant": 1, "constant.string": 2}
	for group, want := range map[string]int{"constant.string.char": 2, "constant.number": 1, "constant": 1} {
		got, ok := GroupStyle(styles, group)
		assert.True(t, ok, group)
		assert.Equal(t, want, got, group)
	}
	_, ok := GroupStyle(styles, "comment.line")
	assert.False(t, ok)
}
