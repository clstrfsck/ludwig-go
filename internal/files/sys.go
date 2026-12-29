// Implementation of O/S support routines for go.

package files

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"os/user"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
)

const (
	nl = "\n"
)

// fileStatus represents file status information
type fileStatus struct {
	Valid bool
	Mode  int
	Mtime int64
	IsDir bool
}

// Shell runs an interactive shell, with the terminal handed over to it, and
// returns an error if it could not run. $SHELL is used if set, /bin/sh
// otherwise.
//
// While the shell has the terminal, the editor catches and discards the
// signals the terminal driver sends to the foreground job, so that a CTRL/C
// meant for a command in the shell does not also stop the editor.
func Shell() error {
	shell, ok := getEnv("SHELL")
	if !ok || shell == "" {
		shell = "/bin/sh"
	}

	reclaim, err := LendTerminal()
	if err != nil {
		return err
	}
	defer reclaim()

	ignored := ignoreJobSignals()
	defer ignored()

	cmd := exec.Command(shell)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		// A shell that exits non-zero has still run, which is all this
		// reports; only a shell that could not be started is a failure.
		if _, ok := errors.AsType[*exec.ExitError](err); !ok {
			return fmt.Errorf("Cannot run %s: %w", shell, err)
		}
	}
	return nil
}

// ignoreJobSignals stops the editor acting on the signals the terminal
// driver sends to the foreground job, and returns a function that restores
// the previous behaviour.
//
// It installs a handler rather than calling signal.Ignore, because an
// ignored (SIG_IGN) disposition is inherited across exec: the shell, and in
// turn a command it runs, would start with the interrupt ignored, so a
// CTRL/C could not stop it. A handler is reset to the default in the child,
// so the shell gets the usual interrupt behaviour while the editor does not
// die from the same CTRL/C.
func ignoreJobSignals() (restore func()) {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGQUIT, syscall.SIGTERM)
	return func() { signal.Stop(ch) }
}

// getEnv retrieves an environment variable
func getEnv(environ string) (string, bool) {
	return os.LookupEnv(environ)
}

// ExitSuccess exits with success status
func ExitSuccess() {
	os.Exit(0)
}

// ExitFailure exits with failure status
func ExitFailure() {
	os.Exit(1)
}

// expandFilename expands ~ in filenames to user home directories
func expandFilename(filename *string) bool {
	if *filename == "" {
		return true
	}
	if strings.HasPrefix(*filename, "~") {
		afterTilde := filepath.Clean((*filename)[1:])
		userPart, rest, _ := strings.Cut(afterTilde, string(filepath.Separator))
		var dir string
		if userPart == "" {
			var err error
			dir, err = os.UserHomeDir()
			if err != nil {
				return false
			}
		} else {
			u, err := user.Lookup(userPart)
			if err != nil {
				return false
			}
			dir = u.HomeDir
		}
		*filename = filepath.Join(dir, rest)
	}
	absPath, err := filepath.Abs(*filename)
	if err != nil {
		return false
	}
	*filename = absPath
	return *filename != ""
}

// DisplayPath returns path relative to the working directory if it is
// inside it, where that is shorter, and as it is otherwise.
func DisplayPath(path string) string {
	wd, err := os.Getwd()
	if err != nil {
		return path
	}
	rel, err := filepath.Rel(wd, path)
	if err != nil || !filepath.IsLocal(rel) {
		return path
	}
	return rel
}

// copyFilename extracts the filename from src_path and appends to dst_path
func copyFilename(srcPath string, dstPath *string) bool {
	*dstPath = filepath.Join(*dstPath, filepath.Base(srcPath))
	return true
}

// openCommand opens a pipe to a command
func openCommand(cmd string) *os.File {
	command := exec.Command("sh", "-c", cmd)

	stdout, err := command.StdoutPipe()
	if err != nil {
		return nil
	}

	command.Stderr = command.Stdout

	if err := command.Start(); err != nil {
		return nil
	}

	// Convert the pipe to a file descriptor
	if f, ok := stdout.(*os.File); ok {
		return f
	}

	return nil
}

