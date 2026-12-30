package editorconfig

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// coreTest is one of the tests that EditorConfig publishes, as its CMake files
// give them: a configuration file, the name of a file, and a regular expression
// for the properties of that, a line each.
var coreTest = regexp.MustCompile(
	`(?m)^\s*new_ec_test(_multiline|_full_ec_file_path)?\(\s*(\S+)\s+(\S+)\s+("(?:\\.|[^"\\])*"|\S+)\s+("(?:\\.|[^"\\])*"|\$\{\w+\})\s*\)`)

var (
	cmakeEscapes = strings.NewReplacer(`\\`, `\`, `\n`, "\n", `\r`, "\r", `\t`, "\t", `\"`, `"`, `\#`, `#`)
	// CMake has backslashes stand for themselves in a bracket expression.
	cmakeClasses = strings.NewReplacer(`[\]`, `\\`)
)

// The published tests are from github.com/editorconfig/editorconfig-core-test,
// at 895b3a6. Those not run here are for the options of a command, and for
// versions of the specification before 0.9.0.
func TestPublishedTests(t *testing.T) {
	const publishedTests = 197
	root, err := filepath.Abs("testdata/core-test")
	require.NoError(t, err)
	run := 0
	for _, group := range []string{"glob", "filetree", "parser", "properties"} {
		dir := filepath.Join(root, group)
		script, err := os.ReadFile(filepath.Join(dir, "CMakeLists.txt"))
		require.NoError(t, err)
		for _, m := range coreTest.FindAllStringSubmatch(string(script), -1) {
			name, configName := m[2], m[3]
			file := cmakeEscapes.Replace(strings.Trim(m[4], `"`))
			want := cmakeClasses.Replace(cmakeEscapes.Replace(strings.Trim(m[5], `"`)))
			if m[1] == "_full_ec_file_path" {
				file = strings.TrimPrefix(file, "${CMAKE_CURRENT_SOURCE_DIR}")
				want = `^\s*$`
			}
			if m[1] == "_multiline" {
				want = `^[\r\n]*` + want + "$"
			}
			run++
			t.Run(group+"/"+name, func(t *testing.T) {
				properties := find(configName, dir+string(filepath.Separator)+file)
				// The tests want the number that Properties leaves to the caller.
				if width := properties["tab_width"]; width != "" && properties["indent_size"] == "tab" {
					properties["indent_size"] = width
				}
				var got strings.Builder
				for _, key := range slices.Sorted(maps.Keys(properties)) {
					fmt.Fprintf(&got, "%s=%s\n", key, properties[key])
				}
				assert.Regexp(t, want, got.String())
			})
		}
	}
	assert.Equal(t, publishedTests, run)
}
