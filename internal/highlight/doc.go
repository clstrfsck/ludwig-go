// Package highlight reads the colour schemes that syntax highlighting draws
// with, which are micro's, and sets up the terminal's colours for them.
//
// A [Scheme] gives a style to each of micro's highlight groups, such as
// "constant.string". [ColorInit] turns the styles of a scheme into ncurses
// attributes, by group, and [GroupStyle] finds the style of a group the
// scheme does not name from the groups it belongs to. The schemes'
// licences are in README.md in this directory.
//
// A [Theme] is a TextMate theme in VS Code's JSON form, which styles the
// scopes a grammar gives a token directly. [Theme.Push] resolves the style
// of a [ScopePath] from the path it is nested in. [LoadTheme] reads one of
// the themes Ludwig ships, which [ColorInit] uses in place of the schemes
// when [ThemesEnabled]; [Colors.Attr] then turns each style it resolves
// into an ncurses attribute.
package highlight
