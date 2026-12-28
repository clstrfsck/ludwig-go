package text

import "slices"

// slackFrames are the frames whose slack lists are not empty.
var slackFrames []*Frame

// noteSlack lists line to be trimmed when the step ends, if its buffer is
// notably longer than its text: by more than ChangeLength's rounding leaves,
// and by more than the eighth or so that the allocator can waste anyway.
func (line *Line) noteSlack() {
	if line.Len()-line.Used > max(10, line.Used/8) {
		line.listSlack()
	}
}

// listSlack lists line to be trimmed when the step ends. The null line is
// left out, as its buffer holds the end-of-file message though Used is 0.
func (line *Line) listSlack() {
	frame := line.Frame()
	if frame == nil || line == frame.eop {
		return
	}
	n := len(frame.slack)
	if n == 0 {
		slackFrames = append(slackFrames, frame)
	} else if frame.slack[n-1] == line {
		return
	}
	frame.slack = append(frame.slack, line)
}

// trimSlack trims the listed lines of every frame.
func trimSlack() {
	slackFrames = slices.DeleteFunc(slackFrames, func(f *Frame) bool {
		f.trimSlack()
		return len(f.slack) == 0
	})
}

// trimSlack cuts the buffer of each listed line still in the frame to its
// text. Dot's line stays listed with its slack, as more typing is likely.
func (f *Frame) trimSlack() {
	listed := f.slack
	f.slack = nil
	for _, line := range listed {
		switch {
		case line.Frame() != f:
		case f.Dot != nil && f.Dot.Line == line:
			if len(f.slack) == 0 {
				f.slack = []*Line{line}
			}
		case line.Len() > line.Used:
			line.resize(line.Used)
		}
	}
}
