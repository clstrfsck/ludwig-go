package text

// LineChain is a run of lines that belongs to no frame, such as lines read
// ahead from a file before they are injected. The zero value is empty.
type LineChain struct {
	First *Line
	Last  *Line
	Count int
}

// Append links line onto the end of the chain.
func (c *LineChain) Append(line *Line) {
	line.blink = c.Last
	if c.Last != nil {
		c.Last.flink = line
	} else {
		c.First = line
	}
	c.Last = line
	c.Count++
}

// TakeFirst detaches the first count lines and returns them as their own
// chain, leaving the rest. count must be between 0 and c.Count.
func (c *LineChain) TakeFirst(count int) LineChain {
	switch count {
	case 0:
		return LineChain{}
	case c.Count:
		taken := *c
		*c = LineChain{}
		return taken
	}

	// Walk from whichever end is nearer.
	var last *Line
	if count < c.Count/2 {
		last = c.First
		for i := 2; i <= count; i++ {
			last = last.flink
		}
	} else {
		last = c.Last
		for i := c.Count; i > count; i-- {
			last = last.blink
		}
	}

	taken := LineChain{First: c.First, Last: last, Count: count}
	c.First = last.flink
	last.flink = nil
	c.First.blink = nil
	c.Count -= count
	return taken
}
