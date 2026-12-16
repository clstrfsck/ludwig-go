package highlight

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ludwig-go/syntax"
)

var updateGolden = flag.Bool("update-golden", false,
	"rewrite the golden files of the samples in syntax/testdata from micro's highlighting")

const sampleDir = "../../syntax/testdata"

// The golden file of each sample holds the groups micro gives its
// characters, so that the grammars converted from the syntax files can be
// compared with micro's highlighting after its highlighter has gone. Run
// with -update-golden after changing a sample or a syntax file.
func TestSampleGoldenFilesHoldMicrosGroups(t *testing.T) {
	samples, err := filepath.Glob(filepath.Join(sampleDir, "*.sample"))
	require.NoError(t, err)
	require.NotEmpty(t, samples)
	defs := sampleDefs(t)
	for _, sample := range samples {
		fileType := strings.TrimSuffix(filepath.Base(sample), ".sample")
		def, ok := defs[fileType]
		require.True(t, ok, "%s: no syntax file for %s", sample, fileType)
		src, err := os.ReadFile(sample)
		require.NoError(t, err)

		golden := strings.TrimSuffix(sample, ".sample") + ".golden"
		got := goldenText(def, string(src))
		if *updateGolden {
			require.NoError(t, os.WriteFile(golden, []byte(got), 0o644))
			continue
		}
		want, err := os.ReadFile(golden)
		require.NoError(t, err, "run go test ./internal/highlight -run Golden -update-golden")
		assert.Equal(t, string(want), got, "%s: micro's groups have changed; run with -update-golden", golden)
	}
}

// sampleDefs parses every syntax file, with the files it includes, by file
// type.
func sampleDefs(t *testing.T) map[string]*Def {
	t.Helper()
	entries, err := syntax.Files.ReadDir(".")
	require.NoError(t, err)
	var files []*File
	headers := map[*File]*Header{}
	for _, entry := range entries {
		data, err := syntax.Files.ReadFile(entry.Name())
		require.NoError(t, err)
		header, err := MakeHeaderYaml(data)
		require.NoError(t, err, entry.Name())
		f, err := ParseFile(data)
		require.NoError(t, err, entry.Name())
		files = append(files, f)
		headers[f] = header
	}
	defs := map[string]*Def{}
	for _, f := range files {
		def, err := ParseDef(f, headers[f])
		require.NoError(t, err, f.FileType)
		ResolveIncludes(def, files)
		defs[def.FileType] = def
	}
	return defs
}

// goldenText describes the groups micro gives src, a line for each of its
// lines: each run of characters in one group as its first column, counted
// in code points from 0, and its group, or "-" for none, separated by
// tabs, as some groups' names have spaces.
func goldenText(def *Def, src string) string {
	lines := strings.Split(strings.TrimSuffix(src, "\n"), "\n")
	matches := NewHighlighter(def).HighlightString(strings.Join(lines, "\n"))
	var b strings.Builder
	for i, line := range lines {
		var runs []string
		current := "-"
		for col := range len([]rune(line)) {
			group := current
			if g, ok := matches[i][col]; ok {
				group = "-"
				if g != 0 {
					group = g.String()
				}
			}
			if col == 0 || group != current {
				runs = append(runs, fmt.Sprintf("%d:%s", col, group))
				current = group
			}
		}
		b.WriteString(strings.Join(runs, "\t"))
		b.WriteByte('\n')
	}
	return b.String()
}
