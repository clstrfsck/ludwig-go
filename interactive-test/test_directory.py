"""FD, which lists a directory in a frame that cannot be edited."""

import pytest


def _listing(editor, **kwargs):
    """An editor showing the directory of its file f.txt, which has another
    file and a directory beside it."""
    ed = editor(content="alpha\n", **kwargs)
    (ed.workdir / "sub").mkdir()
    (ed.workdir / "sub" / "inner.txt").write_text("x\n")
    (ed.workdir / "a.txt").write_text("x\n")
    ed.send("\\FD")
    ed.send("\r")
    assert ed.row(1) == "  ../"
    return ed


def _row_of(ed, name):
    return next(n for n in range(24) if ed.row(n).startswith("  " + name))


def test_fd_lists_the_directory_of_the_file(editor):
    ed = _listing(editor)
    assert ed.row(0) == str(ed.workdir.resolve())[:80]
    names = [r.split()[0] for r in ed.rows()[1:]]
    assert names[:3] == ["../", "a.txt", "f.txt"]
    assert "sub/" in names
    assert ed.screen.cursor.y == _row_of(ed, "f.txt")
    assert ed.screen.cursor.x == 2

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
    assert ed.row(2).startswith("  inner/")
    assert ed.row(3).startswith("  notes.txt")


def test_fd_queries_a_directory_that_does_not_exist(editor):
    ed = editor(content="alpha\n")
    (ed.workdir / "source").mkdir()
    ed.send("\\FD")
    ed.send("soruce\r")
    assert any("No such directory (source?)" in r for r in ed.rows())


@pytest.mark.parametrize("keys", ["x", "\x04", "\x7f", "\x1b[200~one\rtwo\x1b[201~"],
                         ids=["typing", "delete-char", "delete", "paste"])
@pytest.mark.parametrize("mode", ["insert", "overtype", "command"])
def test_the_listing_cannot_be_edited(editor, keys, mode):
    ed = _listing(editor)
    if mode == "command" and keys == "x":
        pytest.skip("a letter is a command")
    ed.send("\\" + {"insert": "I", "overtype": "O", "command": "\\"}[mode])
    before = ed.screen.display[:20]
    ed.child.send(keys)
    ed.settle()

    assert ed.waiting_for_key()
    if mode != "command" or keys.startswith("\x1b"):
        assert any("Frame FILEDIR is read-only." in r for r in ed.rows())
    assert ed.screen.display[:20] == before


def test_typing_at_the_end_of_the_listing_adds_no_line(editor):
    ed = _listing(editor)
    ed.send("\\>A")
    before = ed.screen.display[:20]

    for keys in ("x", "\r"):
        ed.send(keys)
        assert any("Frame FILEDIR is read-only." in r for r in ed.rows())
        assert ed.screen.display[:20] == before


def test_an_edit_works_again_after_the_listing_is_left(editor):
    ed = _listing(editor)
    ed.send("x")
    ed.send("\\ER")
    ed.send("y")
    assert ed.row(0) == "yalpha"
    assert ed.is_running()
