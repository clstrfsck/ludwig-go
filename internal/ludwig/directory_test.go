package ludwig

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/files"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// directoryTest returns a frame to run commands in, and a directory holding
// a.txt, b.txt, .hidden, and a directory sub, which holds c.txt.
func directoryTest(t *testing.T) (*Frame, *Editor, string, *fakeTerminal) {
	t.Helper()
	frame, ed, ft := commandFrame(t)
	closeFilesAfter(t, ed.Files())
	dir := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(dir, "sub"), 0o700))
	for _, name := range []string{"a.txt", "b.txt", ".hidden", "sub/c.txt"} {
		writeFile(t, filepath.Join(dir, name), "x\n")
	}
	return frame, ed, dir, ft
}

// listed returns the directory that frame shows, and the names under it.
func listed(t *testing.T, frame *Frame) (string, []string) {
	t.Helper()
	require.Equal(t, DirectoryFrameName, frame.Span.Name)
	lines := frameText(frame)
	var names []string
	for i, line := range lines[1:] {
		name := frame.listing.nameAt(i + 2)
		assert.Contains(t, line, "  "+name)
		names = append(names, name)
	}
	return lines[0], names
}

func nameAtDot(frame *Frame) string {
	return frame.listing.nameAt(frame.Dot.Line.Number())
}

func TestFDListsADirectory(t *testing.T) {
	frame, ed, dir, _ := directoryTest(t)

	listing, ok := runCommands(t, frame, ed, "FD'"+dir+"'")

	require.True(t, ok)
	shown, names := listed(t, listing)
	assert.Equal(t, dir, shown)
	assert.Equal(t, []string{"..", "sub", "a.txt", "b.txt"}, names)
	assert.Equal(t, "sub", nameAtDot(listing))
	assert.Equal(t, 24, listing.Dot.Col)
	assert.Same(t, frame, listing.ReturnFrame)
	assert.False(t, listing.TextModified)
	assert.NoError(t, validateCommand(listing, ed))

	assert.Equal(t, MsgCantKillFrame, frameKill(frame, ed.codeStore(), DirectoryFrameName))
	_, ok = runCommands(t, listing, ed, "I'x'")
	assert.False(t, ok)

	again, ok := runCommands(t, listing, ed, "FD'"+dir+"/sub'")
	require.True(t, ok)
	assert.Same(t, listing, again)
	assert.Same(t, frame, again.ReturnFrame)
	shown, names = listed(t, again)
	assert.Equal(t, filepath.Join(dir, "sub"), shown)
	assert.Equal(t, []string{"..", "c.txt"}, names)
}

func TestFDWithNoNameListsTheFilesDirectory(t *testing.T) {
	frame, ed, dir, _ := directoryTest(t)
	frame, ok := runCommands(t, frame, ed, "FE'"+dir+"/b.txt'")
	require.True(t, ok)

	listing, ok := runCommands(t, frame, ed, "FD''")

	require.True(t, ok)
	shown, _ := listed(t, listing)
	assert.Equal(t, dir, shown)
	assert.Equal(t, "b.txt", nameAtDot(listing))
}

func TestFDWithNoNameOrFileListsTheWorkingDirectory(t *testing.T) {
	frame, ed, dir, _ := directoryTest(t)
	t.Chdir(filepath.Join(dir, "sub"))

	listing, ok := runCommands(t, frame, ed, "FD''")

	require.True(t, ok)
	_, names := listed(t, listing)
	assert.Equal(t, []string{"..", "c.txt"}, names)
}

func TestFDWithNoNameInAListingReadsItAgain(t *testing.T) {
	frame, ed, dir, _ := directoryTest(t)
	listing, ok := runCommands(t, frame, ed, "FD'"+dir+"' 2A")
	require.True(t, ok)
	require.Equal(t, "b.txt", nameAtDot(listing))
	writeFile(t, filepath.Join(dir, "aa.txt"), "x\n")

	listing, ok = runCommands(t, listing, ed, "FD''")

	require.True(t, ok)
	_, names := listed(t, listing)
	assert.Equal(t, []string{"..", "sub", "a.txt", "aa.txt", "b.txt"}, names)
	assert.Equal(t, "b.txt", nameAtDot(listing))

	require.NoError(t, os.Remove(filepath.Join(dir, "b.txt")))
	listing, ok = runCommands(t, listing, ed, "FD''")
	require.True(t, ok)
	assert.Equal(t, "aa.txt", nameAtDot(listing), "Dot should go to the nearest entry")
}

