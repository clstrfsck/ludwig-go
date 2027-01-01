"""UL: what is typed and done with the mouse, as a procedure to edit and run."""


def _editor(editor):
    return editor(args=["-M", "-I", "-H", "f.txt"])


def test_ul_writes_a_procedure_that_can_be_edited_and_run(editor):
    ed = _editor(editor)
    ed.send("\\ULfix\r")
    assert ed.row(-1) == "Recording into FIX.", ed.rows()
    ed.send("one ")
    ed.send("\\ES")
    assert ed.row(-1).endswith("insert, recording"), ed.rows()
    ed.send("\\A")
    ed.send("\\UL")
    assert ed.row(-1) == "3 commands written into FIX.", ed.rows()

    ed.send("\\EDfix\r")
    assert ed.rows()[:3] == ["I/one /", "ES", "A"], ed.rows()
    ed.send("\\A")
    ed.send("\\K")
    ed.send("\\ER")
    ed.send("\\EXfix\r")
    assert ed.row(0) == "one alpha", ed.rows()
    assert ed.row(1).startswith("one "), ed.rows()
    assert ed.quits_cleanly()


def test_quitting_drops_the_recording(editor):
    ed = _editor(editor)
    ed.send("\\ULfix\r")
    ed.send("x")
    ed.send("\x03")
    ed.send("\\ES")
    assert ed.row(-1).endswith("recording"), ed.rows()
    assert ed.quits_cleanly()


def test_a_recording_can_be_abandoned_and_started_again(editor):
    ed = _editor(editor)
    ed.send("\\ULfix\r")
    ed.send("x")
    ed.send("\\-UL")
    assert ed.row(-1) == "Recording into FIX abandoned.", ed.rows()
    ed.send("\\ULfix\r")
    assert ed.row(-1) == "Recording into FIX.", ed.rows()
    assert ed.quits_cleanly()


def test_what_the_mouse_does_is_recorded_and_can_be_run(editor):
    content = "alpha\nbeta\ngamma\ndelta\n"
    ed = editor(content=content, args=["-M", "-I", "-H", "f.txt"])
    ed.send("\\ULfix\r")
    ed.click(3, 2)
    ed.send("X")
    ed.drag((2, 3), (3, 3), (4, 3))
    ed.send("\x7f")
    ed.drag((1, 4), (4, 4))
    ed.right_click(1, 1)
    ed.right_click(6, 1)
    ed.click(30, 20)
    ed.send("\\UL")
    edited = ["alphadel", "beXta", "gma", "delta"]
    assert ed.rows()[:4] == edited

    ed.send("\\EDfix\r")
    assert ed.rows()[:11] == [
        "UM/+1,3/ ! click", "I/X/",
        "UM/+1,2/", "UM/+0,4/ ! drag", "=D",
        "UM/+1,1/", "UM/+0,4/ ! drag", "=UT",
        "UM/-3,6/ ! click", "I/del/", "<End of File>   FIX",
    ], ed.rows()
    ed.send("\\ER")
    ed.send("\\>UU")
    assert ed.rows()[:4] == content.split(), "all of it can be undone"
    ed.send("\\<A")
    ed.send("\\EXfix\r")
    assert ed.rows()[:4] == edited, ed.rows()
    assert ed.quits_cleanly()


def test_the_wheel_is_recorded_if_it_moves_dot(editor):
    content = "".join(f"line {n}\n" for n in range(1, 101))
    ed = editor(content=content, args=["-M", "-I", "-H", "f.txt"])
    ed.send("\\ULfix\r")
    ed.wheel_down()
    ed.wheel_down()
    ed.wheel_up()
    # The window's top margin keeps Dot further down than the first row.
    assert ed.row(ed.screen.cursor.y) == "line 7", ed.rows()
    ed.send("X")
    ed.send("\\UL")
    ed.send("\\EDfix\r")
    assert ed.rows()[:3] == ["UM/+6,1/ ! click", "I/X/", "<End of File>   FIX"], ed.rows()
    assert ed.quits_cleanly()
