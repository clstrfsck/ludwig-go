"""The matching bracket, shown with EP O=B.

The bracket that matches the one at Dot, or just before it, is drawn bold
and underlined in its own colour, and the mark moves as Dot does, both when
a command moves Dot and while typing.
"""


def _marked(ed, row, col):
    cell = ed.screen.buffer[row][col]
    return cell.bold and cell.underscore


def test_typing_a_closing_bracket_marks_its_partner(editor):
    ed = editor(content="abc\n", args=["-M", "-I", "-H", "f.txt"])
    ed.command("EP'O=B'")
    ed.send("(x)")
    assert ed.row(0) == "(x)abc"
    assert _marked(ed, 0, 0), "the opening bracket is marked"
    assert not _marked(ed, 0, 2), "the bracket typed is under the cursor, not marked"

    ed.key("right")
    assert not _marked(ed, 0, 0), "the mark goes when Dot leaves the bracket"
    assert ed.quits_cleanly()


def test_the_marked_bracket_keeps_its_colour(editor):
    ed = editor(content="func f(a int) {}\n", filename="m.go",
                args=["-M", "-h", "-I", "m.go"], env={"TERM": "xterm-256color"})
    plain = ed.screen.buffer[0][12].fg
    ed.command("EP'O=B'")
    for _ in range(6):
        ed.key("right")
    assert _marked(ed, 0, 12), "the closing bracket is marked"
    assert ed.screen.buffer[0][12].fg == plain
    assert ed.quits_cleanly()