// fileMask returns the current file creation mask
func fileMask() int {
	oldMask := syscall.Umask(0)
	syscall.Umask(oldMask)
	return ^oldMask
}

// fileExists checks if a file exists
func fileExists(filename string) bool {
	_, err := os.Stat(filename)
	return err == nil
}

// fileWriteable checks if a file is writeable
func fileWriteable(filename string) bool {
	f, err := os.OpenFile(filename, os.O_WRONLY, 0)
	if err != nil {
		return false
	}
	f.Close()
	return true
}

// writeFilename writes a filename to a memory file
func writeFilename(memory string, filename string) bool {
	if memory != "" {
		f, err := os.OpenFile(memory, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
		if err != nil {
			return false
		}
		defer f.Close()

		_, err1 := f.WriteString(filename)
		_, err2 := f.WriteString(nl)
		return err1 == nil && err2 == nil
	}
	return false
}

// readFilename reads a filename from a memory file
func readFilename(memory string) (string, bool) {
	f, err := os.Open(memory)
	if err != nil {
		return "", false
	}
	defer f.Close()

	line, err := bufio.NewReader(f).ReadString('\n')
	if err != nil && err != io.EOF {
		return "", false
	}
	filename := strings.TrimRight(line, "\r\n")
	return filename, filename != ""
}

// reapChildren reaps zombie child processes
func reapChildren() {
	for {
		var status syscall.WaitStatus
		pid, err := syscall.Wait4(-1, &status, syscall.WNOHANG, nil)
		if err != nil || pid <= 0 {
			break
		}
	}
}

// chmod changes file permissions
func chmod(filename string, mask int) bool {
	return os.Chmod(filename, os.FileMode(mask)) == nil
}

// seek seeks to a position in a file
func seek(osFile *os.File, where int64) bool {
	_, err := osFile.Seek(where, 0) // SEEK_SET = 0
	return err == nil
}

// tell returns the current position in a file
func tell(osFile *os.File) int64 {
	pos, err := osFile.Seek(0, 1) // SEEK_CUR = 1
	if err != nil {
		return -1
	}
	return pos
}

// stat returns file status information
func stat(filename string) fileStatus {
	fs := fileStatus{
		Valid: false,
		Mode:  0600,
		Mtime: -1,
		IsDir: false,
	}

	info, err := os.Stat(filename)
	if err != nil {
		return fs
	}

	fs.Valid = true
	fs.Mode = int(info.Mode() & 0777)
	fs.Mtime = info.ModTime().Unix()
	fs.IsDir = info.IsDir()
	return fs
}

// maxLinks is how many symbolic links linkTarget follows one after another, in
// case they go round in a circle.
const maxLinks = 40

// linkTarget returns the file that filename leads to if it is a symbolic link,
// whether or not that file exists, and otherwise filename. Renaming a file to
// filename would replace the link.
func linkTarget(filename string) string {
	for range maxLinks {
		target, err := os.Readlink(filename)
		if err != nil {
			break
		}
		if !filepath.IsAbs(target) {
			dir, err := filepath.EvalSymlinks(filepath.Dir(filename))
			if err != nil {
				break
			}
			target = filepath.Join(dir, target)
		}
		filename = target
	}
	return filename
}

// listBackups lists backup versions of a file
func listBackups(backupName string) []int64 {
	dir := filepath.Dir(backupName)
	if dir == "" {
		dir = "."
	}
	bname := filepath.Base(backupName)

	var versions []int64

	entries, err := os.ReadDir(dir)
	if err != nil {
		return versions
	}

	for _, entry := range entries {
		name := entry.Name()
		if len(name) < len(bname) {
			continue
		}
		if !strings.HasPrefix(name, bname) {
			continue
		}

		suffix := name[len(bname):]
		if suffix == "" {
			continue
		}

		v, err := strconv.ParseInt(suffix, 10, 64)
		if err != nil {
			continue
		}
		versions = append(versions, v)
	}

	slices.Sort(versions)

	return versions
}
