// Package highlight reads the colour schemes that syntax highlighting draws
// with, which are micro's, and sets up the terminal's colours for them.
//
// A [Scheme] gives a style to each of micro's highlight groups, such as
// "constant.string". [ColorInit] turns the styles of a scheme into ncurses
// attributes, by group, and [GroupStyle] finds the style of a group the
// scheme does not name from the groups it belongs to. The schemes'
// licences are in README.md in this directory.
package highlight
