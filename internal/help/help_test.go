package help

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/terminal"
)

// closedHelp makes the next Open read a help file afresh, and puts back what
// was open when the test ends.
func closedHelp(t *testing.T) {
	t.Helper()
	wasOld, wasNew := oldFile, newFile
	t.Cleanup(func() { oldFile, newFile = wasOld, wasNew })
	oldFile, newFile = nil, nil
	t.Setenv(oldHelpEnv, "")
	t.Setenv(newHelpEnv, "")
}

func entryOf(t *testing.T, source string) *Entry {
	t.Helper()
	entries, err := parse("# X TITLE\n\n" + source)
	require.NoError(t, err)
	return entries["X"]
}

func rowText(r Row) string {
	var b strings.Builder
	for _, s := range r.Spans {
		b.WriteString(s.Text)
	}
	return b.String()
}

func pageText(p Page) []string {
	var rows []string
	for _, r := range p {
		rows = append(rows, rowText(r))
	}
	return rows
}

// bodyOf lays source out on one page, and returns the rows after the title.
func bodyOf(t *testing.T, source string, width int) []string {
	t.Helper()
	pages := entryOf(t, source).Pages(width, 1000)
	require.Len(t, pages, 1)
	return pageText(pages[0])[2:]
}

func TestInline(t *testing.T) {
	tests := []struct {
		name, source string
		want         []Span
	}{
		{"Plain", "a b", []Span{{"a b", Plain}}},
		{"Code", "type `SD` now", []Span{{"type ", Plain}, {"SD", Code}, {" now", Plain}}},
		{"CodeKeepsMarkup", "`**a** *b*`", []Span{{"**a** *b*", Code}}},
		{"CodeWithABacktick", "`` ` ``", []Span{{"`", Code}}},
		{"Strong", "**EXAMPLES:** x", []Span{{"EXAMPLES:", Strong}, {" x", Plain}}},
		{"Placeholder", "the *n*th", []Span{{"the ", Plain}, {"n", Placeholder}, {"th", Plain}}},
		{"UnderscoreIsItself", "a_b_ _c_", []Span{{"a_b_ _c_", Plain}}},
		{"AsteriskAfterALetter", "the F* commands and F* options", []Span{{"the F* commands and F* options", Plain}}},
		{"AsteriskAlone", "2 * 3 * 4", []Span{{"2 * 3 * 4", Plain}}},
		{"BacktickAlone", "a ` b", []Span{{"a ", Plain}, {"`", Plain}, {" b", Plain}}},
		{"Backslash", `\Gcat`, []Span{{`\Gcat`, Plain}}},
		{"BeyondASCII", "é *ж*", []Span{{"é ", Plain}, {"ж", Placeholder}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, inline(tt.source, Plain))
		})
	}
}

func TestHeadings(t *testing.T) {
	page := entryOf(t, "## A `b`\n### C\n#### D\n").Pages(40, 10)[0]

	assert.Equal(t, []Span{{"X", Title}, {"       ", Plain}, {"TITLE", Title}}, page[0].Spans)
	assert.Equal(t, []Span{{"A ", Subheading}, {"b", Code}}, page[2].Spans)
	assert.Equal(t, []Span{{"C", MinorHeading}}, page[3].Spans)
	assert.Equal(t, []Span{{"#### D", Plain}}, page[4].Spans)
}

func TestFencesAreCodeUnlessText(t *testing.T) {
	page := entryOf(t, "```\na *b*\n```\n\n```text\nc `d`\n```\n").Pages(40, 10)[0]

	assert.Equal(t, []Span{{"  a *b*", Code}}, page[2].Spans)
	assert.Equal(t, []Span{{"  c `d`", Plain}}, page[4].Spans)
}

