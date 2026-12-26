"""Keys bound with UK.

A key bound to a single command runs it as if typed. In the old command
set, I and O typed switch modes, but a key bound to them with text puts the
text in.
"""


def _key(ed, sequence):
    # In one write, as a terminal sends it; typed a key at a time, the
    # Escape would be taken as a key of its own.
    ed.child.send(sequence)
    ed.settle()


def test_a_key_bound_to_insert_or_overtype_with_text_puts_it_in(editor, tmp_path):
    (tmp_path / "init.lud").write_text('UK/function-1/I"x"/\nUK/function-2/O"zz"/\n')
    ed = editor(args=["-M", "-i", "init.lud", "-H", "f.txt"])

    _key(ed, "\x1bOP")
    assert ed.row(0) == "xalpha", "F1 inserts x"
    _key(ed, "\x1bOQ")
    assert ed.row(0) == "xzzpha", "F2 overtypes zz"
    ed.send("q")
    assert ed.row(0) == "xzzqpha", "and typing still inserts, as the mode is unchanged"
    assert ed.quits_cleanly()


def test_a_key_bound_at_the_prompts(editor):
    ed = editor(args=["-M", "-I", "-H", "f.txt"])
    ed.send("\\UK")
    ed.send("function-1\r")
    ed.send("I/y/\r")

    _key(ed, "\x1bOP")
    assert ed.row(0) == "yalpha"
    assert ed.quits_cleanly()
