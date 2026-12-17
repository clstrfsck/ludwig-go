// Package highlight reads the TextMate themes that syntax highlighting
// draws with, and sets up the terminal's colours for them.
//
// A [Theme] is a TextMate theme in VS Code's JSON form, which styles the
// scopes a grammar gives a token. [Theme.Push] resolves the style of a
// [ScopePath] from the path it is nested in. [LoadTheme] reads one of the
// themes Ludwig ships or the user's, and [ColorInit] sets up the terminal
// for one;
// [Colors.Attr] then turns each style resolved into an ncurses attribute.
package highlight