func TestLayout(t *testing.T) {
	tests := []struct {
		name, source string
		width        int
		want         []string
	}{
		{"JoinsAndWrapsAParagraph", "one two\nthree  four", 10, []string{"one two", "three four"}},
		{"KeepsBlankLinesBetweenBlocks", "a\n\nb", 10, []string{"a", "", "b"}},
		{"IndentsTheRestOfAnItem", "- one two three\n- four", 10, []string{"- one two", "  three", "- four"}},
		{"NumbersAnItem", "  1. one two three", 12, []string{"  1. one two", "     three"}},
		{"ParagraphInAnItem", "- a\n\n  b c", 4, []string{"- a", "", "  b", "  c"}},
		{"DoesNotWrapAFence", "```\na  b  c d e f\n```", 5, []string{"a  b  c d e f"}},
		{"IndentsAFenceThatFits", "```\na\n\n b\n```", 10, []string{"  a", "", "   b"}},
		{"Table", "| A | B |\n| - | - |\n| one | x y |\n| `2` | z\\|w |", 20, []string{"  A    B", "  one  x y", "  2    z|w"}},
		{"TableWithNoHeadings", "| | |\n| - | - |\n| a | b |", 20, []string{"  a  b"}},
		{"WrapsTheLastColumn", "| A | B |\n| - | - |\n| a | one two three |", 15, []string{"  A  B", "  a  one two", "     three"}},
		{"EmptyLastCell", "| A | B |\n| - | - |\n| a | |", 20, []string{"  A  B", "  a"}},
		{"LastColumnThatDoesNotFitGoesBelow", "| Aaaa | Bbbb | Cccc |\n| - | - | - |\n| one | two | three four five |\n| six | | |", 18,
			[]string{"  Aaaa  Bbbb", "    Cccc", "  one   two", "    three four", "    five", "  six"}},
		{"EachColumnThatDoesNotFitGoesBelow", "| | | |\n| - | - | - |\n| one two three | four five six | seven |", 14,
			[]string{"  one two", "  three", "    four five", "    six", "    seven"}},
		{"ShortLastColumnNeedsLittleRoom", "| | |\n| - | - |\n| abcdefgh | xy |", 14, []string{"  abcdefgh  xy"}},
		{"LongTermWraps", "abc def ghi jkl\n: y", 12, []string{"  abc def", "  ghi jkl", "      y"}},
		{"TableInAnItem", "- x\n\n  | A | B |\n  | - | - |\n  | a | b |", 20, []string{"- x", "", "    A  B", "    a  b"}},
		{"Definitions", "a\n: one two\n  three\n\n`` bcd``\n: x", 15, []string{"  a     one two", "        three", "   bcd  x"}},
		{"LongTermHasARowToItself", "a\n: x\n\nabcdefghijk\n: y", 20, []string{"  a  x", "  abcdefghijk", "     y"}},
		{"OneLongTerm", "abcdefghijk\n: y", 20, []string{"  abcdefghijk", "      y"}},
		{"NestedDefinitions", "a\n: x\n\n  b\n  : y\n\nc\n: z", 20, []string{"  a  x", "", "    b  y", "", "  c  z"}},
		{"ColonIsTextWithoutATerm", "a\n\n: b", 20, []string{"a", "", ": b"}},
		{"HeadingInAFenceIsText", "```\n# a\n```", 10, []string{"  # a"}},
		{"DoesNotBreakCode", "ab `c d e` f", 7, []string{"ab", "c d e f"}},
		{"BreaksAWordTooLongForARow", "abcdefgh i", 5, []string{"abcde", "fgh i"}},
		{"LeavesOutComments", "a\n\n<!-- b\nc -->\nd", 10, []string{"a", "", "d"}},
		{"WideCharactersTakeTwoColumns", "字字 字", 5, []string{"字字", "字"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, bodyOf(t, tt.source, tt.width))
		})
	}

	t.Run("RowsAreNeverTooLongToRead", func(t *testing.T) {
		for _, row := range bodyOf(t, strings.Repeat("word ", 100), 500) {
			assert.LessOrEqual(t, len(row), maxWidth)
		}
	})
	t.Run("AWideCharacterInOneColumnIsStillShown", func(t *testing.T) {
		assert.Equal(t, []string{"字", "字"}, bodyOf(t, "字字", 1))
	})
}

func TestPages(t *testing.T) {
	lines := func(n int) string { return "```\n" + strings.Repeat("x\n", n) + "```\n" }

	t.Run("BreaksBetweenBlocks", func(t *testing.T) {
		pages := entryOf(t, lines(4)+"\n"+lines(5)).Pages(20, 10)

		require.Len(t, pages, 2)
		assert.Len(t, pages[0], 6)
		assert.Len(t, pages[1], 5)
	})
	t.Run("FillsThePageWithABlockTooLongForOne", func(t *testing.T) {
		pages := entryOf(t, lines(4)+"\n"+lines(25)).Pages(20, 10)

		assert.Len(t, pages[0], 10)
		assert.Len(t, pages[1], 10)
	})
	t.Run("KeepsAHeadingWithWhatFollows", func(t *testing.T) {
		for _, heading := range []string{"## Sub", "### Minor", "**LABEL:**"} {
			pages := entryOf(t, lines(5)+"\n"+heading+"\n\n"+lines(20)).Pages(20, 10)

			assert.Len(t, pages[0], 7, heading)
			assert.Contains(t, []string{"Sub", "Minor", "LABEL:"}, rowText(pages[1][0]))
		}
	})
	t.Run("SetsTheLeadingParameterApartIfThereIsRoom", func(t *testing.T) {
		entry := entryOf(t, "a\n\n**LEADING PARAMETER:** `[none] X`\n")

		assert.Equal(t, []string{"a", "", "", "LEADING PARAMETER: [none] X"}, pageText(entry.Pages(40, 6)[0])[2:])

		tight := entry.Pages(40, 5)
		require.Len(t, tight, 1)
		assert.Equal(t, []string{"a", "", "LEADING PARAMETER: [none] X"}, pageText(tight[0])[2:])
	})
	t.Run("FindsThePlaceAgain", func(t *testing.T) {
		entry := entryOf(t, strings.Repeat("some words to wrap ", 60))
		narrow := entry.Pages(20, 8)
		wide := entry.Pages(60, 8)

		for i, page := range wide {
			at := PageAt(narrow, page)
			assert.LessOrEqual(t, narrow[at][0].at, page[0].at)
			if at+1 < len(narrow) {
				assert.Greater(t, narrow[at+1][0].at, page[0].at, "page %d", i)
			}
		}
	})
}