func TestFDThatFailsKeepsTheListing(t *testing.T) {
	frame, ed, dir, ft := directoryTest(t)
	listing, ok := runCommands(t, frame, ed, "FD'"+dir+"'")
	require.True(t, ok)
	before := frameText(listing)

	for _, tc := range []struct{ name, message string }{
		{dir + "/gone", "No such directory."},
		{dir + "/sbu", "No such directory (sub?)."},
		{dir + "/a.txt", "That is not a directory."},
	} {
		after, ok := runCommands(t, frame, ed, "FD'"+tc.name+"'")
		assert.False(t, ok)
		assert.Same(t, frame, after)
		assert.Equal(t, text.Error(tc.message), ft.Shown())
		assert.Equal(t, before, frameText(listing))
	}
}

func TestFDLeavesAFrameOfItsNameAlone(t *testing.T) {
	frame, ed, dir, ft := directoryTest(t)
	taken := newNamedFrame(t, DirectoryFrameName)

	after, ok := runCommands(t, frame, ed, "FD'"+dir+"'")

	assert.False(t, ok)
	assert.Same(t, frame, after)
	assert.Equal(t, text.Error("The name FILEDIR is already in use."), ft.Shown())
	assert.Empty(t, frameText(taken))
}

func TestListingText(t *testing.T) {
	now := time.Date(2026, 12, 27, 12, 0, 0, 0, time.Local)
	file := func(name string, size int64, date time.Time) files.DirEntry {
		return files.DirEntry{Name: name, Known: true, Regular: true, Size: size, ModTime: date}
	}
	listing := directoryListing{dir: "/home/me", entries: []files.DirEntry{
		{Name: "..", IsDir: true},
		{Name: "inner", IsDir: true, Known: true, ModTime: time.Date(2026, 12, 12, 9, 14, 0, 0, time.Local)},
		file("main.c", 4300, time.Date(2026, 12, 7, 11, 2, 0, 0, time.Local)),
		file("old\n", 12, time.Date(2024, 1, 2, 3, 4, 0, 0, time.Local)),
		file("日本", 1<<20, now),
		{Name: "link", Target: "../else\nwhere", IsDir: true, Known: true, ModTime: now},
		{Name: "broken", Target: "nowhere"},
	}}

	assert.Equal(t, []string{
		"/home/me",
		"                       ../",
		"         12 Dec 09:14  inner/",
		"   4.2K   7 Dec 11:02  main.c",
		"     12   2 Jan  2024  old?",
		"   1.0M  27 Dec 12:00  日本",
		"         27 Dec 12:00  link/ -> ../else?where",
		"                       broken -> nowhere",
	}, listing.text(now))
}

func TestShownSize(t *testing.T) {
	for size, want := range map[int64]string{
		0: "0", 1023: "1023", 1024: "1.0K", 10189: "10K", 10 * 1024: "10K",
		1<<20 - 1: "1.0M", 1023 * 1024: "1023K", 5 << 40: "5.0T",
	} {
		assert.Equal(t, want, shownSize(size), "%d", size)
	}
}

