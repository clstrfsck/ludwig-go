/**********************************************************************}
{                                                                      }
{            L      U   U   DDDD   W      W  IIIII   GGGG              }
{            L      U   U   D   D   W    W     I    G                  }
{            L      U   U   D   D   W ww W     I    G   GG             }
{            L      U   U   D   D    W  W      I    G    G             }
{            LLLLL   UUU    DDDD     W  W    IIIII   GGGG              }
{                                                                      }
{**********************************************************************/

// Name:         EXECSTATE
//
// Description:  The state one command handler works on.

package ludwig

import "ludwig-go/internal/text"

// execState is what a command handler is given: the command and its
// parameters, the frame it acts on, and where it reports its result.
//
// A handler sets cmdSuccess when the command succeeded, and may set cmdErr
// to a message Execute shows afterwards, at the command boundary. Leaving
// both alone means the command failed silently, which is what drives the
// [...:...] alternation. Assigning currentFrame changes the frame the
// editor is in.
type execState struct {
	ed       *Editor
	command  Commands
	rept     LeadParam
	count    int
	tparam   *text.TPar
	fromSpan bool

	// theMark is the mark the leading parameter named, for the commands
	// that take one, and oldFrame the frame the command started in.
	theMark  *text.Mark
	oldFrame *Frame

	currentFrame *Frame
	cmdSuccess   bool
	cmdErr       error

	// returned is set where the old switch returned from Execute early,
	// which skips the Equals mark update that a normal completion does.
	returned bool
}

const (
	MsgNotWhileEditingCmd text.Error = "Operation not allowed while editing frame COMMAND."
	MsgPaging             text.Error = "Paging."
)
