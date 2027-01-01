// Starting and stopping a recording (UL).

package ludwig

import (
	"fmt"

	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// Messages from UL.
const (
	MsgFrameBeingRecorded text.Error = "Can't kill the frame being recorded into."
	MsgNotInAProcedure    text.Error = "Not allowed in a command procedure."
	MsgNotRecording       text.Error = "Nothing is being recorded."
)

func execUserLearn(s *execState) {
	switch {
	case terminal.LudwigMode != terminal.LudwigScreen:
		s.cmdErr = MsgScreenModeOnly
		return
	case s.fromSpan:
		s.cmdErr = MsgNotInAProcedure
		return
	}
	message, err := s.learn()
	if s.cmdErr = err; err == nil {
		showAfterMoving(s.currentFrame, message)
		s.cmdSuccess = true
	}
}

// learn does what UL asks for, and returns what to say.
func (s *execState) learn() (text.Error, error) {
	abandon := s.rept == LeadParamMinus
	name := ""
	// A prompt is only for the name of a new recording.
	if !abandon && (recorder == nil || s.tparam.Dlm != text.TpdPrompt) {
		var request text.TPar
		if err := tparGet1(s.currentFrame, s.tparam, s.command, &request); err != nil {
			return "", err
		}
		name = request.Str.Slice(1, request.Len)
	}
	switch {
	case recorder == nil && name == "":
		return "", MsgNotRecording
	case recorder == nil:
		return startRecording(s.currentFrame, name)
	case name != "":
		return "", text.Error(fmt.Sprintf("Already recording into %s.", recorder.into.Span.Name))
	case abandon:
		return abandonRecording(s.currentFrame, s.ed.codeStore()), nil
	}
	return stopRecording(), nil
}

func startRecording(current *Frame, name string) (text.Error, error) {
	if span, found := spans.find(name); found {
		if span.Frame != nil {
			return "", MsgFrameOfThatNameExists
		}
		return "", MsgSpanOfThatNameExists
	}
	into, ok := FrameEdit(current, name)
	if !ok {
		return "", text.ErrQuiet
	}
	recorder = &recording{into: into}
	return text.Error(fmt.Sprintf("Recording into %s.", name)), nil
}

func stopRecording() text.Error {
	into, script := recorder.into, recorder.script()
	recorder = nil
	name, count := into.Span.Name, script.commandCount()
	if count == 0 {
		return text.Error(fmt.Sprintf("No commands to write into %s.", name))
	}
	into.addLines(script.lines())
	return text.Error(fmt.Sprintf("%d command%s written into %s.", count, plural(count), name))
}

// abandonRecording ends the recording without writing it. Its frame goes too, if
// it can and has no text, so that the name can be used again.
func abandonRecording(current *Frame, c *compiler) text.Error {
	into := recorder.into
	name := into.Span.Name
	recorder = nil
	if into.LastLine().Prev() == nil {
		_ = frameKill(current, c, name) // It stays if it is being edited.
	}
	return text.Error(fmt.Sprintf("Recording into %s abandoned.", name))
}

// recordedInto reports whether frame is being recorded into, and so has to stay.
func (r *recording) recordedInto(frame *Frame) bool { return r != nil && r.into == frame }

// addLines puts lines at the end of the frame, after what may have been put there
// during the recording, with Dot at the first of them.
func (frame *Frame) addLines(lines []string) {
	added := newTextLines(lines)
	end := frame.LastLine()
	text.LinesInject(added, end)
	frame.ModifiedAt(end, 1)
	frame.Dot = text.MarkCreate(added[0], 1, frame.Dot)
}
