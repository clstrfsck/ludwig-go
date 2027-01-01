// Writing what a command set, when undoing leaves nowhere to run it as it was typed.

package ludwig

import (
	"regexp"
	"slices"
	"strings"

	"ludwig-go/internal/text"
)

// setting is something that a command set, which undoing does not take back.
type setting struct {
	action
	frame *Frame
	// dot is where Dot was when it was set or, for a mark or a span, where that is now.
	dot recordedPlace
	// start is where a span starts. It ends at dot.
	start recordedPlace
	// span is the span that was set, or nothing.
	span string
}

// frameVisit is a frame that a command was in, and where it found and left Dot there.
type frameVisit struct {
	frame      *Frame
	dot, ended recordedPlace
	equals     *recordedPlace // where it left the Equals mark, or nil if that is not set
	// killed is set if the command left no frame.
	killed bool
}

// setByCommand notes that command, which has just begun in frame, sets something.
func (c *askedCommand) setByCommand(frame *Frame, command Commands, rept LeadParam, count int, tpar *text.TPar) {
	a := commandAction(command, rept, count)
	a.params = paramsOf(tpar)
	a.needs = modeNeeded(frame, command, true)
	c.settings = append(c.settings, setting{action: a, frame: frame, dot: recordedPlaceOf(frame.Dot)})
}

// ranSetting notes whether the command last noted by running succeeded.
func (r *recording) ranSetting(command Commands, ok bool) {
	asked := r.asking()
	if asked == nil || !setsSomething[command] || len(asked.settings) == 0 {
		return
	}
	last := len(asked.settings) - 1
	done := asked.settings[last]
	earlier := asked.settings[:last]
	if ok {
		// Only the last of those that a repeated procedure makes again is needed.
		earlier = slices.DeleteFunc(earlier, func(s setting) bool { return s.replacedBy(done) })
		earlier = append(earlier, done)
	}
	asked.settings = earlier
}

func (m setting) replacedBy(later setting) bool {
	if m.frame != later.frame || m.command != later.command {
		return false
	}
	if m.command == CmdMark {
		return text.Abs(m.count) == text.Abs(later.count)
	}
	return m.span == later.span && m.String() == later.String()
}

// spanSet notes the name of the span that the command in progress has set.
func (r *recording) spanSet(name string) {
	if asked := r.asking(); asked != nil && len(asked.settings) > 0 {
		asked.settings[len(asked.settings)-1].span = name
	}
}

// keepState notes how the step left what it set and the frames that it was in.
func (s *recordedStep) keepState() {
	asked := s.asked
	if !s.hasState() {
		return
	}
	if !asked.isProcedure() {
		// These have the replies that were given, and are what is written for the command.
		made := slices.DeleteFunc(asked.settings, func(m setting) bool { return m.span == "" && m.command != CmdMark })
		for _, a := range s.actions {
			if a.kind == command && setsSomething[a.command] && !isPlaced(a.command) && a.command != CmdSpanAssign {
				made = append(made, setting{action: a, frame: s.frame, dot: s.dot})
			}
		}
		asked.settings = made
	}
	for i := range asked.visits {
		if v := &asked.visits[i]; v.frame.Dot == nil {
			v.killed = true
		} else {
			v.leftAsNow()
		}
	}
	asked.settings = slices.DeleteFunc(asked.settings, func(m setting) bool {
		switch m.command {
		case CmdSpanDefine:
			_, found := spans.find(m.span)
			return !found && m.rept != LeadParamMinus
		case CmdSpanAssign:
			// What is put in a frame with a history can be undone.
			span, found := spans.find(m.span)
			return !found || span.MarkOne.Line.Frame().History != nil
		case CmdCommand:
			return m.leaves == nil // It put the introducer in the text.
		case CmdFrameEdit, CmdSpanCompile:
			return true
		}
		return false
	})
	for i := range asked.settings {
		asked.settings[i].findPlace(true)
	}
}

func (v *frameVisit) leftAsNow() {
	v.ended, v.equals = recordedPlaceOf(v.frame.Dot), nil
	if mark := v.frame.Marks[text.MarkEquals]; mark != nil {
		equals := recordedPlaceOf(mark)
		v.equals = &equals
	}
}

// isPlaced reports whether what command sets is a place in the text.
func isPlaced(command Commands) bool { return command == CmdMark || command == CmdSpanDefine }

// findPlace notes where a mark or a span is now. If it is no longer set, a later command
// did that, unless the command that set it has only just ended.
func (m *setting) findPlace(justEnded bool) {
	switch {
	case m.command == CmdMark:
		nr := text.Abs(m.count)
		if mark := m.frame.Marks[nr]; mark != nil {
			m.action = commandAction(CmdMark, LeadParamNone, 1).counting(nr)
			m.dot = recordedPlaceOf(mark)
		} else if justEnded {
			m.action = commandAction(CmdMark, LeadParamNInt, -nr)
		}
	case m.command == CmdSpanDefine && m.rept != LeadParamMinus:
		span, found := spans.find(m.span)
		if found && span.Frame == nil && frameOf(span.MarkOne.Line.Frame()) == m.frame {
			m.action = commandAction(CmdSpanDefine, LeadParamMarker, text.MarkEquals)
			m.params = newParams(m.span)
			m.start, m.dot = recordedPlaceOf(span.MarkOne), recordedPlaceOf(span.MarkTwo)
		}
	}
}

