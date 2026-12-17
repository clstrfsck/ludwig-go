"""Syntax highlighting of Go with its TextMate grammar.

A TextMate grammar names its tokens with scopes, which the editor maps onto
the groups the colour schemes style.

After an edit that changes a multi-line highlight state - opening or closing
a Go raw string with a backquote - removing the edit has to put the colours
back, not leave the rest of the file stuck in the changed state.

The editor is run with -h (highlighting on) and a 256-colour terminal, so
the colours are visible to read back.
"""


GO_SRC = (
    "package main\n"
    'import "fmt"\n'
    "func main() {\n"
    '\tfmt.Println("hi")\n'
    "}\n"
)


def _editor(editor, src=GO_SRC):
    # The .go extension is what selects the Go grammar.
    return editor(content=src, filename="m.go",
                  args=["-M", "-h", "-I", "m.go"],
                  env={"TERM": "xterm-256color"})


def _fg(ed, at):
    y, x = at
    return ed.screen.buffer[y][x].fg


def test_go_is_coloured_by_its_grammar(editor):
    ed = _editor(editor, (
        "package main\n"
        "\n"
        "// note\n"
        "func main() {\n"
        '\tfmt.Println("hi")\n'
        "}\n"
    ))
    ed.settle(1.0)
    assert ed.row(4) == '        fmt.Println("hi")'

    comment, plain, function, string = (2, 0), (4, 8), (4, 12), (4, 20)
    colours = {at: _fg(ed, at) for at in (comment, plain, function, string)}
    assert len(set(colours.values())) == 4, f"comments, plain text, function names and strings differ: {colours}"
    assert ed.quits_cleanly()


def test_closing_a_raw_string_restores_highlighting(editor):
    ed = _editor(editor)
    ed.settle(1.0)

    # A keyword and a string literal are different colours to start with.
    original = [ed.row_colours(i) for i in range(5)]
    assert len(original[0]) > 1, "line 0 should have more than one colour at the start"

    # Type a backquote at the top of the file: it opens a Go raw string, so
    # every following line turns into one flat string colour.
    ed.send("`")
    ed.key("right")
    opened = [ed.row_colours(i) for i in range(5)]
    assert all(len(c) == 1 for c in opened), "the raw string should flatten every line's colour"
    assert opened[2] != original[2], "a code line should have changed colour"

    # Delete the backquote again. The file is valid Go once more, so the
    # colours must return to what they were.
    ed.key("left-arrow")          # back onto column 1
    ed.key("left-arrow")
    ed.key("delete-char")         # remove the backquote
    ed.key("right")

    restored = [ed.row_colours(i) for i in range(5)]
    assert restored == original, (
        "deleting the backquote should restore the original highlighting, "
        f"but line colours differ: {restored} vs {original}"
    )
    assert ed.row(0) == "package main", "the text itself should be back to normal"
