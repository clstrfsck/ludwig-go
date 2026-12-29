package editorconfig

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// matches reports whether glob, the name of a section, matches name, which is
// relative to the directory of the .editorconfig file and starts with a slash.
func matches(glob, name string) bool {
	if len(glob) > maxSectionLength {
		return false
	}
	t := newTranslator(glob)
	expr := t.translate(0, len(t.glob), true)
	switch {
	case strings.HasPrefix(glob, "/"):
	case t.hasSlash:
		expr = "/" + expr
	default:
		expr = "/(?:.*/)?" + expr
	}
	re, err := regexp.Compile("(?s)^" + expr + "$")
	if err != nil {
		return false
	}
	found := re.FindStringSubmatch(name)
	if found == nil {
		return false
	}
	for i, r := range t.ranges {
		if number := found[i+1]; number != "" && !r.includes(number) {
			return false
		}
	}
	return true
}

// numberRange is the numbers that {from..to} matches.
type numberRange struct{ from, to int }

func (r numberRange) includes(number string) bool {
	n, err := strconv.Atoi(number)
	return err == nil && strconv.Itoa(n) == number && r.from <= n && n <= r.to
}

var numberRangeForm = regexp.MustCompile(`^([+-]?\d+)\.\.([+-]?\d+)$`)

// translator turns a glob into a regular expression. That matches in time in
// proportion to the length of the name, whatever the glob.
type translator struct {
	glob []rune
	// classEnds has, for each [ that starts a set of characters, where its ]
	// is.
	classEnds map[int]int
	// braceEnds has, for each { that has a }, where that is, and commas the
	// commas between them that are not in braces of their own.
	braceEnds map[int]int
	commas    map[int][]int

	hasSlash bool
	// ranges are those of the expression's capturing groups, in order.
	ranges []numberRange
}

func newTranslator(glob string) *translator {
	t := &translator{
		glob:      []rune(glob),
		classEnds: map[int]int{},
		braceEnds: map[int]int{},
		commas:    map[int][]int{},
	}
	t.findClasses()
	t.findBraces()
	return t
}

// findClasses pairs each [ with the next ]. One with nothing before that, or
// with a slash, is an ordinary character.
func (t *translator) findClasses() {
	open := -1
	for i := 0; i < len(t.glob); i++ {
		switch t.glob[i] {
		case '\\':
			i++
		case '/':
			open = -1
		case '[':
			if open < 0 {
				open = i
			}
		case ']':
			if open >= 0 && t.classStart(open) < i {
				t.classEnds[open] = i
			}
			open = -1
		}
	}
}

// classStart returns where the characters of the set that starts at open are,
// after any ! there.
func (t *translator) classStart(open int) int {
	if open+1 < len(t.glob) && t.glob[open+1] == '!' {
		return open + 2
	}
	return open + 1
}

func (t *translator) findBraces() {
	var open []int
	for i := 0; i < len(t.glob); i++ {
		switch t.glob[i] {
		case '\\':
			i++
		case '[':
			if end, ok := t.classEnds[i]; ok {
				i = end
			}
		case '{':
			open = append(open, i)
		case ',':
			if len(open) > 0 {
				innermost := open[len(open)-1]
				t.commas[innermost] = append(t.commas[innermost], i)
			}
		case '}':
			if len(open) > 0 {
				t.braceEnds[open[len(open)-1]] = i
				open = open[:len(open)-1]
			}
		}
	}
}

// translate returns a regular expression for the part of the glob in [from, to).
// afterSlash is whether that follows a slash, or the one that matches puts
// before a glob with none at its start.
func (t *translator) translate(from, to int, afterSlash bool) string {
	var expr strings.Builder
	for i := from; i < to; i++ {
		startsName := i == from && afterSlash || i > from && t.glob[i-1] == '/'
		if startsName && i+2 < to && string(t.glob[i:i+3]) == "**/" {
			t.hasSlash = true
			i += 2
			expr.WriteString("(?:.*/)?")
			continue
		}
		switch c := t.glob[i]; c {
		case '\\':
			if i+1 < to {
				i++
			}
			expr.WriteString(quote(t.glob[i]))
		case '*':
			if i+1 < to && t.glob[i+1] == '*' {
				i++
				expr.WriteString(".*")
			} else {
				expr.WriteString("[^/]*")
			}
		case '?':
			expr.WriteString("[^/]")
		case '/':
			t.hasSlash = true
			expr.WriteByte('/')
		case '[':
			end, ok := t.classEnds[i]
			if !ok {
				expr.WriteString(quote(c))
				continue
			}
			expr.WriteString(t.class(i, end))
			i = end
		case '{':
			end, ok := t.braceEnds[i]
			if !ok {
				expr.WriteString(quote(c))
				continue
			}
			expr.WriteString(t.braces(i, end, startsName))
			i = end
		default:
			expr.WriteString(quote(c))
		}
	}
	return expr.String()
}

func quote(c rune) string {
	return regexp.QuoteMeta(string(c))
}

// class returns the expression for the set of characters from the [ at open to
// the ] at end.
func (t *translator) class(open, end int) string {
	var expr strings.Builder
	expr.WriteByte('[')
	start := t.classStart(open)
	if start > open+1 {
		expr.WriteByte('^')
	}
	next := func(i int) (rune, int) {
		if t.glob[i] == '\\' && i+1 < end {
			i++
		}
		return t.glob[i], i + 1
	}
	for i := start; i < end; {
		var first, last rune
		first, i = next(i)
		last = first
		if i+1 < end && t.glob[i] == '-' {
			last, i = next(i + 1)
		}
		fmt.Fprintf(&expr, `\x{%x}-\x{%x}`, first, last)
	}
	expr.WriteByte(']')
	return expr.String()
}

// braces returns the expression for what is from the { at open to the } at end:
// a choice, if there are commas, or a range of numbers. Any other braces are
// ordinary characters. afterSlash is as for translate.
func (t *translator) braces(open, end int, afterSlash bool) string {
	commas := t.commas[open]
	if len(commas) == 0 {
		if r, ok := parseRange(string(t.glob[open+1 : end])); ok {
			t.ranges = append(t.ranges, r)
			return `([+-]?\d+)`
		}
		return `\{` + t.translate(open+1, end, false) + `\}`
	}
	var choices []string
	start := open + 1
	for _, comma := range append(commas, end) {
		choices = append(choices, t.translate(start, comma, afterSlash))
		start = comma + 1
	}
	return "(?:" + strings.Join(choices, "|") + ")"
}

func parseRange(s string) (numberRange, bool) {
	ends := numberRangeForm.FindStringSubmatch(s)
	if ends == nil {
		return numberRange{}, false
	}
	from, errFrom := strconv.Atoi(ends[1])
	to, errTo := strconv.Atoi(ends[2])
	return numberRange{from, to}, errFrom == nil && errTo == nil
}
