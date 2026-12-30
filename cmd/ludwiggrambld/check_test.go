package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPatternsThatCanMatchNothingAreRefused(t *testing.T) {
	for _, re := range []string{`a*`, `\b(fun|)\b`, `(x)?`, `^`, `\b[a-z]*\b`, `x|`} {
		assert.Equal(t, "can match an empty string", checkRegex(re, false), re)
	}
	assert.Empty(t, checkRegex(`$`, true), "a region's end may match nothing")
	for _, re := range []string{`a+`, `\bfun\b`, `x?y`, `^#`} {
		assert.Empty(t, checkRegex(re, false), re)
	}
}

func TestLoopsThatMatchTextInMoreThanOneWayAreRefused(t *testing.T) {
	for _, re := range []string{
		`(a+)+`,
		`(a*)*b`,
		`(a|aa)+`,
		`(a|ab|b)*c`,
		`"(\\.|[^"])*"`,
		`^([\w.:/-]+,? ?)+[,{]$`,
		`(?i)(A|ab|B)+x`,
		`([0-9]+\.?)+`,
		`(.*,)+x`,
	} {
		assert.Equal(t, "loops so that text can match it in more than one way", checkRegex(re, false), re)
	}
}

func TestLoopsThatMatchTextOneWayArePassed(t *testing.T) {
	for _, re := range []string{
		`(\d+_)*\d+`,
		`"(\\.|[^"\\])*\\?"`,
		`^[\w.:/-]+((, ?| )[\w.:/-]+)*,? ?[,{]$`,
		`\s*\s*x`,
		`[0-9]+(\.[0-9]+)*\.?`,
		`x(ab|ac)*`,
		`\b(if|else|for|while)\b`,
		`(?i)(a|b)+`,
	} {
		assert.Empty(t, checkRegex(re, false), re)
	}
}

func TestUnparsablePatternIsReported(t *testing.T) {
	assert.Contains(t, checkRegex(`(a`, false), "missing closing )")
}

func TestRE2PatternsAreRewrittenForOniguruma(t *testing.T) {
	assert.Equal(t, `[\[a]`, fromRE2(`[[a]`))
	assert.Equal(t, `[\]a]`, fromRE2(`[]a]`))
	assert.Equal(t, `[^\]a]`, fromRE2(`[^]a]`))
	assert.Equal(t, `[[:alpha:]_]`, fromRE2(`[[:alpha:]_]`))
	assert.Equal(t, `\[x\]`, fromRE2(`\[x\]`))
}

// The syntax files and grammars in the repository build without problems,
// and give a grammar for each converted file type and each vendored grammar.
func TestRepositorySyntaxFilesBuild(t *testing.T) {
	outputs, problems := build("../../syntax", "../../grammars")
	assert.Empty(t, problems)
	for _, fileType := range convertedFileTypes {
		assert.Contains(t, outputs, grammarScope(fileType)+".json.gz")
	}
	vendored, problems := readVendoredGrammars("../../grammars")
	require.Empty(t, problems)
	for scope := range vendored {
		assert.Contains(t, outputs, scope+".json.gz")
	}
	assert.Contains(t, outputs, "languages.json")
	assert.Len(t, outputs, len(convertedFileTypes)+len(vendored)+1)
}
