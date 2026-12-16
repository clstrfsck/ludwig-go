// Package highlight is Ludwig's syntax highlighter.
//
// Apart from embed.go, it is adopted from the micro text editor and keeps
// micro's license; see README.md in this directory. Changes to it should
// stay close to upstream.
//
// A syntax definition is a YAML file. [ParseFile] and [ParseDef] read one
// into a [Def], [ResolveIncludes] fills in the definitions it includes, and
// [NewHighlighter] builds a [Highlighter] from it. The highlighter works
// over any [LineStates], so it needs no knowledge of how the editor stores
// text; it assigns each run of characters a [Group], which [ColorInit] maps
// to terminal colors. The definitions Ludwig ships are in the syntax
// package at the top of the repository.
package highlight
