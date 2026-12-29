"""The options that are on in screen mode unless they are turned off."""


def test_return_splits_and_indents_the_line(editor):
    ed = editor(content="    one two\nend\n", args=["-M", "-I", "-H", "f.txt"])
    ed.settle(1.0)
    ed.send("\\8J")
    ed.send("\r")
    ed.settle()
    assert [ed.row(i) for i in range(3)] == ["    one·", "    two", "end"]
    assert ed.quits_cleanly()


def test_the_tab_key_inserts_white_space(editor):
    ed = editor(content="one\nend\n", args=["-M", "-I", "-H", "f.txt"])
    ed.settle(1.0)
    ed.send("\t")
    assert ed.row(0) == "        one"
    ed.command("EP'K=O'")
    ed.send("\t")
    assert ed.row(0) == "        one", "in overtype mode it only moves"
    assert ed.screen.cursor.x == 16
    assert ed.quits_cleanly()
    assert (ed.workdir / "f.txt").read_text() == "        one\nend\n"


def test_the_initialization_file_can_turn_them_off(editor, tmp_path):
    rc = tmp_path / "rc"
    rc.write_text("EP'$O=(-B,-F,-G,-I,-N,-T,-V)'\n")
    ed = editor(content="    one two\nend\n", args=["-M", "-i", str(rc), "-H", "f.txt"])
    ed.settle(1.0)
    ed.command("EP")
    ed.settle(1.0)
    options = next(row for row in ed.rows() if "Editing options" in row)
    assert options.count("None") == 2, "in this frame and in new ones"
    ed.send("\r")
    ed.settle(1.0)
    ed.send("\r")
    ed.settle()
    assert ed.row(0) == "    one two"
    ed.send("\t")
    assert [ed.row(i) for i in range(2)] == ["    one two", "end"], "TAB only moves"
    assert ed.quits_cleanly()


def test_the_parameter_display_fits_the_screen(editor):
    ed = editor(content="one\n", args=["-M", "-I", "f.txt"])
    ed.settle(1.0)
    ed.command("EP")
    ed.settle(1.0)
    assert ed.row(0).startswith(" Ludwig")
    assert ed.row(22) == "  New Values:", "the row below it is for messages"
    options = next(row for row in ed.rows() if "Editing options" in row)
    assert options.endswith(")"), "neither list of options should be cut short"
    assert any("Indentation" in row and "I = Automatic (spaces) -- Automatic" in row for row in ed.rows())
