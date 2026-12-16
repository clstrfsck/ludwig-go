# Plan: TextMate grammars for syntax highlighting

This plan moves Ludwig's syntax highlighting to TextMate grammars, the format
VS Code uses, through the pure-Go package
[textmate-go](https://github.com/eugenioenko/textmate-go). Ludwig ends up with
one highlighting engine:

- **A real TextMate grammar** highlights each language for which one exists
  under a licence Ludwig can ship.
- **A grammar converted from micro's syntax file** fills each remaining gap,
  such as crontab, man pages or Meson. Conversion runs at build time, so the
  editor only ever loads TextMate grammars.

micro's highlighter and its YAML parser leave the binary, and so does the
`yaml.v3` dependency. micro's colour schemes stay.

The plan describes the code on `main` after "Bring faketerminal behaviour
closer to ncurses" (#162). The measurements come from the `textmate-go-spike`
branch, where `cmd/tmgospike` holds the converter and the comparison tools.

## Why now

An earlier spike (`textmate-spike`) wrote a TextMate tokenizer on top of
`regexp2`. Its tokens matched VS Code's exactly, but it was 3–9 times slower
than VS Code, and 10–40 times slower than micro's highlighter. That is why
Ludwig stayed with micro.

textmate-go removes that objection. It is a port of `vscode-textmate`, the
tokenizer in VS Code, on top of the same author's fork of `regexp2`. On the
same files and the same machine:

**Accuracy.** Its tokens matched VS Code's, character for character:

- on the samples for all 16 languages that the first spike tested, about
  7,600 lines;
- on 48,062 lines of real Go, C, Markdown, Python and YAML.

Some patterns use recursive subroutine calls (`\g<name>`), which `regexp2`
cannot express. textmate-go expands each one to a fixed depth and reports a
diagnostic. Nothing is skipped, and none of the test files nested deeply
enough to tell the difference.

**Speed**, in µs per line, best of three runs:

| Files | micro (now) | textmate-go | first spike | VS Code |
|---|---|---|---|---|
| Go, 38,740 lines | 8.2 | 17.9 | 108 | 30.3 |
| C | 6.8 | 26.7 | 263 | 67.4 |
| Markdown | 2.0 | 38.1 | 107 | 44.3 |
| Python | 6.2 | 19.2 | 77 | 31.2 |
| YAML | 6.2 | 12.6 | 129 | 32.1 |
| C++ (sample ×20) | 13.6 | 119 | – | 165 |
| TypeScript (sample ×20) | 6.7 | 33.0 | – | 68.5 |
| JavaScript (sample ×20) | 8.5 | 31.5 | – | 56.1 |
| SQL (sample ×20) | 29.1 | 40.8 | – | 163 |
| Shell (sample ×20) | 3.8 | 14.6 | – | 23.5 |

textmate-go is 1.2–4 times faster than VS Code. It is still 1.4–9 times slower
than micro, and 19 times slower for Markdown, whose micro syntax file is very
simple. The first use of a grammar also costs something while its patterns
compile: about 10 ms for Go, 25 ms for Markdown and 110 ms for C++.

**What that means.** Re-highlighting after an edit stays negligible, because
only the lines up to where the state agrees again are redone. Loading a file is
the problem. Ludwig highlights a whole frame as soon as a file is read, which
for 10,000 lines would take about 0.18 s of Go or 1.2 s of C++. So Ludwig must
highlight only as far as the screen has reached; see step 2.

## How highlighting works now

- `internal/highlight` is micro's highlighter, colour schemes and syntax
  files: 159 syntax files and 30 schemes, embedded in the binary.
- `internal/ludwig/syntax.go` connects it to the editor:
  - `Frame.Highlighter` is the frame's `*highlight.Highlighter`.
  - Each `text.Line` keeps its end state in `HlState` and its coloured runs in
    `HlMatch`. Both have types from `internal/highlight`, so `internal/text`
    depends on the highlighter.
  - `setupSyntaxHighlighting` chooses the language when a file is read: the
    one `-L` gave, or else one detected from the file name and its first
    lines (`syntax_detect.go`), using the `detect` section of each syntax
    file. It then highlights the whole frame.
  - An edit calls `syntaxMarkLineDirty`. Before the next redraw,
    `syntaxApplyDirty` re-highlights from the first dirty line until the state
    agrees again, and redraws the lines on screen.
  - `syntaxDrawLine` draws a line run by run, looking up each group's style in
    the colour scheme.
- `-C` and `LUD_COLORSCHEME` choose a scheme. `-L` chooses a language, and
  `-L list` and `-C list` print the names.

## Which grammar highlights a language

Each of micro's 158 file types gets exactly one grammar, chosen in this order:

1. **A grammar from textmate-go's `grammars` package**, if it has one for the
   language. Its 124 grammars are all under licences Ludwig can ship; see
   "Licences".
2. **Another real grammar, vendored into the repository**, if one exists under
   a suitable licence. Shiki's `tm-grammars` collection, for one, lists MIT
   grammars for several of the gaps: Fortran (free and fixed form), Vim
   script, Raku, Haml, Jinja, just, Stata, git rebase lists and log files.
   Each needs its licence checked at its source before it is taken.
3. **micro's syntax file, converted**, only when there is no such grammar.

By name alone, 77 of micro's file types have a grammar in textmate-go's
package. Some of the other 81 are only differently named, such as `patch`
(`source.diff`), `html4` and `html5` (HTML), `python2` (Python) and `msbuild`
(XML), and the second source closes a few more. The rest are converted. They
include nginx, Ada and gnuplot, whose only grammars found so far are GPL-3.0,
and others with no grammar anywhere: crontab, git config, man pages, groff,
Meson, sed, Tcl, Nim, dot, nftables, Caddyfile, Octave, RPM spec files,
LilyPond, Forth and Pony.

The C++ grammar is VS Code's `cpp.tmLanguage.json`, under MIT, so C++ uses it
even though it is the slowest grammar measured.

Languages only TextMate has, such as COBOL, Typst, Nushell, Gherkin and CSV,
come with the grammars package; see "Languages and detection".

## Converted micro syntax files

### How the conversion works

The converter turns a micro syntax file into a TextMate grammar whose scopes
are micro's own group names, such as `constant.string`, so the editor needs no
scope table for it. micro and TextMate choose between rules differently, so
the conversion cannot be a rule-for-rule translation. It follows micro as
follows:

- **Regions.** micro starts the region whose start comes first, and applies
  patterns only to the text before it; inside a region, only to the text
  before its end or a nested region. The grammar matches each run of text
  between region boundaries as one token, and tokenizes that token again with
  the patterns. That stops a pattern reaching across a boundary, as in micro.
  Regions become `begin`/`end` rules, and `limit-group` becomes the
  delimiters' scope.
- **Patterns overwrite.** micro applies every pattern and lets a later one
  overwrite an earlier one. The grammar tokenizes each pattern's match again
  with the patterns after it. A pattern also gives way to a later pattern
  that matches at the same place at least as far, and stops where a later
  match starts inside it and runs past its end. Comparing the lengths of two
  matches takes lookaheads and backreferences, as TextMate has no other way
  to do it.
- **Skips.** A region's `skip` hides text while micro looks for that region's
  start and end, but not from patterns or other regions. The grammar steps
  over a skip match whole, unless another delimiter starts inside it.
- **Includes** are copied in where micro would resolve them.
- **Regular expressions** are written for Go's RE2. A few RE2 forms mean
  something else to Oniguruma, such as `[` and a leading `]` inside a
  character class, and are rewritten.

Two traps found on the way:

- vscode-textmate, and so textmate-go, rewrites `\z` so that it never matches
  at the end of text ending in a newline. The converter uses `(?![\s\S])`.
- micro's patterns were written for RE2, which runs in linear time. Some nest
  quantifiers in ways that backtrack exponentially in `regexp2`, and the
  lookaheads that make later patterns win run them many more times; see
  "Hand fixes".

### How closely it matches micro

Every syntax file converts, and textmate-go compiles all 4,595 patterns that
result without a diagnostic. The converted grammars were compared with
micro's highlighter character by character, leaving out spaces and tabs, on
real files from a Mac and the samples above:

| Agreement | Files |
|---|---|
| 100% | Go (38,740 lines), Python, HTML, man pages (9,127 lines), Ruby, Tcl, zsh, awk, CSS, Rust, TOML, patch, Java, ini, SQL, XML, C, C++, JSON, YAML, makefile and shell samples |
| 99.4–99.99% | makefiles (6,485 lines), JavaScript, Emacs Lisp, Vim script, Markdown, CMake |
| 97.0% | Perl |
| 73.4% | shell scripts (6,249 lines) |

Most of these languages will use a real grammar. They were tested because they
give large, varied files to check the conversion with.

The differences that remain have two causes:

- **A quirk of micro's.** After a region's delimiter, micro matches the rest
  of the line as if it were a new line, so `^` matches there. In `x="a"#b`,
  micro takes `#b` for a comment; in Perl, `'x'=>` starts a POD block that runs
  to the end of the file. TextMate matches `^` only at the start of the line,
  which is right. In the shell scripts, one such line puts micro in a
  different string state for thousands of lines.
- **Overlaps TextMate cannot express.** When a later pattern starts before an
  earlier one and ends inside it, micro still shows the rest of the earlier
  match, and TextMate does not. This is the rest of the Markdown and Vim
  differences.

### Speed and size

The converted grammars run at 4–60 µs per line on large files: 2–8 times
slower than micro, and about as fast as real grammars. For Go, the converted
grammar takes 17.7 µs per line and the real one 17.9. Tcl takes 20.8 and man
pages 4.4. The first line of a converted grammar costs a few milliseconds.

They are large, as each pattern's lookaheads repeat the patterns after it.
All 158 come to 8.2 MB of compact JSON, or 0.47 MB gzipped file by file. The
81 that may be needed for gaps come to 3.0 MB, or 0.19 MB gzipped.
Decompressing and parsing one takes 0.4–4 ms. Converting a grammar while
loading it instead would add up to 1 ms, but would keep micro's YAML parser in
the binary.

### Hand fixes

The syntax files in the repository stay the source for converted grammars,
and get these fixes. The build checks for both kinds of problem, so they
cannot come back.

- **Patterns that can match nothing.** TextMate stops tokenizing a line at an
  empty match in the middle of it. 23 patterns in 13 syntax files can match
  an empty string. Those that matter are in the files that will be converted:
  crontab, Forth, Golo, Octave and ZScript, and justfile unless a real just
  grammar is taken.
- **Patterns that backtrack exponentially.** 40 patterns in 16 files nest
  unbounded quantifiers. Most are harmless, such as `(\d+_)*\d+`, but
  Caddyfile's `^([\w.:/-]+,? ?)+[,{]$` makes a long line take seconds, and
  ZScript has one too. Each is rewritten so that no text can match it in more
  than one way.

## Design

### One engine, through `Grammar.TokenizeLine`

`Frame.Highlighter` becomes the TextMate engine. Each line keeps:

- its end state, a textmate-go `*StateStack`, which the editor never looks
  inside;
- its coloured runs, each a start column and a terminal style. Styles are
  resolved when a line is tokenized, so drawing does not depend on the engine.
  Schemes are fixed at start-up, so styles never need resolving again.

`internal/text` then stops depending on `internal/highlight`.

textmate-go's `Document` keeps its own copy of the lines, as a `[]string`.
Ludwig would have to keep that copy in step with every edit, and the text
would be held twice. Instead, the engine calls `Grammar.TokenizeLine` and keeps
each line's state on the line itself, as micro's state is kept now. It
re-tokenizes from an edit until `StateStack.Equal` says the state agrees
again. This is the same convergence micro's `ReHighlightStates` does, and the
editor code around it can stay as it is.

Token positions are code points, as Ludwig's columns are, so no conversion is
needed.

### Scopes to styles: through micro's groups

The 30 colour schemes are written for micro's groups, and stay. Scopes from a
converted grammar are micro groups already. For a real grammar, a token
carries a stack of scopes, such as `source.go string.quoted.double.go
constant.character.escape.go`, and the engine maps the innermost scope it
knows onto a group, by a table of scope prefixes:

| Scope prefix | micro group |
|---|---|
| `comment` | `comment` |
| `string` | `constant.string` |
| `constant.character.escape` | `constant.specialChar` |
| `constant.numeric` | `constant.number` |
| `constant.language` | `constant.bool` |
| `keyword.control`, `keyword` | `statement` |
| `keyword.operator` | `symbol.operator` |
| `storage.type`, `entity.name.type`, `support.type` | `type` |
| `storage.modifier` | `type.keyword` |
| `entity.name.function`, `support.function` | `identifier` |
| `entity.name.tag` | `symbol.tag` |
| `entity.other.attribute-name` | `identifier.var` |
| `meta.preprocessor`, `keyword.control.directive` | `preproc` |
| `markup.heading`, `markup.bold`, `markup.italic` | `special` |
| `invalid` | `error` |

A scheme that does not style a group uses the group it belongs to, as now:
`constant.number` falls back to `constant`. Every group in the table is styled
by at least five of the 30 schemes.

The table is a starting point, to be tuned by comparing screens. This way all
30 schemes keep working, `-C` stays as it is, and the work is independent of
any theme format. textmate-go's `ClassifyScopes` puts scopes into about 20
broad categories, and could help fill the table.

### Languages and detection

micro's detection is tuned and tested, including `-L` names and telling
`x.h` apart by its first 100 lines. It stays in charge of choosing the
language. Its rules, the `detect` section of each syntax file, are generated
into a table at build time along with the converted grammars, so detection no
longer reads the syntax files at run time.

A table maps each micro file type onto the scope of its grammar, for example
`go` → `source.go`, `patch` → `source.diff`, `html5` → `text.html.basic` and
`crontab` → `source.micro.crontab`. When micro's detection finds nothing,
`grammars.ScopeForFilename` and the grammars' `firstLineMatch` give a second
chance, which picks up the languages only TextMate has.

`-L` takes either kind of name, and `-L list` lists them together.

### Building the converted grammars

This follows how the help files are built now: generated by a Taskfile step,
ignored by git, and embedded.

- micro's syntax files move out of the embedded package, to a source
  directory such as `syntax/` at the top of the repository.
- A builder command, `cmd/ludwiggrambld`, converts the syntax files of the
  file types the language table marks as converted, and writes each grammar
  gzipped, together with the detection table, into a directory the highlighter
  embeds.
- The builder fails if a pattern does not compile, can match an empty string,
  or nests quantifiers that let text match in more than one way.
- A `build-grammars` task runs it, and `build` and `build-release` depend on
  it. As with the help files, a plain `go build` on a fresh checkout fails
  until `task` has run once.

### Licences

Ludwig is MIT-licensed. A grammar is suitable if its licence lets it be
shipped inside an MIT binary: MIT, Apache-2.0 and BSD are; MPL-2.0 is, as its
copyleft covers only the grammar file, whose source must stay available. GPL
grammars, such as Shiki's nginx, Ada and gnuplot grammars, are not.

textmate-go's `grammars` package records each grammar's source and licence:

- 108 MIT, 14 Apache-2.0, 1 BSD-3-Clause (Haskell);
- 2 MPL-2.0 (HCL, Terraform). The manifest links to their sources;
- 1 under the old TextMate bundle licence (TOML), to be checked. If it is
  not suitable, TOML is converted from micro's syntax file.

micro's syntax files are MIT-licensed, as `internal/highlight/README.md`
records. Apache-2.0 asks that any NOTICE files be passed on. A third-party
notices file in the repository would cover all of this, including any
grammars vendored from other sources.

### Size

textmate-go with all 124 grammars adds about 2.8 MB to a stripped binary,
and the converted grammars and detection table about 0.2 MB. Ludwig's binary
is about 4.0 MB today, so it would grow to about 7 MB, less what micro's
highlighter, its YAML parser and the 320 KB of syntax files take now.

## Steps

Each step can be merged on its own, and the editor works after each one.
micro's highlighter stays behind a switch only until the last step.

1. **Engine-neutral runs.** Store runs as column and style, and states as an
   opaque value, behind a small engine interface. Remove `internal/text`'s
   dependency on `internal/highlight`. The interface exists so that both
   engines can run during the change; it goes in step 6.
   *Done when* behaviour is unchanged: all unit, system and interactive tests
   pass with no changes to their expectations.

2. **Lazy highlighting.**
   - Each frame records the line up to which states are known.
   - Highlighting extends that line when lines below it are drawn, and goes
     a screenful further, so scrolling does not stall.
   - An edit re-highlights from the edit until the state agrees again, or
     until it reaches that line.
   - Commands that never draw, such as searching or batch mode, do no
     highlighting.

   *Done when* the time to show the first screen of a large file no longer
   depends on the file's length, and the highlighting tests still pass. A new
   unit test should check that an edit above the screen recolours lines that
   are on screen, such as opening a block comment.

3. **TextMate engine for Go**, behind an environment switch while it is tried
   out.
   - It uses `TokenizeLine`, keeps states on lines and maps scopes to groups.
   - It sets `TokenizeOptions`: `MaxLineRunes` (say 5,000) and a per-line
     `TimeLimit` (say 20 ms). A line over a limit is drawn plain, or with the
     tokens found before the limit, rather than holding up the editor. Lines
     can now be 32,000 characters long.
   - Grammar diagnostics are not shown to the user. A test checks that each
     embedded grammar Ludwig uses has only the expected subroutine-depth
     diagnostics.

   *Done when* Go files look right in all 30 schemes. A unit test should check
   the style runs for a short Go sample, and an interactive test should check
   colours on a real terminal.

4. **Converted grammars.** Move the syntax files, add the builder and the
   `build-grammars` task, make the hand fixes, and generate the detection
   table.
   *Done when* the builder's checks pass, and each converted grammar agrees
   with micro's highlighter on a sample of its language, apart from the
   differences explained above. The samples and the colours micro gave them
   are kept as golden files, as micro's highlighter will be gone after step 6.
   Two lines differ, both overlaps TextMate cannot express: a URL in an
   `href` in erb, and `server {` in nginx.

5. **All languages, and detection.** Add the language table, vendor the
   suitable grammars from other sources, and add `firstLineMatch` detection and
   the combined `-L list`.
   - Tune the scope table. With Go's grammar in all 30 schemes, nothing
     became unreadable, but compared with micro:
     - TODO, XXX and FIXME in comments lose their style, which cmc-16,
       cmc-tc and simple draw on a bright background. The Go grammar has no
       scope for them. A small injection grammar can add one for every real
       grammar: its `injectionSelector` is `comment`, and its one pattern,
       `(TODO|XXX|FIXME):?`, gets a scope such as `comment.todo`, which the
       table maps to `todo`. Injections are untested with textmate-go, so
       check that first. Converted grammars keep micro's `todo` rules and
       need no injection.
     - Brackets, commas and periods lose the `symbol` colours about half the
       schemes give them. Go's grammar names them
       `punctuation.definition.begin.bracket.round.go` and
       `punctuation.other.comma.go`, which other grammars name differently.
     - `package`, `import`, `func` and `type` move from micro's `preproc` to
       `statement`, as every `keyword` does.
     - Type names, function names and the package name are coloured, which
       micro's Go syntax file did not colour.

     `tools/shots.py` draws a sample in every scheme with both engines, side
     by side, to compare by eye.

   - `convertedFileTypes` in `cmd/ludwiggrambld` lists the 61 file types
     converted so far: those with no grammar in textmate-go's package by
     name or by an obvious alias, and no candidate to vendor. It becomes
     the converted half of the language table. A file type that leaves the
     list takes its sample and golden file in `syntax/testdata` with it; one
     that joins it needs both, written with `-update-golden` while micro's
     highlighter is still there. Only the listed files are held to the
     builder's checks.
   - With `LUD_TEXTMATE`, a converted file type already uses its grammar,
     whose scopes are micro's groups, so they need no scope table.

   *Done when* the detection tests pass for every kind of language, and each
   language has a sample checked by eye.

6. **Make it the only engine, and document it.** Remove the switch, micro's
   highlighter, its YAML parser, the engine interface and the `yaml.v3`
   dependency. Update the spec, the man page (`-L`, `-C`), the README and
   `internal/highlight/README.md`. Add the third-party notices.
   - The builder reads the syntax files with `go.yaml.in/yaml/v3`, which
     textmate-go needs anyway, so `gopkg.in/yaml.v3` can go.
   - Remove `syntax/embed.go`, which only micro's highlighter uses, and the
     golden-file writer, `internal/highlight/golden_test.go`. The golden
     files stay; `internal/grammar` compares the converted grammars with
     them.

## Risks

- **A young dependency with one maintainer.** textmate-go and its `regexp2`
  fork have the same single author, and the API may change before a stable
  release. To limit the damage:
  - pin the version;
  - keep every call to it inside the engine's file, so API changes touch one
    place;
  - both are MIT-licensed, so we could fork them if they were abandoned.
- **C++ and other heavy grammars.** Even lazily, a screenful of C++ costs a
  few ms, and the first use of the grammar about 110 ms. Lazy highlighting
  keeps the first; the second is paid once per session.
- **Regular-expression engine.** Every pattern now runs on a backtracking
  engine. The builder checks converted grammars, and the per-line time limit
  guards against any pattern the checks miss, in real grammars too.
  - The builder checks the loops Go's parser leaves, which has already
    merged alternatives of single characters into one class, as regexp2
    does before it runs them. It may also simplify in ways regexp2 does
    not, such as factoring out common prefixes, and an ambiguity hidden
    that way is not caught.
  - regexp2 v2.8.4 works out which characters a match can start with
    wrongly when a single negated character, such as `[^x]`, follows
    another branch or an optional loop: `a|[^x]` and `a*[^x]` get the
    leading set `[^ax]`, so a match starting with `a` is skipped. So
    `(?:\\.|(?!")[^\n])+` on `\0"` finds `0`, not `\0`. The cause is the
    `NtNotone` case of `tryFindFirstCharClass`, which adds the character to
    the set and negates the whole set. The converter avoids `[^\n]` in what
    it generates, but a micro pattern or a real grammar of that shape can
    miss matches. It should be reported upstream.
- **Recursive patterns** are matched only to a fixed depth, as noted above.
- **Colours change.** Real grammars tag more precisely than micro's syntax
  files, so the same scheme will colour some things differently. The scope
  table decides how much. Converted grammars keep micro's colours, except
  where micro's quirk with `^` made them wrong.

## Later

- **VS Code themes.** Load theme JSON and match `tokenColors` selectors, as
  VS Code does, with selector specificity, descendant selectors and
  exclusions. This would allow VS Code themes to be used directly, and colour
  more finely than micro's groups do.
- **User grammars and themes**, from a directory such as
  `~/.config/ludwig/`.
- **Injection grammars**, such as SQL inside strings. textmate-go's registry
  accepts injections, but none were tested.
- **More real grammars**, replacing converted ones as suitable grammars for
  those languages appear.

## Reproducing the measurements

On the `textmate-go-spike` branch, `cmd/tmgospike/README.md` shows how to set
up VS Code's tokenizer as a reference, and how to:

- tokenize and time files with textmate-go, and compare its tokens with VS
  Code's (`tokenize`, `time`, `compare.py`);
- time micro's highlighter (`micro`);
- convert all of micro's syntax files and check that their patterns compile
  (`convert-all`);
- compare a converted grammar with micro's highlighter on a file
  (`compare-micro`).
