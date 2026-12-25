// Package os is the host boundary for the emitted Moxie os package. It is the
// syscall surface a transpiled program needs, expressed with Moxie text and
// int32 counts.
//
// Only what is the same on every target lives here. The filesystem and the file
// handle are not: the host build forwards them to Go's os (os_host.go.txt) and
// the browser build goes through a Node bridge the runner installs
// (os_js.go.txt), because Go's os under TinyGo's wasm target answers ENOSYS for
// every file operation.
package os

import (
	"errors"
	gos "os"

	"moxieout/io"
	mfs "moxieout/io/fs"
	"moxieout/moxierun"
)

func Exit(code int32) { gos.Exit(int(code)) }

func Getenv(key []byte) []byte { return []byte(gos.Getenv(string(key))) }

func Setenv(key, val []byte) error { return gos.Setenv(string(key), string(val)) }

func Unsetenv(key []byte) error { return gos.Unsetenv(string(key)) }

func LookupEnv(key []byte) ([]byte, bool) {
	v, ok := gos.LookupEnv(string(key))
	return []byte(v), ok
}

func Environ() [][]byte {
	env := gos.Environ()
	out := make([][]byte, 0, len(env))
	for _, e := range env {
		out = append(out, []byte(e))
	}
	return out
}

func Getpid() int32 { return moxierun.Pid() }

// Stdin is the runtime's reader on every target: the browser has no os.Stdin.
var Stdin io.Reader = moxierun.StdinReader{}

type FileInfo = mfs.FileInfo

type DirEntry = mfs.DirEntry

const (
	O_RDONLY int32 = 0x0
	O_WRONLY int32 = 0x1
	O_RDWR   int32 = 0x2
	O_CREATE int32 = 0x40
	O_EXCL   int32 = 0x80
	O_TRUNC  int32 = 0x200
	O_APPEND int32 = 0x400
)

var (
	ErrNotExist   = gos.ErrNotExist
	ErrExist      = gos.ErrExist
	ErrPermission = gos.ErrPermission
	ErrClosed     = gos.ErrClosed
	ErrInvalid    = gos.ErrInvalid

	ErrShortWrite    = io.ErrShortWrite
	ErrUnexpectedEOF = io.ErrUnexpectedEOF
	ErrNoDeadline    = errors.New("no deadline")
)

// ProcAttr is the process attribute block. Sys is an opaque platform handle.
type ProcAttr struct {
	Dir   []byte
	Env   [][]byte
	Files []*File
	Sys   any
}

var (
	PathSeparator     byte = '/'
	PathListSeparator byte = ':'
)

func IsPathSeparator(c uint8) bool { return c == PathSeparator }

func NewSyscallError(op []byte, err error) error {
	return gos.NewSyscallError(string(op), err)
}

type SyscallError = gos.SyscallError

func ErrDeadlineExceeded() error { return gos.ErrDeadlineExceeded }

func IsNotExist(err error) bool { return gos.IsNotExist(err) }

func IsExist(err error) bool { return gos.IsExist(err) }

func IsPermission(err error) bool { return gos.IsPermission(err) }

func IsTimeout(err error) bool { return gos.IsTimeout(err) }
