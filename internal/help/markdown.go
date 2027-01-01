package help

import (
	"errors"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Style is how a piece of text stands out.
type Style int

// The styles of text.
const (
	Plain Style = iota
	Title
	Subheading
	Strong
	Code
	Placeholder
)

// Span is a piece of text in one style.
type Span struct {
	Text  string
	Style Style
}

type blockKind int

const (
	paragraph blockKind = iota
	heading
	verbatim
)

// block is a paragraph, a list item, a heading or a fenced block.
type block struct {
	kind blockKind
	// spaced is whether a blank line comes before the block.
	spaced bool
	indent int
	// marker is what starts a list item, such as "- ".
	marker string
	spans  []Span
	// lines are the lines of a fenced block.
	lines []string
}

// Entry is the help on one topic.
type Entry struct {
	Key, Title string
	blocks     []block
}

var errNoEntries = errors.New("no help entries found")

var (
	listItem     = regexp.MustCompile(`^( *)(- |\d+\. )(.*)$`)
	commentStart = "<!--"
	commentEnd   = "-->"
	fence        = "```"
)

// parse reads a help file, which is in a small part of Markdown: headings,
// paragraphs, list items, fenced blocks, code spans, **strong** text and
// *placeholders*. Each top-level heading starts an entry, and is the key of
// the entry and then its title. Anything else, such as an underscore or a
// backslash, stands for itself.
func parse(source string) (map[string]*Entry, error) {
	entries := map[string]*Entry{}
	var p parser
	for line := range strings.Lines(source) {
		line = strings.TrimRight(line, " \r\n")
		if title, ok := strings.CutPrefix(line, "# "); ok && !p.inFence && !p.inComment {
			p = parser{entry: newEntry(strings.TrimSpace(title))}
			entries[p.entry.Key] = p.entry
			continue
		}
		p.add(line)
	}
	if len(entries) == 0 {
		return nil, errNoEntries
	}
	return entries, nil
}

func newEntry(heading string) *Entry {
	key, title, _ := strings.Cut(heading, " ")
	return &Entry{Key: strings.ToUpper(key), Title: strings.TrimSpace(title)}
}

// parser adds lines to an entry. Lines before the first entry are dropped.
type parser struct {
	entry              *Entry
	inFence, inComment bool
	// blank is whether the line before was blank.
	blank bool
	// open is whether the next line can go on with the last block.
	open bool
	// text is the source of the last block, while it is open.
	text string
}

func (p *parser) add(line string) {
	content := strings.TrimLeft(line, " ")
	switch {
	case p.inComment || !p.inFence && strings.HasPrefix(content, commentStart):
		p.inComment = !strings.Contains(content, commentEnd)
	case p.entry == nil:
	case strings.HasPrefix(content, fence):
		if p.inFence = !p.inFence; p.inFence {
			p.start(block{kind: verbatim, indent: len(line) - len(content)})
		}
		p.open = false
	case p.inFence:
		b := p.last()
		b.lines = append(b.lines, line[min(b.indent, len(line)-len(content)):])
	case content == "":
		p.blank, p.open = true, false
	default:
		p.addText(line, content)
	}
}

func (p *parser) addText(line, content string) {
	if subheading, ok := strings.CutPrefix(content, "## "); ok {
		p.start(block{kind: heading, spans: inline(subheading, Subheading)})
		p.open = false
		return
	}
	if item := listItem.FindStringSubmatch(line); item != nil {
		p.start(block{indent: len(item[1]), marker: item[2]})
		p.text = item[3]
	} else if p.open {
		p.text += " " + content
	} else {
		p.start(block{indent: len(line) - len(content)})
		p.text = content
	}
	p.open = true
	p.last().spans = inline(p.text, Plain)
}

func (p *parser) start(b block) {
	b.spaced = p.blank
	p.blank = false
	p.entry.blocks = append(p.entry.blocks, b)
}

func (p *parser) last() *block {
	return &p.entry.blocks[len(p.entry.blocks)-1]
}

// inline splits text into spans, in base where nothing says otherwise.
func inline(text string, base Style) []Span {
	var spans []Span
	plainFrom := 0
	for i := 0; i < len(text); {
		span, length := markedSpan(text, i)
		if length == 0 {
			_, size := utf8.DecodeRuneInString(text[i:])
			i += size
			continue
		}
		if plainFrom < i {
			spans = append(spans, Span{text[plainFrom:i], base})
		}
		spans = append(spans, span)
		i += length
		plainFrom = i
	}
	if plainFrom < len(text) {
		spans = append(spans, Span{text[plainFrom:], base})
	}
	return spans
}

// markedSpan returns the code, strong text or placeholder that starts at
// text[at:], and the length of its source, or 0 if none does.
func markedSpan(text string, at int) (Span, int) {
	rest := text[at:]
	switch rest[0] {
	case '`':
		ticks := rest[:len(rest)-len(strings.TrimLeft(rest, "`"))]
		inside, ok := untilTicks(rest[len(ticks):], ticks)
		if !ok {
			// None of these backticks can start a span, so pass them all.
			return Span{ticks, Plain}, len(ticks)
		}
		return Span{unpadded(inside), Code}, len(inside) + 2*len(ticks)
	case '*':
		marker, style := "*", Placeholder
		if strings.HasPrefix(rest, "**") {
			marker, style = "**", Strong
		}
		before, _ := utf8.DecodeLastRuneInString(text[:at])
		if at > 0 && (unicode.IsLetter(before) || unicode.IsDigit(before)) {
			return Span{}, 0
		}
		inside, _, ok := strings.Cut(rest[len(marker):], marker)
		if !ok || inside == "" || strings.Trim(inside, " ") != inside {
			return Span{}, 0
		}
		return Span{inside, style}, len(inside) + 2*len(marker)
	}
	return Span{}, 0
}

// untilTicks returns what comes before the first run of backticks in text that
// is exactly ticks.
func untilTicks(text, ticks string) (string, bool) {
	for i := 0; i < len(text); {
		if text[i] != '`' {
			i++
			continue
		}
		run := len(text[i:]) - len(strings.TrimLeft(text[i:], "`"))
		if run == len(ticks) {
			return text[:i], true
		}
		i += run
	}
	return "", false
}

// unpadded takes off the space at each end that lets code start or end with a
// backtick.
func unpadded(code string) string {
	if len(code) > 2 && code[0] == ' ' && code[len(code)-1] == ' ' && strings.Trim(code, " ") != "" {
		return code[1 : len(code)-1]
	}
	return code
}

func (b block) startsWith(label string) bool {
	return len(b.spans) > 0 && b.spans[0] == Span{label, Strong}
}

// isLabel reports whether b is only strong text, which introduces what follows.
func (b block) isLabel() bool {
	return b.kind == paragraph && b.marker == "" &&
		!slices.ContainsFunc(b.spans, func(s Span) bool { return s.Style != Strong })
}
