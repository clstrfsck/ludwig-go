package ludwig

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
		{"x.f", fixedFortran, "fortran-fixed-form"},
		{"x.f", freeFortran, "fortran"},
		{"x.f", fsharp, "fsharp"},
		{"x.f", nil, "fortran-fixed-form"},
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
	SyntaxInit(textMateTestStyles)
	t.Cleanup(func() { SyntaxInit(map[string]int{}) })
	h := syntaxDetect("notes.txt", nil)
	require.NotNil(t, h)
	assert.Equal(t, "unknown", h.language())
	frame, line := contentLineInFrame("see https://example.com/a, or mail ann@example.com")
	syntaxHighlightFrame(frame, h)
	assert.Equal(t, []string{"- see ", "underlined https://example.com/a", "- , or mail ", "underlined ann@example.com"},
		textMateSpans(line), "the URL ends before its comma")
}

// Twig includes HTML, which includes JavaScript in a script element; the
// JavaScript rules must reach the Twig file.
func TestIncludedGrammarIsIncludedAtAnyDepth(t *testing.T) {
	SyntaxInit(textMateTestStyles)
	t.Cleanup(func() { SyntaxInit(map[string]int{}) })
	h := syntaxDetect("x.twig", nil)
	require.NotNil(t, h)
	frame, line := contentLineInFrame("<script>s = 'abc';</script>")
	syntaxHighlightFrame(frame, h)
	assert.Contains(t, textMateSpans(line), "constant.string 'abc'", "a JavaScript string")
}
