package textmate

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/dlclark/regexp2"
)

// matchTimeout bounds a single regex search, so that a grammar with a
// pathological pattern cannot hang the editor.
const matchTimeout = 50 * time.Millisecond

// posixClasses maps Oniguruma's POSIX bracket names to .NET class contents.
var posixClasses = map[string]string{
	"alnum":  `\p{L}\p{M}\p{Nd}`,
	"alpha":  `\p{L}\p{M}`,
	"ascii":  `\x00-\x7F`,
	"blank":  `\p{Zs}\t`,
	"cntrl":  `\p{Cc}`,
	"digit":  `0-9`,
	"graph":  `\p{L}\p{M}\p{N}\p{P}\p{S}`,
	"lower":  `\p{Ll}`,
	"print":  `\p{L}\p{M}\p{N}\p{P}\p{S}\p{Zs}`,
	"punct":  `\p{P}\p{S}`,
	"space":  `\s`,
	"upper":  `\p{Lu}`,
	"word":   `\w`,
	"xdigit": `0-9A-Fa-f`,
}

// propertyNames maps Oniguruma property names that .NET does not know,
// lower-cased: Oniguruma ignores their case.
var propertyNames = map[string]string{
	"alpha": `\p{L}\p{M}`, "alnum": `\p{L}\p{M}\p{Nd}`, "digit": `\p{Nd}`,
	"upper": `\p{Lu}`, "lower": `\p{Ll}`, "space": `\s`, "word": `\w`,
	"punct": `\p{P}`, "print": `\P{C}`, "graph": `\P{C}`, "xdigit": `0-9A-Fa-f`,
	"latin": `\p{IsBasicLatin}\p{IsLatin-1Supplement}\p{IsLatinExtended-A}\p{IsLatinExtended-B}`,
	"han":   `\p{IsCJKUnifiedIdeographs}`,
}

// callDepth is how deeply a recursive subexpression call, \g<name>, is
// expanded: .NET has no recursion, and grammars use it only for nesting
// such as brackets within brackets.
const callDepth = 4

// translate rewrites an Oniguruma pattern, as TextMate grammars use, into
// the .NET syntax regexp2 accepts.
func translate(src string) (string, error) {
	src, err := expandCalls(src)
	if err != nil {
		return "", err
	}
	t := translator{src: src, names: map[string]int{}}
	return t.run()
}

type translator struct {
	src       string
	pos       int
	out       strings.Builder
	atomStart int // where in out the last quantifiable atom starts, or -1
	groups    []int
	extended  bool
	captures  int
	names     map[string]int
}

func (t *translator) run() (string, error) {
	t.atomStart = -1
	for t.pos < len(t.src) {
		c := t.src[t.pos]
		switch {
		case c == '\\':
			start := t.out.Len()
			if err := t.escape(false); err != nil {
				return "", err
			}
			t.atomStart = start
		case c == '[':
			start := t.out.Len()
			if err := t.class(); err != nil {
				return "", err
			}
			t.atomStart = start
		case c == '(':
			if err := t.openGroup(); err != nil {
				return "", err
			}
		case c == ')':
			if len(t.groups) == 0 {
				return "", fmt.Errorf("unbalanced )")
			}
			t.out.WriteByte(')')
			t.pos++
			t.atomStart = t.groups[len(t.groups)-1]
			t.groups = t.groups[:len(t.groups)-1]
		case c == '*' || c == '+' || c == '?':
			t.out.WriteByte(c)
			t.pos++
			t.quantified()
		case c == '{' && t.isInterval():
			end := strings.IndexByte(t.src[t.pos:], '}')
			lo, hi, comma := strings.Cut(t.src[t.pos+1:t.pos+end], ",")
			t.pos += end + 1
			l, errL := strconv.Atoi(lo)
			h, errH := strconv.Atoi(hi)
			if comma && errL == nil && errH == nil && l > h && t.atomStart >= 0 {
				// Oniguruma reads {n,m} with n > m as a possessive {m,n}.
				fmt.Fprintf(&t.out, "{%d,%d}", h, l)
				str := t.out.String()
				t.out.Reset()
				t.out.WriteString(str[:t.atomStart])
				t.out.WriteString("(?>")
				t.out.WriteString(str[t.atomStart:])
				t.out.WriteByte(')')
				t.atomStart = -1
				continue
			}
			t.out.WriteString(t.src[t.pos-end-1 : t.pos])
			t.quantified()
		case t.extended && c == '#':
			end := strings.IndexByte(t.src[t.pos:], '\n')
			if end < 0 {
				end = len(t.src) - t.pos
			}
			t.out.WriteString(t.src[t.pos : t.pos+end])
			t.pos += end
		case t.extended && (c == ' ' || c == '\t' || c == '\n' || c == '\r'):
			t.out.WriteByte(c)
			t.pos++
		default:
			t.atomStart = t.out.Len()
			t.out.WriteByte(c)
			t.pos++
		}
	}
	if len(t.groups) != 0 {
		return "", fmt.Errorf("unbalanced (")
	}
	return t.out.String(), nil
}