func TestAListingIsShownFromItsTop(t *testing.T) {
	frame, ed, dir, ft := directoryTest(t)
	long := filepath.Join(dir, "long")
	require.NoError(t, os.Mkdir(long, 0o700))
	for i := range 60 {
		writeFile(t, filepath.Join(long, fmt.Sprintf("f%02d", i)), "")
	}
	Screen.Fixup(frame)

	listing, ok := runCommands(t, frame, ed, "FD'"+long+"'")
	require.True(t, ok)
	Screen.Fixup(listing)
	assert.Equal(t, strings.Repeat(" ", 23)+"../", ft.Row(2))

	listing, ok = runCommands(t, listing, ed, "40A")
	require.True(t, ok)
	Screen.Fixup(listing)
	before := ft.Rows()
	listing, ok = runCommands(t, listing, ed, "FD''")
	require.True(t, ok)
	Screen.Fixup(listing)
	assert.Equal(t, before, ft.Rows(), "reading it again should not move the window")

	listing, ok = runCommands(t, listing, ed, "FD'"+dir+"'")
	require.True(t, ok)
	Screen.Fixup(listing)
	assert.Equal(t, strings.Repeat(" ", 23)+"../", ft.Row(2))
	assert.Empty(t, ft.Row(24), "nothing of the longer listing should be left")
}

// press does what key does in frame, which must give it a meaning of its own.
func press(t *testing.T, frame *Frame, ed *Editor, key int) (*Frame, bool) {
	t.Helper()
	own := frame.ownKey(key)
	require.NotNil(t, own)
	return own(frame, ed)
}

// goTo puts Dot on the entry name.
func goTo(t *testing.T, frame *Frame, name string) {
	t.Helper()
	nr := frame.listing.lineOf(name)
	require.NotZero(t, nr, name)
	frame.Dot = text.MarkCreate(frame.LineFromNumber(nr), 1, frame.Dot)
}

func TestReturnOpensTheEntryAtDot(t *testing.T) {
	frame, ed, dir, _ := directoryTest(t)
	odd := " -odd ~name\n"
	require.NoError(t, os.Mkdir(filepath.Join(dir, odd), 0o700))
	writeFile(t, filepath.Join(dir, odd, "deep.txt"), "deep\n")
	listing, ok := runCommands(t, frame, ed, "FD'"+dir+"'")
	require.True(t, ok)

	goTo(t, listing, "b.txt")
	opened, ok := press(t, listing, ed, terminal.CR)
	require.True(t, ok)
	assert.Equal(t, "B.TXT", opened.Span.Name)
	assert.Equal(t, []string{"x"}, frameText(opened))
	assert.Same(t, listing, opened.ReturnFrame)

	again, ok := press(t, listing, ed, terminal.CR)
	require.True(t, ok)
	assert.Same(t, opened, again, "the frame that has the file should be used")

	goTo(t, listing, odd)
	listing, ok = press(t, listing, ed, terminal.CR)
	require.True(t, ok)
	_, names := listed(t, listing)
	assert.Equal(t, []string{"..", "deep.txt"}, names)
	assert.Equal(t, filepath.Join(dir, odd), listing.listing.dir)

	goTo(t, listing, "..")
	listing, ok = press(t, listing, ed, terminal.CR)
	require.True(t, ok)
	assert.Equal(t, dir, listing.listing.dir)
	assert.Equal(t, odd, nameAtDot(listing))
}

func TestReturnOnWhatCannotBeOpened(t *testing.T) {
	frame, ed, dir, ft := directoryTest(t)
	require.NoError(t, syscall.Mkfifo(filepath.Join(dir, "pipe"), 0o600))
	require.NoError(t, os.Symlink("nowhere", filepath.Join(dir, "broken")))
	listing, ok := runCommands(t, frame, ed, "FD'"+dir+"'")
	require.True(t, ok)
	require.NoError(t, os.Remove(filepath.Join(dir, "sub", "c.txt")))
	require.NoError(t, os.Remove(filepath.Join(dir, "sub")))
	before := frameText(listing)

	for _, tc := range []struct{ name, message string }{
		{"pipe", "That is not an ordinary file."},
		{"broken", "as input"},
		{"sub", "as input"},
	} {
		goTo(t, listing, tc.name)
		after, ok := press(t, listing, ed, terminal.CR)
		assert.False(t, ok, tc.name)
		assert.Same(t, listing, after)
		assert.Contains(t, ft.Messages(), tc.message)
		assert.Equal(t, before, frameText(listing))
	}
	for _, line := range []*text.Line{listing.FirstLine(), listing.LastLine()} {
		listing.Dot = text.MarkCreate(line, 1, listing.Dot)
		after, ok := press(t, listing, ed, terminal.CR)
		assert.False(t, ok)
		assert.Same(t, listing, after)
	}
}

