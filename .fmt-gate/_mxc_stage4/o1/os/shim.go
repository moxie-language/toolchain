// Package os is the host boundary for the emitted Moxie os package. It is the
// syscall surface a transpiled program needs, expressed with Moxie text and
// int32 counts.
package os

import (
	"errors"
	gos "os"
	"unsafe"

	"moxieout/io"
	mfs "moxieout/io/fs"
	"moxieout/moxierun"
	"moxieout/time"
)

type writer struct{ f *gos.File }

func (w writer) Write(p []byte) (int32, error) {
	n, err := w.f.Write(p)
	return int32(n), err
}

type reader struct{ f *gos.File }

func (r reader) Read(p []byte) (int32, error) {
	n, err := r.f.Read(p)
	return int32(n), err
}

// Moxie's streams are *File, so they carry Write and WriteString alike. Stdin
// keeps the runtime reader: the js target has no gos.Stdin.
var (
	Stdout           = &File{f: gos.Stdout}
	Stderr           = &File{f: gos.Stderr}
	Stdin  io.Reader = moxierun.StdinReader{}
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

func Getwd() ([]byte, error) {
	d, err := gos.Getwd()
	return []byte(d), err
}

func Chdir(dir []byte) error { return gos.Chdir(string(dir)) }

func Mkdir(path []byte, mode mfs.FileMode) error { return gos.Mkdir(string(path), gos.FileMode(mode)) }

func MkdirAll(path []byte, mode mfs.FileMode) error {
	return gos.MkdirAll(string(path), gos.FileMode(mode))
}

func Remove(path []byte) error { return gos.Remove(string(path)) }

func ReadFile(path []byte) ([]byte, error) { return gos.ReadFile(string(path)) }

func WriteFile(path, data []byte, mode mfs.FileMode) error {
	return gos.WriteFile(string(path), data, gos.FileMode(mode))
}

type FileInfo = mfs.FileInfo

type fileInfo struct{ gos.FileInfo }

func (fi fileInfo) Name() []byte        { return []byte(fi.FileInfo.Name()) }
func (fi fileInfo) Size() int64         { return fi.FileInfo.Size() }
func (fi fileInfo) Mode() mfs.FileMode  { return mfs.FileMode(fi.FileInfo.Mode()) }
func (fi fileInfo) ModTime() time.Time  { return time.Unix(0, fi.FileInfo.ModTime().UnixNano()) }
func (fi fileInfo) IsDir() bool         { return fi.FileInfo.IsDir() }
func (fi fileInfo) Sys() unsafe.Pointer { return nil }

func Stat(path []byte) (FileInfo, error) {
	fi, err := gos.Stat(string(path))
	if err != nil {
		return nil, err
	}
	return fileInfo{fi}, nil
}

const (
	O_RDONLY int32 = 0x0
	O_WRONLY int32 = 0x1
	O_RDWR   int32 = 0x2
	O_CREATE int32 = 0x40
	O_EXCL   int32 = 0x80
	O_TRUNC  int32 = 0x200
	O_APPEND int32 = 0x400
)

type DirEntry = mfs.DirEntry

type dirEntry struct{ d gos.DirEntry }

func (d dirEntry) Name() []byte       { return []byte(d.d.Name()) }
func (d dirEntry) IsDir() bool        { return d.d.IsDir() }
func (d dirEntry) Type() mfs.FileMode { return mfs.FileMode(d.d.Type()) }

func (d dirEntry) Info() (mfs.FileInfo, error) {
	fi, err := d.d.Info()
	if err != nil {
		return nil, err
	}
	return fileInfo{fi}, nil
}

func ReadDir(name []byte) ([]mfs.DirEntry, error) {
	ents, err := gos.ReadDir(string(name))
	if err != nil {
		return nil, err
	}
	out := make([]mfs.DirEntry, 0, len(ents))
	for _, e := range ents {
		out = append(out, dirEntry{e})
	}
	return out, nil
}

func OpenFile(name []byte, flag int32, perm mfs.FileMode) (*File, error) {
	f, err := gos.OpenFile(string(name), int(flag), gos.FileMode(perm))
	if err != nil {
		return nil, err
	}
	return &File{f: f}, nil
}

func Create(name []byte) (*File, error) {
	f, err := gos.Create(string(name))
	if err != nil {
		return nil, err
	}
	return &File{f: f}, nil
}

func Open(path []byte) (*File, error) {
	f, err := gos.Open(string(path))
	if err != nil {
		return nil, err
	}
	return &File{f: f}, nil
}

type File struct{ f *gos.File }

func (f *File) Read(p []byte) (int32, error) {
	n, err := f.f.Read(p)
	return int32(n), err
}

func (f *File) Write(p []byte) (int32, error) {
	n, err := f.f.Write(p)
	return int32(n), err
}

func (f *File) Close() error { return f.f.Close() }

func (f *File) WriteString(p []byte) (int32, error) {
	n, err := f.f.Write(p)
	return int32(n), err
}

func (f *File) Sync() error { return f.f.Sync() }

func (f *File) Name() []byte { return []byte(f.f.Name()) }

func (f *File) Stat() (FileInfo, error) {
	fi, err := f.f.Stat()
	if err != nil {
		return nil, err
	}
	return fileInfo{fi}, nil
}

func (f *File) Truncate(size int64) error { return f.f.Truncate(size) }

func (f *File) Chown(uid, gid int32) error { return f.f.Chown(int(uid), int(gid)) }

func Getpid() int32 { return moxierun.Pid() }

func Rename(oldpath, newpath []byte) error {
	return gos.Rename(string(oldpath), string(newpath))
}

func RemoveAll(path []byte) error {
	return gos.RemoveAll(string(path))
}

var Args = func() [][]byte {
	out := make([][]byte, 0, len(gos.Args))
	for _, a := range gos.Args {
		out = append(out, []byte(a))
	}
	return out
}()

// Process is an opaque handle; the exec surface starts and waits on it
// through the host, which this shim does not implement.

func (f *File) Fd() uintptr { return f.f.Fd() }

func (f *File) ReadAt(p []byte, off int64) (int32, error) {
	n, err := f.f.ReadAt(p, off)
	return int32(n), err
}

func (f *File) WriteAt(p []byte, off int64) (int32, error) {
	n, err := f.f.WriteAt(p, off)
	return int32(n), err
}

func (f *File) Seek(offset int64, whence int32) (int64, error) {
	return f.f.Seek(offset, int(whence))
}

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

func (f *File) Readdir(n int32) ([]FileInfo, error) {
	infos, err := f.f.Readdir(int(n))
	if err != nil {
		return nil, err
	}
	out := make([]FileInfo, 0, len(infos))
	for _, fi := range infos {
		out = append(out, fileInfo{fi})
	}
	return out, nil
}

func (f *File) Readdirnames(n int32) ([][]byte, error) {
	names, err := f.f.Readdirnames(int(n))
	if err != nil {
		return nil, err
	}
	out := make([][]byte, 0, len(names))
	for _, name := range names {
		out = append(out, []byte(name))
	}
	return out, nil
}

func (f *File) ReadDir(n int32) ([]mfs.DirEntry, error) {
	ents, err := f.f.ReadDir(int(n))
	if err != nil {
		return nil, err
	}
	out := make([]mfs.DirEntry, 0, len(ents))
	for _, e := range ents {
		out = append(out, dirEntry{e})
	}
	return out, nil
}

func Lstat(path []byte) (FileInfo, error) {
	fi, err := gos.Lstat(string(path))
	if err != nil {
		return nil, err
	}
	return fileInfo{fi}, nil
}

func IsPathSeparator(c uint8) bool { return c == PathSeparator }

func Chmod(name []byte, mode mfs.FileMode) error {
	return gos.Chmod(string(name), gos.FileMode(mode))
}

func Hostname() ([]byte, error) {
	h, err := gos.Hostname()
	return []byte(h), err
}

func Executable() ([]byte, error) {
	e, err := gos.Executable()
	return []byte(e), err
}

func NewSyscallError(op []byte, err error) error {
	return gos.NewSyscallError(string(op), err)
}

type SyscallError = gos.SyscallError

func ErrDeadlineExceeded() error { return gos.ErrDeadlineExceeded }

func IsNotExist(err error) bool { return gos.IsNotExist(err) }

func IsExist(err error) bool { return gos.IsExist(err) }

func IsPermission(err error) bool { return gos.IsPermission(err) }

func IsTimeout(err error) bool { return gos.IsTimeout(err) }
