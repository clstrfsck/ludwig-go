package window

// document is the file on the screen.
type document struct {
	name   string // without a directory, or "" if there is none
	edited bool
}

func (d document) title() string {
	title := "Ludwig"
	if d.name != "" {
		title = d.name + " — " + title
	}
	if d.edited {
		title = "• " + title
	}
	return title
}
