// Package highlight reads the TextMate themes that syntax highlighting
// draws with, and maps their colours onto a terminal's palette.
//
// A [Theme] is a TextMate theme in VS Code's JSON form, which styles the
// scopes a grammar gives a token. [Theme.Push] resolves the style of a
// [ScopePath] from the path it is nested in. [LoadTheme] reads one of the
// themes Ludwig ships or the user's, and [ChooseTheme] the one a terminal
// draws with. [TerminalColor] maps a theme's colour onto the terminal's
// palette.
package highlight
