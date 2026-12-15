"""Choosing the language to highlight a file as.

The language is detected from the file's name and first lines, or given with
-L. A new file has no lines yet, so it is highlighted by its name, or by -L.
"""

import subprocess

TYPED = 'x = f("s")'


def _new_file(editor, name, *options):
    # The fixture writes a file of its own; the one edited is never written,
    # so that Ludwig starts it as a new file.
    ed = editor(content="", filename="unused.txt",
                args=["-M", "-I", *options, name], env={"TERM": "xterm-256color"})
    ed.send(TYPED)
    assert ed.row(0) == TYPED
    return ed


def test_new_file_is_highlighted_by_its_name(editor):
    ed = _new_file(editor, "new.py")
    assert len(ed.row_colours(0)) > 1, "a new Python file should be highlighted as it is typed"
    assert ed.quits_cleanly()


def test_language_option_highlights_a_file_its_name_does_not(editor):
    plain = _new_file(editor, "plain")
    assert len(plain.row_colours(0)) == 1, "nothing tells the language of a file called plain"
    assert plain.quits_cleanly()

    ed = _new_file(editor, "script", "-L", "Python")
    assert len(ed.row_colours(0)) > 1, "-L should give the language, in any case"
    assert ed.quits_cleanly()


def test_unknown_language_is_reported_and_nothing_opened(ludwig_exe, tmp_path):
    result = subprocess.run([str(ludwig_exe), "-M", "-I", "-L", "perlx", "new.txt"],
                            cwd=tmp_path, stdin=subprocess.DEVNULL, capture_output=True,
                            text=True, timeout=10)
    assert "Unknown language (perlx)" in result.stdout + result.stderr
    assert not (tmp_path / "new.txt").exists()


def test_list_prints_the_language_names_and_opens_nothing(ludwig_exe, tmp_path):
    result = subprocess.run([str(ludwig_exe), "-L", "list", "new.txt"], cwd=tmp_path,
                            stdin=subprocess.DEVNULL, capture_output=True, text=True,
                            timeout=10)
    assert result.returncode == 0
    names = result.stdout.split()
    assert names == sorted(names, key=str.lower)
    assert {"c", "c++", "go", "python", "shell"} <= set(names)
    assert "unknown" not in names
    assert not (tmp_path / "new.txt").exists()
