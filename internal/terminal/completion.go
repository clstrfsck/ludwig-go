package terminal

import (
	"slices"
	"unicode"
	"unicode/utf8"
)

// Completer returns the replies that a prompt's reply so far could be
// completed to, in the order to offer them. Each is a whole reply, not only
// what would be added.
type Completer func(reply string) []string

// ReplyHelp is the help a prompt gives with its reply. Any part may be nil.
type ReplyHelp struct {
	Complete Completer
	// Check returns what is wrong with a reply, or nothing. The prompt then
	// asks before it takes the reply.
	Check func(reply string) string
	// Changed is called when the reply has changed, and first when the prompt
	// is shown, to show what is known of it elsewhere on the screen. It may
	// move the cursor. typed is the reply without the match that TAB chose.
	Changed func(typed, reply string)
	// Earlier are the replies that UP-ARROW and DOWN-ARROW go through,
	// oldest first. ShowLast starts with the last of them shown.
	Earlier  []string
	ShowLast bool
	// Key is offered each key but RETURN before the prompt acts on it, with
	// the reply so far and whether the cursor is at its end. If it handles the
	// key, it returns what the reply becomes, and whether to accept that
	// without a beep.
	Key func(key int, reply string, atEnd bool) (becomes string, ok, handled bool)
	// Note returns what to show beside the reply, or nothing.
	Note func() string
}

// completion is what TAB and BACK-TAB do at a prompt. While they go through
// matches, matches holds them and current is the one shown.
type completion struct {
	complete Completer
	maxLen   int
	typed    string // the reply before going through matches
	matches  []string
	current  int
}

// press returns the reply that TAB, or BACK-TAB if back, turns reply into. It
// completes as far as the matches agree, and once they agree on no more, goes
// to the next of them, or the previous. It reports whether the result is a
// match that was chosen or is the only one; if not, the user should be told.
func (c *completion) press(reply string, back bool) (string, bool) {
	if c.matches == nil {
		matches := slices.DeleteFunc(c.complete(reply), func(match string) bool { return !c.canBeTyped(match) })
		switch len(matches) {
		case 0:
			return reply, false
		case 1:
			return matches[0], matches[0] != reply
		}
		if prefix := commonPrefix(matches); utf8.RuneCountInString(prefix) > utf8.RuneCountInString(reply) {
			return prefix, false
		}
		c.typed, c.matches = reply, matches
		c.current = slices.Index(matches, reply)
		if back && c.current < 0 {
			c.current = 0
		}
	}
	step := 1
	if back {
		step = len(c.matches) - 1
	}
	c.current = (c.current + step) % len(c.matches)
	return c.matches[c.current], true
}

// typedOf returns reply, or what it was before going through matches.
func (c *completion) typedOf(reply string) string {
	if c.matches != nil {
		return c.typed
	}
	return reply
}

// reset makes the next press look for matches afresh.
func (c *completion) reset() {
	c.matches = nil
}

// canBeTyped reports whether str could be typed as a reply. A file's name may
// hold bytes that are not UTF-8, or control characters.
func (c *completion) canBeTyped(str string) bool {
	if !utf8.ValidString(str) || utf8.RuneCountInString(str) > c.maxLen {
		return false
	}
	for _, r := range str {
		if !unicode.IsPrint(r) {
			return false
		}
	}
	return true
}

// commonPrefix returns the characters that all of strs, of which there is at
// least one, start with.
func commonPrefix(strs []string) string {
	prefix := []rune(strs[0])
	for _, str := range strs[1:] {
		n := 0
		for _, r := range str {
			if n == len(prefix) || prefix[n] != r {
				break
			}
			n++
		}
		prefix = prefix[:n]
	}
	return string(prefix)
}
