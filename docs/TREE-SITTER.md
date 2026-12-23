# Tree-sitter highlighting for Go

**Paused.** The bindings this plan uses need CGo, which `docs/NO-CGO.md`
removes. It resumes once tree-sitter can be used without CGo, such as
compiled to WebAssembly and run by `wazero`, or if Ludwig keeps CGo after
all.

This plan adds a second highlighting engine, which parses Go with
tree-sitter rather than tokenizing it line by line with a TextMate grammar.
Every other language keeps its TextMate grammar, and Go falls back to its
own when the parser cannot be used. Themes do not change: the new engine
gives tokens TextMate scopes, which themes already style. None of the steps
is done. "Why" and "How highlighting works now" record the starting point;
"Design" describes what is to be built, and "Steps" the order to build it
in.

- **One language, Go**, with the official C library and Go grammar, through
  their Go bindings. Ludwig already uses CGo for ncurses.
- **Ludwig writes its own queries**, whose capture names are the TextMate
  scopes the Go grammar emits, so a theme colours both engines' tokens the
  same way.
- **Locals** resolve a name to the parameter, variable or constant it
  refers to, so a parameter is drawn as one wherever it is used.
- **The editor stays single-threaded.** Parsing is synchronous and
  incremental, and only the lines about to be drawn are styled.

## Why

A TextMate grammar sees one line at a time, through regular expressions. It
cannot tell what a name refers to, and in Go it often cannot tell what kind
of name it is. The Go grammar gives this function these scopes, leaving out
the punctuation:

```go
func progWindup(ed *ludwig.Editor, setHangup bool) error {
	ludwig.Hangup = setHangup
	x := fmt.Sprintf("%d\n", len(s.items))
```

| Text | Scope | What it is |
|---|---|---|
| `setHangup` in the parameters | `variable.parameter.go` | a parameter |
| `setHangup` in the body | `variable.other.go` | the same parameter |
| `ludwig` in `*ludwig.Editor` | `entity.name.type.go` | a package |
| `ludwig` and `Hangup` in `ludwig.Hangup =` | `variable.other.assignment.go` | a package and a variable in it |
| `fmt` | `variable.other.go` | a package |
| `items` in `s.items` | `variable.other.go` | a field |

So VS Code, whose semantic tokens from gopls know what each name is, draws
the second `setHangup` in Catppuccin's italic parameter style, and Ludwig
draws it as an ordinary variable.

Tree-sitter parses the whole file into a syntax tree, which it updates
incrementally as the text changes, and recovers from syntax errors without
losing the rest of the file. Queries over the tree tell a field from a
variable, and a package in a qualified type from a type, and locals queries
connect a name to its definition within a function.

A language server would know more, but at much greater cost. Its replies
come seconds later, from another process, so the editor would have to wait
for keys and for replies at once, and discard or shift replies that the
text has since outgrown. Tree-sitter needs none of that.

### What tree-sitter does not fix

Tree-sitter sees one file's syntax. It cannot know that a name is a type or
a constant declared in another file, or what a package's real name is when
it differs from its import path. Package-level names declared in the same
file can be resolved; others stay as the queries' default captures. Type
information needs a language server, whose semantic tokens could later be
laid over either engine.

## How highlighting works now

- `internal/ludwig/syntax.go` holds the language table, `languageDefs`, and
  `setupSyntaxHighlighting`, which gives a frame a highlighter for the
  language of its file: the one `-L` names, or one detected from the file's
  name and first lines.
- `Frame.Highlighter` is a `*textMateEngine`, from
  `internal/ludwig/syntax_textmate.go`. Its `highlightLine` tokenizes one
  line, starting from the state of the line before it, sets the line's
  `HlState` and `HlRuns`, and reports whether the line's end state is
  unchanged.
- Lines are highlighted only as they are about to be drawn.
  `highlightProgress` records how far that has gone, which lines are dirty,
  and from where the screen must be redrawn. Edits mark lines dirty through
  `syntaxMarkLineDirty`, `syntaxLinesInserted` and `syntaxLinesRemoved`.
  Before a redraw, the dirty lines are highlighted again, and so are the
  lines after them, until one's state is unchanged.
- `HlRuns` are `text.StyleRun`s: a start column, counted in characters, and
  an attribute value. `themeTokenStyle` turns a token's scope path,
  outermost first, into an attribute value, through `highlight.Theme` and a
  cache keyed by path.
- Ludwig's injected grammar `text.todo.ludwig` marks `TODO`, `XXX` and
  `FIXME` in comments as `comment.todo.ludwig`.
- A `text.Str` holds one byte per character while every character is in
  Latin-1, and one rune per character otherwise. Columns count characters
  either way.

## Design

### Libraries