// quantified follows a quantifier just written: a lazy ? is kept, and a
// possessive + becomes an atomic group around the atom and its quantifier.
func (t *translator) quantified() {
	if t.pos < len(t.src) && t.src[t.pos] == '?' {
		t.out.WriteByte('?')
		t.pos++
	} else if t.pos < len(t.src) && t.src[t.pos] == '+' && t.atomStart >= 0 {
		s := t.out.String()
		t.out.Reset()
		t.out.WriteString(s[:t.atomStart])
		t.out.WriteString("(?>")
		t.out.WriteString(s[t.atomStart:])
		t.out.WriteByte(')')
		t.pos++
	}
	if t.atomStart >= 0 && t.pos < len(t.src) && (strings.IndexByte("*+?", t.src[t.pos]) >= 0 || t.src[t.pos] == '{' && t.isInterval()) {
		// Oniguruma lets a quantifier apply to a quantified atom; .NET
		// needs the group made explicit.
		s := t.out.String()
		t.out.Reset()
		t.out.WriteString(s[:t.atomStart])
		t.out.WriteString("(?:")
		t.out.WriteString(s[t.atomStart:])
		t.out.WriteByte(')')
		return
	}
	t.atomStart = -1
}

func (t *translator) isInterval() bool {
	end := strings.IndexByte(t.src[t.pos:], '}')
	if end < 2 {
		return false
	}
	body := t.src[t.pos+1 : t.pos+end]
	lo, hi, comma := strings.Cut(body, ",")
	if lo == "" && !comma {
		return false
	}
	for _, part := range []string{lo, hi} {
		for _, r := range part {
			if r < '0' || r > '9' {
				return false
			}
		}
	}
	return lo != "" || hi != ""
}

func (t *translator) openGroup() error {
	t.groups = append(t.groups, t.out.Len())
	rest := t.src[t.pos:]
	switch {
	case strings.HasPrefix(rest, "(?#"):
		end := strings.IndexByte(rest, ')')
		if end < 0 {
			return fmt.Errorf("unterminated comment")
		}
		t.pos += end + 1
		t.groups = t.groups[:len(t.groups)-1]
		return nil
	case strings.HasPrefix(rest, "(?~"):
		return fmt.Errorf("absent operator (?~")
	case strings.HasPrefix(rest, "(?<") && len(rest) > 3 && rest[3] != '=' && rest[3] != '!':
		// .NET numbers named groups after the others, but TextMate captures
		// count all groups from the left, so a named group becomes a plain
		// one and references to it use its number.
		end := strings.IndexByte(rest, '>')
		if end < 0 {
			return fmt.Errorf("unterminated group name")
		}
		t.captures++
		t.names[rest[3:end]] = t.captures
		t.out.WriteByte('(')
		t.pos += end + 1
		return nil
	case strings.HasPrefix(rest, "(?") && len(rest) > 2 && isFlag(rest[2]):
		// Inline options. Oniguruma's m is .NET's s: dot matches newline.
		i := 2
		for i < len(rest) && (isFlag(rest[i]) || rest[i] == '-') {
			i++
		}
		flags := strings.ReplaceAll(rest[2:i], "m", "s")
		if strings.Contains(rest[2:i], "x") && !strings.Contains(rest[2:i], "-x") {
			t.extended = true
		}
		t.out.WriteString("(?" + flags)
		t.pos += i
		if i < len(rest) && rest[i] == ')' {
			// (?x) on its own applies to the rest of the enclosing group.
			t.out.WriteByte(')')
			t.pos++
			t.groups = t.groups[:len(t.groups)-1]
		}
		return nil
	}
	if !strings.HasPrefix(rest, "(?") {
		t.captures++
	}
	t.out.WriteByte('(')
	t.pos++
	return nil
}

