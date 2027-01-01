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
	// leg is where it was set, as an index in the command's path.
	leg int
}

// frameVisit is a frame that a command was in, and where it found and left Dot there.
type frameVisit struct {
	frame      *Frame
	dot, ended recordedPlace
	equals     *recordedPlace // where it left the Equals mark, or nil if that is not set
	// began and stopped are dot and ended as they were before any undoing.
	began, stopped recordedPlace
	// killed is set if the command left no frame.
	killed bool
}

// setByCommand notes that command, which has just begun in frame, sets something.
func (c *askedCommand) setByCommand(frame *Frame, command Commands, rept LeadParam, count int, tpar *text.TPar) {
	a := commandAction(command, rept, count)
	a.params = paramsOf(tpar)
	a.needs = modeNeeded(frame, command, true)
	c.settings = append(c.settings, setting{action: a, frame: frame, dot: recordedPlaceOf(frame.Dot), leg: len(c.path) - 1})
}

// ran notes that a command last noted by running has ended in frame, and whether it
// succeeded.
func (r *recording) ran(frame *Frame, command Commands, rept LeadParam, count int, ok bool) {
	asked := r.asking()
	if asked == nil {
		return
	}
	if command == CmdFrameReturn && ok {
		r.linksUsed(asked.path[len(asked.path)-1].frame, count)
		asked.arrive(frame, []action{commandAction(command, rept, count)})
	} else {
		if command == CmdFrameReturn {
			r.linkMissed(asked.path[len(asked.path)-1].frame, count)
		}
		asked.arrive(frame, nil)
	}
	if !setsSomething[command] || command == CmdFrameEdit || len(asked.settings) == 0 {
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
	if m.command != later.command {
		return false
	}
	switch m.command {
	case CmdMark:
		return m.frame == later.frame && text.Abs(m.count) == text.Abs(later.count)
	case CmdSpanDefine:
		if m.isPlaced() && later.isPlaced() {
			return m.span == later.span
		}
	case CmdUserKey, CmdSpanAssign, CmdInsertMode, CmdOvertypeMode, CmdCommand:
	default:
		if m.frame != later.frame {
			return false
		}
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
		asked.settings = s.typedSettings()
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
		case CmdSpanCompile:
			return true
		}
		return false
	})
	for i := range asked.settings {
		asked.settings[i].findPlace(true)
	}
}

// typedSettings returns what a command that is not a procedure set, as it is written for
// the command, which has the replies that were given.
func (s *recordedStep) typedSettings() []setting {
	var made []setting
	span := ""
	for _, m := range s.asked.settings {
		if m.isPlaced() {
			made = append(made, m)
		}
		span = m.span
	}
	for _, a := range s.actions {
		if a.kind == command && setsSomething[a.command] && a.command != CmdFrameEdit && !a.isPlaced() {
			made = append(made, setting{action: a, frame: s.frame, dot: s.dot, span: span})
		}
	}
	return made
}

// left notes where the command left Dot in each frame that it was in.
func (c *askedCommand) left() {
	c.returnsAfter = recorder.returnFramesNow()
	for i := range c.visits {
		if v := &c.visits[i]; v.frame.Dot == nil {
			v.killed = true
		} else {
			v.leftAsNow()
			v.began, v.stopped = v.dot, v.ended
		}
	}
}

func (v *frameVisit) leftAsNow() {
	v.ended, v.equals = recordedPlaceOf(v.frame.Dot), nil
	if mark := v.frame.Marks[text.MarkEquals]; mark != nil {
		equals := recordedPlaceOf(mark)
		v.equals = &equals
	}
}

// isPlaced reports whether what the action sets, or takes away if it is a mark, is a place
// in the text.
func (a action) isPlaced() bool {
	return a.command == CmdMark || a.command == CmdSpanDefine && a.rept != LeadParamMinus
}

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
		} else if m.count > 0 {
			m.placeAnywhere()
		}
	case m.command == CmdSpanDefine && m.rept != LeadParamMinus:
		span, found := spans.find(m.span)
		if found && span.Frame == nil && frameOf(span.MarkOne.Line.Frame()) == m.frame {
			m.action = commandAction(CmdSpanDefine, LeadParamMarker, text.MarkEquals)
			m.params = newParams(m.span)
			m.start, m.dot = recordedPlaceOf(span.MarkOne), recordedPlaceOf(span.MarkTwo)
		} else if !justEnded {
			m.placeAnywhere()
		}
	}
}

// placeAnywhere puts a mark or a span that is no longer set where Dot is, as the line that it
// was on may have gone.
func (m *setting) placeAnywhere() {
	m.dot = recordedPlaceOf(m.frame.Dot)
	m.start = m.dot
}

// putBackIn notes that what the command set is to be written in frame as starting from
// dot, where undoing put Dot, and ending there.
func (c *askedCommand) putBackIn(frame *Frame, dot recordedPlace) {
	for i := range c.visits {
		if v := &c.visits[i]; v.frame == frame && !v.killed {
			v.leftAsNow()
			v.dot, v.ended = dot, dot
		}
	}
}

// redoneIn notes that the command itself has been redone in frame, and returns where that
// left Dot.
func (c *askedCommand) redoneIn(frame *Frame) recordedPlace {
	v := c.visit(frame)
	v.dot, v.ended = v.began, v.stopped
	return v.ended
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
	// usesDotColumn finds the parameters of EP, without spaces, that depend on where Dot is.
	usesDotColumn = regexp.MustCompile(`(?i)\bt=[sc]|\bm=.*\.`)
	// usesDotLine finds those that take tab stops from Dot's line, or put it in.
	usesDotLine = regexp.MustCompile(`(?i)\bt=[tir]`)
)

// withoutSpaces returns the parameters as EP reads them, for usesDotColumn and usesDotLine.
func (p params) withoutSpaces() string { return strings.ReplaceAll(p.String(), " ", "") }

func (m setting) needsColumn() bool {
	switch m.command {
	case CmdSetMarginLeft, CmdSetMarginRight:
		return m.rept != LeadParamMinus
	case CmdFrameParameters:
		return usesDotColumn.MatchString(m.params.withoutSpaces())
	}
	return false
}

// canRepeat reports whether the setting can be made by a command of its own.
func (m setting) canRepeat() bool {
	if m.isPlaced() && m.rept != LeadParamMinus {
		return true
	}
	prompts := m.params.mayPrompt()
	switch m.command {
	case CmdFrameParameters:
		// With no parameter it prompts, or only shows them. In a span it may be anything.
		return !prompts && len(m.params.parts) > 0 && !m.params.nameSpan() && !usesDotLine.MatchString(m.params.withoutSpaces())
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
		// A close only went to another frame.
		return slices.DeleteFunc(slices.Clone(s.actions), func(a action) bool {
			return a.command != CmdFrameEdit && a.command != CmdFrameReturn
		})
	}
	return s.retraced(byUndo, s.asked.settings)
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
