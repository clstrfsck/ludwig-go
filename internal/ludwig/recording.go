// Recording what is done at the keyboard as commands.

package ludwig

import (
	"slices"
	"strings"
	"unicode"

	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// recorder records what is done at the keyboard, or is nil if nothing is to be
// recorded. Its methods may be called either way. They are called where each
// thing is done, as only there is it known what a key did.
var recorder *recording

// recording is what has been done since the recording started, in steps that
// match those of the frames' histories, so that undoing can take them out.
type recording struct {
	into  *Frame // to write it in
	steps []*recordedStep
	begun int // how many steps have been
	// open is the step in progress, or nil if the recording started during it.
	open *recordedStep
	// undone holds, for each frame, what redoing each step undone in it puts
	// back, the next last. It is nil for a step from before the recording.
	undone map[*text.Frame][][]*recordedStep
	// bound are the keys that have been bound, which have no meaning yet when a script that
	// binds them is compiled.
	bound map[int]bool
	// undoneTo is where undoing or redoing last left Dot in each frame.
	undoneTo map[*text.Frame]recordedPlace
	// linked are the frames from which ER leads where it does because of what was recorded, and
	// so does in a script.
	linked map[*Frame]bool
}

// recordedStep is a run of typing, or a command with the keys that carried it on.
type recordedStep struct {
	frame *Frame
	nr    int // in the order that they were done
	// dot is where Dot was when it began, and ended where it was after.
	dot, ended recordedPlace
	// fromNull is set if it began on the null line.
	fromNull bool
	mode     inMode
	actions  []action
	// asked is the command, or nil for typing.
	asked *askedCommand
	keys  []commandKey

	// changed are the frames whose histories have the step.
	changed []*text.Frame
	// undoneIn are those of them that it is undone in.
	undoneIn []*text.Frame
	moved    bool
	left     *Frame // the frame that it went to, or nil
	// undoes is set for undoing a step from before the recording.
	undoes bool
	// stray is set for a move made after undoing, which redoing puts back.
	stray bool
	// targets set only the targets that the step gave searches in its frame, which undoing does
	// not take back.
	targets []action
	// detours are for the frames where it is written as starting from elsewhere.
	detours []detour
	// displaced is set if it would run from elsewhere, or on other text, than it did, as what
	// came before it was undone. Then only what it set is written.
	displaced bool
	// afterFile is set if it was redone after a file was read, and is written after that.
	afterFile bool
}

type recordedPlace struct{ line, col int }

func recordedPlaceOf(mark *text.Mark) recordedPlace {
	return recordedPlace{mark.Line.Number(), mark.Col}
}

// askedCommand is a command as asked for, and what was then answered.
type askedCommand struct {
	action
	tpar    *text.TPar
	replies map[int][]string // to the prompts for each trailing parameter
	// ran is how many commands it has run, itself among them.
	ran     int
	answers []verifyResponse
	found   []int // the counts that lead to the match found as its target was typed
	// foundByMoving is set if no count leads to that match.
	foundByMoving bool
	// noted is set if the command has said what it did.
	noted bool
	// keyInLine is set if it is a key's procedure run by a command line, which
	// succeeds even if the procedure fails, as keyFailed says it did.
	keyInLine, keyFailed bool
	// notCompiled is set if it, or a procedure in it, could not be compiled.
	notCompiled bool
	// sets is set if it, or a command in it, is one of setsSomething.
	sets bool
	// refused is set if it was not allowed in the frame that it was typed in.
	refused bool
	// quitDeclined is set if it, or a procedure in it, asked to quit and was refused.
	quitDeclined bool
	// opened opens again the files and directories that were opened without a command.
	opened []action
	// visits are the frames that it has been in, with the one that it began in first.
	visits []frameVisit
	// path is how it went from frame to frame, from the one that it began in.
	path []arrival
	// returnsBefore and returnsAfter are where ER led from each frame before and after it.
	returnsBefore, returnsAfter returnFrames
	// leadNowhere are the frames where it stopped at an ER that leads somewhere in a script.
	leadNowhere []*Frame
	// settings are what it, or a command in it, set.
	settings []setting
	// editedIn are the frames that it may have changed, if there had been text to change.
	editedIn []*Frame
	// equalsIn are the frames whose Equals mark it, or a command in it, may have used.
	equalsIn []*Frame
	// targets set only the targets that it gave searches, each in its frame.
	targets []action
	// targetIn are the frames where a search in it used the target of an earlier one.
	targetIn []*Frame
	// needs is the keyboard mode that it began in, if what it did depended on that,
	// and leaves the one that it set, or nil.
	needs, leaves *inMode
}

// commandKey is a key of a command line, and how it is written there.
type commandKey struct {
	key  int
	text string
	// begins is set if a command, with its leading parameter, starts here.
	begins bool
	// procedure is set for a key that is written as the procedure bound to it.
	procedure bool
}

// CommandFrameName is the name of the frame that holds the commands given to FX and ^.
const CommandFrameName = "COMMAND"

func (r *recording) begin(frame *Frame) {
	if r != nil {
		r.begun++
		r.open = &recordedStep{
			frame:    frame,
			nr:       r.begun,
			dot:      recordedPlaceOf(frame.Dot),
			fromNull: frame.Dot.Line.Next() == nil,
			mode:     modeNow(),
		}
	}
}

// end ends the step in progress, in frame. ok is whether its command succeeded.
func (r *recording) end(frame *Frame, ok bool) {
	if r == nil || r.open == nil {
		return
	}
	s := r.open
	r.open = nil
	s.changed = text.ChangedFrames()
	if frame != s.frame {
		s.left = frame
	}
	// A command that killed the frame it began in left no Dot there.
	if s.frame.Dot != nil {
		s.ended = recordedPlaceOf(s.frame.Dot)
		s.moved = s.ended != s.dot
	}
	if s.asked != nil {
		s.asked.arrive(frame, nil)
		s.asked.left()
		if s.asked.command == CmdUserUndo && s.asked.noted {
			// All that is left to write is the Equals mark, which undoing does not put back.
			at := recordedPlaceOf(frame.Dot)
			marks := &recordedStep{frame: frame, nr: s.nr, dot: at, ended: at, moved: true}
			marks.noteMove(recordedPlaceOf(frame.Dot), "")
			r.add(marks)
			return
		}
		s.finish(ok)
		s.keepState()
		if s.asked.isProcedure() {
			r.unlink(s)
		}
	}
	r.linksWritten(s.actions)
	if len(s.actions) > 0 || s.altered() {
		r.add(s)
	}
}

func (s *recordedStep) altered() bool {
	return len(s.changed) > 0 || s.moved || s.left != nil || s.asked != nil && len(s.asked.path) > 1
}

// noting returns the step that a command says what it did in, or nil if that is
// not to be written: a procedure is written as a whole.
func (r *recording) noting() *recordedStep {
	if r == nil || r.open == nil {
		return nil
	}
	if asked := r.open.asked; asked != nil {
		if asked.isProcedure() {
			return nil
		}
		asked.noted = true
	}
	return r.open
}

func (r *recording) note(a action) {
	if s := r.noting(); s != nil {
		s.actions = append(s.actions, a)
	}
}

// rolledBack notes that an interrupt took back all that the command in progress did.
func (r *recording) rolledBack() {
	if s := r.noting(); s != nil {
		s.actions = nil
	}
}

// typedText notes that the length characters before Dot have been typed.
func (r *recording) typedText(frame *Frame, length int) {
	if r == nil {
		return
	}
	command := CmdInsertText
	if modeNow().typing == modeOvertype {
		command = CmdOvertypeText
	}
	line, from := frame.Dot.Line, frame.Dot.Col-length
	r.note(action{
		kind:    typing,
		command: command,
		text:    line.Str.Slice(from, length),
		padded:  line.Used < frame.Dot.Col && (from == 1 || line.Str.Get(from-1) == ' '),
	})
}

// wrapped notes that typing wrapped: the moved characters before Dot went to a new
// line, and blanks were trimmed from before them.
func (r *recording) wrapped(moved, blanks int) {
	r.note(action{kind: wrapping, moved: moved, blanks: blanks})
}

// tabbed notes that TAB put in the blanks from column from to Dot.
func (r *recording) tabbed(frame *Frame, from int) {
	if r == nil {
		return
	}
	tabs, width := 0, 0
	for _, w := range frame.Dot.Line.Str.Tabs(from, frame.Dot.Col-1) {
		tabs++
		width += w
	}
	if length := frame.Dot.Col - from; width != length {
		r.typedText(frame, length)
	} else {
		r.note(action{command: CmdUserInsertTab, rept: LeadParamPInt, count: tabs})
	}
	r.equalsAfterText(frame.Dot.Col - from)
}

func (r *recording) pasted(paste *text.TPar) {
	r.note(action{kind: pasting, command: CmdInsertText, text: paramText(paste)})
	r.equalsAfterText(paste.Len)
}

// tried notes a command that a key gave, unless it could do nothing.
func (r *recording) tried(command Commands, rept LeadParam, count int, ok bool) {
	if s := r.noting(); s != nil && ok {
		s.actions = append(s.actions, action{
			command: command, rept: rept, count: count, needs: modeNeeded(s.frame, command, false),
		})
	}
}

// running notes that a command, or a procedure it is in, is about to run in frame.
func (r *recording) running(frame *Frame, command Commands, rept LeadParam, count int, tpar *text.TPar) {
	if asked := r.asking(); asked != nil {
		asked.ran++
		if setsSomething[command] {
			asked.sets = true
		}
		asked.arrive(frame, nil)
		if setsSomething[command] && command != CmdFrameEdit {
			asked.setByCommand(frame, command, rept, count, tpar)
		}
		if edits := commandEdits[command]; edits != nil && !slices.Contains(asked.editedIn, frame) && edits(frame, rept, true) {
			asked.editedIn = append(asked.editedIn, frame)
		}
		if !slices.Contains(asked.equalsIn, frame) && mayUseEquals(command, rept, count, tpar) {
			asked.equalsIn = append(asked.equalsIn, frame)
		}
		if asked.isProcedure() {
			asked.noteTargets(frame, command, paramsOf(tpar))
		}
		r.needsMode(modeNeeded(frame, command, asked.isProcedure()))
	}
}

// modeUsed notes that what the command in progress does depends on the mode now.
func (r *recording) modeUsed() {
	now := modeNow()
	r.needsMode(&now)
}

// needsMode notes the mode that the command in progress needs, or as much of it as
// the command has not set itself.
func (r *recording) needsMode(mode *inMode) {
	asked := r.asking()
	if asked == nil || mode == nil {
		return
	}
	if set := asked.leaves; set != nil && (set.typing != anyMode || mode.typing == anyMode) {
		return
	}
	if asked.needs == nil {
		asked.needs = &inMode{anyMode, r.open.mode.command}
	}
	if asked.needs.typing == anyMode {
		asked.needs.typing = mode.typing
	}
}

// modeSet notes that the command in progress has set the mode, even if to what it
// already was. typing is anyMode if that part of it was left alone.
func (r *recording) modeSet(typing keyboardMode, command bool) {
	asked := r.asking()
	if asked == nil {
		return
	}
	set := inMode{typing, command}
	if typing == anyMode && asked.leaves != nil {
		set.typing = asked.leaves.typing
	}
	asked.leaves = &set
	if n := len(asked.settings); n > 0 {
		asked.settings[n-1].leaves = &set
	}
}

// movedDown notes a move that the key's own command would not make in a script.
func (r *recording) movedDown(lines int) {
	r.note(moveDotAction(lines, "+0", ""))
}

// joined notes that Dot's line, with Dot at its start, was joined to the one
// before. It takes a mark to do that in a script, so that it does not depend on how long the
// lines are.
func (r *recording) joined() {
	s := r.noting()
	if s == nil {
		return
	}
	nr := text.MaxUserMarkNumber
	for nr > 1 && s.frame.Marks[nr] != nil {
		nr--
	}
	r.tried(CmdMark, LeadParamPInt, nr, true)
	r.tried(CmdAdvance, LeadParamMinus, -1, true)
	r.tried(CmdJump, LeadParamPIndef, 0, true)
	r.tried(CmdDeleteChar, LeadParamMarker, nr, true)
	r.tried(CmdMark, LeadParamNInt, -nr, true)
	r.equalsLeft()
}

// typingInterrupted notes that an interrupt took back what was just typed. That leaves the
// line that typing on the null line made.
func (r *recording) typingInterrupted() {
	s := r.noting()
	if s == nil || !s.fromNull || len(s.actions) > 0 || s.frame.Dot.Line.Next() == nil {
		return
	}
	// Text put in from column 1 leaves no blanks before it.
	dot := recordedPlaceOf(s.frame.Dot)
	start := recordedPlace{dot.line, 1}
	s.actions = append(s.actions,
		action{kind: moving, move: markMove{from: dot, dot: start}},
		action{kind: pasting, command: CmdInsertText, text: "x"},
		action{command: CmdDeleteChar}.counting(-1))
	s.noteMove(start, "")
}

// settingMade notes a reply to a command that prompts for settings until there
// are no more.
func (r *recording) settingMade(reply string) {
	if s := r.noting(); s != nil {
		s.actions = append(s.actions, action{
			command: s.asked.command, params: newParams(reply), leaves: s.asked.leaves,
		})
	}
}

// asking returns the command of the step in progress, or nil if there is none.
func (r *recording) asking() *askedCommand {
	if r == nil || r.open == nil {
		return nil
	}
	return r.open.asked
}

func (r *recording) ask(a action, tpar *text.TPar) {
	if r != nil && r.open != nil {
		returns := r.returnFramesNow()
		r.open.asked = &askedCommand{
			action: a, tpar: tpar, replies: map[int][]string{}, returnsBefore: returns,
			visits: []frameVisit{{frame: r.open.frame, dot: r.open.dot}},
			path:   []arrival{{frame: r.open.frame, returns: returnFrames{r.open.frame: returns[r.open.frame]}}},
		}
	}
}

// askComment is ask for what has no command.
func (r *recording) askComment(comment string) {
	r.ask(action{kind: remark, text: comment}, nil)
}

// openedFile notes that the file name was opened in frame, which is where the editor was
// unless moved is set. isNew is set if there was no such file.
func (r *recording) openedFile(frame *Frame, name string, moved, isNew bool) {
	asked := r.asking()
	if asked == nil {
		return
	}
	edit := action{frame: frame, command: CmdFileEdit, params: newParams(name)}
	if isNew {
		start := edit
		start.command = CmdFileOutput
		edit.otherwise = &start
	}
	if moved {
		asked.opened = append(asked.opened, editAction(frame))
	}
	asked.opened = append(asked.opened, edit)
}

// openedFrame notes that the editor went to frame, as that has the file that was to be opened,
// but not as FE would open it.
func (r *recording) openedFrame(frame *Frame) {
	if asked := r.asking(); asked != nil {
		asked.opened = append(asked.opened, editAction(frame))
	}
}

func (r *recording) openedDirectory(name string) {
	if asked := r.asking(); asked != nil {
		asked.opened = append(asked.opened, action{command: CmdFileDirectory, params: newParams(name)})
	}
}

func (r *recording) askBinding(b *keyBinding) {
	// What the mouse did depends on its event, so it is noted as it is done.
	if b.Command != CmdMouse {
		r.ask(bindingAction(b), b.Tpar)
	}
}

// keyRead notes a key of a command line, after the introducer.
func (r *recording) keyRead(key int) {
	if r != nil && r.open != nil {
		written := ""
		if !terminal.IsSpecialKey(key) {
			// As a parameter keeps it: a line break or a tab typed there is a space.
			written = text.NewStrFrom(string(rune(key))).String()
		}
		r.open.keys = append(r.open.keys, commandKey{key: key, text: written})
	}
}

// commandBegins notes that the last key read is the first of a command.
func (r *recording) commandBegins() {
	if r != nil && r.open != nil {
		r.open.keys[len(r.open.keys)-1].begins = true
	}
}

// keyIsCommand notes that the last key of the command line is the command bound
// to it, which is written in its place unless it is a character that will name it when the
// script is compiled.
func (r *recording) keyIsCommand(b *keyBinding) {
	if r == nil || r.open == nil {
		return
	}
	last := &r.open.keys[len(r.open.keys)-1]
	if !unicode.IsPrint(rune(last.key)) || r.bound[text.KeyToUpper(last.key)] {
		a := bindingAction(b)
		a.params = paramsOf(b.Tpar)
		// The command line carries on after a key's procedure that fails.
		last.procedure = a.kind == procedure
		a.failed = last.procedure
		if last.text = a.String(); last.text == "" {
			last.text = a.written().String() + "\n" // A comment ends with its line.
		}
	}
}

// keyBound notes that UK has bound key.
func (r *recording) keyBound(key int) {
	if r == nil {
		return
	}
	if r.bound == nil {
		r.bound = map[int]bool{}
	}
	r.bound[text.KeyToUpper(key)] = true
}

// askLine notes the command line just compiled, whose first instruction is in.
func (r *recording) askLine(in *instruction, oneCommand bool) {
	if r == nil || r.open == nil {
		return
	}
	keys := r.open.keys
	if !oneCommand {
		r.ask(procedureAction(linesOfKeys(keys)), nil)
		return
	}
	a := commandAction(in.Op, in.Rep, in.Cnt)
	if in.Op == CmdExtended {
		a = bindingAction(CmdTable.binding(text.KeyToUpper(keys[len(keys)-1].key)))
		a.rept, a.count = in.Rep, in.Cnt
	}
	r.ask(a, in.Tpar)
	r.open.asked.keyInLine = in.Op == CmdExtended
}

// linesOfKeys returns what was typed as a command line. It goes on to a new line, before
// a command, only when there is no more room in a frame's line.
func linesOfKeys(keys []commandKey) string {
	const room = text.MaxStrLen - len("[]")
	var lines, line, command strings.Builder
	endCommand := func() {
		if line.Len()+command.Len() > room && line.Len() > 0 {
			lines.WriteString(line.String() + "\n")
			line.Reset()
		}
		line.WriteString(command.String())
		command.Reset()
	}
	for i, k := range keys {
		if k.begins {
			endCommand()
		}
		command.WriteString(k.text)
		if k.procedure && handlerFollows(keys[i+1:]) {
			// It has a handler already, and can have only one.
			whole := "(" + command.String() + ")"
			command.Reset()
			command.WriteString(whole)
		}
	}
	endCommand()
	return lines.String() + line.String()
}

func handlerFollows(keys []commandKey) bool {
	for _, k := range keys {
		if k.text != " " {
			return k.text == "["
		}
	}
	return false
}

// reply notes a reply to a prompt for the nr'th trailing parameter of the command in
// progress, but not of one that it runs.
func (r *recording) reply(nr int, reply string) {
	if asked := r.asking(); asked != nil && asked.ran <= 1 {
		asked.replies[nr] = append(asked.replies[nr], reply)
	}
}

// keyEnded notes whether a key's procedure succeeded in a command line. The last to
// end is the outermost.
func (r *recording) keyEnded(ok bool) {
	if asked := r.asking(); asked != nil && asked.keyInLine {
		asked.keyFailed = !ok
	}
}

// compileFailed notes that a procedure that the command in progress was to run, or to
// bind to a key, could not be compiled.
func (r *recording) compileFailed() {
	if asked := r.asking(); asked != nil {
		asked.notCompiled = true
	}
}

// refusedHere notes that the command typed is not allowed in this frame. One that is part
// of a procedure is refused by the script too.
func (r *recording) refusedHere() {
	if asked := r.asking(); asked != nil && asked.ran <= 1 && asked.kind == command {
		asked.refused = true
	}
}

// quitDeclined notes that a quit was asked about and declined.
func (r *recording) quitDeclined() {
	if asked := r.asking(); asked != nil {
		asked.quitDeclined = true
	}
}

func (r *recording) answered(answer verifyResponse) {
	if asked := r.asking(); asked != nil {
		asked.answers = append(asked.answers, answer)
	}
}

func (r *recording) foundAfter(counts []int) {
	if asked := r.asking(); asked != nil {
		asked.found, asked.foundByMoving = counts, len(counts) == 0
	}
}

// finish works out what the step's command is to be written as.
func (s *recordedStep) finish(ok bool) {
	asked := s.asked
	if asked.noted || asked.refused {
		return
	}
	if asked.kind == command {
		asked.noteTargets(s.frame, asked.command, asked.params(s.frame))
	}
	s.targets = slices.DeleteFunc(slices.Clone(asked.targets), func(a action) bool { return a.frame != s.frame })
	done := asked.actions(s.frame)
	if len(done) == 0 {
		s.actions = append(s.actions, s.targets...)
		return
	}
	last := &done[len(done)-1]
	if asked.notCompiled {
		// This ends the script that it is in, whatever handler it has.
		s.actions = append(s.actions, action{kind: remark, text: "did not compile: " + last.String()})
		s.noteWhereLeft(byFailure)
		return
	}
	if asked.quitDeclined {
		// Run where there is nothing to ask about, it would quit.
		s.actions = append(s.actions, action{kind: remark, text: "did not quit: " + last.String()})
		s.noteWhereLeft(byQuit)
		return
	}
	done[0].needs = asked.needs
	last.leaves = asked.leaves
	if asked.isProcedure() {
		done[0].equalsIn, done[0].targetIn = asked.equalsIn, asked.targetIn
	}
	switch {
	case asked.command == CmdReplace && !slices.Contains(asked.answers, verifyReplyAlways) && len(asked.answers) > 0:
		// Each replacement was agreed to by itself, so none is left to fail.
	case terminal.Interrupted():
		if !s.altered() && len(asked.opened) == 0 {
			s.actions = append(s.actions, s.targets...)
			return
		}
		what := last.String()
		if asked.kind == remark {
			what = asked.text
		}
		s.actions = append(s.actions, action{kind: remark, text: "interrupted: " + what})
		if len(asked.opened) > 0 {
			s.actions = append(s.actions, asked.opened...)
			return
		}
		s.noteWhereLeft(byInterrupt)
		return
	case !ok || asked.keyFailed:
		if !asked.isProcedure() && !s.altered() && len(asked.opened) == 0 {
			s.actions = append(s.actions, s.targets...)
			return
		}
		last.failed = true
	}
	s.actions = append(s.actions, done...)
	if asked.command == CmdReplace && s.frame.GetTpar.Len > 0 {
		// The searches that pass over matches set the target of G, which R does not.
		s.actions = append(s.actions,
			action{command: CmdGet, params: newParams(quotedParam(&s.frame.GetTpar)), onlyTarget: true}.counting(0))
	}
	if asked.command == CmdReplace && !slices.ContainsFunc(done, func(a action) bool { return a.command == CmdReplace }) {
		s.actions = append(s.actions, s.targets...)
	}
	if asked.foundByMoving {
		s.noteMove(s.dot, byMatch)
	}
	s.actions = append(s.actions, asked.opened...)
	if asked.switchesMode() {
		// Typed, it sets the Equals mark, which EP does not.
		s.noteMove(recordedPlaceOf(s.frame.Dot), "")
	}
}

// noteTargets notes that the command, or one in it, is a search in frame, if it is, and
// whether that was given a target or used the last one.
func (c *askedCommand) noteTargets(frame *Frame, command Commands, given params) {
	set := action{frame: frame, command: command, params: given, onlyTarget: true}
	switch command {
	case CmdGet, CmdReplace:
		set = set.counting(0)
	case CmdEqualString:
		set.failed = true
	default:
		return
	}
	switch {
	case len(given.parts) == 0 || given.mayPrompt():
	case given.parts[0] != "":
		c.targets = slices.DeleteFunc(c.targets, func(a action) bool { return a.frame == frame && a.command == command })
		c.targets = append(c.targets, set)
	case !slices.Contains(c.targetIn, frame):
		c.targetIn = append(c.targetIn, frame)
	}
}

// switchesMode reports whether the command changes the keyboard mode as it was typed,
// but in a script would insert or overtype text.
func (c *askedCommand) switchesMode() bool {
	return FileData.OldCmds && c.kind == command && takesTextOnlyInSpans(c.command)
}

// actions returns the commands that do what the command did in frame, given how
// it was answered.
func (c *askedCommand) actions(frame *Frame) []action {
	a := c.action
	if a.kind != command {
		return []action{a}
	}
	switch a.command {
	case CmdNoop, CmdHelp, CmdExitSuccess, CmdResizeWindow:
		return nil
	}
	if c.switchesMode() {
		mode := map[Commands]keyboardMode{CmdInsertText: modeInsert, CmdOvertypeText: modeOvertype}
		return []action{settingMode(mode[a.command])}
	}
	if CmdTable.Attributes[a.command].TpCount >= 0 || a.rept != LeadParamMinus {
		a.params = c.params(frame)
	}
	switch a.command {
	case CmdGet:
		return c.searches(a)
	case CmdReplace:
		return c.replacements(a)
	case CmdDoLastCommand:
		a.command, a.params = CmdSpanExecute, newParams(CommandFrameName)
	}
	return []action{a}
}

// params returns the command's parameters, with the replies in place of its
// prompts, and the target it used if it was given none.
func (c *askedCommand) params(frame *Frame) params {
	given := paramsOf(c.tpar)
	if len(c.replies) > 0 {
		answered := make([]string, len(given.parts))
		for i, part := range given.parts {
			replies := slices.Clone(c.replies[i+1])
			answered[i] = answeredParam(given.delim, part, &replies)
		}
		given = newParams(answered...)
	}
	if len(given.parts) == 0 || given.parts[0] != "" {
		return given
	}
	switch c.command {
	case CmdGet:
		return newParams(quotedParam(&frame.GetTpar))
	case CmdEqualString:
		return newParams(quotedParam(&frame.EqsTpar))
	case CmdReplace:
		return newParams(quotedParam(&frame.Rep1Tpar), quotedParam(&frame.Rep2Tpar))
	}
	return given
}

// answeredParam returns what a parameter in delim comes to, as it is written within
// another, once its prompts are answered by replies in turn. It follows tparAnalyse,
// which works out what is nested in a parameter first.
func answeredParam(delim rune, param string, replies *[]string) string {
	for {
		if isNested(param) && !isQuote(delim) {
			param = answeredParam(rune(param[0]), param[1:len(param)-1], replies) // All of them are ASCII.
		}
		looksUp := delim == text.TpdSpan || delim == text.TpdEnvironment
		switch {
		case (delim == text.TpdPrompt || looksUp) && len(*replies) > 0:
			// A prompt left over after a look up was in the text that it found.
			param, *replies = (*replies)[0], (*replies)[1:]
			delim = 0
		case delim == text.TpdPrompt:
			return "" // It was not needed, so it was never shown.
		case isNestingDelimiter(delim):
			return string(delim) + param + string(delim)
		default:
			return param
		}
	}
}

func isQuote(delim rune) bool {
	return delim == text.TpdSmart || delim == text.TpdExact || delim == text.TpdLit
}

// searches returns the searches that lead to the match that was accepted.
func (c *askedCommand) searches(get action) []action {
	refused := 0
	for _, answer := range c.answers {
		if !accepted(answer) {
			refused++
		}
	}
	switch {
	case c.foundByMoving:
		// This only makes it the target for the next search that is given none.
		return []action{get.counting(0)}
	case len(c.found) > 0:
		var done []action
		for _, count := range c.found {
			done = append(done, get.counting(count))
		}
		return done
	case refused == 0:
	case get.count < 0:
		get = get.counting(get.count - refused)
	default:
		get = get.counting(get.count + refused)
	}
	return []action{get}
}

// replacements returns what R did as each match was agreed to or passed over.
func (c *askedCommand) replacements(replace action) []action {
	if len(c.answers) == 0 {
		return []action{replace}
	}
	step := 1
	switch replace.rept {
	case LeadParamMinus, LeadParamNInt, LeadParamNIndef:
		step = -1
	}
	var done []action
	refused, replaced := 0, 0
	for _, answer := range c.answers {
		if !accepted(answer) {
			refused++
			continue
		}
		if refused > 0 {
			get := action{command: CmdGet, params: params{replace.params.delim, replace.params.parts[:1]}}
			done = append(done, get.counting(refused*step))
			refused = 0
		}
		next := replace.counting(step)
		if answer == verifyReplyAlways {
			next = replace
			if replace.rept != LeadParamPIndef && replace.rept != LeadParamNIndef {
				next = replace.counting(replace.count - replaced*step)
			}
		}
		done = append(done, next)
		replaced++
	}
	return done
}

func (r *recording) actions() []action {
	var all []action
	for _, s := range r.steps {
		for _, a := range s.remaining() {
			if a.frame == nil {
				a.frame = s.frame
			}
			all = append(all, a)
		}
	}
	return withTargetsUsed(all)
}

// withTargetsUsed leaves out the actions that only set a target that no later one uses.
func withTargetsUsed(actions []action) []action {
	usedLater := map[*Frame]bool{}
	var all []action
	for _, a := range slices.Backward(actions) {
		if a.onlyTarget && !usedLater[a.frame] {
			continue
		}
		for _, frame := range a.targetIn {
			usedLater[frame] = true
		}
		all = append(all, a)
	}
	slices.Reverse(all)
	return all
}

// script returns what was recorded as a procedure.
func (r *recording) script() script {
	return written(withModes(drafted(r.actions())))
}
