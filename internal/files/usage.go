package files

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// fileUsage is a single line, as it is shown on the message line of the screen.
const fileUsage = "usage: [-EMnNtTUzZ] [-e lf|crlf|cr] [-bB n] [-L name] [-m file] " +
	"[--] [file]"

type optionHelp struct {
	option      string
	description string
}

var commonOptions = []optionHelp{
	{"-b n", "back up output files, deleting the oldest beyond n (1)"},
	{"-B n", "as -b, but delete all the extra backups, not just one"},
	{"-c", "create a new file, which must not exist already"},
	{"-C name", "theme for highlighting; \"-C list\" lists them"},
	{"-e break", "end every line with lf, crlf or cr (default: as the input)"},
	{"-E", "ignore .editorconfig files"},
	{"-h", "highlight syntax (default)"},
	{"-H", "do not highlight syntax"},
	{"-i file", "file of commands to execute at start-up (~/.ludwigrc)"},
	{"-I", "do not execute any start-up commands"},
	{"-L name", "language to highlight the file as; \"-L list\" lists them"},
	{"-m file", "file that remembers the last file edited (~/.lud_memory)"},
	{"-M", "do not use or update the memory file"},
	{"-n", "end files with a line break (default: as edited)"},
	{"-N", "end files with no line break, nor any empty lines"},
	{"-o", "use the old command language (default)"},
	{"-O", "use the new command language"},
	{"-p", "use the mouse in the editor (default)"},
	{"-P", "leave the mouse to the terminal"},
	{"-r", "read only: open the file without an output file"},
	{"-s n", "characters of its file that a frame reads in (100000000)"},
	{"-t", "always write leading spaces as tabs"},
	{"-T", "write every tab as spaces (default: as edited)"},
	{"-u, -?", "show this message"},
	{"-U", "write the output file as UTF-8 (default: as the input)"},
	{"-w n", "tab stop width, 2 to 8 (8)"},
	{"-z", "take the blanks off the ends of lines"},
	{"-Z", "keep the blanks at the ends of lines (default)"},
}

// compareOptions orders options by letter, the lower case of each first.
func compareOptions(a, b optionHelp) int {
	return cmp.Or(
		cmp.Compare(strings.ToLower(a.option[:2]), strings.ToLower(b.option[:2])),
		cmp.Compare(b.option[:2], a.option[:2]),
	)
}

// commandUsage describes the command line of the program running.
func commandUsage() string {
	options := commonOptions[:len(commonOptions):len(commonOptions)]
	for _, o := range ProgramOptions {
		options = append(options, optionHelp{fmt.Sprintf("-%c %s", o.Letter, o.Usage), o.Description})
	}
	slices.SortFunc(options, compareOptions)
	options = append(options, optionHelp{"--", "end the options, for a file name that starts with -"})

	var b strings.Builder
	fmt.Fprintf(&b, "usage: %s [options] [--] [file [file] | directory]\n\n", ProgramName)
	b.WriteString("A second file is where to write the edited text.  Defaults are in parentheses.\n")
	for _, o := range options {
		fmt.Fprintf(&b, "\n  %-8s  %s", o.option, o.description)
	}
	return b.String()
}
