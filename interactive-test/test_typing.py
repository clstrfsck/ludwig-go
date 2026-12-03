"""Typed text in a highlighted file.

With highlighting on, typed text goes into the line one key at a time so the
colours keep up with the typing. A run of typed text must still behave as one
edit, as it does without highlighting: CTRL/C before the run ends takes all
of it back, and the Equals mark is left at the start of the run.
"""

GO_SRC = (
    "package main\n"
    'import "fmt"\n'
    "func main() {\n"
    '\tfmt.Println("hi")\n'
    "}\n"
)


def _editor(editor, args=()):
    return editor(content=GO_SRC, filename="m.go",
                  args=["-M", "-h", *args, "-I", "m.go"],
                  env={"TERM": "xterm-256color"})


def test_highlighting_follows_typing(editor):
    ed = _editor(editor)
    ed.settle(1.0)
    original = [ed.row_colours(i) for i in range(5)]

    # No control key follows: the colours must change on the backquote alone.
    ed.send("`")
    assert ed.row(0) == "`package main"
    after = [ed.row_colours(i) for i in range(5)]
    assert after[2] != original[2], "opening a raw string should recolour the lines below at once"
    assert all(len(c) == 1 for c in after), "every line should be in the string colour"


def test_interrupt_takes_back_typed_text(editor):
    ed = _editor(editor)
    ed.settle(1.0)
    original_rows = [ed.row(i) for i in range(5)]
    original = [ed.row_colours(i) for i in range(5)]

    ed.send("`xyz")
    assert ed.row(0) == "`xyzpackage main"

    ed.interrupt_key()
    assert [ed.row(i) for i in range(5)] == original_rows, "the typed text should be gone"
    assert [ed.row_colours(i) for i in range(5)] == original, "the colours should be restored"

    # The line itself, not just the screen, must be back: an edit that
    # redraws it shows what is really there.
    ed.key("right")
    ed.key("left-arrow")
    assert ed.row(0) == "package main"
    assert ed.quits_cleanly()


def test_interrupt_takes_back_overtyped_text(editor):
    ed = _editor(editor)
    ed.settle(1.0)
    original_rows = [ed.row(i) for i in range(5)]
    original = [ed.row_colours(i) for i in range(5)]

    # O with no parameter switches to overtype mode; the RETURN that ends
    # the command line then moves Dot down onto the import line.
    ed.command("O")
    ed.send("`xyz")
    assert ed.row(1) == '`xyzrt "fmt"'

    ed.interrupt_key()
    assert [ed.row(i) for i in range(5)] == original_rows, "the overtyped text should be restored"
    assert [ed.row_colours(i) for i in range(5)] == original, "the colours should be restored"
    assert ed.quits_cleanly()


def test_equals_mark_is_at_the_start_of_the_typing(editor):
    ed = _editor(editor)
    ed.settle(1.0)

    ed.send("xyz")
    # =D deletes from the Equals mark to Dot: exactly the typed text.
    ed.command("=d")
    assert ed.row(0) == "package main"
    assert ed.quits_cleanly()


def test_pasted_text_is_highlighted_once_it_has_all_arrived(editor):
    ed = _editor(editor)
    ed.settle(1.0)
    original = [ed.row_colours(i) for i in range(5)]

    # Sent in one write, as a terminal delivers a paste. Highlighting waits
    # while keys are queued, but must still be applied once they run out.
    ed.child.send("`abc")
    ed.settle(0.6)
    assert ed.row(0) == "`abcpackage main"
    after = [ed.row_colours(i) for i in range(5)]
    assert after[2] != original[2], "the lines below should be recoloured after the paste"
    assert all(len(c) == 1 for c in after), "every line should be in the string colour"


def test_highlighting_follows_rubout(editor):
    ed = _editor(editor)
    ed.settle(1.0)
    original = [ed.row_colours(i) for i in range(5)]

    ed.send("`")
    assert ed.row_colours(2) != original[2], "the raw string should recolour the lines below"

    # Rubout the backquote. No control key follows, so the colours have to
    # come back on the rubout alone.
    ed.key("rubout")
    assert ed.row(0) == "package main"
    assert [ed.row_colours(i) for i in range(5)] == original, "rubout should restore the colours"
    assert ed.quits_cleanly()


def test_highlighting_follows_delete(editor):
    ed = _editor(editor)
    ed.settle(1.0)
    original = [ed.row_colours(i) for i in range(5)]

    ed.send("`")
    ed.key("left-arrow")
    ed.key("delete-char")
    assert ed.row(0) == "package main"
    assert [ed.row_colours(i) for i in range(5)] == original, "delete should restore the colours"
    assert ed.quits_cleanly()