- `github.com/tree-sitter/go-tree-sitter`, the official bindings, MIT.
  They wrap the C library, which they compile from source. The API this
  plan relies on is `Parser.ParseWithOptions` or `Parser.ParseCtx`, which
  can stop a parse that takes too long, `Tree.Edit`, `Tree.ChangedRanges`,
  `Query`, and `QueryCursor` with `SetByteRange`. Their queries support the
  `#eq?`, `#match?` and `#any-of?` predicates.
- `github.com/tree-sitter/tree-sitter-go/bindings/go`, the Go grammar's
  generated parser, MIT, at v0.25.0.

Both compile C with the system's compiler, as Ludwig's CGo does already, so
CI needs nothing new. Their objects hold C memory and must be closed: a
frame's parser, tree and query cursor are closed when its engine is
replaced or the frame is destroyed. The bindings attach finalizers too, but
relying on them would keep a closed file's tree alive until the next
collection.

### An engine interface

`Frame.Highlighter` becomes an interface, `syntaxEngine`, which both
engines implement. Each engine owns how it keeps its lines up to date, so
`highlightProgress` and the per-line state become the TextMate engine's
own. The interface has what the editor needs from either:

- the language, as `language()` gives it now;
- notice of edits: a line changed, lines inserted, lines about to be removed;
- making sure the lines up to one about to be drawn have runs;
- applying pending edits, and reporting the first line whose colours on
  screen may be out of date;
- closing, to free what the engine holds.

`syntaxDrawLine` does not change: both engines leave `HlRuns` on each line.

### Keeping the tree in step with the text

The engine keeps the source it last parsed, which queries also need, as the
tree points into it by byte offset. When edits are pending, it builds the
frame's source again, as UTF-8 with a newline after each line, and finds
the one edit between the old and new sources from their common prefix and
suffix. That edit goes to `Tree.Edit`, with its start and old and new ends
as byte offsets and as rows and byte columns, and the parser parses the new
source, reusing the old tree.

The edit notices need say only that something changed, not where. Building
the source is linear in the file's size, as the comparison is, but for a 40 KB
file such as `screen.go` that should be tens of microseconds, and it
happens once for all the edits made since the last redraw. Step 2 measures this.

`Tree.ChangedRanges` between the old and new trees gives the ranges whose
syntax changed. Those and the edit's own range are the lines whose runs
must be styled again.

### Queries in TextMate's vocabulary

Ludwig writes its own `highlights.scm` and `locals.scm` for Go, in
`internal/ludwig/treesitter/go/`. Their capture names are the TextMate
scopes the Go grammar gives the same text, such as
`@entity.name.function.go` and `@string.quoted.double.go`, so there is no
table mapping tree-sitter's names onto scopes. A token's scope path is
`source.go` followed by the captures that contain it, outermost first, as a
TextMate token's is, and goes to `themeTokenStyle` unchanged.

The queries others have written fit worse:

- the grammar's own `highlights.scm` has 16 captures, too few to match the
  TextMate grammar;
- nvim-treesitter's (Apache-2.0) use Neovim's capture names and predicates
  the bindings do not support, such as `#lua-match?`, and its Go locals
  give parameters no kind of their own;
- Helix's (MPL-2.0) are the nearest in what they capture, but use Helix's
  names, and would stay under the MPL as files of Ludwig.

Writing Ludwig's own keeps them under Ludwig's licence and in its
vocabulary. Go's grammar has 112 named node types, and the queries will be a
few hundred lines.

Where two patterns capture the same node, the first wins, as in
tree-sitter's own highlighter. A capture nested in another nests in the
scope path, so the escape in `"%d\n"` is
`string.quoted.double.go constant.character.escape.go`.

`TODO`, `XXX` and `FIXME` in a comment are found with the same regular
expression as `text.todo.ludwig`'s, within the comment's text, and given
`comment.todo.ludwig` inside the comment's scope.

### Locals

`locals.scm` captures scopes (`@local.scope`), definitions
(`@local.definition.<scope>`) and references (`@local.reference`), after
tree-sitter's convention. A definition's capture name carries the scope its
references are given:
`(parameter_declaration (identifier) @local.definition.variable.parameter.go)`.

The engine walks the captures in order, keeping a stack of scopes. A
definition is added to the innermost scope; a reference takes the scope of
the definition of its name in the nearest scope that has one, and otherwise
keeps the scope `highlights.scm` gave it. Go lets a name be used only after
its declaration within a block, but parameters and named results through
the whole function, which the queries' scopes reflect.

Imports are definitions in the file's scope: an alias, or else the last
element of the import path that is not a major version such as `v3`. A
reference to one in a selector's operand, such as `fmt` in `fmt.Sprintf`,
is then a package. A package whose name differs from its path is not
found, which is the price of seeing one file.

### Styling only what is drawn

