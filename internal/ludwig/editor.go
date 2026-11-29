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
// Description:  Editor holds the state of an editing session: the
//               automatically defined frames, and the state that used to
//               live in package-level variables. It is created at start-up
//               and passed to the command execution functions.

package ludwig

// Editor holds the state of an editing session.
type Editor struct {
	cmd  *FrameObject
	heap *FrameObject
	oops *FrameObject
}

// NewEditor creates an editor using the given automatically defined frames.
func NewEditor(cmdFrame *FrameObject, heapFrame *FrameObject, oopsFrame *FrameObject) *Editor {
	return &Editor{
		cmd:  cmdFrame,
		heap: heapFrame,
		oops: oopsFrame,
	}
}

// Cmd returns the COMMAND frame.
func (ed *Editor) Cmd() *FrameObject {
	return ed.cmd
}

// Heap returns the HEAP frame.
func (ed *Editor) Heap() *FrameObject {
	return ed.heap
}

// Oops returns the OOPS frame.
func (ed *Editor) Oops() *FrameObject {
	return ed.oops
}
