package main

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func repositoryGrammars(t *testing.T) vendoredGrammars {
	t.Helper()
	vendored, problems := readVendoredGrammars("../../grammars")
	require.Empty(t, problems)
	return vendored
}

// chosenFileTypes returns each file type the lists name, once.
func chosenFileTypes() []string {
	all := slices.Concat(convertedFileTypes, slices.Collect(maps.Keys(textMateFileTypes)))
	slices.Sort(all)
	return slices.Compact(all)
}

func TestEachFileTypeHasOneGrammarChosen(t *testing.T) {
	vendored := repositoryGrammars(t)
	assert.Empty(t, checkLanguageChoices(chosenFileTypes(), vendored))

	fileTypes := append(chosenFileTypes(), "brainfuck")
	assert.Equal(t, []string{"file type brainfuck: no grammar chosen"}, checkLanguageChoices(fileTypes, vendored))

	fileTypes = slices.DeleteFunc(chosenFileTypes(), func(f string) bool { return f == "go" })
	assert.Equal(t, []string{"file type go: no syntax file"}, checkLanguageChoices(fileTypes, vendored))

	assert.Contains(t, checkLanguageChoices(chosenFileTypes(), vendoredGrammars{}),
		"file type nim: no grammar source.nim", "a vendored grammar must be there")

	textMateFileTypes["crontab"] = "source.crontab"
	defer delete(textMateFileTypes, "crontab")
	assert.Equal(t, []string{
		"file type crontab: more than one grammar chosen",
		"file type crontab: no grammar source.crontab",
	}, checkLanguageChoices(chosenFileTypes(), vendored))
}

func TestTextMateOnlyLanguagesAreTheUnusedGrammars(t *testing.T) {
	languages, problems := textMateOnlyLanguages(map[string]bool{}, repositoryGrammars(t))
	assert.Empty(t, problems)
	byName := map[string]language{}
	for _, lang := range languages {
		byName[lang.FileType] = lang
	}
	assert.Equal(t, "source.cobol", byName["cobol"].Grammar)
	assert.Equal(t, "source.fortran.fixed", byName["fortran-fixed-form"].Grammar, "a vendored grammar")
	assert.NotEmpty(t, byName["fortran-fixed-form"].Filename, "detected by its own rules")
	assert.NotContains(t, byName, "go", "Go's grammar is a file type's")
	assert.NotContains(t, byName, "nim", "so is a vendored one")
	assert.NotContains(t, byName, "html-derivative", "a support grammar is no language")
	assert.NotContains(t, byName, "cpp-macro")

	_, problems = textMateOnlyLanguages(map[string]bool{"cobol": true}, repositoryGrammars(t))
	assert.Equal(t, []string{"grammar cobol: its name is a file type's"}, problems)
}

func TestFirstLinesComeFromTheGrammars(t *testing.T) {
	languages := []language{
		{FileType: "yaml", Grammar: "source.yaml"},
		{FileType: "go", Grammar: "source.go"},
		{FileType: "crontab", Grammar: "source.micro.crontab", Converted: true},
		{FileType: "justfile", Grammar: "source.just"},
		{FileType: "twig", Grammar: "text.html.twig"},
		{FileType: "gherkin", Grammar: "text.gherkin.feature"},
	}
	assert.Empty(t, addFirstLines(languages, repositoryGrammars(t)))
	assert.NotEmpty(t, languages[0].FirstLine)
	assert.Empty(t, languages[1].FirstLine, "Go's grammar has no firstLineMatch")
	assert.Empty(t, languages[2].FirstLine)
	assert.NotEmpty(t, languages[3].FirstLine, "from a vendored grammar")
	assert.Equal(t, `^(?:\{\{|\{%|\{#)`, languages[4].FirstLine)
	assert.Regexp(t, `^\^\\s\*\(\?:.*\|Feature\|.*\):$`, languages[5].FirstLine)
}

func TestVendoredGrammarsMustGiveTheirSourceAndLicence(t *testing.T) {
	dir := t.TempDir()
	grammar := `{"scopeName": "source.x", "patterns": []}`
	for name, info := range map[string]string{
		"none.json":       ``,
		"no-licence.json": `"information_for_contributors": ["Source: https://example.com/x.json"],`,
		"good.json":       `"information_for_contributors": ["Source: https://example.com/x.json", "Licence: MIT"],`,
	} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte("{"+info+grammar[1:]), 0o644))
	}
	vendored, problems := readVendoredGrammars(dir)
	assert.Len(t, problems, 2)
	require.Contains(t, vendored, "source.x")
	assert.Equal(t, "good", vendored["source.x"].name)
}

func TestVendoredGrammarsMustNotReplaceTextMates(t *testing.T) {
	dir := t.TempDir()
	go1 := `{"information_for_contributors": ["Source: x", "Licence: MIT"], "scopeName": "source.go", "patterns": []}`
	require.NoError(t, os.WriteFile(filepath.Join(dir, "go.json"), []byte(go1), 0o644))
	_, problems := readVendoredGrammars(dir)
	assert.Len(t, problems, 1)
}
