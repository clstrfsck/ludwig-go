package ludwig

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/highlight"
	"ludwig-go/syntax"
)

func detectedFileType(filename string, lines ...string) string {
	contents := make([][]byte, len(lines))
	for i, line := range lines {
		contents[i] = []byte(line)
	}
	h := syntaxDetect(filename, contents)
	if h == nil {
		return ""
	}
	return h.language()
}

func TestSyntaxDetection(t *testing.T) {
	SyntaxInit(map[string]int{})
	tests := []struct {
		filename string
		lines    []string
		want     string
	}{
		{"x.go", nil, "go"},
		{"/src/project/Makefile", nil, "makefile"},
		{"x.go", []string{"#!/bin/sh"}, "go"},
		{"script", []string{"#!/bin/sh", "echo hi"}, "shell"},
		{"", []string{"#!/usr/bin/env python3"}, "python"},
		{"x.h", []string{"int f(void);"}, "c"},
		{"x.h", []string{"#pragma once", "", "class Shape {", "};"}, "c++"},
		{"x.h", []string{"#import <Foundation/Foundation.h>", "@interface Shape", "@end"}, "objective-c"},
		{"notes.txt", []string{"see https://example.com"}, "unknown"},
		{"", nil, "unknown"},
	}
	for _, tc := range tests {
		assert.Equal(t, tc.want, detectedFileType(tc.filename, tc.lines...), "%q %q", tc.filename, tc.lines)
	}
}

// Each name here fits more than one language. A file's contents decide
// between them, and the likelier language wins for a new, empty file.
func TestAmbiguousNamesAreSettledByContents(t *testing.T) {
	useMicro(t)
	SyntaxInit(map[string]int{})
	forth := []string{": square ( n -- n*n ) dup * ;", "variable counter", "10 cells allot"}
	fsharp := []string{"module Shapes", "open System", "", "// swap the order of the values", "let square x = x * x",
		"type Shape = Circle of float | Square of float", "[<EntryPoint>]",
		"let main argv = square 3 |> printfn \"%d\"; 0"}
	fixedFortran := []string{"      PROGRAM HELLO", "      INTEGER I", "      DO 10 I = 1, 3",
		"        PRINT *, 'Hello'", "   10 CONTINUE", "      END"}
	freeFortran := []string{"program shapes", "  implicit none", "  type :: point",
		"    real :: x, y", "  end type point", "  integer :: i", "  print *, 'hi'", "end program shapes"}
	perl := []string{"package Shapes::Square;", "use strict;", "use warnings;",
		"sub new { my ($class) = @_; return bless { side => 1 }, $class; }", "1;"}
	puppet := []string{"class nginx {", "  package { 'nginx':", "    ensure => installed,", "  }",
		"  service { 'nginx':", "    ensure  => running,", "    require => Package['nginx'],", "  }", "}"}
	octave := []string{"function y = square(x)", "  % Square a number", "  y = x .^ 2;",
		"endfunction", "disp(square(3))"}
	matlab := []string{"function y = square(x)", "% Square a number", "y = x .^ 2;", "end"}
	objc := []string{"#import \"Shape.h\"", "", "@implementation Shape",
		"- (double)area {", "    for (int i = 0; i < 3; i++) {}", "    return 0;", "}", "@end"}
	objcpp := []string{"#import <Foundation/Foundation.h>", "#include <vector>",
		"@interface Box : NSObject", "@property std::vector<int> items;", "@end"}
	groff := []string{".TL", "A Memo", ".AU \"A. Author\"", ".P", "Some \\fBbold\\fP text."}
	ebuild := []string{"EAPI=8", "DESCRIPTION=\"A tool\"", "SRC_URI=\"https://example.com/x.tar.gz\"",
		"SLOT=\"0\"", "KEYWORDS=\"~amd64\"", "inherit cmake"}
	tests := []struct {
		filename string
		lines    []string
		want     string
	}{
		{"x.fs", forth, "forth"},
		{"x.fs", fsharp, "fsharp"},
		{"x.fs", nil, "fsharp"},
		{"x.f", fixedFortran, "fortran"},
		{"x.f", freeFortran, "fortran"},
		{"x.f", fsharp, "fsharp"},
		{"x.f", nil, "fortran"},
		{"x.pp", perl, "perl"},
		{"x.pp", puppet, "puppet"},
		{"x.pp", nil, "puppet"},
		{"x.m", objc, "objective-c"},
		{"x.m", octave, "octave"},
		{"x.m", matlab, "octave"},
		{"x.m", nil, "objective-c"},
		{"x.mm", objcpp, "objective-c"},
		{"x.mm", groff, "groff"},
		{"x.mm", nil, "objective-c"},
		{"x.hh", []string{"class Shape {};"}, "c++"},
		{"x.hh", nil, "c++"},
		{"x.ebuild", ebuild, "ebuild"},
		{"x.ebuild", nil, "ebuild"},
		{".zprofile", []string{"export PATH=$HOME/bin:$PATH"}, "zsh"},
		{".zprofile", []string{"autoload -Uz compinit", "compinit"}, "zsh"},
	}
	for _, tc := range tests {
		assert.Equal(t, tc.want, detectedFileType(tc.filename, tc.lines...), "%q %q", tc.filename, tc.lines)
	}
}

