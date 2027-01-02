package help

import (
	"cmp"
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

func textOf(shown []Row) []string {
	var rows []string
	for _, r := range shown {
		rows = append(rows, rowText(r))
	}
	return rows
}

// bodyOf lays source out, and returns the rows after the title.
func bodyOf(t *testing.T, source string, width int) []string {
	t.Helper()
	return textOf(entryOf(t, source).Rows(width, 1000))[2:]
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
		{"AsteriskInAWord", "2*n* and a*b*", []Span{{"2*n* and a*b*", Plain}}},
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
	page := entryOf(t, "## A `b`\n### C\n#### D\n").Rows(40, 10)

	assert.Equal(t, []Span{{"X", Title}, {"       ", Plain}, {"TITLE", Title}}, page[0].Spans)
	assert.Equal(t, []Span{{"A ", Subheading}, {"b", Code}}, page[2].Spans)
	assert.Equal(t, []Span{{"C", MinorHeading}}, page[3].Spans)
	assert.Equal(t, []Span{{"#### D", Plain}}, page[4].Spans)
}

func TestFencesAreCodeUnlessText(t *testing.T) {
	page := entryOf(t, "```\na *b*\n```\n\n```text\nc `d`\n```\n").Rows(40, 10)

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
		{"NestedTermsLineUpOnlyWithEachOther", "a\n: x\n\n  bbbbbb\n  : y\n\nccc\n: z\n\n  d\n  : w", 20,
			[]string{"  a    x", "", "    bbbbbb  y", "", "  ccc  z", "", "    d  w"}},
		{"TextEndsAListOfDefinitions", "a\n: x\n\nb\n\ncccc\n: y", 20, []string{"  a  x", "", "b", "", "  cccc  y"}},
		{"SecondColonIsText", "a\n: b\n: c", 20, []string{"  a  b : c"}},
		{"ColonAfterAnItemIsText", "- a\n: b", 20, []string{"- a : b"}},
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
			assert.LessOrEqual(t, len(row), MaxWidth)
		}
	})
	t.Run("AWideCharacterInOneColumnIsStillShown", func(t *testing.T) {
		assert.Equal(t, []string{"字", "字"}, bodyOf(t, "字字", 1))
	})
}

