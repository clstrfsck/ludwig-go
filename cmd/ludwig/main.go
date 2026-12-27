// Command ludwig is the Ludwig text editor, in a terminal or in batch mode.
package main

import (
	"os"

	"ludwig-go/internal/app"
)

func main() {
	app.Run(os.Args, app.Program{Name: "ludwig"})
}
