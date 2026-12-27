package ludwig

import (
	"strings"
	"unicode"

	"ludwig-go/internal/files"
	"ludwig-go/internal/terminal"
)

// completerFor returns what completes a reply to a prompt that asks for what
// kind names, or nil if nothing does.
func completerFor(kind Prompt) terminal.Completer {
	switch kind {
	case SpanPrompt:
		return func(reply string) []string { return namesStarting(spans.all(), reply) }
	case FramePrompt:
		return func(reply string) []string { return namesStarting(spans.frames(), reply) }
	case FilePrompt:
		return files.CompleteFileParam
	}
	return nil
}

// namesStarting returns the names in list that start with reply, read as a
// span name is: without its leading spaces, and in upper case.
func namesStarting(list func(func(*Span) bool), reply string) []string {
	prefix := strings.Map(unicode.ToUpper, strings.TrimLeft(reply, " "))
	var names []string
	for span := range list {
		if span.Name != "" && strings.HasPrefix(span.Name, prefix) {
			names = append(names, span.Name)
		}
	}
	return names
}
