package editorconfig

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWhatCannotBeUnderstoodIsPassedOver(t *testing.T) {
	dir := t.TempDir()
	writeConfig(t, dir, `root = true
[*.c]
no equals sign
indent_size = 4
[unfinished
quoted = "a"
continued = b\
[*.h]
indent_size = 8
`)

	assert.Equal(t, Properties{
		"indent_size": "4", "tab_width": "4", "quoted": `"a"`, "continued": `b\`,
	}, For(filepath.Join(dir, "x.c")))
}

func TestTheClosestFileWins(t *testing.T) {
	outside := t.TempDir()
	top := filepath.Join(outside, "top")
	below := filepath.Join(top, "a", "b")
	require.NoError(t, os.MkdirAll(below, 0o755))
	writeConfig(t, outside, "[*]\ncharset = latin1\n")
	writeConfig(t, top, "root = true\n[*]\nend_of_line = lf\nindent_style = tab\n")
	writeConfig(t, below, "root = false\n[*]\nindent_style = unset\n")

	assert.Equal(t, Properties{"end_of_line": "lf", "indent_style": "unset"}, For(filepath.Join(below, "x")))
	assert.Equal(t, Properties{"end_of_line": "lf", "indent_style": "tab", "indent_size": "tab"},
		For(filepath.Join(top, "not", "there", "x")))
}

func TestOnlyFilesAreRead(t *testing.T) {
	top := t.TempDir()
	writeConfig(t, top, "root = true\n[*]\nkey = value\n")
	withPipe, withDirectory := filepath.Join(top, "pipe"), filepath.Join(top, "directory")
	require.NoError(t, os.Mkdir(withPipe, 0o755))
	require.NoError(t, syscall.Mkfifo(filepath.Join(withPipe, configName), 0o600))
	require.NoError(t, os.MkdirAll(filepath.Join(withDirectory, configName), 0o755))

	for _, dir := range []string{withPipe, withDirectory} {
		assert.Equal(t, Properties{"key": "value"}, For(filepath.Join(dir, "x")))
	}
}

func TestMatches(t *testing.T) {
	for _, tt := range []struct {
		glob, name string
		want       bool
	}{
		{"{a[,]b,c}", "/a,b", true},
		{"{a[,]b,c}", "/c", true},
		{"{a[}]b,c}", "/a}b", true},
		{"[ab*c{1..2}]", "/{", true},
		{"[ab*c{1..2}]", "/1", true},
		{"[ab*c{1..2}]", "/d", false},
		{"[]", "/[]", true},
		{"[z-a]", "/m", false},
		{"[a-]", "/-", true},
		{"{-3..3}.c", "/-2.c", true},
		{"{-3..3}.c", "/-4.c", false},
		{"{3..1}", "/2", false},
		{"{1..99999999999999999999}", "/2", false},
		{"{{1..3},x}{7..9}", "/x8", true},
		{"{{1..3},x}{7..9}", "/x5", false},
		{"dir/", "/dir/x", false},
		{"a/**/b", "/a/b", true},
		{"a/**/b", "/a/x/y/b", true},
		{"**/x", "/x", true},
		{"**/x", "/a/b/x", true},
		{"**/x", "/ax", false},
		{"**/*.go", "/m.go", true},
		{"/**/x", "/x", true},
		{"**/**/x", "/x", true},
		{"a/**/**/b", "/a/b", true},
		{"{**/x,y/z}", "/x", true},
		{"{**/x,y/z}", "/a/x", true},
		{"{y/z,{**/x,w}}", "/x", true},
		{"a/{**/b,c}", "/a/b", true},
		{"a{**/b,c}", "/ab", false},
		{"*", "/a\nb", true},
		{"a.c", "/abc", false},
		{`\`, `/\`, true},
		{"", "/a", false},
	} {
		assert.Equal(t, tt.want, matches(tt.glob, tt.name), "%q %q", tt.glob, tt.name)
	}
}

func TestAPatternCannotTakeLong(t *testing.T) {
	name := "/" + strings.Repeat("a", 250)
	start := time.Now()
	for _, glob := range []string{
		strings.Repeat("*a", 2000) + "b",
		strings.Repeat("{", 4096),
		strings.Repeat("{[", 2048),
		strings.Repeat("{", 2048) + strings.Repeat("}", 2048),
		strings.Repeat("{a,", 1365),
		"{1..2000000000}",
		strings.Repeat("a", 1<<20),
	} {
		assert.False(t, matches(glob, name), "%.20s", glob)
	}
	assert.Less(t, time.Since(start), 5*time.Second)
}

func writeConfig(t *testing.T, dir, contents string) {
	t.Helper()
	require.NoError(t, os.WriteFile(filepath.Join(dir, configName), []byte(contents), 0o644))
}
