"""FD, which lists a directory in a frame that cannot be edited."""

import pytest

NAME_COLUMN = 23


def _name(row):
    """The name on a row of the listing."""
    return row[NAME_COLUMN:]


def _listing(editor, **kwargs):
    """An editor showing the directory of its file f.txt, which has another
    file and a directory beside it."""
    ed = editor(content="alpha\n", **kwargs)
    (ed.workdir / "sub").mkdir()
    (ed.workdir / "sub" / "inner.txt").write_text("x\n")
    (ed.workdir / "a.txt").write_text("x\n")
    ed.send("\\FD")
    ed.send("\r")
    assert ed.row(1) == " " * NAME_COLUMN + "../"
    return ed


def _row_of(ed, name):
    return next(n for n in range(24) if _name(ed.row(n)).startswith(name))


def _move_to(ed, name):
    rows = _row_of(ed, name) - ed.screen.cursor.y
    for _ in range(abs(rows)):
        ed.key("down-arrow" if rows > 0 else "up-arrow")
    assert ed.screen.cursor.y == _row_of(ed, name)


def test_fd_lists_the_directory_of_the_file(editor):
    ed = _listing(editor)
    assert ed.row(0) == str(ed.workdir.resolve())[:80]
    names = [_name(r) for r in ed.rows()[1:]]
    assert names[:4] == ["../", "sub/", "a.txt", "f.txt"]
    assert ed.screen.cursor.y == _row_of(ed, "f.txt")
    assert ed.screen.cursor.x == NAME_COLUMN

    ed.send("\\ER")
    assert ed.row(0) == "alpha"


def test_fd_completes_only_directories(editor):
    ed = editor(content="alpha\n")
    (ed.workdir / "source" / "inner").mkdir(parents=True)
    (ed.workdir / "south.txt").write_text("x\n")
    (ed.workdir / "source" / "notes.txt").write_text("x\n")

    ed.send("\\FD")
    ed.send("so\t")
    assert any(r.endswith("Dir    :source/") for r in ed.rows())
    ed.send("\r")
    assert _name(ed.row(2)) == "inner/"
    assert _name(ed.row(3)) == "notes.txt"


def test_fd_queries_a_directory_that_does_not_exist(editor):
    ed = editor(content="alpha\n")
    (ed.workdir / "source").mkdir()
    ed.send("\\FD")
    ed.send("soruce\r")
    assert any("No such directory (source?)" in r for r in ed.rows())


@pytest.mark.parametrize("keys", ["x", "\x04", "\x1b[200~one\rtwo\x1b[201~"],
                         ids=["typing", "delete-char", "paste"])
@pytest.mark.parametrize("mode", ["insert", "overtype", "command"])
def test_the_listing_cannot_be_edited(editor, keys, mode):
    ed = _listing(editor)
    if mode == "command" and keys == "x":
        pytest.skip("a letter is a command")
    ed.send("\\" + {"insert": "I", "overtype": "O", "command": "-\\"}[mode])
    before = ed.screen.display[:20]
    ed.child.send(keys)
    ed.settle()

    assert ed.waiting_for_key()
    assert any("Frame FILEDIR is read-only." in r for r in ed.rows())
    assert ed.screen.display[:20] == before


def test_typing_at_the_end_of_the_listing_adds_no_line(editor):
    ed = _listing(editor)
    ed.send("\\>A")
    before = ed.screen.display[:20]

    ed.send("\r")
    assert ed.screen.display[:20] == before
    ed.send("x")
    assert any("Frame FILEDIR is read-only." in r for r in ed.rows())
    assert ed.screen.display[:20] == before


def test_an_edit_works_again_after_the_listing_is_left(editor):
    ed = _listing(editor)
    ed.send("x")
    ed.send("\\ER")
    ed.send("y")
    assert ed.row(0) == "yalpha"
    assert ed.is_running()


@pytest.mark.parametrize("mode", ["insert", "command"])
@pytest.mark.parametrize("back", ["\x7f", "\x08"], ids=["delete", "backspace"])
def test_moving_around_and_opening_a_file(editor, mode, back):
    ed = _listing(editor)
    if mode == "command":
        ed.send("\\-\\")

    _move_to(ed, "sub/")
    ed.send("\r")
    assert [_name(r) for r in ed.rows()[1:3]] == ["../", "inner.txt"]
    assert ed.screen.cursor.y == 2

    ed.send(back)
    assert ed.screen.cursor.y == _row_of(ed, "sub/")
    ed.send("\r\r")
    assert ed.row(0) == "x"

    ed.send("ER" if mode == "command" else "\\ER")
    assert _name(ed.row(2)) == "inner.txt"
    assert ed.screen.cursor.y == 2


def test_return_goes_to_the_frame_that_has_the_file(editor):
    ed = _listing(editor)
    ed.send("\\ER")
    ed.send("z")
    ed.send("\\FD")
    ed.send("\r\r")
    assert ed.row(0) == "zalpha"


