/**********************************************************************}
{                                                                      }
{            L      U   U   DDDD   W      W  IIIII   GGGG              }
{            L      U   U   D   D   W    W     I    G                  }
{            L      U   U   D   D   W ww W     I    G   GG             }
{            L      U   U   D   D    W  W      I    G    G             }
{            LLLLL   UUU    DDDD     W  W    IIIII   GGGG              }
{                                                                      }
{**********************************************************************/

// Name:         EDITOR
//
// Description:  The state of an editing session: the automatically defined
//               frames, and the state that used to live in package-level
//               variables. Created at start-up and passed to the command
//               execution functions.

package ludwig

import "ludwig-go/internal/text"

type Editor struct {
	cmd      *Frame
	heap     *Frame
	oops     *Frame
	compiler *Compiler
	files    FileState

	// execute runs one command. The commands and the interpreter use it to
	// run another command, which is how they reach the dispatcher without
	// depending on it.
	execute ExecuteFunc
}

// ExecuteFunc runs one command on a frame, returning the frame the editor is
// left in and whether the command succeeded.
type ExecuteFunc func(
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
	return &Editor{compiler: NewCompiler(), execute: Execute}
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
	return ed.execute(frame, ed, command, rept, count, tparam, fromSpan)
}

func (ed *Editor) SetFrames(cmdFrame *Frame, heapFrame *Frame, oopsFrame *Frame) {
	ed.cmd = cmdFrame
	ed.heap = heapFrame
	ed.oops = oopsFrame
}

func (ed *Editor) Compiler() *Compiler {
	return ed.compiler
}

func (ed *Editor) Files() *FileState {
	return &ed.files
}

func (ed *Editor) Cmd() *Frame {
	return ed.cmd
}

func (ed *Editor) Heap() *Frame {
	return ed.heap
}

func (ed *Editor) Oops() *Frame {
	return ed.oops
}