// Only the part of a syntax file before its rules is parsed for its header
// at start-up, which must give the same header as the whole file.
func TestSyntaxHeaderPartHasTheWholeHeader(t *testing.T) {
	entries, err := syntax.Files.ReadDir(".")
	require.NoError(t, err)
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".yaml") {
			continue
		}
		data, err := syntax.Files.ReadFile(entry.Name())
		require.NoError(t, err)
		whole, err := highlight.MakeHeaderYaml(data)
		require.NoError(t, err, entry.Name())
		part, err := highlight.MakeHeaderYaml(syntaxHeaderPart(data))
		require.NoError(t, err, entry.Name())
		assert.Less(t, len(syntaxHeaderPart(data)), len(data), "%s: the header was not cut", entry.Name())
		assert.Equal(t, whole.FileType, part.FileType, entry.Name())
		for _, pair := range [][2]*regexp.Regexp{
			{whole.FileNameRegex, part.FileNameRegex},
			{whole.HeaderRegex, part.HeaderRegex},
			{whole.SignatureRegex, part.SignatureRegex},
		} {
			assert.Equal(t, fmt.Sprint(pair[0]), fmt.Sprint(pair[1]), entry.Name())
		}
	}
}

func TestSyntaxHeaderPartNeedsDetectBeforeRules(t *testing.T) {
	late := []byte("filetype: late\n\nrules:\n    - comment: \"#.*\"\n\ndetect:\n    filename: \"\\\\.late$\"\n")
	assert.Equal(t, late, syntaxHeaderPart(late))
	hdr, err := highlight.MakeHeaderYaml(syntaxHeaderPart(late))
	require.NoError(t, err)
	assert.True(t, hdr.MatchFileName("x.late"))
}

func TestSignatureIsSoughtInTheFirstLines(t *testing.T) {
	SyntaxInit(map[string]int{})
	lines := make([]string, syntaxSignatureLines)
	for i := range lines {
		lines[i] = fmt.Sprintf("int f%d(void);", i)
	}
	lines[syntaxSignatureLines-1] = "class Shape {};"
	assert.Equal(t, "c++", detectedFileType("x.h", lines...))
}

// openHighlighted reads a file of the given name and contents into a frame
// with FI, which chooses the frame's highlighter.
func openHighlighted(t *testing.T, name string, lines []string) *Frame {
	t.Helper()
	return openHighlightedWith(t, "", name, lines)
}

// openHighlightedWith is openHighlighted with options for FI before the
// file's name.
func openHighlightedWith(t *testing.T, options, name string, lines []string) *Frame {
	t.Helper()
	SyntaxInit(map[string]int{})
	frame, fs, dir, _ := fileTest(t)
	path := filepath.Join(dir, name)
	writeFile(t, path, strings.Join(lines, "\n")+"\n")
	require.True(t, fs.command(frame, CmdFileInput, LeadParamNone, 0, literalTpar(options+path), true))
	require.NotNil(t, frame.Highlighter)
	return frame
}

