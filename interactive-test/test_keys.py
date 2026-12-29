"""Keys that only some terminals tell apart.

A terminal that sends a CSI u report for CTRL and Shift with a letter lets
UK bind CONTROL-SHIFT-A apart from CONTROL-A, which sends the same byte in
the legacy encoding, and RETURN and TAB with a modifier apart from RETURN
and TAB.
"""


def _report(ed, sequence):
    # In one write, as a terminal sends it; typed a key at a time, the
    # Escape would be taken as a key of its own.
    ed.child.send(sequence)
    ed.settle()


def test_control_shift_letter_is_bound_apart_from_control(editor, tmp_path):
    (tmp_path / "init.lud").write_text('UK/control-shift-a/(I"x")/\n')
    ed = editor(args=["-M", "-i", "init.lud", "-H", "f.txt"])

    _report(ed, "\x1b[97;6u")
    assert ed.row(0) == "xalpha", "CTRL and Shift with A runs what UK bound"
    ed.send("\x01")
    assert ed.row(0) == "xalpha", "CTRL with A is still unbound"
    _report(ed, "\x1b[27;6;65~")
    assert ed.row(0) == "xxalpha", "xterm's modifyOtherKeys report is the same key"
    assert ed.quits_cleanly()


def test_modified_return_and_tab_are_bound_apart(editor, tmp_path):
    (tmp_path / "init.lud").write_text(
        'UK/shift-return/(I"s")/\n'
        'UK/control-return/(I"c")/\n'
        'UK/control-tab/(I"t")/\n'
    )
    ed = editor(args=["-M", "-i", "init.lud", "-H", "f.txt"])

    _report(ed, "\x1b[13;2u")
    _report(ed, "\x1b[27;5;13~")
    _report(ed, "\x1b[9;5u")
    assert ed.row(0) == "sctalpha", "each runs what UK bound"
    assert ed.quits_cleanly()


def test_unbound_reported_keys_act_as_the_plain_keys(editor):
    ed = editor(args=["-M", "-I", "-H", "f.txt"])
    ed.send("ab")
    _report(ed, "\x1b[13;2u")
    ed.send("cd")
    assert ed.rows()[:3] == ["ab", "cdalpha", "beta"], "SHIFT-RETURN, unbound, is RETURN"
    _report(ed, "\x1b[27;5;13~")
    assert (ed.screen.cursor.x, ed.screen.cursor.y) == (0, 2), "and so is CONTROL-RETURN"
    _report(ed, "\x1b[27;6;75~")
    assert ed.rows()[:3] == ["ab", "cd", "beta"], "CONTROL-SHIFT-K is CONTROL-K, which deletes the line"
    assert ed.quits_cleanly()


def test_function_keys_with_modifiers_are_named_for_them(editor, tmp_path):
    (tmp_path / "init.lud").write_text(
        'UK/control-function-1/(I"c")/\n'
        'UK/function-37/(I"s")/\n'
    )
    ed = editor(args=["-M", "-i", "init.lud", "-H", "f.txt"])

    _report(ed, "\x1b[1;5P")
    _report(ed, "\x1b[1;6P")
    assert ed.row(0) == "csalpha", "CTRL with F1 is CONTROL-FUNCTION-1, and FUNCTION-37 still names CTRL and Shift with F1"
    assert ed.quits_cleanly()


def test_shift_end_can_be_bound(editor, tmp_path):
    (tmp_path / "init.lud").write_text('UK/shift-end/(I"x")/\n')
    ed = editor(args=["-M", "-i", "init.lud", "-H", "f.txt"])

    _report(ed, "\x1b[1;2F")
    assert ed.row(0) == "xalpha"
    assert ed.quits_cleanly()