func TestBackspaceListsTheParent(t *testing.T) {
	frame, ed, dir, _ := directoryTest(t)
	for _, key := range []int{terminal.BS, terminal.DEL} {
		listing, ok := runCommands(t, frame, ed, "FD'"+dir+"/sub'")
		require.True(t, ok)

		listing, ok = press(t, listing, ed, key)

		require.True(t, ok)
		assert.Equal(t, dir, listing.listing.dir)
		assert.Equal(t, "sub", nameAtDot(listing))
	}

	root, ok := runCommands(t, frame, ed, "FD'/'")
	require.True(t, ok)
	assert.Zero(t, root.listing.lineOf(".."))
	before := frameText(root)
	_, ok = press(t, root, ed, terminal.BS)
	assert.False(t, ok)
	assert.Equal(t, before, frameText(root))
}

func TestDotGoesBackToItsPlaceInEachDirectory(t *testing.T) {
	frame, ed, dir, _ := directoryTest(t)
	writeFile(t, filepath.Join(dir, "sub", "d.txt"), "")
	writeFile(t, filepath.Join(dir, "sub", "e.txt"), "")
	listing, ok := runCommands(t, frame, ed, "FD'"+dir+"/sub'")
	require.True(t, ok)
	goTo(t, listing, "d.txt")

	listing, ok = press(t, listing, ed, terminal.BS)
	require.True(t, ok)
	listing, ok = press(t, listing, ed, terminal.CR)
	require.True(t, ok)
	assert.Equal(t, "d.txt", nameAtDot(listing))

	listing, ok = press(t, listing, ed, terminal.BS)
	require.True(t, ok)
	goTo(t, listing, "a.txt")
	listing, ok = runCommands(t, listing, ed, "FD'"+dir+"/sub' FD'"+dir+"'")
	require.True(t, ok)
	assert.Equal(t, "a.txt", nameAtDot(listing))

	require.NoError(t, os.Remove(filepath.Join(dir, "sub", "d.txt")))
	listing, ok = runCommands(t, listing, ed, "FD'"+dir+"/sub'")
	require.True(t, ok)
	assert.Equal(t, "e.txt", nameAtDot(listing), "Dot should go to the nearest entry")
}

func TestOnlyAListingHasKeysOfItsOwn(t *testing.T) {
	frame, ed, dir, _ := directoryTest(t)
	assert.Nil(t, frame.ownKey(terminal.CR))
	listing, ok := runCommands(t, frame, ed, "FD'"+dir+"'")
	require.True(t, ok)
	assert.Nil(t, listing.ownKey('x'))
}

func TestCursorKeysLeaveAListingsOwnKeysToIt(t *testing.T) {
	frame, ed, dir, ft := directoryTest(t)
	listing, ok := runCommands(t, frame, ed, "FD'"+dir+"'")
	require.True(t, ok)
	Screen.Fixup(listing)
	ft.Type(terminal.CR)

	require.True(t, arrowCommand(listing, CmdDown, LeadParamNone, 1, false))

	assert.Equal(t, "a.txt", nameAtDot(listing))
	assert.Equal(t, terminal.CR, terminal.GetKey())
}

