package grammar

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	textmate "github.com/eugenioenko/textmate-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const sampleDir = "../../syntax/testdata"

// knownDifferences lists, by file type, the lines of its sample on which a
// converted grammar cannot agree with micro, by number from 1. Where a
// later pattern starts before an earlier one's match and ends inside it,
// micro shows the rest of the earlier match, which TextMate cannot:
//
//   - erb: in href="https://example.com/login">Log, a string covers the
//     start of the URL, and micro shows the URL's ">" after it.
//   - nginx: in "    server {", the directive covers the space before
//     "server" and the word, and micro shows the block's "{" after it.
var knownDifferences = map[string][]int{
	"erb":   {13},
	"nginx": {16},
}

func convertedRegistry() *textmate.Registry {
	return textmate.NewRegistry(textmate.RegistryOptions{
		LoadGrammar: func(scope string) (*textmate.RawGrammar, error) {
			data, err := Converted(scope)
			if err != nil {
				return nil, nil
			}
			return textmate.ParseRawGrammar(data)
		},
	})
}

// Each converted grammar colours the sample of its language as micro did,
// as its golden file records, apart from spaces and tabs.
func TestConvertedGrammarsAgreeWithMicro(t *testing.T) {
	table, err := Languages()
	require.NoError(t, err)
	registry := convertedRegistry()
	for _, lang := range append([]Language{table.Default}, table.Languages...) {
		if lang.Grammar == "" {
			continue
		}
		t.Run(lang.FileType, func(t *testing.T) {
			sample := filepath.Join(sampleDir, lang.FileType+".sample")
			src, err := os.ReadFile(sample)
			require.NoError(t, err, "every converted grammar needs a sample")
			golden, err := os.ReadFile(filepath.Join(sampleDir, lang.FileType+".golden"))
			require.NoError(t, err)

			g, err := registry.LoadGrammar(lang.Grammar)
			require.NoError(t, err)
			require.NotNil(t, g)
			lines := strings.Split(strings.TrimSuffix(string(src), "\n"), "\n")
			want := parseGolden(t, string(golden))
			require.Len(t, want, len(lines), "the golden file has a line for each line of the sample")

			var state *textmate.StateStack
			for i, line := range lines {
				r := g.TokenizeLine(line, state)
				state = r.RuleStack
				got := tokenGroups(lang.Grammar, line, r.Tokens)
				differs := differingColumns(line, want[i], got)
				if slices.Contains(knownDifferences[lang.FileType], i+1) {
					assert.NotEmpty(t, differs, "line %d is listed as differing, but agrees", i+1)
					continue
				}
				assert.Empty(t, differs, "line %d: %q\nmicro:     %v\nconverted: %v", i+1, line, want[i], got)
			}
			assert.Empty(t, g.Diagnostics())
		})
	}
}

// Each sample is of a language with a converted grammar.
func TestEverySampleHasAConvertedGrammar(t *testing.T) {
	table, err := Languages()
	require.NoError(t, err)
	converted := map[string]bool{}
	for _, lang := range append([]Language{table.Default}, table.Languages...) {
		converted[lang.FileType] = lang.Grammar != ""
	}
	samples, err := filepath.Glob(filepath.Join(sampleDir, "*.sample"))
	require.NoError(t, err)
	for _, sample := range samples {
		fileType := strings.TrimSuffix(filepath.Base(sample), ".sample")
		assert.True(t, converted[fileType], "%s: %s has no converted grammar", sample, fileType)
	}
}

// tokenGroups returns the group of each character of line: the innermost
// scope of its token, unless that is the grammar's own scope.
func tokenGroups(root, line string, tokens []textmate.Token) []string {
	groups := make([]string, len([]rune(line)))
	for i := range groups {
		groups[i] = "-"
	}
	for _, token := range tokens {
		group := token.Scopes[len(token.Scopes)-1]
		if group == root {
			group = "-"
		}
		for col := token.Start; col < min(token.End, len(groups)); col++ {
			groups[col] = group
		}
	}
	return groups
}

// parseGolden returns, for each line of a golden file, whose runs are
// separated by tabs, the group of each
// of its characters, as far as the last run's first character; the last
// run goes on to the end of the line.
func parseGolden(t *testing.T, golden string) [][]string {
	t.Helper()
	var out [][]string
	for line := range strings.SplitSeq(strings.TrimSuffix(golden, "\n"), "\n") {
		var groups []string
		for run := range strings.FieldsFuncSeq(line, func(r rune) bool { return r == '\t' }) {
			col, group, ok := strings.Cut(run, ":")
			require.True(t, ok, "bad run %q", run)
			start, err := strconv.Atoi(col)
			require.NoError(t, err)
			for len(groups) < start {
				groups = append(groups, groups[len(groups)-1])
			}
			groups = append(groups, group)
		}
		out = append(out, groups)
	}
	return out
}

// differingColumns returns the columns of line, other than spaces and tabs,
// whose groups differ. A group whose name has spaces, such as "bold
// default", is a list of scopes to TextMate, of which the last is the
// innermost.
func differingColumns(line string, want, got []string) []string {
	var differs []string
	for col, r := range []rune(line) {
		if r == ' ' || r == '\t' {
			continue
		}
		w := want[min(col, len(want)-1)]
		if i := strings.LastIndexByte(w, ' '); i >= 0 {
			w = w[i+1:]
		}
		if w != got[col] {
			differs = append(differs, fmt.Sprintf("%d: micro %s, converted %s", col, w, got[col]))
		}
	}
	return differs
}