func TestFrameHighlighterIsChosenByTheFileContents(t *testing.T) {
	cpp := openHighlighted(t, "shape.h", []string{"#pragma once", "", "class Shape {", "};"})
	assert.Equal(t, "c++", cpp.Highlighter.language())
	classLine := cpp.FirstGroup.FirstLine.Next().Next()
	syntaxHighlightThrough(cpp, classLine)
	assert.NotEmpty(t, classLine.HlRuns, "class Shape { is highlighted")

	c := openHighlighted(t, "shape.h", []string{"int area(void);"})
	assert.Equal(t, "c", c.Highlighter.language())
}

func TestSignatureAfterTheFirstLinesIsIgnored(t *testing.T) {
	lines := make([]string, syntaxSignatureLines+1)
	for i := range syntaxSignatureLines {
		lines[i] = fmt.Sprintf("int f%d(void);", i)
	}
	lines[syntaxSignatureLines] = "class Shape {};"
	frame := openHighlighted(t, "shape.h", lines)
	assert.Equal(t, "c", frame.Highlighter.language(), "the first language the name fits")
}

func TestFileOfNoLanguageHighlightsAddresses(t *testing.T) {
	useMicro(t)
	SyntaxInit(map[string]int{})
	h := syntaxDetect("notes.txt", nil)
	require.NotNil(t, h)
	line := "see https://example.com/a, or mail ann@example.com"
	m := microHighlighter(t, h).HighlightString(line)[0]
	url := strings.Index(line, "https")
	mail := strings.Index(line, "ann@")
	assert.Equal(t, highlight.Group(0), groupAt(t, m, 0), "plain text")
	assert.Equal(t, highlight.Groups["identifier"], groupAt(t, m, url))
	assert.Equal(t, highlight.Group(0), groupAt(t, m, strings.Index(line, ", or")), "the URL ends before its comma")
	assert.Equal(t, highlight.Groups["special"], groupAt(t, m, mail))
}

func TestEveryLanguageHasASyntaxFile(t *testing.T) {
	SyntaxInit(map[string]int{})
	require.Greater(t, len(languageDefs), 150)
	require.NotNil(t, syntaxDefault)
	fileTypes := map[string]bool{}
	for _, def := range append([]*languageDef{syntaxDefault}, languageDefs...) {
		assert.NotNil(t, microDefinition(def.fileType), def.fileType)
		assert.False(t, fileTypes[def.fileType], "%s is defined twice", def.fileType)
		fileTypes[def.fileType] = true
	}
	assert.Len(t, microSyntaxFiles(), len(fileTypes), "the table has every syntax file")
}

// Twig includes HTML, which includes JavaScript in a script element; the
// JavaScript rules must reach the Twig file. As in micro, only JavaScript's
// regions, such as strings, apply inside the element, not its keywords.
func TestIncludedSyntaxIsIncludedAtAnyDepth(t *testing.T) {
	useMicro(t)
	SyntaxInit(map[string]int{})
	h := syntaxDetect("x.twig", nil)
	require.NotNil(t, h)
	line := "<script>s = 'abc';</script>"
	matches := microHighlighter(t, h).HighlightString(line)[0]
	assert.Equal(t, highlight.Groups["constant.string"], groupAt(t, matches, 13), "%q: a JavaScript string", line)
}

// Groups are registered as syntax files are parsed, after the colour table
// is first built, and must still get the scheme's styles.
func TestGroupsOfLaterSyntaxFilesGetStyles(t *testing.T) {
	useMicro(t)
	SyntaxInit(map[string]int{"default": 1, "indent-char": 42})
	t.Cleanup(func() { SyntaxInit(map[string]int{}) })
	require.NotNil(t, syntaxDetect("x.sql", nil))
	g, ok := highlight.Groups["indent-char.whitespace"]
	require.True(t, ok)
	assert.Equal(t, 42, syntaxColorLookup[g], "indent-char.whitespace takes indent-char's style")
}

func microHighlighter(t *testing.T, h syntaxEngine) *highlight.Highlighter {
	t.Helper()
	micro, ok := h.(*microEngine)
	require.True(t, ok, "%s is highlighted by micro's highlighter", h.language())
	return micro.h
}

// groupAt returns the group a line is drawn in at pos: that of the last
// change at or before it.
func groupAt(t *testing.T, m highlight.LineMatch, pos int) highlight.Group {
	t.Helper()
	last := -1
	for p := range m {
		if p <= pos && p > last {
			last = p
		}
	}
	require.GreaterOrEqual(t, last, 0, "no group starts at or before %d", pos)
	return m[last]
}