func TestParseWithoutEntries(t *testing.T) {
	for _, source := range []string{"", "text\n## Sub\n", "2 9\n   A 0 1\n"} {
		_, err := parse(source)
		assert.ErrorIs(t, err, errNoEntries)
	}
}

func TestOpen(t *testing.T) {
	write := func(t *testing.T, source string) string {
		path := filepath.Join(t.TempDir(), "help.md")
		require.NoError(t, os.WriteFile(path, []byte(source), 0o644))
		return path
	}

	t.Run("EachCommandSetHasItsOwnFile", func(t *testing.T) {
		closedHelp(t)
		t.Setenv(newHelpEnv, write(t, "# zz MINE\r\n\r\ntext\r\n"))

		old, err := Open(true)
		require.NoError(t, err)
		assert.Equal(t, "ADVANCE", old.Entry("A").Title)
		assert.Nil(t, old.Entry("ZZZ"))

		own, err := Open(false)
		require.NoError(t, err)
		assert.Equal(t, "MINE", own.Entry("ZZ").Title)
	})
	t.Run("MissingFileFallsBackToTheEmbeddedOne", func(t *testing.T) {
		closedHelp(t)
		t.Setenv(oldHelpEnv, filepath.Join(t.TempDir(), "none.md"))

		file, err := Open(true)

		require.NoError(t, err)
		assert.NotNil(t, file.Entry("A"))
	})
	t.Run("FileWithoutEntriesIsAnErrorEachTime", func(t *testing.T) {
		closedHelp(t)
		t.Setenv(oldHelpEnv, write(t, "1 1\n   A 0 1\n"))

		for range 2 {
			_, err := Open(true)
			assert.Error(t, err)
		}
	})
}

func TestEmbeddedHelp(t *testing.T) {
	for name, source := range map[string]string{"Old": oldHelp, "New": newHelp} {
		t.Run(name, func(t *testing.T) {
			entries, err := parse(source)
			require.NoError(t, err)

			headings := regexp.MustCompile(`(?m)^# \S+`).FindAllString(source, -1)
			assert.Len(t, entries, len(headings), "each key is used once")
			assert.Zero(t, strings.Count(source, "\n```")%2, "each fence is closed")

			contents := strings.Join(pageText(entries[Contents].Pages(80, 1000)[0]), "\n")
			for key, entry := range entries {
				assert.LessOrEqual(t, len(key), terminal.KeyLen, "the prompt takes no longer key")
				if key >= "0" && key <= "9" {
					assert.Contains(t, contents, "  "+key+". ")
				}
				if key >= "1" && key <= "9" {
					assert.Contains(t, contents, key+". "+entry.Title)
				}
				for _, row := range slices.Concat(entry.Pages(78, 22)...) {
					assert.LessOrEqual(t, terminal.StringWidth(rowText(row)), maxWidth, "%s: %s", key, rowText(row))
					for _, s := range row.Spans {
						if s.Style != Code && !strings.Contains(s.Text, "/*****/") {
							assert.NotContains(t, s.Text, "**", "stray markup in %s", key)
						}
					}
				}
			}
			assert.Len(t, entries[Contents].Pages(78, 22), 1, "the contents fit on a small screen")
		})
	}
}

func TestEmbeddedHelpOnNarrowScreens(t *testing.T) {
	for name, source := range map[string]string{"Old": oldHelp, "New": newHelp} {
		t.Run(name, func(t *testing.T) {
			entries, err := parse(source)
			require.NoError(t, err)
			allText := func(pages []Page) string {
				text := strings.Join(pageText(slices.Concat(pages...)), "")
				return strings.ReplaceAll(text, " ", "")
			}

			for key, entry := range entries {
				fenced := map[string]bool{}
				for _, b := range entry.blocks {
					for _, line := range b.lines {
						fenced[strings.TrimSpace(line)] = true
					}
				}
				want := allText(entry.Pages(78, 22))
				for width := 20; width < 78; width++ {
					pages := entry.Pages(width, 22)
					assert.Equal(t, want, allText(pages), "%s at %d", key, width)
					for _, row := range slices.Concat(pages...)[1:] {
						if text := rowText(row); !fenced[strings.TrimSpace(text)] {
							assert.LessOrEqual(t, terminal.StringWidth(text), width, "%s: %s", key, text)
						}
					}
				}
			}
		})
	}
}

func FuzzPages(f *testing.F) {
	f.Add("- a `b c` *d*\n\n## e\n```\nf\n```\n", 5, 3)
	f.Add("| a | `b` |\n|-|-|\n| c\\| | |\n\nd\n: e\n\n  f\n  : g\n", 9, 4)
	f.Fuzz(func(t *testing.T, source string, width, height int) {
		entries, err := parse("# X Y\n" + source)
		require.NoError(t, err)
		for _, page := range entries["X"].Pages(width, height) {
			assert.NotEmpty(t, page)
			assert.LessOrEqual(t, len(page), max(height, 1))
		}
	})
}
