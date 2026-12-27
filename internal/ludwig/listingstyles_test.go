package ludwig

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/highlight"
)

// styledListing lists a directory in theme, and returns the frame and the parts
// of the line for each name, by the style of each part.
func styledListing(t *testing.T, theme string) (*Frame, *Editor, func(name string) map[string]highlight.Style) {
	t.Helper()
	frame, ed, dir, _ := directoryTest(t)
	loaded, err := highlight.LoadTheme(theme)
	require.NoError(t, err)
	styles := map[int]highlight.Style{}
	numbers := map[highlight.Style]int{}
	SyntaxInit(loaded, func(s highlight.Style) int {
		if numbers[s] == 0 {
			numbers[s] = len(numbers) + 1
			styles[numbers[s]] = s
		}
		return numbers[s]
	})
	t.Cleanup(syntaxInitPlain)
	writeFile(t, filepath.Join(dir, "b.txt~1"), "")
	require.NoError(t, os.Symlink("a.txt", filepath.Join(dir, "日本")))
	require.NoError(t, os.Symlink("sub", filepath.Join(dir, "todir")))
	require.NoError(t, os.Symlink("nowhere", filepath.Join(dir, "lost")))
	listing, ok := runCommands(t, frame, ed, "FD'"+dir+"'")
	require.True(t, ok)
	listing, ok = press(t, listing, ed, '.')
	require.True(t, ok)

	return listing, ed, func(name string) map[string]highlight.Style {
		line := listing.LineFromNumber(max(1, listing.listing.lineOf(name)))
		src := []rune(line.Str.Slice(1, line.Used))
		parts := map[string]highlight.Style{}
		runs := line.HlRuns()
		for i, run := range runs {
			end := len(src)
			if i+1 < len(runs) {
				end = runs[i+1].Start
			}
			parts[strings.TrimSpace(string(src[run.Start:end]))] = styles[run.Style]
		}
		return parts
	}
}

func TestListingColours(t *testing.T) {
	listing, _, parts := styledListing(t, "catppuccin-mocha")
	plain := syntaxTheme.DefaultStyle()
	directory, quiet, broken := parts("sub")["sub/"], parts("a.txt"), parts("lost")["lost -> nowhere"]

	assert.True(t, directory.Bold)
	assert.NotEqual(t, plain.FG, directory.FG)
	assert.Equal(t, directory, parts("..")["../"])
	assert.Equal(t, directory, parts("")[listing.listing.dir])
	assert.Equal(t, plain, quiet["a.txt"])
	assert.NotEqual(t, plain.FG, broken.FG)

	faint := parts(".hidden")[".hidden"]
	assert.NotEqual(t, plain.FG, faint.FG)
	assert.Equal(t, faint, parts("b.txt~1")["b.txt~1"])
	assert.Equal(t, plain, parts("日本")["日本"])
	assert.Equal(t, faint, parts("日本")["-> a.txt"])
	assert.Equal(t, directory, parts("todir")["todir/"])
	assert.Equal(t, faint, parts("todir")["-> sub"])
}

func TestListingColoursCanBeReadInEveryTheme(t *testing.T) {
	t.Cleanup(syntaxInitPlain)
	for _, name := range highlight.ThemeNames() {
		theme, err := highlight.LoadTheme(name)
		require.NoError(t, err)
		var used []highlight.Style
		SyntaxInit(theme, func(s highlight.Style) int {
			used = append(used, s)
			return len(used)
		})
		used = nil
		_, ok := newListingStyles()
		require.True(t, ok)
		plain := theme.DefaultStyle()
		for _, style := range used {
			if !style.FG.RGB || !style.BG.RGB {
				continue
			}
			least := min(minContrast, minContrastShare*contrast(plain.FG, plain.BG))
			assert.GreaterOrEqual(t, contrast(style.FG, style.BG), least, name)
			if commentsArePlain := theme.Push(nil, "comment").Style().FG == plain.FG; !commentsArePlain {
				assert.NotEqual(t, plain.FG, style.FG, name)
			}
		}
	}
}

func TestAListingWithNoThemeHasNoColours(t *testing.T) {
	frame, ed, dir, _ := directoryTest(t)
	theme := syntaxTheme
	syntaxTheme = nil
	t.Cleanup(func() { syntaxTheme = theme })

	listing, ok := runCommands(t, frame, ed, "FD'"+dir+"'")

	require.True(t, ok)
	for line := range listing.Lines() {
		assert.Nil(t, line.HlRuns())
	}
}

func TestTextCopiedFromAListingIsNotColoured(t *testing.T) {
	listing, ed, _ := styledListing(t, "catppuccin-mocha")

	other, ok := runCommands(t, listing, ed, "M 2A SD'S' ER SC'S'")

	require.True(t, ok)
	require.NotSame(t, listing, other)
	assert.Contains(t, strings.Join(frameText(other), "\n"), "a.txt")
	for line := range other.Lines() {
		assert.Nil(t, line.HlRuns())
	}
}
