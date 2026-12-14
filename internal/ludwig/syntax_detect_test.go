package ludwig

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/highlight"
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
	return h.Def.FileType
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

func TestSignatureIsSoughtInTheFirstLines(t *testing.T) {
	SyntaxInit(map[string]int{})
	lines := make([]string, syntaxSignatureLines)
	for i := range lines {
		lines[i] = fmt.Sprintf("int f%d(void);", i)
	}
	lines[syntaxSignatureLines-1] = "class Shape {};"
	assert.Equal(t, "c++", detectedFileType("x.h", lines...))
}

func TestEverySyntaxFileLoads(t *testing.T) {
	SyntaxInit(map[string]int{})
	require.Greater(t, len(syntaxFiles), 150)
	require.NotNil(t, syntaxDefault)
	fileTypes := map[string]bool{}
	for _, sf := range append([]*syntaxFile{syntaxDefault}, syntaxFiles...) {
		assert.NotNil(t, sf.definition(), sf.header.FileType)
		assert.False(t, fileTypes[sf.header.FileType], "%s is defined twice", sf.header.FileType)
		fileTypes[sf.header.FileType] = true
	}
}

// Twig includes HTML, which includes JavaScript in a script element; the
// JavaScript rules must reach the Twig file. As in micro, only JavaScript's
// regions, such as strings, apply inside the element, not its keywords.
func TestIncludedSyntaxIsIncludedAtAnyDepth(t *testing.T) {
	SyntaxInit(map[string]int{})
	h := syntaxDetect("x.twig", nil)
	require.NotNil(t, h)
	line := "<script>s = 'abc';</script>"
	matches := h.HighlightString(line)[0]
	assert.Equal(t, highlight.Groups["constant.string"], groupAt(matches, 13), "%q: a JavaScript string", line)
}

// Groups are registered as syntax files are parsed, after the colour table
// is first built, and must still get the scheme's styles.
func TestGroupsOfLaterSyntaxFilesGetStyles(t *testing.T) {
	SyntaxInit(map[string]int{"default": 1, "indent-char": 42})
	t.Cleanup(func() { SyntaxInit(map[string]int{}) })
	require.NotNil(t, syntaxDetect("x.sql", nil))
	g, ok := highlight.Groups["indent-char.whitespace"]
	require.True(t, ok)
	assert.Equal(t, 42, syntaxColorLookup[g], "indent-char.whitespace takes indent-char's style")
}

func groupAt(m highlight.LineMatch, pos int) highlight.Group {
	last := -1
	for p := range m {
		if p <= pos && p > last {
			last = p
		}
	}
	return m[last]
}
