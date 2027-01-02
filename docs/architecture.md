# Ludwig architecture

Five diagrams, each showing one mechanism: how the packages depend on each
other, how the lower layers call back up without importing the editor, how
text is stored, how a keystroke becomes a command, and how an interrupt
reaches a command that is already running.

Names are the real types and functions. For why the editor is shaped this
way, and what was deliberately left alone, see [`design-notes.md`](design-notes.md)
and [`archive/`](archive/).

---

## 1. Packages and their dependencies

Twelve packages under `internal/`, plus `cmd/ludwig`, whose `main` only calls
`app.Run`, and `cmd/ludwig-gui`, which does so with the terminal that
`window` shows. The build tools under `cmd/` are left out.
Imports only ever point one way, so the graph is acyclic. `internal/ludwig`
is the editor itself; `internal/text` is the base whose types every other
editing layer passes around.

```mermaid
graph TD
    CMD["cmd/ludwig"]
    GUI["cmd/ludwig-gui"]
    WIN["window<br/><small>a window on a grid terminal · 1.8k</small>"]
    APP["app<br/><small>start-up, shutdown · 0.3k</small>"]
    LUD["internal/ludwig<br/><small>the editor · 12.3k lines</small>"]
    PAT["pattern<br/><small>search · 2.1k</small>"]
    FIL["files<br/><small>file I/O · 1.5k</small>"]
    HLP["help<br/><small>help text, pages · 0.6k</small>"]
    EDC["editorconfig<br/><small>.editorconfig files · 0.3k</small>"]
    TRM["terminal<br/><small>screen, keys · 2.9k</small>"]
    HL["highlight<br/><small>colour themes · 1.0k</small>"]
    CFG["config<br/><small>configuration directory · 0.03k</small>"]
    GRM["grammar<br/><small>TextMate grammars · 0.1k</small>"]
    TXT["text<br/><small>lines, marks, edits · 2.2k</small>"]

    CMD --> APP
    GUI --> APP
    GUI --> WIN
    WIN --> TRM
    WIN --> HL
    WIN --> CFG
    APP --> LUD
    LUD --> PAT
    LUD --> FIL
    LUD --> TRM
    LUD --> HLP
    LUD --> HL
    LUD --> GRM
    LUD ==> TXT
    PAT --> TXT
    FIL --> TXT
    FIL --> EDC
    TRM --> TXT
    TRM --> HL
    HLP --> TRM
    HL --> CFG

    classDef key fill:#e2f1e8,stroke:#1f7a4d,stroke-width:2px,color:#1c2420
    class LUD,TXT key
```

Every arrow is an import. The thick edge is the one that matters most: the
editor and every service hand text around as `text`'s types (`Line`, `Mark`,
`Str`). `text` imports none of the editor's own packages; a `Line` caches its
highlighting as style runs and a state only the editor reads. `grammar`
embeds the grammars and language table that `cmd/ludwiggrambld` builds; the
editor tokenizes with textmate-go, and `terminal` draws with tcell and
`window` with Ebitengine, all outside this graph. `cmd/ludwig` must not
import `window`, as Ebitengine makes a Linux binary need glibc. Line counts are
non-test Go.

---

## 2. How the lower layers call back up

Imports run downward, but `text` has to tell the screen what to redraw, and
`files` has to show messages and hand the terminal to a subshell. Neither may
import the editor — that would be a cycle. Instead each package exposes a
variable holding a function, with a harmless default, and the editor fills
them in once at start-up in `hooks.go`.

```mermaid
graph TD
    LUD["internal/ludwig<br/><small>hooks.go · init()</small>"]

    subgraph base["lower packages"]
        TXT["text<br/><small>SetDisplay(d Display)</small><br/><small>var Interrupted</small><br/><small>default: draws nothing</small>"]
        FIL["files<br/><small>var ShowMessage</small><br/><small>var LendTerminal, Stdin</small><br/><small>default: discards messages</small>"]
    end

    LUD -. "assigns once, at start-up" .-> TXT
    LUD -. "assigns once, at start-up" .-> FIL
    TXT ==> |"calls: redraw, interrupted?"| LUD
    FIL ==> |"calls: message, lend terminal"| LUD

    classDef key fill:#e2f1e8,stroke:#1f7a4d,stroke-width:2px,color:#1c2420
    class LUD key
```

The dotted arrows run once: `init()` points `text.SetDisplay` at the screen
and `files.LendTerminal` at the terminal. The thick arrows run during
editing. Because each variable defaults to doing nothing useful, `text` and
`files` are unit-testable with no editor present — which is also what
batch mode relies on.

---

## 3. How a frame stores its text

A frame's lines are held in order by a B-tree, the frame's *index*. Its
bottom nodes hold up to 64 lines each, and every other node up to 64
children, and each node counts the lines under it. A line records its bottom
node and its slot there, so its number is that slot plus the counts before
it at each level above, and finding line *n* goes down the tree by counts
and indexes a bottom node. Both take time that grows with the depth of the
tree: four levels for 2,500,000 lines, about a 100 MB file. An insert or
delete changes only the nodes on its path, and the bottom nodes either side
of a deleted run merge if their lines fit in one. A mark is a line pointer
and a column, and each line keeps a list of the marks on it so that an edit
can move them.

