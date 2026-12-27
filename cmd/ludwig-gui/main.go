// Command ludwig-gui is the Ludwig text editor in a window of its own.
package main

import (
	"fmt"
	"os"

	"ludwig-go/internal/app"
	"ludwig-go/internal/files"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
	"ludwig-go/internal/window"
)

func main() {
	restoreDirectory()
	settings, problems := window.LoadSettings()
	w := window.New(settings)
	terminal.Use(w.Terminal())
	program := app.Program{
		Name:  "ludwig-gui",
		Theme: settings.Theme,
		Options: []files.ProgramOption{
			{Letter: 'F', Usage: "font", Set: func(value string) error {
				if value == "list" {
					return listFonts()
				}
				return w.SetFont(value)
			}},
			{Letter: 'G', Usage: "size", Set: w.SetSize},
		},
		Notices: func() []error { return append(problems, w.FontProblem()) },
	}
	w.Run(func() { app.Run(os.Args, program) })
}

// listFonts prints the fonts that -F can name. It returns an error even if it
// succeeds, as there is then no editing to do.
func listFonts() error {
	names, err := window.MonospacedFonts()
	if err != nil {
		return err
	}
	for _, name := range names {
		fmt.Println(name)
	}
	return text.ErrQuiet
}