func TestDotGoesNearAnEntryThatIsHidden(t *testing.T) {
	frame, ed, dir, _ := directoryTest(t)
	writeFile(t, filepath.Join(dir, "a.txt-lw"), "")
	listing, ok := runCommands(t, frame, ed, "FD'"+dir+"'")
	require.True(t, ok)
	goTo(t, listing, "b.txt")

	listing, ok = press(t, listing, ed, '.')
	require.True(t, ok)
	_, names := listed(t, listing)
	assert.Equal(t, []string{"..", "sub", ".hidden", "a.txt", "a.txt-lw", "b.txt"}, names)
	assert.Equal(t, "b.txt", nameAtDot(listing))

	goTo(t, listing, "sub")
	listing, ok = press(t, listing, ed, terminal.CR)
	require.True(t, ok)
	assert.True(t, listing.listing.hidden, "hidden files should stay shown in other directories")
	listing, ok = press(t, listing, ed, terminal.BS)
	require.True(t, ok)

	goTo(t, listing, "a.txt-lw")
	listing, ok = press(t, listing, ed, '.')
	require.True(t, ok)
	_, names = listed(t, listing)
	assert.Equal(t, []string{"..", "sub", "a.txt", "b.txt"}, names)
	assert.Equal(t, "b.txt", nameAtDot(listing))
}

func TestReloadingAListing(t *testing.T) {
	frame, ed, dir, ft := directoryTest(t)
	gone := filepath.Join(dir, "sub")
	listing, ok := runCommands(t, frame, ed, "FD'"+gone+"'")
	require.True(t, ok)
	mark := text.MarkCreate(listing.Dot.Line, 1, nil)
	listing.Marks[1] = mark

	listing, ok = press(t, listing, ed, 'g')
	require.True(t, ok)
	assert.Same(t, mark, listing.Marks[1], "a listing that has not changed should be left alone")

	writeFile(t, filepath.Join(gone, "b.txt"), "x\n")
	listing, ok = press(t, listing, ed, 'g')
	require.True(t, ok)
	_, names := listed(t, listing)
	assert.Equal(t, []string{"..", "b.txt", "c.txt"}, names)
	assert.Equal(t, "c.txt", nameAtDot(listing))

	require.NoError(t, os.RemoveAll(gone))
	before := frameText(listing)
	for _, key := range []int{'g', '.'} {
		_, ok = press(t, listing, ed, key)
		assert.False(t, ok)
		assert.Contains(t, ft.Messages(), "No such directory")
		assert.Equal(t, before, frameText(listing))
		assert.False(t, listing.listing.hidden)
	}
}

func TestStartingAFileFromAListing(t *testing.T) {
	frame, ed, dir, ft := directoryTest(t)
	listing, ok := runCommands(t, frame, ed, "FD'"+dir+"'")
	require.True(t, ok)
	reply := func(from *Frame, name string) (*Frame, bool) {
		Screen.Fixup(from)
		ft.TypeString(name + "\r")
		return press(t, from, ed, 'n')
	}

	started, ok := reply(listing, "new.go")
	require.True(t, ok)
	assert.Equal(t, "NEW.GO", started.Span.Name)
	assert.Same(t, listing, started.ReturnFrame)
	require.NotNil(t, started.outputFileObj())
	assert.Equal(t, filepath.Join(dir, "new.go"), started.outputFileObj().Filename)
	assert.NoFileExists(t, filepath.Join(dir, "new.go"))

	again, ok := reply(listing, "new.go")
	require.True(t, ok)
	assert.Same(t, started, again, "the frame that has the new file should be used")

	listing, ok = press(t, listing, ed, 'g')
	require.True(t, ok)
	_, names := listed(t, listing)
	assert.Equal(t, []string{"..", "sub", "a.txt", "b.txt"}, names)

	existing, ok := reply(listing, "b.txt")
	require.True(t, ok)
	assert.Equal(t, []string{"x"}, frameText(existing))

	same, ok := reply(listing, "")
	assert.True(t, ok)
	assert.Same(t, listing, same)

	inSub, ok := reply(listing, "sub/d.txt")
	require.True(t, ok)
	assert.Equal(t, filepath.Join(dir, "sub", "d.txt"), inSub.outputFileObj().Filename)

	listing, ok = reply(listing, "sub")
	require.True(t, ok)
	assert.Equal(t, filepath.Join(dir, "sub"), listing.listing.dir)
}

