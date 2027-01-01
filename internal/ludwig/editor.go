// The state of an editing session: the automatically defined frames, and
// the state that used to live in package-level variables. Created at
// start-up and passed to the command execution functions.

package ludwig

import "ludwig-go/internal/text"

// Editor owns a session's state: its three automatic frames, the compiled
// code store, the open files, and the function that runs one command.
type Editor struct {
	cmd      *Frame
	heap     *Frame
	oops     *Frame
	compiler *compiler
	files    FileState
	// stopped is where the procedure run by the last command stopped, or nil if
	// that command was not a procedure that failed.
	stopped *stoppedProcedure

	// execute runs one command. The commands and the interpreter use it to
	// run another command, which is how they reach the dispatcher without
	// depending on it.
	execute executeFunc
}

// executeFunc runs one command on a frame, returning the frame the editor is
// left in and whether the command succeeded.
type executeFunc func(
	frame *Frame,
	ed *Editor,
	command Commands,
	rept LeadParam,
	count int,
	tparam *text.TPar,
	fromSpan bool,
) (*Frame, bool)

// NewEditor creates an editor with no frames: creating the automatically
// defined frames needs the compiler this returns, so they are recorded
// afterwards with SetFrames.
func NewEditor() *Editor {
	return &Editor{compiler: newCompiler(), execute: Execute}
}

// Execute runs one command, as Execute does.
func (ed *Editor) Execute(
	frame *Frame,
	command Commands,
	rept LeadParam,
	count int,
	tparam *text.TPar,
	fromSpan bool,
) (*Frame, bool) {
	recorder.running(frame, command, rept, count, tparam)
	after, ok := ed.execute(frame, ed, command, rept, count, tparam, fromSpan)
	recorder.ran(after, command, rept, count, ok)
	return after, ok
}

// SetFrames records the three automatic frames, which NewEditor cannot
// create because they need the editor that returns them.
func (ed *Editor) SetFrames(cmdFrame *Frame, heapFrame *Frame, oopsFrame *Frame) {
	ed.cmd = cmdFrame
	ed.heap = heapFrame
	ed.oops = oopsFrame
}

func (ed *Editor) codeStore() *compiler {
	return ed.compiler
}

// Files returns the table of open files.
func (ed *Editor) Files() *FileState {
	return &ed.files
}

func (ed *Editor) cmdFrame() *Frame {
	return ed.cmd
}

func (ed *Editor) heapFrame() *Frame {
	return ed.heap
}

func (ed *Editor) oopsFrame() *Frame {
	return ed.oops
}
