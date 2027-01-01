// Writing what was recorded as a command procedure.

package ludwig

import (
	"slices"
	"strconv"
	"strings"
	"unicode"

	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

type actionKind int

const (
	command   actionKind = iota
	procedure            // text to run as it is
	typing               // text that command puts in, a character at a time
	pasting              // text that command puts in
	wrapping             // typing going on to a new line, as recording.wrapped says
	moving               // leaving Dot and the Equals mark as move says
	remark               // text for the reader only
)

// action is something done at the keyboard, as it is to be written.
type action struct {
	kind actionKind
	// frame is where it is done, or nil if that is not known.
	frame   *Frame
	command Commands
	rept    LeadParam
	count   int
	params  params
	text    string
	// padded is set if typing may have filled in the line before it, or made the
	// line, neither of which rubbing it all out takes back.
	padded bool
	// failed is set if it failed, but not before doing something.
	failed bool
	// otherwise is what to do instead if it fails, or nil.
	otherwise *action
	// needs is the keyboard mode it has to be run in, and leaves the one it changes
	// to, or nil.
	needs, leaves *inMode
	// equalsIn are the frames whose Equals mark a procedure may use.
	equalsIn []*Frame
	// targetIn are the frames where a search in a procedure uses the target of an earlier one.
	targetIn []*Frame
	// onlyTarget is set if it does nothing but set a target.
	onlyTarget    bool
	moved, blanks int
	move          markMove
	// comment is for the reader, on the same line.
	comment string
}

// params are trailing parameters, whose lines are separated by line breaks. With
// no delimiter to write them with, delim is 0.
type params struct {
	delim rune
	parts []string
}

// delimiters are those with no meaning of their own, the plainest first.
const delimiters = "/|~#^_:;=+%*,.-\\[](){}<>@!§¶«»¡¿·×÷±¬¦"

func newParams(parts ...string) params {
	p := params{parts: parts}
	for _, delim := range delimiters {
		if !slices.ContainsFunc(parts, func(part string) bool { return strings.ContainsRune(part, delim) }) {
			p.delim = delim
			break
		}
	}
	return p
}

// paramsOf returns the parameters as they were given.
func paramsOf(tpar *text.TPar) params {
	var p params
	for part := tpar; part != nil; part = part.Nxt {
		p.delim = tpar.Dlm
		p.parts = append(p.parts, paramText(part))
	}
	return p
}

func paramText(tpar *text.TPar) string {
	var lines []string
	for line := tpar; line != nil; line = line.Con {
		lines = append(lines, line.Str.Slice(1, line.Len))
	}
	return strings.Join(lines, "\n")
}

// quotedParam returns tpar, once worked out, as a parameter that gives it again.
func quotedParam(tpar *text.TPar) string {
	if isNestingDelimiter(tpar.Dlm) {
		return string(tpar.Dlm) + paramText(tpar) + string(tpar.Dlm)
	}
	return paramText(tpar)
}

// mayPrompt reports whether a command given the parameters may ask for one. The text of a
// span that they name may too.
func (p params) mayPrompt() bool {
	return p.delim == text.TpdPrompt || slices.ContainsFunc(p.parts, func(part string) bool {
		return isNested(part) && strings.ContainsRune(part, text.TpdPrompt)
	})
}

// nameSpan reports whether a parameter is to be taken from a span.
func (p params) nameSpan() bool {
	return p.delim == text.TpdSpan || slices.ContainsFunc(p.parts, func(part string) bool {
		return isNested(part) && rune(part[0]) == text.TpdSpan
	})
}

func (p params) String() string {
	if len(p.parts) == 0 {
		return ""
	}
	delim := string(p.delim)
	return delim + strings.Join(p.parts, delim) + delim
}

func commandAction(op Commands, rept LeadParam, count int) action {
	return action{command: op, rept: rept, count: count}
}

func procedureAction(text string) action {
	return action{kind: procedure, count: 1, text: text}
}

func bindingAction(b *keyBinding) action {
	if b.Command == CmdExtended {
		return procedureAction(b.Procedure)
	}
	return commandAction(b.Command, b.Rep, b.count())
}

func (a action) isProcedure() bool {
	if a.kind != command {
		return a.kind == procedure
	}
	switch a.command {
	case CmdSpanExecute, CmdSpanExecuteNoRecompile, CmdFileExecute, CmdExecuteString, CmdDoLastCommand:
		return true
	}
	return false
}

// counting returns the action with a leading parameter that is just a count.
func (a action) counting(count int) action {
	a.count = count
	switch {
	case count == 1:
		a.rept = LeadParamNone
	case count == -1:
		a.rept = LeadParamMinus
	case count < 0:
		a.rept = LeadParamNInt
	default:
		a.rept = LeadParamPInt
	}
	return a
}

// plainly returns the action with no more of a leading parameter than it needs.
func (a action) plainly() action {
	if a.kind == command && repeatable[a.command] && countsAlike(a, a) {
		return a.counting(a.count)
	}
	return a
}

// countsAlike reports whether a and b both have a count, in the same direction.
func countsAlike(a, b action) bool {
	direction := func(a action) int {
		switch a.rept {
		case LeadParamNone, LeadParamPlus, LeadParamPInt:
			return 1
		case LeadParamMinus, LeadParamNInt:
			return -1
		}
		return 0
	}
	return direction(a) != 0 && direction(a) == direction(b)
}

// repeatable are the commands that a count repeats, with nothing else to it. Deleting
// two words at once is not the same as deleting one twice, at the end of a line.
var repeatable = map[Commands]bool{
	CmdUp:             true,
	CmdDown:           true,
	CmdLeft:           true,
	CmdRight:          true,
	CmdReturn:         true,
	CmdTab:            true,
	CmdBacktab:        true,
	CmdRubout:         true,
	CmdAdvance:        true,
	CmdJump:           true,
	CmdWindowForward:  true,
	CmdWindowBackward: true,
	CmdReplace:        true,
	CmdInsertLine:     true,
	CmdInsertChar:     true,
	CmdDeleteLine:     true,
	CmdDeleteChar:     true,
	CmdSwapLine:       true,
	CmdDittoUp:        true,
	CmdDittoDown:      true,
	CmdCaseUp:         true,
	CmdCaseLow:        true,
	CmdCaseEdit:       true,
	CmdWordAdvance:    true,
	CmdUserInsertTab:  true,
}

// repeats reports whether b is what a does, over again.
func repeats(a, b action) bool {
	if a.kind != b.kind || a.failed || b.failed || !countsAlike(a, b) || !sameNeeds(a, b) {
		return false
	}
	switch a.kind {
	case command:
		return repeatable[a.command] && a.command == b.command &&
			a.params.delim == b.params.delim && slices.Equal(a.params.parts, b.params.parts)
	case procedure:
		return a.text == b.text && strings.HasPrefix(a.text, "(")
	}
	return false
}

// mayUseEquals reports whether a command in a procedure may depend on where the Equals
// mark is. Where the target of a search is not in the procedure, it may be a pattern.
func mayUseEquals(command Commands, rept LeadParam, count int, tpar *text.TPar) bool {
	switch command {
	case CmdEqualMark:
		return true
	case CmdGet, CmdReplace, CmdEqualString:
		target := paramsOf(tpar).String()
		if tpar == nil || tpar.Len == 0 || strings.ContainsAny(target, "=$&") {
			return true
		}
	}
	return rept == LeadParamMarker && count == text.MarkEquals
}

// usesEquals reports whether the action may depend on where the Equals mark of its
// frame is.
func (a action) usesEquals() bool {
	switch {
	case a.rept == LeadParamMarker && a.count == text.MarkEquals:
		return true
	case a.kind == procedure:
		return strings.Contains(a.text, "=")
	}
	switch a.command {
	case CmdExecuteString, CmdGet, CmdReplace, CmdEqualString:
		// It may be in the commands, or in a pattern, which may come from a span.
		return strings.ContainsAny(a.params.String(), "=$")
	}
	// What a procedure run by name does is not known.
	return a.command == CmdEqualMark || a.isProcedure()
}

// setsEquals reports whether the action leaves the Equals mark in a place that does
// not depend on where it was.
func (a action) setsEquals() bool {
	switch {
	case a.kind == typing || a.kind == pasting || a.kind == moving && (a.move.equals != nil || a.move.noEquals):
		return true
	case a.kind != command || a.failed:
		return false
	case a.command == CmdAdvance || a.command == CmdUserMoveDot || isArrowCommand(a.command):
		return true
	}
	return CmdTable.Attributes[a.command].EqAction != eqNil
}

// equalsNeeded returns, for each of the actions, whether those after it may depend on
// where it leaves the Equals mark. Each frame has its own.
func equalsNeeded(actions []action) []bool {
	needed := make([]bool, len(actions))
	usedLater := map[*Frame]bool{}
	for i, a := range slices.Backward(actions) {
		needed[i] = usedLater[a.frame]
		usedLater[a.frame] = a.usesEquals() || needed[i] && !a.setsEquals()
		for _, frame := range a.equalsIn {
			usedLater[frame] = true
		}
	}
	return needed
}

// equalsMissed returns, for each of the actions, whether the next that may depend on where
// it leaves the Equals mark stopped, which may be for want of the mark.
func equalsMissed(actions []action) []bool {
	missed := make([]bool, len(actions))
	missedLater := map[*Frame]bool{}
	for i, a := range slices.Backward(actions) {
		missed[i] = missedLater[a.frame]
		if a.setsEquals() {
			missedLater[a.frame] = false
		}
		if a.usesEquals() {
			missedLater[a.frame] = a.failed
		}
		for _, frame := range a.equalsIn {
			missedLater[frame] = a.failed
		}
	}
	return missed
}

// draft is a script being put together, with what belongs together joined.
type draft struct{ actions []action }

func (d *draft) last(n int) *action {
	if len(d.actions) < n {
		return &action{kind: remark}
	}
	return &d.actions[len(d.actions)-n]
}

func (d *draft) dropLast() { d.actions = d.actions[:len(d.actions)-1] }

func (d *draft) add(actions ...action) { d.actions = append(d.actions, actions...) }

func (d *draft) join(a action) {
	a = a.plainly()
	last := d.last(1)
	switch {
	case a.kind == typing && last.kind == typing && a.command == last.command:
		last.text += a.text
	case a.kind == typing && d.coversRubout(a):
		rubbedOut := last.count
		d.dropLast()
		last = d.last(1)
		last.text = withoutLast(last.text, rubbedOut) + a.text
	case a.kind == wrapping:
		d.wrap(a)
	case last.kind == typing && last.command == CmdInsertText &&
		a.command == CmdDeleteChar && countsAlike(a, action{rept: LeadParamMinus}) &&
		(!last.padded || -a.count < textLen(last.text)):
		d.rubOut(-a.count)
	case repeats(*last, a):
		*last = last.counting(last.count + a.count)
	default:
		d.add(a)
	}
}

// coversRubout reports whether a is overtyping of everything that was just rubbed
// out of earlier overtyping. Until it is typed over, it is blank.
func (d *draft) coversRubout(a action) bool {
	rubout, before := d.last(1), d.last(2)
	return a.command == CmdOvertypeText && before.kind == typing && before.command == a.command &&
		rubout.kind == command && rubout.command == CmdRubout && countsAlike(*rubout, action{rept: LeadParamNone}) &&
		rubout.count <= min(textLen(before.text), textLen(a.text))
}

// rubOut takes count characters off the end of the text just typed, and then off
// what was there before it.
func (d *draft) rubOut(count int) {
	last := d.last(1)
	typed := min(textLen(last.text), count)
	last.text = withoutLast(last.text, typed)
	if last.text == "" {
		d.dropLast()
	}
	if count > typed {
		d.join(action{command: CmdDeleteChar}.counting(typed - count))
	}
}

// wrap goes on to a new line. If what moves there was all just inserted, it is
// inserted there instead.
func (d *draft) wrap(a action) {
	split := action{command: CmdSplitLine}
	last := d.last(1)
	if last.kind == typing && last.command == CmdInsertText && textLen(last.text) >= a.moved+a.blanks {
		runes := []rune(last.text)
		word := string(runes[len(runes)-a.moved:])
		if last.text = withoutLast(last.text, a.moved+a.blanks); last.text == "" {
			d.dropLast()
		}
		d.add(split)
		if word != "" {
			d.add(action{kind: typing, command: CmdInsertText, text: word})
		}
		return
	}
	jump := action{command: CmdJump}
	if a.moved > 0 {
		d.add(jump.counting(-a.moved))
	}
	if a.blanks > 0 {
		d.add(action{command: CmdDeleteChar}.counting(-a.blanks))
	}
	d.add(split)
	if a.moved > 0 {
		d.add(jump.counting(a.moved))
	}
}

func textLen(s string) int { return len([]rune(s)) }

func withoutLast(s string, count int) string {
	runes := []rune(s)
	return string(runes[:len(runes)-count])
}

// drafted returns the actions with what belongs together joined.
func drafted(actions []action) []action {
	actions = withMovesAsCommands(actions)
	needed := equalsNeeded(actions)
	var d draft
	for i, a := range actions {
		if a.kind != wrapping && needed[i] {
			// The Equals mark is to be where the last of them leaves it.
			d.add(a.plainly())
			continue
		}
		d.join(a)
	}
	return d.actions
}

// script is a procedure: commands and comments, each of one line or more.
type script []string

func written(actions []action) script {
	var s script
	for _, a := range actions {
		s = append(s, a.written()...)
	}
	return s
}

func (s script) String() string { return strings.Join(s, "\n") }

func (s script) lines() []string { return strings.Split(s.String(), "\n") }

func (s script) commandCount() int {
	count := 0
	for _, part := range s {
		if !strings.HasPrefix(part, commentStart) {
			count++
		}
	}
	return count
}

// written returns the action as commands, or as a comment if it cannot be a
// command, with no line too long for a frame.
func (a action) written() script {
	switch a.kind {
	case remark:
		return commentOf(a.text)
	case typing, pasting:
		return insertion(a.command, a.text)
	}
	whole := a.String()
	if a.kind == procedure && tooLong(whole) && strings.HasPrefix(a.text, "(") {
		// The brackets may be all that makes a line of a key's procedure too long.
		a.text = "(\n" + a.text[1:len(a.text)-1] + "\n)"
		whole = a.String()
	}
	switch {
	case whole == "":
		return commentOf("no way to write " + strings.TrimPrefix(a.command.String(), "Cmd"))
	case tooLong(whole):
		return commentOf("too long to write: " + whole)
	case a.comment != "":
		whole += " " + commentStart + a.comment
	}
	return script{whole}
}

func tooLong(s string) bool {
	for line := range strings.SplitSeq(s, "\n") {
		if textLen(line) > text.MaxStrLen {
			return true
		}
	}
	return false
}

// String returns the action as it is typed on a command line, or nothing if that
// is not possible.
func (a action) String() string {
	typed := a.text
	if a.kind != procedure {
		name, ok := commandName(a.command)
		if !ok || len(a.params.parts) > 0 && a.params.delim == 0 {
			return ""
		}
		typed = name + a.params.String()
	}
	typed = leadText(a.rept, a.count) + typed
	switch {
	case a.otherwise != nil:
		typed += "[:" + a.otherwise.String() + "]"
	case a.failed:
		// The empty handler lets the script go on, as whoever typed it did.
		typed += "[]"
	}
	return typed
}

const commentStart = "! "

// commentOf returns comment as one, cutting lines that are too long for a frame.
func commentOf(comment string) script {
	lines := strings.Split(comment, "\n")
	for i, line := range lines {
		runes := []rune(commentStart + line)
		lines[i] = string(runes[:min(len(runes), text.MaxStrLen)])
	}
	return script{strings.Join(lines, "\n")}
}

// insertion returns the commands that put in inserted just as it is, though it
// may look like a parameter with a meaning.
func insertion(op Commands, inserted string) script {
	name, ok := commandName(op)
	if !ok {
		return commentOf("no way to write " + inserted)
	}
	quoted := inserted
	if isNested(inserted) {
		quoted = string(text.TpdLit) + inserted + string(text.TpdLit)
	}
	p := newParams(quoted)
	if whole := name + p.String(); p.delim != 0 && !tooLong(whole) {
		return script{whole}
	}
	half := textLen(inserted) / 2
	return append(insertion(op, withoutLast(inserted, textLen(inserted)-half)),
		insertion(op, string([]rune(inserted)[half:]))...)
}

func leadText(rept LeadParam, count int) string {
	switch rept {
	case LeadParamPlus:
		return "+"
	case LeadParamMinus:
		return "-"
	case LeadParamPInt, LeadParamNInt:
		return strconv.Itoa(count)
	case LeadParamPIndef:
		return ">"
	case LeadParamNIndef:
		return "<"
	case LeadParamMarker:
		switch count {
		case text.MarkEquals:
			return "="
		case text.MarkModified:
			return "%"
		case markOpeningBracket:
			return "@("
		case markClosingBracket:
			return "@)"
		}
		return "@" + strconv.Itoa(count)
	}
	return ""
}

// commandName returns what op is called in the command set in use, with the keys
// as they are bound now: by a letter if it can be, or else by two or more, or by
// another character.
func commandName(op Commands) (string, bool) {
	for letter := 'A'; letter <= 'Z'; letter++ {
		if namesCommand(letter, op) {
			return string(letter), true
		}
	}
	for prefix := CmdPrefixAst; prefix < CmdNoSuch; prefix++ {
		for i := CmdTable.ExpansionStart[prefix]; i < CmdTable.ExpansionStart[prefix+1]; i++ {
			if expansion := CmdTable.Expansions[i]; expansion.Command == op {
				if name, ok := commandName(prefix); ok {
					return name + string(rune(expansion.Extn)), true
				}
			}
		}
	}
	const startsSomethingElse = "0123456789+-<>.,@=%!()[]: "
	for char := '!'; char <= unicode.MaxLatin1; char++ {
		if !strings.ContainsRune(startsSomethingElse, char) && unicode.IsPrint(char) && namesCommand(char, op) {
			return string(char), true
		}
	}
	return "", false
}

func namesCommand(char rune, op Commands) bool {
	key := int(char)
	b := CmdTable.binding(key)
	return b.Command == op && b.Rep == LeadParamNone && b.Tpar == nil && text.KeyToUpper(key) == key
}

// keyName returns what to call key in a comment.
func keyName(key int) string {
	if !terminal.IsSpecialKey(key) && unicode.IsPrint(rune(key)) {
		return string(rune(key))
	}
	if name, ok := userKeyCodeToName(key); ok {
		return name
	}
	return "a key"
}
