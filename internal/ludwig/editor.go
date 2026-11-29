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

type Editor struct {
	cmd      *FrameObject
	heap     *FrameObject
	oops     *FrameObject
	compiler *Compiler
	files    FileState
}

// NewEditor creates an editor with no frames: creating the automatically
// defined frames needs the compiler this returns, so they are recorded
// afterwards with SetFrames.
func NewEditor() *Editor {
	return &Editor{compiler: NewCompiler()}
}

func (ed *Editor) SetFrames(cmdFrame *FrameObject, heapFrame *FrameObject, oopsFrame *FrameObject) {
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

func (ed *Editor) Cmd() *FrameObject {
	return ed.cmd
}

func (ed *Editor) Heap() *FrameObject {
	return ed.heap
}

func (ed *Editor) Oops() *FrameObject {
	return ed.oops
}