func isFlag(c byte) bool { return c == 'i' || c == 'm' || c == 'x' || c == 's' }

// escape copies or rewrites the escape at t.pos.
func (t *translator) escape(inClass bool) error {
	if t.pos+1 >= len(t.src) {
		return fmt.Errorf("trailing backslash")
	}
	c := t.src[t.pos+1]
	switch c {
	case 'h':
		t.pos += 2
		if inClass {
			t.out.WriteString("0-9a-fA-F")
		} else {
			t.out.WriteString("[0-9a-fA-F]")
		}
	case 'H':
		if inClass {
			return fmt.Errorf(`\H in a class`)
		}
		t.pos += 2
		t.out.WriteString("[^0-9a-fA-F]")
	case 'x':
		if t.pos+2 < len(t.src) && t.src[t.pos+2] == '{' {
			end := strings.IndexByte(t.src[t.pos:], '}')
			if end < 0 {
				return fmt.Errorf(`unterminated \x{`)
			}
			n, err := strconv.ParseUint(t.src[t.pos+3:t.pos+end], 16, 32)
			if err != nil || n > 0x10FFFF {
				return fmt.Errorf(`unsupported \x{%s}`, t.src[t.pos+3:t.pos+end])
			}
			writeRune(&t.out, rune(n))
			t.pos += end + 1
			return nil
		}
		t.out.WriteString(t.src[t.pos : t.pos+2])
		t.pos += 2
	case 'p', 'P':
		if t.pos+2 < len(t.src) && t.src[t.pos+2] == '{' {
			end := strings.IndexByte(t.src[t.pos:], '}')
			if end < 0 {
				return fmt.Errorf(`unterminated \p{`)
			}
			name := t.src[t.pos+3 : t.pos+end]
			negated := c == 'P' || strings.HasPrefix(name, "^")
			name = strings.TrimPrefix(name, "^")
			if mapped, ok := propertyNames[strings.ToLower(name)]; ok {
				switch {
				case negated && inClass:
					return fmt.Errorf(`negated \p{%s} in a class`, name)
				case negated:
					t.out.WriteString("[^" + mapped + "]")
				case inClass:
					t.out.WriteString(mapped)
				default:
					t.out.WriteString("[" + mapped + "]")
				}
			} else {
				letter := "p"
				if negated {
					letter = "P"
				}
				t.out.WriteString(`\` + letter + "{" + name + "}")
			}
			t.pos += end + 1
			return nil
		}
		t.out.WriteString(t.src[t.pos : t.pos+2])
		t.pos += 2
	case 'k':
		end := strings.IndexByte(t.src[t.pos:], '>')
		if t.pos+2 >= len(t.src) || t.src[t.pos+2] != '<' || end < 0 {
			return fmt.Errorf(`malformed \k`)
		}
		name := t.src[t.pos+3 : t.pos+end]
		n, ok := t.names[name]
		if !ok {
			if _, err := strconv.Atoi(name); err != nil {
				return fmt.Errorf(`\k<%s> before its group`, name)
			}
			n, _ = strconv.Atoi(name)
		}
		fmt.Fprintf(&t.out, `(?:\%d)`, n)
		t.pos += end + 1
	case 'N':
		if inClass {
			return fmt.Errorf(`\N in a class`)
		}
		t.out.WriteString(`[^\n]`)
		t.pos += 2
	case 'K', 'X', 'R', 'O', 'y', 'Y':
		return fmt.Errorf(`unsupported \%c`, c)
	default:
		t.out.WriteString(t.src[t.pos : t.pos+2])
		t.pos += 2
	}
	return nil
}

// class copies a character class, flattening Oniguruma's nested classes and
// POSIX brackets into a single .NET class.
func (t *translator) class() error {
	t.out.WriteByte('[')
	t.pos++
	if t.pos < len(t.src) && t.src[t.pos] == '^' {
		t.out.WriteByte('^')
		t.pos++
	}
	if t.pos < len(t.src) && t.src[t.pos] == ']' {
		t.out.WriteString(`\]`)
		t.pos++
	}
	depth := 1
	for t.pos < len(t.src) {
		c := t.src[t.pos]
		switch {
		case c == '\\':
			if err := t.escape(true); err != nil {
				return err
			}
		case c == '[' && strings.HasPrefix(t.src[t.pos:], "[:"):
			end := strings.Index(t.src[t.pos:], ":]")
			if end < 0 {
				return fmt.Errorf("unterminated POSIX class")
			}
			name := t.src[t.pos+2 : t.pos+end]
			if strings.HasPrefix(name, "^") {
				return fmt.Errorf("negated POSIX class [:%s:]", name)
			}
			mapped, ok := posixClasses[name]
			if !ok {
				return fmt.Errorf("unknown POSIX class [:%s:]", name)
			}
			t.out.WriteString(mapped)
			t.pos += end + 2
		case c == '[' && strings.HasPrefix(t.src[t.pos:], "[^"):
			end := strings.IndexByte(t.src[t.pos:], ']')
			if end < 0 {
				return fmt.Errorf("unterminated nested class")
			}
			complement, err := complementRanges(t.src[t.pos+2 : t.pos+end])
			if err != nil {
				return err
			}
			t.out.WriteString(complement)
			t.pos += end + 1
		case c == '[':
			depth++
			t.pos++
		case c == ']':
			depth--
			t.pos++
			if depth == 0 {
				t.out.WriteByte(']')
				return nil
			}
		case c == '&' && strings.HasPrefix(t.src[t.pos:], "&&"):
			return fmt.Errorf("class intersection &&")
		case c == '-' && strings.HasPrefix(t.src[t.pos:], "-["):
			t.out.WriteString(`\-`)
			t.pos++
		default:
			t.out.WriteByte(c)
			t.pos++
		}
	}
	return fmt.Errorf("unterminated class")
}

// regex is a pattern from a grammar, compiled on first use. A pattern that
// uses \G or \A is compiled in variants with those anchors allowed or
// replaced by something that never matches, as vscode-textmate does.
type regex struct {
	src      string
	hasG     bool
	hasA     bool
	variants [4]*regexp2.Regexp
	err      error
	compiled [4]bool
}

func newRegex(src string) *regex {
	return &regex{src: src, hasG: hasEscape(src, 'G'), hasA: hasEscape(src, 'A')}
}

// hasEscape reports whether src has an unescaped \c.
func hasEscape(src string, c byte) bool {
	for i := 0; i+1 < len(src); i++ {
		if src[i] == '\\' {
			if src[i+1] == c {
				return true
			}
			i++
		}
	}
	return false
}

func replaceEscape(src string, c byte, with string) string {
	var b strings.Builder
	for i := 0; i < len(src); i++ {
		if src[i] == '\\' && i+1 < len(src) {
			if src[i+1] == c {
				b.WriteString(with)
			} else {
				b.WriteString(src[i : i+2])
			}
			i++
			continue
		}
		b.WriteByte(src[i])
	}
	return b.String()
}

// get returns the variant for whether \G and \A may match here.
func (r *regex) get(allowG, allowA bool) (*regexp2.Regexp, error) {
	allowG = allowG || !r.hasG
	allowA = allowA || !r.hasA
	i := 0
	if allowG {
		i |= 1
	}
	if allowA {
		i |= 2
	}
	if !r.compiled[i] {
		r.compiled[i] = true
		src := r.src
		if !allowG {
			src = replaceEscape(src, 'G', `￿`)
		}
		if !allowA {
			src = replaceEscape(src, 'A', `￿`)
		}
		translated, err := translate(src)
		if err == nil {
			var re *regexp2.Regexp
			re, err = regexp2.Compile(translated, regexp2.None)
			if err == nil {
				re.MatchTimeout = matchTimeout
				r.variants[i] = re
			}
		}
		if err != nil {
			r.err = err
		}
	}
	return r.variants[i], r.err
}

// CheckPattern reports whether a grammar pattern can be translated and
// compiled. Back-references to a begin pattern are checked as literal text.
func CheckPattern(src string) error {
	src = replaceBackrefs(src)
	_, err := newRegex(src).get(true, true)
	return err
}

func replaceBackrefs(src string) string {
	var b strings.Builder
	for i := 0; i < len(src); i++ {
		if src[i] == '\\' && i+1 < len(src) {
			if src[i+1] >= '1' && src[i+1] <= '9' {
				b.WriteString("x")
			} else {
				b.WriteString(src[i : i+2])
			}
			i++
			continue
		}
		b.WriteByte(src[i])
	}
	return b.String()
}

// writeRune writes r as a pattern character: escaped below U+10000, and as
// itself above, which regexp2 accepts as it matches runes.
func writeRune(b *strings.Builder, r rune) {
	if r <= 0xFFFF {
		fmt.Fprintf(b, `\u%04X`, r)
	} else {
		b.WriteRune(r)
	}
}

// complementRanges turns the body of a negated class nested in another,
// which .NET cannot express, into the ranges it matches. Only bodies of
// plain characters and ranges are handled.
func complementRanges(body string) (string, error) {
	var chars []rune
	src := []rune(body)
	for i := 0; i < len(src); i++ {
		c := src[i]
		if c == '\\' {
			if i+1 >= len(src) {
				return "", fmt.Errorf("trailing backslash")
			}
			switch src[i+1] {
			case 'x':
				j := i + 2
				hex := ""
				if j < len(src) && src[j] == '{' {
					k := j + 1
					for k < len(src) && src[k] != '}' {
						k++
					}
					hex = string(src[j+1 : k])
					i = k
				} else if j+2 <= len(src) {
					hex = string(src[j : j+2])
					i = j + 1
				}
				n, err := strconv.ParseUint(hex, 16, 32)
				if err != nil {
					return "", fmt.Errorf("negated nested class")
				}
				c = rune(n)
			case 'u':
				if i+6 > len(src) {
					return "", fmt.Errorf("negated nested class")
				}
				n, err := strconv.ParseUint(string(src[i+2:i+6]), 16, 32)
				if err != nil {
					return "", fmt.Errorf("negated nested class")
				}
				c = rune(n)
				i += 5
			case 't':
				c, i = '\t', i+1
			case 'n':
				c, i = '\n', i+1
			default:
				if isWordByte(src[i+1]) {
					return "", fmt.Errorf("negated nested class with \\%c", src[i+1])
				}
				c, i = src[i+1], i+1
			}
		}
		chars = append(chars, c)
	}
	type span struct{ lo, hi rune }
	var spans []span
	for i := 0; i < len(chars); i++ {
		if i+2 < len(chars) && chars[i+1] == '-' {
			spans = append(spans, span{chars[i], chars[i+2]})
			i += 2
		} else {
			spans = append(spans, span{chars[i], chars[i]})
		}
	}
	slices.SortFunc(spans, func(a, b span) int { return int(a.lo - b.lo) })
	var b strings.Builder
	next := rune(0)
	emit := func(lo, hi rune) {
		writeRune(&b, lo)
		if hi > lo {
			b.WriteByte('-')
			writeRune(&b, hi)
		}
	}
	for _, sp := range spans {
		if sp.lo > next {
			emit(next, sp.lo-1)
		}
		next = max(next, sp.hi+1)
	}
	if next <= 0x10FFFF {
		emit(next, 0x10FFFF)
	}
	return b.String(), nil
}

func isWordByte(r rune) bool {
	return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9'
}

// expandCalls replaces each subexpression call, \g<name>, with the body of
// the named group, nested to callDepth, beyond which it cannot match.
func expandCalls(src string) (string, error) {
	if !strings.Contains(src, `\g<`) {
		return src, nil
	}
	bodies := namedGroups(src)
	var expand func(s string, depth int) (string, error)
	expand = func(s string, depth int) (string, error) {
		var b strings.Builder
		err := scanPattern(s, func(i int, inClass bool) int {
			if !inClass && strings.HasPrefix(s[i:], `\g<`) {
				end := strings.IndexByte(s[i:], '>')
				name := s[i+3 : i+end]
				body, ok := bodies[name]
				if !ok {
					return -1
				}
				if depth == 0 {
					b.WriteString("(?!)")
				} else {
					inner, err := expand(decapture(body), depth-1)
					if err != nil {
						return -1
					}
					b.WriteString("(?:" + inner + ")")
				}
				return i + end + 1
			}
			return 0
		}, &b)
		return b.String(), err
	}
	return expand(src, callDepth)
}

// scanPattern walks an Oniguruma pattern, calling at for each position
// outside escapes, with whether it is in a class. at returns the position
// to continue from having written its own output, 0 to copy the character,
// or -1 to fail.
func scanPattern(s string, at func(i int, inClass bool) int, b *strings.Builder) error {
	depth := 0
	for i := 0; i < len(s); {
		if next := at(i, depth > 0); next < 0 {
			return fmt.Errorf("cannot expand call at %d", i)
		} else if next > 0 {
			i = next
			continue
		}
		c := s[i]
		switch {
		case c == '\\' && i+1 < len(s):
			b.WriteString(s[i : i+2])
			i += 2
			continue
		case c == '[':
			if depth == 0 || !strings.HasPrefix(s[i:], "[:") {
				depth++
				b.WriteByte(c)
				i++
				if depth == 1 && i < len(s) && s[i] == '^' {
					b.WriteByte('^')
					i++
				}
				if depth == 1 && i < len(s) && s[i] == ']' {
					b.WriteByte(']')
					i++
				}
				continue
			}
		case c == ']' && depth > 0:
			depth--
		}
		b.WriteByte(c)
		i++
	}
	return nil
}

// namedGroups returns the bodies of the groups of a pattern, by name and by
// number; group 0 is the whole pattern.
func namedGroups(s string) map[string]string {
	bodies := map[string]string{"0": s}
	captures := 0
	type open struct {
		name  string
		start int
	}
	var stack []open
	var discard strings.Builder
	scanPattern(s, func(i int, inClass bool) int {
		if inClass {
			return 0
		}
		switch s[i] {
		case '(':
			if strings.HasPrefix(s[i:], "(?<") && i+3 < len(s) && s[i+3] != '=' && s[i+3] != '!' {
				end := strings.IndexByte(s[i:], '>')
				captures++
				stack = append(stack, open{s[i+3:i+end] + "\x00" + strconv.Itoa(captures), i + end + 1})
				return 0
			}
			if strings.HasPrefix(s[i:], "(?") {
				stack = append(stack, open{"", i + 1})
				return 0
			}
			captures++
			stack = append(stack, open{strconv.Itoa(captures), i + 1})
		case ')':
			if len(stack) > 0 {
				top := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				for _, name := range strings.Split(top.name, "\x00") {
					if name != "" {
						bodies[name] = s[top.start:i]
					}
				}
			}
		}
		return 0
	}, &discard)
	return bodies
}

// decapture makes the groups of a pattern non-capturing, so that a copy of
// it does not change the numbers of the groups after it.
func decapture(s string) string {
	var b strings.Builder
	scanPattern(s, func(i int, inClass bool) int {
		if inClass || s[i] != '(' {
			return 0
		}
		if !strings.HasPrefix(s[i:], "(?") {
			b.WriteString("(?:")
			return i + 1
		}
		if strings.HasPrefix(s[i:], "(?<") && i+3 < len(s) && s[i+3] != '=' && s[i+3] != '!' {
			end := strings.IndexByte(s[i:], '>')
			b.WriteString("(?:")
			return i + end + 1
		}
		return 0
	}, &b)
	return b.String()
}