// putBackIn notes that what the command set is to be written in frame as starting from
// dot, where undoing put Dot, and ending there.
func (c *askedCommand) putBackIn(frame *Frame, dot recordedPlace) {
	for i := range c.visits {
		if v := &c.visits[i]; v.frame == frame {
			v.dot, v.ended = dot, dot
		}
	}
}

// undoneIn notes that the command itself has been undone in frame. Undoing leaves Dot where
// the command's first edit was, unless the command began in that frame.
func (c *askedCommand) undoneIn(frame *Frame) {
	for i := range c.visits {
		if v := &c.visits[i]; v.frame == frame && !v.killed {
			v.leftAsNow()
		}
	}
	c.findPlacesIn(frame)
}

// findPlacesIn finds where undoing has left the marks and spans that the command set.
func (c *askedCommand) findPlacesIn(frame *Frame) {
	for i := range c.settings {
		if c.settings[i].frame == frame {
			c.settings[i].findPlace(false)
		}
	}
}

var (
	// usesDotColumn finds the parameters of EP that depend on where Dot is.
	usesDotColumn = regexp.MustCompile(`(?i)\bt=[sc]|\bm=.*\.`)
	// usesDotLine finds those that take tab stops from Dot's line, or put it in.
	usesDotLine = regexp.MustCompile(`(?i)\bt=[tir]`)
)

func (m setting) needsColumn() bool {
	switch m.command {
	case CmdSetMarginLeft, CmdSetMarginRight:
		return m.rept != LeadParamMinus
	case CmdFrameParameters:
		return usesDotColumn.MatchString(m.params.String())
	}
	return false
}

// canRepeat reports whether the setting can be made by a command of its own.
func (m setting) canRepeat() bool {
	if isPlaced(m.command) && m.rept != LeadParamMinus {
		return true
	}
	prompts := m.params.delim == text.TpdPrompt || slices.ContainsFunc(m.params.parts, func(part string) bool {
		return isNested(part) && strings.ContainsRune(part, text.TpdPrompt)
	})
	switch m.command {
	case CmdFrameParameters:
		// With no parameter it prompts, or only shows them.
		return !prompts && len(m.params.parts) > 0 && !usesDotLine.MatchString(m.params.String())
	case CmdFileInput, CmdFileOutput, CmdFileEdit, CmdFileWrite, CmdFileRewind, CmdFileKill, CmdFileSave,
		CmdFileDirectory, CmdFileGlobalInput, CmdFileGlobalOutput, CmdFileGlobalRewind, CmdFileGlobalKill:
		return false
	}
	return !prompts
}

// whatItSet returns the commands that leave set what the step set, and Dot where it was
// left in each frame, without doing anything else that it did.
func (s *recordedStep) whatItSet() []action {
	if s.asked == nil {
		if s.left != nil {
			return []action{editAction(s.left)}
		}
		return nil
	}
	var all []action
	in, last := s.frame, s.frame
	if s.left != nil {
		last = s.left
	}
	goTo := func(frame *Frame) {
		if frame != in {
			edit := editAction(frame)
			edit.frame = in
			all = append(all, edit)
			in = frame
		}
	}
	for _, v := range s.asked.visits {
		if v.killed {
			continue
		}
		goTo(v.frame)
		dot := v.dot
		unsure := slices.Contains(s.changed, v.frame.Frame) && !slices.Contains(s.undoneIn, v.frame.Frame)
		move := func(to recordedPlace, equals *recordedPlace, by string) {
			if dot != to || equals != nil {
				all = append(all, action{
					kind: moving, frame: v.frame, move: markMove{from: dot, dot: to, equals: equals, by: by, unsure: unsure},
				})
				dot = to
			}
		}
		for _, m := range s.asked.settings {
			switch {
			case m.frame != v.frame || !s.repeats(m):
				continue
			case m.command == CmdSpanDefine && m.rept == LeadParamMarker:
				move(m.dot, &m.start, bySetting)
			case m.command == CmdMark && m.count > 0:
				move(m.dot, nil, bySetting)
			case m.needsColumn():
				move(recordedPlace{dot.line, m.dot.col}, nil, bySetting)
			}
			a := m.action
			a.frame = v.frame
			// It may have been made and killed by the same procedure.
			a.failed = a.failed || s.asked.isProcedure() && a.command == CmdFrameKill
			all = append(all, a)
		}
		move(v.ended, v.equals, byUndo)
	}
	goTo(last)
	return all
}

// repeats reports whether whatItSet makes the setting m again. What was typed as one
// command and has not been undone is not affected by where it is run.
func (s *recordedStep) repeats(m setting) bool {
	return m.canRepeat() || !s.asked.isProcedure() && len(s.undoneIn) == 0
}

// setsMoreThanItCanRepeat reports whether whatItSet leaves something out.
func (s *recordedStep) setsMoreThanItCanRepeat() bool {
	return s.asked != nil && slices.ContainsFunc(s.asked.settings, func(m setting) bool { return !s.repeats(m) })
}
