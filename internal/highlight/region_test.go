package highlight

import (
	"strings"
	"testing"
)

func testHighlighter(t *testing.T, syntax string) *Highlighter {
	t.Helper()
	f, err := ParseFile([]byte(syntax))
	if err != nil {
		t.Fatalf("ParseFile: %v", err)
	}
	def, err := ParseDef(f, &Header{})
	if err != nil {
		t.Fatalf("ParseDef: %v", err)
	}
	return NewHighlighter(def)
}

// groupAt returns the group a line is drawn in at pos: that of the last
// change at or before it.
func groupAt(t *testing.T, m LineMatch, pos int) Group {
	t.Helper()
	last := -1
	for p := range m {
		if p <= pos && p > last {
			last = p
		}
	}
	if last < 0 {
		t.Fatalf("no group starts at or before %d", pos)
	}
	return m[last]
}

// The rules inside a region must be applied no matter where on the line the
// region begins. The end match is located in the region's own slice of the
// line, so its index must not be compared against the region's absolute start
// offset: when the two happened to be equal, every rule inside the region was
// skipped and the contents were left with the region's own group.
const regionSyntax = `filetype: test

detect:
    filename: "\\.test$"

rules:
    - comment:
        start: "//"
        end: "$"
        rules:
            - todo: "TODO"
`

func TestRegionRulesAppliedAtAnyStartOffset(t *testing.T) {
	for prefix := range 24 {
		line := strings.Repeat("x", prefix) + "// TODO"
		h := testHighlighter(t, regionSyntax)
		matches := h.HighlightString(line)

		g, ok := matches[0][prefix+3]
		if !ok || g != Groups["todo"] {
			t.Errorf("prefix %d: %q: todo inside the comment was not highlighted", prefix, line)
		}
	}
}

// The rules inside a region must be applied even if it contains a nested region.
const nestedRegionSyntax = `filetype: test

detect:
    filename: "\\.test$"

rules:
    - comment:
        start: "//"
        end: "$"
        rules:
            - todo: "TODO"
            - comment:
                start: "<"
                end: ">"
                rules:
                    - error: "FIXME"
`

func TestRegionRulesApplyWithNestedRegion(t *testing.T) {
	line := "xxx // TODO < FIXME > "
	h := testHighlighter(t, nestedRegionSyntax)
	matches := h.HighlightString(line)

	g, ok := matches[0][7]
	if !ok || g != Groups["todo"] {
		t.Errorf("%q: todo inside the comment was not highlighted", line)
	}
	if got := groupAt(t, matches[0], 15); got != Groups["error"] {
		t.Errorf("%q: FIXME inside the nested region was not highlighted", line)
	}
}

// A nested region must not stop the rest of its parent from being
// highlighted, as in an HTML tag with a quoted attribute before another.
const tagSyntax = `filetype: test

detect:
    filename: "\\.test$"

rules:
    - symbol.tag:
        start: "<"
        end: ">"
        rules:
            - identifier: "\\b[a-z]+="
            - constant.string:
                start: "\""
                end: "\""
`

func TestRegionRulesApplyAfterNestedRegion(t *testing.T) {
	line := `<a style="abcd" size=5>`
	h := testHighlighter(t, tagSyntax)
	matches := h.HighlightString(line)

	for _, pos := range []int{3, 16} {
		if got := groupAt(t, matches[0], pos); got != Groups["identifier"] {
			t.Errorf("%q: attribute at %d was not highlighted", line, pos)
		}
	}
	if got := groupAt(t, matches[0], 11); got != Groups["constant.string"] {
		t.Errorf("%q: the quoted value was not highlighted", line)
	}
}

// Rules inside a region see only the region, so "$" matches at its end.
const regionEndSyntax = `filetype: test

detect:
    filename: "\\.test$"

rules:
    - constant:
        start: "\\("
        end: "\\)"
        rules:
            - todo: "b$"
`

func TestDollarMatchesTheEndOfARegion(t *testing.T) {
	line := "(ab) b"
	h := testHighlighter(t, regionEndSyntax)
	matches := h.HighlightString(line)

	if got := groupAt(t, matches[0], 2); got != Groups["todo"] {
		t.Errorf("%q: b at the end of the region was not highlighted", line)
	}
	if got := groupAt(t, matches[0], 5); got == Groups["todo"] {
		t.Errorf("%q: b outside the region was highlighted", line)
	}
}
