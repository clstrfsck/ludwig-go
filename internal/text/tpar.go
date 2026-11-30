package text

// TPar is a trailing parameter: the text after a command, with the
// delimiter that introduced it. Nxt chains the parameters of one command,
// and Con the lines of a multi-line parameter.
type TPar struct {
	Len int
	Dlm byte
	Str *Str
	Nxt *TPar
	Con *TPar
}
