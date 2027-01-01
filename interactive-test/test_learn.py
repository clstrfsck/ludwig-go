"""UL: what is typed, written as a command procedure that can be edited and run."""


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
