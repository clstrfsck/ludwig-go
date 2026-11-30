/**********************************************************************}
{                                                                      }
{            L      U   U   DDDD   W      W  IIIII   GGGG              }
{            L      U   U   D   D   W    W     I    G                  }
{            L      U   U   D   D   W ww W     I    G   GG             }
{            L      U   U   D   D    W  W      I    G    G             }
{            LLLLL   UUU    DDDD     W  W    IIIII   GGGG              }
{                                                                      }
{**********************************************************************/

// Name:        SYS_LINUX
//
// Description: Implementation of O/S support routines for go.

package files

import (
	"bufio"
	"io"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"

	"golang.org/x/term"
)

const (
	nl = "\n"
)

// FileStatus represents file status information
type FileStatus struct {
	Valid bool
	Mode  int
	Mtime int64
	IsDir bool
}

// Suspend sends SIGTSTP to suspend the process
func Suspend() bool {
	pid := os.Getpid()
	return syscall.Kill(pid, syscall.SIGTSTP) == nil
}

// Shell launches a shell
func Shell() bool {
	// TODO: Should really make this work
	return false
}

// IsTTY checks if stdin and stdout are connected to a terminal
func IsTTY() bool {
	return term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd()))
}

// GetEnv retrieves an environment variable
func GetEnv(environ string) (string, bool) {
	return os.LookupEnv(environ)
}

// InitSig initializes signal handlers
func InitSig() {
	// Nothing yet
}

// ExitSuccess exits with success status
func ExitSuccess() {
	os.Exit(0)
}

// ExitFailure exits with failure status
func ExitFailure() {
	os.Exit(1)
}

// ExpandFilename expands ~ in filenames to user home directories
func ExpandFilename(filename *string) bool {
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

// CopyFilename extracts the filename from src_path and appends to dst_path
func CopyFilename(srcPath string, dstPath *string) bool {
	*dstPath = filepath.Join(*dstPath, filepath.Base(srcPath))
	return true
}

// OpenCommand opens a pipe to a command
func OpenCommand(cmd string) *os.File {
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

// FileMask returns the current file creation mask
func FileMask() int {
	oldMask := syscall.Umask(0)
	syscall.Umask(oldMask)
	return ^oldMask
}

// FileExists checks if a file exists
func FileExists(filename string) bool {
	_, err := os.Stat(filename)
	return err == nil
}

// FileWriteable checks if a file is writeable
func FileWriteable(filename string) bool {
	f, err := os.OpenFile(filename, os.O_WRONLY, 0)
	if err != nil {
		return false
	}
	f.Close()
	return true
}

// WriteFilename writes a filename to a memory file
func WriteFilename(memory string, filename string) bool {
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

// ReadFilename reads a filename from a memory file
func ReadFilename(memory string) (string, bool) {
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

// ReapChildren reaps zombie child processes
func ReapChildren() {
	for {
		var status syscall.WaitStatus
		pid, err := syscall.Wait4(-1, &status, syscall.WNOHANG, nil)
		if err != nil || pid <= 0 {
			break
		}
	}
}

// Chmod changes file permissions
func Chmod(filename string, mask int) bool {
	return os.Chmod(filename, os.FileMode(mask)) == nil
}

// Seek seeks to a position in a file
func Seek(osFile *os.File, where int64) bool {
	_, err := osFile.Seek(where, 0) // SEEK_SET = 0
	return err == nil
}

// Tell returns the current position in a file
func Tell(osFile *os.File) int64 {
	pos, err := osFile.Seek(0, 1) // SEEK_CUR = 1
	if err != nil {
		return -1
	}
	return pos
}

// Stat returns file status information
func Stat(filename string) FileStatus {
	fs := FileStatus{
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

// ListBackups lists backup versions of a file
func ListBackups(backupName string) []int64 {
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