func TestRows(t *testing.T) {
	t.Run("SetsTheLeadingParameterApartUnlessThatStopsItFitting", func(t *testing.T) {
		entry := entryOf(t, "a\n\n**LEADING PARAMETER:** `[none] X`\n")
		apart := []string{"a", "", "", "LEADING PARAMETER: [none] X"}

		assert.Equal(t, apart, textOf(entry.Rows(40, 6))[2:])
		assert.Equal(t, []string{"a", "", "LEADING PARAMETER: [none] X"}, textOf(entry.Rows(40, 5))[2:])
		assert.Equal(t, apart, textOf(entry.Rows(40, 4))[2:])
	})
	t.Run("FindsThePlaceAgain", func(t *testing.T) {
		entry := entryOf(t, strings.Repeat("some words to wrap\n\n", 20)+"```\na\n\n\nb\n```\n")
		narrow := entry.Rows(10, 8)
		wide := entry.Rows(60, 8)

		for i, row := range wide {
			assert.Equal(t, i, RowAt(wide, row))
			at := RowAt(narrow, row)
			assert.LessOrEqual(t, narrow[at].at, row.at)
			if at+1 < len(narrow) {
				assert.Greater(t, narrow[at+1].at, row.at, "row %d", i)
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

func TestParseStartsEachSourceAfresh(t *testing.T) {
	for _, open := range []string{"```\na", "<!-- a"} {
		entries, err := parse("# X ONE\n"+open, "b\n\n# Y TWO\n")
		require.NoError(t, err)

		assert.Equal(t, "TWO", entries["Y"].Title)
		assert.NotContains(t, textOf(entries["X"].Rows(40, 10)), "  b")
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
		assert.Len(t, own.Entries(), 1, "the shared help is not added to it")
	})
	t.Run("DoesNothingOnceRead", func(t *testing.T) {
		closedHelp(t)
		for _, oldCommands := range []bool{true, false} {
			first, err := Open(oldCommands)
			require.NoError(t, err)

			assert.Zero(t, testing.AllocsPerRun(10, func() { _, _ = Open(oldCommands) }))
			again, err := Open(oldCommands)
			require.NoError(t, err)
			assert.Same(t, first, again)
		}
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
	for name, own := range map[string]string{"Old": oldHelp, "New": newHelp} {
		t.Run(name, func(t *testing.T) {
			entries, err := parse(own, sharedHelp)
			require.NoError(t, err)

			source := own + sharedHelp
			headings := regexp.MustCompile(`(?m)^# \S+`).FindAllString(source, -1)
			assert.Len(t, entries, len(headings), "each key is used once")
			assert.Zero(t, strings.Count(source, "\n```")%2, "each fence is closed")

			contents := strings.Join(textOf(entries[Contents].Rows(80, 1000)), "\n")
			topicsInH := strings.Join(textOf(entries["H"].Rows(80, 1000)), "\n")
			for key, entry := range entries {
				assert.LessOrEqual(t, len(key), terminal.KeyLen, "the prompt takes no longer key")
				if key >= "0" && key <= "9" {
					assert.Contains(t, contents, "  "+key+". ")
				}
				if key >= "1" && key <= "9" {
					assert.Contains(t, contents, key+". "+entry.Title)
					assert.Contains(t, topicsInH, "  "+key+". "+entry.Title)
				}
				for _, row := range entry.Rows(78, 22) {
					assert.LessOrEqual(t, terminal.StringWidth(rowText(row)), MaxWidth, "%s: %s", key, rowText(row))
					for _, s := range row.Spans {
						if s.Style != Code && !strings.Contains(s.Text, "/*****/") {
							assert.NotContains(t, s.Text, "**", "stray markup in %s", key)
						}
					}
				}
			}
			assert.LessOrEqual(t, len(entries[Contents].Rows(78, 22)), 22, "the contents fit on a small screen")
		})
	}
}

func TestEntriesAreInOrderOfTheirKeys(t *testing.T) {
	group := func(key string) int {
		switch first := key[0]; {
		case first >= '0' && first <= '9':
			return 0
		case first >= 'A' && first <= 'Z':
			return 1
		}
		return 2
	}
	heading := regexp.MustCompile(`(?m)^# (\S+)`)
	for name, source := range map[string]string{"Old": oldHelp, "New": newHelp, "Shared": sharedHelp} {
		t.Run(name, func(t *testing.T) {
			var keys []string
			for _, match := range heading.FindAllStringSubmatch(source, -1) {
				keys = append(keys, match[1])
			}
			require.NotEmpty(t, keys)

			want := slices.SortedFunc(slices.Values(keys), func(a, b string) int {
				return cmp.Or(cmp.Compare(group(a), group(b)), strings.Compare(a, b))
			})
			assert.Equal(t, want, keys)
		})
	}
}

func TestLeadingParametersNameTheirEntry(t *testing.T) {
	line := regexp.MustCompile("(?m)^(?:# (\\S+) .*|\\*\\*LEADING PARAMETER:\\*\\*.*\\] *(\\S+?) *`+)$")
	for name, source := range map[string]string{"Old": oldHelp, "New": newHelp, "Shared": sharedHelp} {
		t.Run(name, func(t *testing.T) {
			var key string
			checked := 0
			for _, match := range line.FindAllStringSubmatch(source, -1) {
				if match[1] != "" {
					key = match[1]
					continue
				}
				assert.Equal(t, key, match[2])
				checked++
			}
			assert.Equal(t, strings.Count(source, "LEADING PARAMETER:"), checked, "each is checked")
		})
	}
}

func TestReferencesLeadToEntries(t *testing.T) {
	reference := regexp.MustCompile(`\b(?:[Ss]ee(?: the| help entry| command)?|[Ss]ection|[Tt]opic|type)\s+([A-Z]{1,4}|[0-9])\b`)
	for name, own := range map[string]string{"Old": oldHelp, "New": newHelp} {
		t.Run(name, func(t *testing.T) {
			entries, err := parse(own, sharedHelp)
			require.NoError(t, err)

			references := reference.FindAllStringSubmatch(own+sharedHelp, -1)
			assert.NotEmpty(t, references)
			for _, match := range references {
				assert.NotNil(t, entries[match[1]], "%q leads nowhere", match[0])
			}
		})
	}
}

func TestEntriesThatAreTheSameAreShared(t *testing.T) {
	oldEntries, err := parse(oldHelp)
	require.NoError(t, err)
	newEntries, err := parse(newHelp)
	require.NoError(t, err)

	for key, entry := range oldEntries {
		if other := newEntries[key]; other != nil {
			assert.False(t, assert.ObjectsAreEqual(entry, other), "%s belongs in sharedhlp.md", key)
		}
	}
}

func TestEmbeddedHelpOnNarrowScreens(t *testing.T) {
	for name, own := range map[string]string{"Old": oldHelp, "New": newHelp} {
		t.Run(name, func(t *testing.T) {
			entries, err := parse(own, sharedHelp)
			require.NoError(t, err)
			allText := func(rows []Row) string {
				text := strings.Join(textOf(rows), "")
				return strings.ReplaceAll(text, " ", "")
			}

			for key, entry := range entries {
				fenced := map[string]bool{}
				for _, b := range entry.blocks {
					for _, line := range b.lines {
						fenced[strings.TrimSpace(line)] = true
					}
				}
				want := allText(entry.Rows(78, 22))
				for width := 20; width < 78; width++ {
					rows := entry.Rows(width, 22)
					assert.Equal(t, want, allText(rows), "%s at %d", key, width)
					for _, row := range rows[1:] {
						if text := rowText(row); !fenced[strings.TrimSpace(text)] {
							assert.LessOrEqual(t, terminal.StringWidth(text), width, "%s: %s", key, text)
						}
					}
				}
			}
		})
	}
}

func FuzzRows(f *testing.F) {
	f.Add("- a `b c` *d*\n\n## e\n```\nf\n```\n", 5, 3)
	f.Add("| a | `b` |\n|-|-|\n| c\\| | |\n\nd\n: e\n\n  f\n  : g\n", 9, 4)
	f.Fuzz(func(t *testing.T, source string, width, height int) {
		entries, err := parse("# X Y\n" + source)
		require.NoError(t, err)
		rows := entries["X"].Rows(width, height)
		require.NotEmpty(t, rows)
		assert.False(t, rows[len(rows)-1].blank())
		for i := range rows[1:] {
			assert.LessOrEqual(t, rows[i].at, rows[i+1].at)
		}
	})
}
