"""The matching brackets, shown with EP O=B.

The opening bracket that matches a closing bracket just before Dot is
marked, and so is the closing bracket that matches an opening bracket at
Dot. A marked bracket keeps its colour on a background tinted with it, or
is drawn in reverse video where there is no theme to mix colours from. The
marks move as Dot does, both when a command moves Dot and while typing.
"""


def test_typing_a_closing_bracket_marks_its_partner(editor):
    # Without highlighting there is no theme, so the mark is reverse video.
    ed = editor(content="abc\n", args=["-M", "-I", "-H", "f.txt"])
    ed.command("EP'O=B'")
    ed.send("(x)")
    assert ed.row(0) == "(x)abc"
    assert ed.screen.buffer[0][0].reverse, "the opening bracket is marked"
    assert not ed.screen.buffer[0][2].reverse, "the bracket typed is not marked"

    ed.key("right")
    assert not ed.screen.buffer[0][0].reverse, "the mark goes when Dot leaves the bracket"
    assert ed.quits_cleanly()


def test_the_marked_bracket_is_on_a_background_of_its_colour(editor):
    ed = editor(content="func f(a int) {}\n", filename="m.go",
                args=["-M", "-h", "-I", "m.go"], env={"TERM": "xterm-256color"})
    plain = ed.screen.buffer[0][12]
    ed.command("EP'O=B'")
    for _ in range(6):
        ed.key("right")
    marked = ed.screen.buffer[0][12]
    assert marked.bg != plain.bg, "the closing bracket is marked"
    assert marked.fg == plain.fg, "in its own colour"
    assert not marked.reverse
    assert ed.quits_cleanly()