Parsing covers the whole file, but querying need not. In Go, no local scope
crosses a top-level declaration, so the engine queries one top-level
declaration at a time, with `QueryCursor.SetByteRange`, and sets the runs of
all its lines together. A line's `HlState` records the tree generation its
runs were made from. When the lines up to one about to be drawn must have
runs, the engine queries the declarations covering the lines whose
generation is stale.

After an edit, the lines in the changed ranges are made stale, and the
first of them is where the screen is redrawn from. The rest of the file
keeps its runs, shifted with its lines as now.

Crossing from Go into C costs something for every capture, so the engine
reads a declaration's captures in one pass and makes runs from them, rather
than asking for each line in turn.

### Choosing the engine

`languageDef` gains the tree-sitter language that highlights it, set only
for Go. `setupSyntaxHighlighting` gives a Go file the tree-sitter engine,
and gives it the TextMate engine instead if the first parse fails or takes
longer than a time limit, as a huge generated file might. Until the last
step, the tree-sitter engine is used only with `LUD_TREESITTER` set, as
themes were behind `LUD_THEMES`.

## Steps

The steps are committed one by one on a single branch, and the editor works
after each one.

1. **Engine interface.** Make `Frame.Highlighter` a `syntaxEngine`, and move
   `highlightProgress` and the per-line state into the TextMate engine. No
   behaviour changes.
   *Done when* every unit, interactive and system test passes unchanged.

2. **Measure.** Add both libraries, and a benchmark that parses Ludwig's own
   Go sources, the largest of them repeatedly with small edits, and a
   generated file of 50,000 lines. Record here what the libraries add to
   the 6.2 MB binary and to a clean build's time, the time to parse each
   file from scratch and after an edit, and the time to query one
   top-level declaration with a draft of `highlights.scm`.
   *Done when* the numbers are recorded and support going on: an edit to
   `screen.go` reparsed and restyled in well under a millisecond, and a
   first parse of the generated file in under the time limit to be chosen.

3. **Highlights, behind a switch.** Add the tree-sitter engine and
   `highlights.scm`, parsing and styling the whole file after every edit.
   Add a test that compares the two engines' styles, character by
   character, over Ludwig's Go sources in a few themes, and lists where
   they differ.
   *Done when* every difference listed is one this plan intends, such as a
   field or a package drawn as one, and `TODO` marks match.

4. **Incremental parsing and lazy styling.** Find the edit by prefix and
   suffix, reparse with the old tree, restyle only the changed ranges, and
   query only the declarations about to be drawn. Port the lazy-highlighting
   tests of `syntax_lazy_test.go` to the new engine.
   *Done when* those tests pass, and a test that makes random edits finds
   the runs after each one the same as a fresh parse's.

5. **Locals.** Add `locals.scm`, the scope stack, and imports.
   *Done when* `setHangup` in the body of `progWindup` is drawn italic in
   Catppuccin Mocha, as in VS Code, checked by an interactive test, and the
   comparison of step 3 shows only intended differences.

6. **On by default.** Remove `LUD_TREESITTER`. Update the README,
   `ludwig.1`, `docs/architecture.md`, `internal/highlight/README.md` and
   `THIRD_PARTY_NOTICES.md`, which gains tree-sitter, its Go bindings and
   the Go grammar. Move this plan to `docs/archive/`.
   *Done when* `task check` passes, and Go files open with the new engine.

## Risks

- **Size and build time.** The Go grammar's generated parser is 1.5 MB
  of C. Step 2 measures what it costs before anything depends on
  it.
- **Queries to maintain.** Ludwig's queries must follow the grammar's node
  types, which change between releases. A query that names a node type
  the grammar no longer has fails to compile, so a test that compiles the
  queries catches it when the grammar is upgraded.
- **Two engines that differ.** A Go file looks different from before. The
  comparison of step 3 makes each difference a decision, but users of
  themes that style `variable.other.go` specially will notice.
- **C memory.** A tree, parser or cursor not closed leaks until a finalizer
  runs. Frames are destroyed in several places, so each must close its
  engine.
- **Columns.** Tree-sitter counts bytes, and runs count characters. A
  Latin-1 character such as `é` is one byte in a narrow `Str` but two in
  the UTF-8 source, so the conversion is tested with narrow and wide lines.

## Later

- **More languages.** Each needs its parser, linked in, and Ludwig's own
  queries. Tree-sitter grammars cannot be loaded at run time as TextMate
  grammars are without loading shared libraries, so user grammars stay
  TextMate.
- **Injections**, such as Go templates or SQL in strings, through
  tree-sitter's injection queries.
- **Semantic tokens from a language server**, laid over either engine's
  runs, for what only type information can tell.
- **Commands on the tree**, such as moving by or selecting a syntax node.
