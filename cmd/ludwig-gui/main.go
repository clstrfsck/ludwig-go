// Command ludwig-gui is the Ludwig text editor in a window of its own.
package main

import (
	"fmt"
	"os"

	"ludwig-go/internal/app"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/window"
)

func main() {
	w := window.New(80, 24)
	terminal.Use(w.Terminal())
	if err := w.Run(func() { app.Run(os.Args) }); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