@pytest.mark.parametrize("mode", ["insert", "overtype", "command"])
def test_a_new_file_is_listed_once_it_is_saved(editor, mode):
    ed = _listing(editor)
    ed.send("\\" + {"insert": "I", "overtype": "O", "command": "-\\"}[mode])
    ed.send("n")
    ed.send("beta.txt")
    assert any("[New file]" in r for r in ed.rows())
    ed.send("\r")
    assert ed.row(0).startswith("<End of File>")
    if mode == "command":
        ed.send("I")
    ed.send("hello")
    ed.send("\\ER")
    assert not any("beta" in r for r in ed.rows())

    ed.send("\\ED")
    ed.send("BETA.TXT\r")
    ed.send("\\-FO")
    assert (ed.workdir / "beta.txt").read_text() == "hello\n"
    ed.send("\\ER")
    assert _row_of(ed, "beta.txt") == _row_of(ed, "a.txt") + 1


def test_g_and_returning_read_the_directory_again(editor):
    ed = _listing(editor)
    (ed.workdir / "b.txt").write_text("x\n")
    assert not any("b.txt" in r for r in ed.rows())
    ed.send("g")
    assert ed.screen.cursor.y == _row_of(ed, "f.txt") == _row_of(ed, "b.txt") + 1

    ed.send("\\ER")
    (ed.workdir / "c.txt").write_text("x\n")
    ed.send("\\ED")
    ed.send("FILEDIR\r")
    assert ed.screen.cursor.y == _row_of(ed, "f.txt") == _row_of(ed, "c.txt") + 1


def test_returning_to_a_directory_that_has_gone_says_so(editor):
    ed = _listing(editor)
    _move_to(ed, "sub/")
    ed.send("\r")
    ed.send("\\ER")
    (ed.workdir / "sub" / "inner.txt").unlink()
    (ed.workdir / "sub").rmdir()
    ed.send("\\ED")
    ed.send("FILEDIR\r")
    assert any("No such directory" in r for r in ed.rows())
    assert _name(ed.row(2)) == "inner.txt"


def test_dot_shows_and_hides_hidden_files(editor):
    ed = _listing(editor)
    (ed.workdir / ".secret").write_text("x\n")
    ed.key("down-arrow")
    ed.send(".")
    assert any(_name(r) == ".secret" for r in ed.rows())
    ed.send(".")
    assert not any(_name(r) == ".secret" for r in ed.rows())
    assert not any("read-only" in r for r in ed.rows())


def test_other_letters_are_still_refused(editor):
    ed = _listing(editor)
    ed.send("G")
    assert any("Frame FILEDIR is read-only." in r for r in ed.rows())


def test_the_listing_is_coloured(editor):
    ed = editor(content="alpha\n", args=["-M", "-h", "-I", "f.txt"], env={"TERM": "xterm-256color"})
    (ed.workdir / "sub").mkdir()
    ed.send("\\FD")
    ed.send("\r")
    sub, file = _row_of(ed, "sub/"), _row_of(ed, "f.txt")
    directory, name = ed.screen.buffer[sub][NAME_COLUMN], ed.screen.buffer[file][NAME_COLUMN]
    date = ed.screen.buffer[file][NAME_COLUMN - 3]
    assert directory.bold and not name.bold
    assert len({directory.fg, name.fg, date.fg}) == 3
    assert directory.bg == name.bg == date.bg

    ed.key("down-arrow")
    ed.send("\\G")
    ed.send("sub\r")
    ed.send("\\ER")
    ed.send("\\ED")
    ed.send("FILEDIR\r")
    assert ed.screen.buffer[sub][NAME_COLUMN].fg == directory.fg


@pytest.mark.parametrize("name", ["./", "sub"])
def test_starting_with_a_directory_lists_it(editor, tmp_path, name):
    (tmp_path / "sub").mkdir()
    (tmp_path / "sub" / "inner.txt").write_text("x\n")
    ed = editor(content="alpha\n", args=["-M", "-I", name])
    assert ed.row(0) == str((tmp_path / name).resolve())[:80]
    first, file = ("sub/", "f.txt") if name == "./" else ("inner.txt", "inner.txt")
    assert ed.screen.cursor.y == 2 == _row_of(ed, first)
    assert not list(tmp_path.rglob("*-lw*"))

    _move_to(ed, file)
    ed.send("\r")
    assert ed.row(0) == ("alpha" if name == "./" else "x")
    ed.send("\\ER")
    ed.send("\\ER")
    assert ed.row(0).startswith("<End of File>")
    assert "LUDWIG" in ed.row(0)


def test_the_initialization_file_runs_before_the_listing(editor, tmp_path):
    (tmp_path / "start").write_text("I'hello'\n")
    ed = editor(content="alpha\n", args=["-M", "-i", "start", "."])
    assert ed.row(1).endswith("../")
    ed.send("\\ER")
    assert ed.row(0) == "hello"


def test_starting_with_a_directory_that_cannot_be_read_says_so(editor, tmp_path):
    closed = tmp_path / "closed"
    closed.mkdir(mode=0)
    try:
        ed = editor(content="alpha\n", args=["-M", "-I", "closed"])
        assert any("cannot be read" in r for r in ed.rows())
        assert ed.is_running()
    finally:
        closed.chmod(0o700)