```mermaid
graph LR
    FR["Frame<br/><small>Dot, Marks[0..10]</small>"]
    IX["Index node<br/><small>97 lines under it</small>"]
    B1["Bottom node<br/><small>64 lines</small>"]
    B2["Bottom node<br/><small>33 lines</small>"]
    L1["line 1"]
    L2["line 2"]
    L65["line 65"]
    EOF["&lt;End of File&gt;<br/><small>sentinel</small>"]
    DOT["Mark (Dot)<br/><small>Line, Col</small>"]

    FR --> |index| IX
    IX --> B1
    IX --> B2
    B1 --> |"slot 0"| L1
    B1 --> |"slot 1"| L2
    B2 --> |"slot 0"| L65
    B2 --> |"slot 32"| EOF
    FR --> |Dot| DOT
    DOT ==> |"points at"| L2
    L2 --> |"Line.Marks lists it"| DOT

    classDef key fill:#e2f1e8,stroke:#1f7a4d,stroke-width:2px,color:#1c2420
    class DOT key
```

A position is a line pointer plus a column, and the line knows which marks
sit on it. When text moves, the edit walks that line's own `Marks` and shifts
them — which is why lines are long-lived objects rather than offsets into a
buffer, and why a gap buffer or piece table would not drop in behind this.

The index is private to `text`; callers use `Next`, `Prev`, the `Frame.Lines`
iterator, `Line.Number` and `Frame.LineFromNumber`, and `Frame.Check` checks
the whole structure. Lines do not link to their neighbours, nor do bottom
nodes: `Next` and `Prev` step through the line's bottom node, and go up and
down the tree to reach the one beside it. A run of lines that belongs to no
frame, such as lines read ahead from a file, is a slice of them.

---

## 4. From a keystroke to a command

`ExecuteImmed` is the main loop. A key is either typed text, which goes
straight into the line, or the start of a command. A single-key command runs
at once through the dispatch table; a command typed after the introducer
(`\`) is compiled first, then interpreted.

```mermaid
flowchart TD
    LOOP["ExecuteImmed<br/><small>main loop · GetKey()</small>"]

    TEXT["typed text<br/><small>GetText()</small>"]
    KEY["single-key command<br/><small>CmdTable.Keys[key]</small>"]
    LINE["&bsol; command line<br/><small>codeCompile()</small>"]

    EDIT["text.Insert / Overtype"]
    INTERP["codeInterpret<br/><small>runs each instruction</small>"]
    EXEC["Editor.Execute<br/><small>commandHandlers[cmd]</small>"]
    HAND["handler<br/><small>e.g. arrowCommand</small>"]

    LOOP --> |printable| TEXT
    LOOP --> |"bound key"| KEY
    LOOP --> |"introducer &bsol;"| LINE
    TEXT --> EDIT
    LINE --> |instructions| INTERP
    KEY --> EXEC
    INTERP ==> |"per instruction"| EXEC
    EXEC --> HAND
    HAND ==> |"runs another command"| EXEC
    HAND --> |"Screen.Fixup, then next key"| LOOP
    EDIT --> |"reports change via Display"| LOOP

    classDef key fill:#e2f1e8,stroke:#1f7a4d,stroke-width:2px,color:#1c2420
    class LOOP,EXEC key
```

Three routes in, one dispatcher. Everything that is a command reaches
`Editor.Execute`, which looks it up in `commandHandlers` and calls one
function. The thick edges are recursion: a handler, or an interpreted span,
runs further commands through the same dispatcher — that is how spans,
repeat counts and `[...:...]` alternation work. Typed text skips dispatch and
edits the line directly, reporting the change through `Display` (§2).

A run of typed text, up to the next control key, is one edit: CTRL/C before
the run ends takes all of it back, and the Equals mark is left at its start.
Without highlighting, `GetText` only echoes the keys and the line is edited
once at the end. With highlighting, `typeTextLive` edits the line on every
key so the colours keep up, and undoes the run itself if it is interrupted.

---

## 5. How an interrupt reaches the editor

CTRL/C has to stop a command whether the editor is busy running one or idle
waiting for a key. The terminal is in raw mode throughout, so the driver
never turns CTRL/C into a signal: it arrives as a key, read by a goroutine
that watches the terminal for as long as the editor runs. What the watcher
does with it depends on whether `GetKey` is waiting.

```mermaid
flowchart TD
    USER["user types CTRL/C"]
    W["key watcher<br/><small>goroutine reading tcell's events</small>"]

    IDLE["GetKey waiting<br/><small>at a prompt or the main loop</small>"]
    BUSY["a command is running"]
    KILL["kill -INT"]
    SIG["CatchInterrupts<br/><small>SIGINT handler</small>"]

    FLAG["interrupt flag<br/><small>atomic.Bool</small>"]
    USE["long loops and prompts check it;<br/>the main loop clears it and redraws"]

    USER --> W
    W --> |"queued as a key"| IDLE
    W --> |"Interrupt()"| BUSY
    KILL --> SIG
    IDLE ==> |"Interrupt()"| FLAG
    BUSY ==> FLAG
    SIG ==> |"Interrupt()"| FLAG
    FLAG --> USE

    classDef key fill:#e2f1e8,stroke:#1f7a4d,stroke-width:2px,color:#1c2420
    class FLAG key
```

At a prompt, the key is queued, and `GetKey` turns it into the interrupt when
it reads it, so that it abandons the prompt rather than being typed. While a
command runs, nothing reads keys, so the watcher sets the flag at once. The
suspend character, usually CTRL/Z, takes the same two routes: queued as a
key at a prompt, where its binding suspends the editor, and otherwise a
request that `GetKey` acts on before it next waits. Signals sent from
outside, SIGINT and SIGTSTP, are still caught, and do the same.

This was missing from the published Pascal source, whose ncurses screen code
never caught the interrupt at all; the behaviour is restored from an older
Unix version of Ludwig.
