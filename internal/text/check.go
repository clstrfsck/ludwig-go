package text

// The errors Frame.Check reports, one per way a frame's lines and the groups
// holding them can be inconsistent.
const (
	DbgFirstNotAtTop   Error = "First Not at Top."
	DbgInvalidBlink    Error = "Incorrect blink."
	DbgInvalidFramePtr Error = "Invalid frame ptr."
	DbgInvalidGroupPtr Error = "Invalid group ptr."
	DbgInvalidLineNr   Error = "Invalid line nr."
	DbgInvalidNrLines  Error = "Invalid nr lines."
	DbgInvalidOffsetNr Error = "Invalid offset nr."
	DbgLastNotAtEnd    Error = "Last not at end."
	DbgLinePtrIsNil    Error = "Line ptr is nil."
)

// Check reports whether the frame's lines, and the groups that hold them,
// are linked and counted consistently. It returns the first problem found.
func (f *Frame) Check() error {
	if f.firstGroup == nil || f.lastGroup == nil {
		return DbgInvalidGroupPtr
	}
	if f.firstGroup.blink != nil {
		return DbgFirstNotAtTop
	}
	if f.lastGroup.flink != nil {
		return DbgLastNotAtEnd
	}
	var prevGroup *lineGroup
	var prevLine *Line
	line := f.firstGroup.firstLine
	lineNr := 1
	for group := f.firstGroup; group != nil; group = group.flink {
		if group.blink != prevGroup {
			return DbgInvalidBlink
		}
		if group.frame != f {
			return DbgInvalidFramePtr
		}
		if group.firstLine == nil || group.lastLine == nil {
			return DbgLinePtrIsNil
		}
		if group.firstLine != line {
			return DbgFirstNotAtTop
		}
		count := 0
		for end := group.lastLine.flink; line != end; line = line.flink {
			if line == nil {
				return DbgLinePtrIsNil
			}
			if line.blink != prevLine {
				return DbgInvalidBlink
			}
			if line.group != group {
				return DbgInvalidGroupPtr
			}
			if line.offsetNr != count {
				return DbgInvalidOffsetNr
			}
			count++
			prevLine = line
		}
		if group.lastLine != prevLine {
			return DbgLastNotAtEnd
		}
		if group.firstLineNr != lineNr {
			return DbgInvalidLineNr
		}
		if group.nrLines != count {
			return DbgInvalidNrLines
		}
		lineNr += count
		prevGroup = group
	}
	if prevGroup != f.lastGroup || line != nil {
		return DbgLastNotAtEnd
	}
	return nil
}