func TestAFileThatCannotBeStartedLeavesNoFrame(t *testing.T) {
	frame, ed, dir, ft := directoryTest(t)
	listing, ok := runCommands(t, frame, ed, "FD'"+dir+"'")
	require.True(t, ok)
	Screen.Fixup(listing)

	// The first RETURN is queried, and the second takes the name as it is.
	ft.TypeString("nowhere/x.txt\r\r")
	after, ok := press(t, listing, ed, 'n')

	assert.False(t, ok)
	assert.Same(t, listing, after)
	_, found := spans.find("X.TXT")
	assert.False(t, found)
	assert.NotEmpty(t, ft.Messages())
}

func TestDotGoesToTheNextEntryIgnoringCase(t *testing.T) {
	frame, ed, dir, _ := directoryTest(t)
	for _, name := range []string{"Apple", "Bean"} {
		writeFile(t, filepath.Join(dir, name), "")
	}
	listing, ok := runCommands(t, frame, ed, "FD'"+dir+"'")
	require.True(t, ok)
	_, names := listed(t, listing)
	require.Equal(t, []string{"..", "sub", "a.txt", "Apple", "b.txt", "Bean"}, names)
	goTo(t, listing, "b.txt")
	require.NoError(t, os.Remove(filepath.Join(dir, "b.txt")))

	listing, ok = press(t, listing, ed, 'g')

	require.True(t, ok)
	assert.Equal(t, "Bean", nameAtDot(listing))
}

func TestDotStaysAmongTheDirectoriesWhenItsOwnHasGone(t *testing.T) {
	frame, ed, dir, _ := directoryTest(t)
	for _, name := range []string{"Bin", "zoo"} {
		require.NoError(t, os.Mkdir(filepath.Join(dir, name), 0o700))
	}
	listing, ok := runCommands(t, frame, ed, "FD'"+dir+"'")
	require.True(t, ok)
	_, names := listed(t, listing)
	require.Equal(t, []string{"..", "Bin", "sub", "zoo", "a.txt", "b.txt"}, names)

	for _, step := range []struct{ gone, next string }{{"Bin", "sub"}, {"zoo", "a.txt"}} {
		goTo(t, listing, step.gone)
		require.NoError(t, os.Remove(filepath.Join(dir, step.gone)))
		listing, ok = press(t, listing, ed, 'g')
		require.True(t, ok)
		assert.Equal(t, step.next, nameAtDot(listing), "after %s", step.gone)
	}
}

func TestHiddenFilesAreShownIfDotBelongsOnOne(t *testing.T) {
	frame, ed, dir, _ := directoryTest(t)
	require.NoError(t, os.Mkdir(filepath.Join(dir, ".git"), 0o700))
	file, ok := runCommands(t, frame, ed, "FE'"+dir+"/.hidden'")
	require.True(t, ok)

	listing, ok := runCommands(t, file, ed, "FD''")
	require.True(t, ok)
	assert.Equal(t, ".hidden", nameAtDot(listing))

	listing, ok = press(t, listing, ed, '.')
	require.True(t, ok)
	assert.Zero(t, listing.listing.lineOf(".hidden"))

	listing, ok = runCommands(t, listing, ed, "FD'"+dir+"/.git'")
	require.True(t, ok)
	listing, ok = press(t, listing, ed, terminal.BS)
	require.True(t, ok)
	assert.Equal(t, ".git", nameAtDot(listing))
}

func TestEffectOfNameIn(t *testing.T) {
	_, _, dir, _ := directoryTest(t)
	for name, want := range map[string][2]string{
		" ":              {},
		"new":            {"New file", ""},
		"sub/new":        {"New file", ""},
		"a.txt":          {"Opens this file", ""},
		"sub":            {"Lists this directory", ""},
		"sub/":           {"Lists this directory", ""},
		"new/":           {"", "No such directory"},
		"gone/new":       {"", "No such directory"},
		"a.txt/new":      {"", "No such directory"},
		"~no-such-user/": {"", "No such home directory"},
	} {
		effect, problem := effectOfNameIn(dir, name)
		assert.Equal(t, want, [2]string{effect, problem}, name)
	}
}
