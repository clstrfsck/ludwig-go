# TextMate grammars for syntax highlighting

This plan moved Ludwig's syntax highlighting to TextMate grammars, the format
VS Code uses, through the pure-Go package
[textmate-go](https://github.com/eugenioenko/textmate-go). All six steps are
done. "Why now" and "How highlighting worked before" record the starting
point; "Design" and the sections after it describe the code as it is, and
"Steps" what each step did and found. Ludwig has one highlighting engine:

- **A real TextMate grammar** highlights each language for which one exists
  under a licence Ludwig can ship.
- **A grammar converted from micro's syntax file** fills each remaining gap,
  such as crontab, man pages or Meson. Conversion runs at build time, so the
  editor only ever loads TextMate grammars.

micro's highlighter and its YAML parser have left the binary, and so has the
`yaml.v3` dependency. micro's colour schemes stay.

The plan started from the code on `main` after "Bring faketerminal behaviour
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
the problem. Ludwig highlighted a whole frame as soon as a file was read,
which for 10,000 lines would take about 0.18 s of Go or 1.2 s of C++. So
Ludwig now highlights only as far as the screen has reached; see step 2.

## How highlighting worked before

- `internal/highlight` was micro's highlighter, colour schemes and syntax
  files: 158 syntax files and 30 schemes, embedded in the binary.
- `internal/ludwig/syntax.go` connected it to the editor:
  - `Frame.Highlighter` was the frame's `*highlight.Highlighter`.
  - Each `text.Line` kept its end state in `HlState` and its coloured runs in
    `HlMatch`. Both had types from `internal/highlight`, so `internal/text`
    depended on the highlighter.
  - `setupSyntaxHighlighting` chose the language when a file was read: the
    one `-L` gave, or else one detected from the file name and its first
    lines (`syntax_detect.go`), using the `detect` section of each syntax
    file. It then highlighted the whole frame.
  - An edit called `syntaxMarkLineDirty`. Before the next redraw,
    `syntaxApplyDirty` re-highlighted from the first dirty line until the
    state agreed again, and redrew the lines on screen.
  - `syntaxDrawLine` drew a line run by run, looking up each group's style in
    the colour scheme.
- `-C` and `LUD_COLORSCHEME` chose a scheme. `-L` chose a language, and
  `-L list` and `-C list` printed the names. All of these are unchanged.

## Which grammar highlights a language

Each of micro's 158 file types gets exactly one grammar, chosen in this order:

1. **A grammar from textmate-go's `grammars` package**, if it has one for the
   language. Its 126 grammars are all under licences Ludwig can ship; see
   "Licences". 87 file types use one, some under another name, such as
   `patch` (`source.diff`), `html4` and `html5` (HTML), `python2` and `sage`
   (Python), `msbuild` (XML), `ino` (C++), `vi` (Vim script) and `zsh` (the
   shell grammar).
2. **Another real grammar, vendored into `grammars/`**, if one exists under a
   suitable licence. 15 file types use one: Apache configuration, AsciiDoc,
   CUDA, erb, Fortran, git rebase lists, `go.mod`, Haml, Jinja in HTML, just,
   log files, Nim, PO, Raku and Stata.
3. **micro's syntax file, converted**, when there is no such grammar. 56 file
   types are. They include nginx, Ada and gnuplot, whose only grammars found
   are GPL-3.0; GLSL and Tcl, whose grammars have no licence; Octave, whose
   only grammar is MATLAB's, which knows none of Octave's own syntax; and
   others with no grammar found: crontab, git config, man pages, groff, Meson,
   sed, dot, nftables, Caddyfile, RPM spec files, LilyPond, Forth and Pony.

The C++ grammar is VS Code's `cpp.tmLanguage.json`, under MIT, so C++ uses it
even though it is the slowest grammar measured.

Languages only TextMate highlights, such as COBOL, Typst, Gherkin, CSV, Lean
and fixed-form Fortran, come with the grammars; see "Languages and
detection".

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

Most of these languages use a real grammar. They were tested because they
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
  an empty string. Those that matter are in the files that are converted:
  crontab, Forth, Golo, Octave and ZScript, and justfile unless a real just
  grammar is taken.
- **Patterns that backtrack exponentially.** 40 patterns in 16 files nest
  unbounded quantifiers. Most are harmless, such as `(\d+_)*\d+`, but
  Caddyfile's `^([\w.:/-]+,? ?)+[,{]$` makes a long line take seconds, and
  ZScript has one too. Each is rewritten so that no text can match it in more
  than one way.

## Design

### One engine, through `Grammar.TokenizeLine`

`Frame.Highlighter` is the TextMate engine, a `*textMateEngine`. Each line
keeps:

- its end state, a textmate-go `*StateStack`, which the editor never looks
  inside;
- its coloured runs, each a start column and a terminal style. Styles are
  resolved when a line is tokenized, so drawing does not depend on the engine.
  Schemes are fixed at start-up, so styles never need resolving again.

`internal/text` depends on no highlighting package.

textmate-go's `Document` keeps its own copy of the lines, as a `[]string`.
Ludwig would have to keep that copy in step with every edit, and the text
would be held twice. Instead, the engine calls `Grammar.TokenizeLine` and keeps
each line's state on the line itself, as micro's state was kept. It
re-tokenizes from an edit until `StateStack.Equal` says the state agrees
again. This is the same convergence micro's `ReHighlightStates` did, so the
editor code around it stayed as it was.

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
| `comment.todo`, from the injection below | `todo` |
| `string` | `constant.string` |
| `constant.character.escape`, `constant.other.placeholder` | `constant.specialChar` |
| `constant.numeric`, `keyword.other.unit` | `constant.number` |
| `constant.language` | `constant.bool` |
| `constant.other`, `support.constant`, `variable.other.constant` | `constant` |
| `keyword`, `keyword.control`, `variable.language` | `statement` |
| `keyword.operator` | `symbol.operator` |
| `storage.type`, `entity.name.type`, `entity.name.class`, `entity.other.inherited-class`, `support.type`, `support.class` | `type` |
| `storage.modifier` | `type.keyword` |
| `entity.name.function`, `support.function`, `variable.other.key` | `identifier` |
| `entity.name.tag`, `punctuation.definition.tag` | `symbol.tag` |
| `entity.other.attribute-name` | `identifier.var` |
| `meta.preprocessor`, `keyword.control.directive` | `preproc` |
| `markup.heading`, `entity.name.section`, `markup.raw`, `markup.inline.raw`, `markup.fenced_code` | `special` |
| `markup.bold`, `markup.italic`, `markup.strikethrough` | `type` |
| `markup.quote` | `statement` |
| `markup.underline.link` | `underlined` |
| `punctuation.definition.list.begin.markdown` | `identifier` |
| `punctuation.separator`, `.terminator`, `.accessor`, `.delimiter`, `.comma`, `.other.comma`, `.other.period`, `.other.colon` | `symbol` |
| `markup.inserted`, `markup.deleted`, `markup.changed` | `brightgreen`, `brightred`, `brightyellow` |
| `meta.diff.header`, `.from-file`, `.to-file`; `meta.diff.range` | `magenta`, `red`, `green`; `brightyellow` |
| `invalid` | `error` |

Grammars name brackets in too many ways for prefixes, such as
`punctuation.definition.begin.bracket.round.go`,
`punctuation.section.parens.begin.bracket.round.c` and `meta.brace.round.js`.
A `punctuation` or `meta.brace` scope that no prefix matches takes
`symbol.brackets` if one of its segments is a word such as `bracket`,
`brace`, `paren`, `round`, `square`, `block` or `array`. Quotes and comment
markers, `punctuation.definition.string` and
`punctuation.definition.comment`, match nothing, and so take the group of
the string or comment around them.

The Markdown entries follow micro's Markdown syntax file, and the section
and key entries its INI file, so that TOML's tables and keys are coloured as
INI's are. Diffs take the colours micro's patch syntax file gives them, which
are colours, not groups a scheme styles. Variables, plain identifiers and
prose stay in the default colour, as micro leaves them.

A small injection grammar, whose `injectionSelector` is `L:comment`, gives
TODO, XXX and FIXME in the comments of every real grammar the scope
`comment.todo.ludwig`. Converted grammars keep micro's `todo` rules, and get
no injection.

A scheme that does not style a group uses the group it belongs to, as with
micro's highlighter:
`constant.number` falls back to `constant`. Every group in the table, apart
from the diff colours, is styled by at least five of the 30 schemes.

This way all 30 schemes kept working, `-C` stayed as it was, and the work is
independent of any theme format.

### Languages and detection

micro's detection is tuned and tested, including `-L` names and telling
`x.h` apart by its first 100 lines. It stayed in charge of choosing the
language. Its rules, the `detect` section of each syntax file, are generated
into a table at build time along with the converted grammars, so detection no
longer reads the syntax files at run time.

A table maps each micro file type onto the scope of its grammar, for example
`go` → `source.go`, `patch` → `source.diff`, `html5` → `text.html.basic`,
`nim` → `source.nim` and `crontab` → `source.micro.crontab`. Where several
file types share a grammar, a file found by the grammar is given the one
that the grammar's ID or alias names, such as `c++` over `ino`.

The grammars no file type uses become languages of their own, named by the
grammar's ID or vendored file. A few have rules like micro's, as fixed-form
Fortran does: it shares free form's file names, and its columns tell it
apart. When micro's detection finds nothing, `grammars.ScopeForFilename` and
then the grammars' `firstLineMatch` give a second chance, which picks up the
other languages only TextMate has.

The builder copies each `firstLineMatch` into the table, so that detection
never loads a grammar. Two are replaced, as they match lines common in other
files: Twig's took `<html` or a DOCTYPE anywhere in the line, and now takes
`{{`, `{%` or `{#` at its start; Gherkin's took the word "Feature" anywhere,
and now takes it, in any of Gherkin's languages, at the start of the line
and followed by a colon.

`-L` takes either kind of name, and `-L list` lists them together.

### Building the grammars

This follows how the help files are built: generated by a Taskfile step,
ignored by git, and embedded.

- micro's syntax files are in `syntax/`, and vendored grammars in
  `grammars/`, at the top of the repository.
- A builder command, `cmd/ludwiggrambld`, converts the syntax files of the
  file types the language table marks as converted, and writes each grammar,
  converted or vendored, gzipped, together with the detection table, into
  `internal/grammar/data`, which the `internal/grammar` package embeds.
- The builder fails if a file type has not exactly one grammar, if a
  converted pattern does not compile, can match an empty string, or nests
  quantifiers that let text match in more than one way, or if a vendored
  grammar does not give its source and licence.
- A `build-grammars` task runs it, and `build` and `build-release` depend on
  it. As with the help files, a plain `go build` on a fresh checkout fails
  until `task` has run once.
- `tools/vendor_grammars.py` fetches the vendored grammars from pinned
  commits. JSON has no comments, so it writes each grammar's source,
  licence and licence text into the grammar's
  `information_for_contributors` field, which VS Code's own grammars use
  for such notes and TextMate ignores.

### Licences

Ludwig is MIT-licensed. A grammar is suitable if its licence lets it be
shipped inside an MIT binary: MIT, Apache-2.0 and BSD are; MPL-2.0 is, as its
copyleft covers only the grammar file, whose source must stay available. GPL
grammars, such as Shiki's nginx, Ada and gnuplot grammars, are not.

textmate-go's `grammars` package records each grammar's source and licence:

- 108 MIT, 14 Apache-2.0, 1 BSD-3-Clause (Haskell);
- 2 MPL-2.0 (HCL, Terraform). The manifest links to their sources;
- 1 under the TextMate bundle licence (TOML): "Permission to copy, use,
  modify, sell and distribute this software is granted", as is. That is
  suitable.

The vendored grammars come from Shiki's `tm-grammars` collection, VS Code
and vscode-go. Each one's licence was checked at its source:

- MIT: AsciiDoc, CUDA, Fortran (both forms), git rebase lists, `go.mod`,
  Haml, Jinja in HTML, just, log files, Nim, Stata, and the C++ macro grammar
  that CUDA includes;
- BSD-2-Clause: Apache configuration;
- the TextMate bundle licence: erb, PO and Raku.

The C++ macro grammar comes from better-cpp-syntax, whose LICENSE was
GPL-3.0 at the commit VS Code took it from. Its author has since returned
the repository to MIT ("revert license to MIT"), and VS Code distributes the
grammar under MIT, so it is taken as MIT. Its file says so.

Some candidates were not taken: GLSL's and Tcl's grammars have no licence,
and nginx's, Ada's and gnuplot's are GPL-3.0.

micro's syntax files are MIT-licensed, as `syntax/README.md` records.
Apache-2.0 asks that any NOTICE files be passed on. `THIRD_PARTY_NOTICES.md`
covers all of this, including the vendored grammars, whose licence texts are
in their files.

### Size

textmate-go with all its grammars adds about 2.8 MB to a stripped binary,
and the converted grammars and detection table about 0.2 MB. Ludwig's
stripped binary was about 4.0 MB before the change, and is 5.95 MB after
step 6, with micro's highlighter, its YAML parser and the 320 KB of syntax
files gone.

## Steps

The steps were committed one by one on a single branch, and the editor
worked after each one. micro's highlighter stayed behind a switch until the
last step.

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
   are kept as golden files, as micro's highlighter is gone after step 6.
   One line differs, an overlap TextMate cannot express: `server {` in
   nginx.

5. **All languages, and detection.** Add the language table, vendor the
   suitable grammars from other sources, and add `firstLineMatch` detection and
   the combined `-L list`.
   - The language table is in `cmd/ludwiggrambld/languages.go`. Each file
     type is in exactly one of `textMateFileTypes`, whose grammars are
     textmate-go's or vendored, and `convertedFileTypes`. A file type that
     leaves the converted list takes its sample and golden file in
     `syntax/testdata` with it; one that joins it needs both. Until step 6
     the golden file was written with `-update-golden`; since then it is
     written by hand.
   - With `LUD_TEXTMATE`, every language uses its grammar, and the
     TextMate-only languages, detection and `-L` names are added. Without
     it, nothing changes.
   - Tune the scope table, as "Scopes to styles" describes. Compared with
     micro's Go syntax, `package`, `import`, `func` and `type` move from
     `preproc` to `statement`, as every `keyword` does, and type names,
     function names and the package name are coloured.
   - A grammar compiles a rule's patterns when a line first reaches the
     rule. For C++ that can take longer than the per-line time limit, so a
     line stopped by the time limit is tried once more.
   - The registry is given `HasGrammar`, so a grammar that another includes
     is loaded when tokenizing first reaches the include. Markdown no longer
     loads every language it can embed up front. And textmate-go's eager
     loading misses includes in a capture's `patterns`, so without it a
     shell session's commands, which the shell grammar tokenizes from a
     capture, were left plain.
   - `grammars/testdata` holds a sample of each language a real grammar
     highlights, most of them Shiki's. A test checks that each grammar
     tokenizes its sample within the limits and colours some of it.
     `tools/shots.py --samples` draws each sample, to check by eye; until
     step 6 it drew both engines side by side.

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
   - `internal/highlight` keeps only the colour schemes, and is held to
     the lint rules like the rest of the code. The check that every group
     text is drawn in has a style in each scheme moves to
     `internal/ludwig`, and takes the groups from the scope table and the
     converted grammars.
   - The golden files can no longer be regenerated, so a change to a
     converted language's sample or rules needs its golden file edited by
     hand; `syntax/README.md` gives their format.
   - The third-party notices are in `THIRD_PARTY_NOTICES.md`. For the
     licence texts of textmate-go's grammars, it points to the package's
     `NOTICE`, which covers all of Shiki's collection and is 700 KB.
   - Two colours change from micro's, as the interactive tests record: the
     diff grammar gives a patch's context lines no scope, so they are
     plain rather than bright blue, and the Markdown grammar underlines a
     URL only in a link or between `<` and `>`, not on its own.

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
    miss matches. It is reported upstream as
    [eugenioenko/regexp2#22](https://github.com/eugenioenko/regexp2/issues/22).
- **Recursive patterns** are matched only to a fixed depth, as noted above.
- **Colours change.** Real grammars tag more precisely than micro's syntax
  files, so the same scheme colours some things differently. The scope
  table decides how much. Converted grammars keep micro's colours, except
  where micro's quirk with `^` made them wrong.

## Later

- **VS Code themes.** Load theme JSON and match `tokenColors` selectors, as
  VS Code does, with selector specificity, descendant selectors and
  exclusions. This would allow VS Code themes to be used directly, and colour
  more finely than micro's groups do.
- **User grammars and themes**, from a directory such as
  `~/.config/ludwig/`.
- **More injection grammars**, such as SQL inside strings. Only the TODO
  injection is used so far.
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
