# Syntax Files

The files in this directory are those of the
[micro text editor](https://micro-editor.github.io/), as they were on its
development branch on 8 December 2026, after release v2.0.15.
`default.yaml` is used for a file that no other matches.

Three group names, which micro's own colour schemes do not style either,
are corrected:

| File | micro's name | Here |
|---|---|---|
| `justfile.yaml` | `bracket` | `symbol.brackets` |
| `nginx.yaml` | `constant-string` | `constant.string` |
| `solidity.yaml` | `operator` | `symbol.operator` |

Some patterns are rewritten so that a grammar converted from them is safe
to run on a backtracking engine; see "Converted grammars" below. Each
matches what micro's pattern matched, except as noted:

| Files | Pattern | Change |
|---|---|---|
| `git-config`, `inputrc`, `lfe`, `mpdconf`, `nanorc`, `nginx`, `nim`, `peg`, `po`, `pony`, `rpmspec`, `sls`, `tcl` | strings, `"(\\.\|[^"])*"` | a backslash is no longer matched by both alternatives |
| `caddyfile` | site addresses | the words and their separators are matched one way only |
| `gomod` | module paths and versions | the same |
| `prql` | annotations, `@{...}` | the same |
| `zscript` | decimal numbers | the same |
| `erb` | HTML tags | `( .*\|>)*?>` becomes `( .*)?>` |
| `crontab`, `forth`, `golo`, `octave`, `zscript` | patterns that could match nothing | they no longer do, which micro never coloured |

The micro editor syntax files are published under the following license:

```text
Micro's syntax files are licensed under the MIT "Expat" License:

Copyright (c) 2020: Zachary Yedidia, et al.

Permission is hereby granted, free of charge, to any person obtaining
a copy of this software and associated documentation files (the
"Software"), to deal in the Software without restriction, including
without limitation the rights to use, copy, modify, merge, publish,
distribute, sublicense, and/or sell copies of the Software, and to
permit persons to whom the Software is furnished to do so, subject to
the following conditions:

The above copyright notice and this permission notice shall be
included in all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND,
EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF
MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT.
IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY
CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT,
TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE
SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.
```

Each yaml file specifies how to detect the filetype based on file extension or
header (first line of the line).  In addition, a signature can be provided to
help resolving ambiguities when multiple matching filetypes are detected.
Then there are patterns and regions linked to highlight groups which tell micro
how to highlight that filetype.

## How Ludwig uses these files

The editor does not read these files. `cmd/ludwiggrambld` reads them at
build time, and writes to `internal/grammar/data`, which the editor embeds:

- the `detect` section of every file, as a table that chooses each file's
  language;
- for each language that has no suitable TextMate grammar, its file's
  rules converted into a grammar. Each group's text takes the TextMate
  scope `internal/grammar/microgroups` gives the group, so that themes
  colour it as they colour real grammars. A syntax file that uses a group
  it gives no scope, such as `special` or a colour name in a language it
  does not list, is refused.

The `build-grammars` task runs it. It refuses a pattern that can match an
empty string, or that loops so that some text can match it in more than one
way, which would make a backtracking engine take exponential time.

### Converted grammars

`testdata` holds a sample of each converted language. Its golden file
records the group micro's highlighter gave each character, which
`internal/grammar` maps to its scope and checks the converted grammar
against. micro's
highlighter is no longer part of Ludwig, so the golden files cannot be
regenerated: a change to a sample, or to the rules of a converted
language, needs its golden file changed by hand to match. Each line of a
golden file lists the runs of the sample's line, separated by tabs: the
column at which a run starts, counted in code points from 0, a colon, and
its group, or `-` for none.
