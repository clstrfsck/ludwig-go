package terminal

// recall is what UP-ARROW and DOWN-ARROW do at a prompt: go back and forward
// through earlier replies, oldest first, with what was typed after the last.
type recall struct {
	replies []string
	at      int // the reply shown, or len(replies) for what was typed
	typed   string
}

// press returns the reply to show in place of reply, an earlier one if back
// and a later one if not, and whether there is one.
func (r *recall) press(reply string, back bool) (string, bool) {
	switch {
	case back && r.at == 0, !back && r.at == len(r.replies):
		return reply, false
	case back:
		if r.at == len(r.replies) {
			r.typed = reply
		}
		r.at--
	default:
		r.at++
	}
	if r.at == len(r.replies) {
		return r.typed, true
	}
	return r.replies[r.at], true
}
