//go:build js

package os

import (
	"errors"
	gos "os"
	"syscall/js"
	"unsafe"

	mfs "moxieout/io/fs"
	"moxieout/moxierun"
	"moxieout/time"
)

// The browser target has no filesystem of its own. Go's os under TinyGo's wasm
// target answers ENOSYS for every file operation because wasm_exec defines a
// stub `fs`, so a Node-hosted run gets its files through a bridge the runner
// installs: globalThis.__moxieFS, one method per operation, each returning an
// object with either `data` or `err`. Keeping the try/catch on the JavaScript
// side means the Go side never has to recover from a thrown value.
//
// The bridge is a host facility, not a transpiler feature: a browser run with no
// runner installed gets a named error from every operation, which is the truth
// about that environment.

func moxieFS() js.Value { return js.Global().Get("__moxieFS") }

func fsErr(op []byte, v js.Value) error {
	msg := "operation not available: install the runner bridge (globalThis.__moxieFS)"
	if !v.IsUndefined() && !v.IsNull() {
		if e := v.Get("err"); e.Type() == js.TypeString && e.String() != "" {
			msg = e.String()
		}
	}
	return errors.New(string(op) + ": " + msg)
}

func fsOK(op []byte, v js.Value) (js.Value, error) {
	if v.IsUndefined() || v.IsNull() {
		return v, fsErr(op, v)
	}
	if e := v.Get("err"); e.Type() == js.TypeString && e.String() != "" {
		return v, fsErr(op, v)
	}
	return v, nil
}

func bytesFromJS(op []byte, v js.Value) ([]byte, error) {
	if _, err := fsOK(op, v); err != nil {
		return nil, err
	}
	b := v.Get("data")
	if b.IsUndefined() || b.IsNull() {
		return []byte{}, nil
	}
	out := make([]byte, b.Length())
	js.CopyBytesToGo(out, b)
	return out, nil
}

func ReadFile(path []byte) ([]byte, error) {
	return bytesFromJS([]byte("os.ReadFile"), moxieFS().Call("readFile", string(path)))
}

func WriteFile(path, data []byte, mode mfs.FileMode) error {
	_, err := fsOK([]byte("os.WriteFile"), moxieFS().Call("writeFile", string(path), data))
	return err
}

func Getwd() ([]byte, error) {
	v, err := fsOK([]byte("os.Getwd"), moxieFS().Call("getwd"))
	if err != nil {
		return nil, err
	}
	return []byte(v.Get("data").String()), nil
}

func Chdir(dir []byte) error {
	_, err := fsOK([]byte("os.Chdir"), moxieFS().Call("chdir", string(dir)))
	return err
}

func Mkdir(path []byte, mode mfs.FileMode) error {
	_, err := fsOK([]byte("os.Mkdir"), moxieFS().Call("mkdir", string(path)))
	return err
}

func MkdirAll(path []byte, mode mfs.FileMode) error {
	_, err := fsOK([]byte("os.MkdirAll"), moxieFS().Call("mkdirAll", string(path)))
	return err
}

func Remove(path []byte) error {
	_, err := fsOK([]byte("os.Remove"), moxieFS().Call("remove", string(path)))
	return err
}

func RemoveAll(path []byte) error {
	_, err := fsOK([]byte("os.RemoveAll"), moxieFS().Call("removeAll", string(path)))
	return err
}

func Rename(oldpath, newpath []byte) error {
	_, err := fsOK([]byte("os.Rename"), moxieFS().Call("rename", string(oldpath), string(newpath)))
	return err
}

func Chmod(name []byte, mode mfs.FileMode) error {
	_, err := fsOK([]byte("os.Chmod"), moxieFS().Call("chmod", string(name), int32(mode)))
	return err
}

type fileInfo struct {
	name  []byte
	size  int64
	mode  mfs.FileMode
	mtime float64
	dir   bool
}

func (fi *fileInfo) Name() []byte        { return fi.name }
func (fi *fileInfo) Size() int64         { return fi.size }
func (fi *fileInfo) Mode() mfs.FileMode  { return fi.mode }
func (fi *fileInfo) ModTime() time.Time  { return time.Unix(0, int64(fi.mtime*1000000)) }
func (fi *fileInfo) IsDir() bool         { return fi.dir }
func (fi *fileInfo) Sys() unsafe.Pointer { return nil }

func infoFromJS(op []byte, v js.Value) (FileInfo, error) {
	if _, err := fsOK(op, v); err != nil {
		return nil, err
	}
	d := v.Get("data")
	return &fileInfo{
		name:  []byte(d.Get("name").String()),
		size:  int64(d.Get("size").Int()),
		mode:  mfs.FileMode(d.Get("mode").Int()),
		mtime: d.Get("mtime").Float(),
		dir:   d.Get("isDir").Bool(),
	}, nil
}

func Stat(path []byte) (FileInfo, error) {
	return infoFromJS([]byte("os.Stat"), moxieFS().Call("stat", string(path)))
}

func Lstat(path []byte) (FileInfo, error) {
	return infoFromJS([]byte("os.Lstat"), moxieFS().Call("lstat", string(path)))
}

type dirEntry struct {
	fi *fileInfo
}

func (d *dirEntry) Name() []byte       { return d.fi.name }
func (d *dirEntry) IsDir() bool        { return d.fi.dir }
func (d *dirEntry) Type() mfs.FileMode { return d.fi.mode }
func (d *dirEntry) Info() (mfs.FileInfo, error) { return d.fi, nil }

func ReadDir(name []byte) ([]mfs.DirEntry, error) {
	v, err := fsOK([]byte("os.ReadDir"), moxieFS().Call("readDir", string(name)))
	if err != nil {
		return nil, err
	}
	arr := v.Get("data")
	n := arr.Length()
	out := make([]mfs.DirEntry, 0, n)
	for i := 0; i < n; i++ {
		e := arr.Index(i)
		out = append(out, &dirEntry{fi: &fileInfo{
			name:  []byte(e.Get("name").String()),
			size:  int64(e.Get("size").Int()),
			mode:  mfs.FileMode(e.Get("mode").Int()),
			mtime: e.Get("mtime").Float(),
			dir:   e.Get("isDir").Bool(),
		}})
	}
	return out, nil
}

// A file handle is not a browser concept: the bridge above moves whole files.
// The surface still has to exist because the emitted package is closed, so each
// handle operation names itself and fails.
func unavailable(op []byte) error {
	return errors.New(string(op) + " is not available on the browser target")
}

// File is a handle. Stdout and Stderr are the RUNTIME's writers, not Go's:
// gos.Stdout under js writes to the browser console directly, which bypasses the
// host callback the runner installs, so a captured run would see no output.
type File struct{
	f *gos.File
	stdio bool
	isErr bool
}

var (
	Stdout = &File{stdio: true}
	Stderr = &File{stdio: true, isErr: true}
)

// Args is what the runner passes as globalThis.__moxieArgv. A page has no
// command line of its own, and the emitted os package reads Args, so the runner
// is the only place the values can come from.
var Args = func() (args [][]byte) {
	v := js.Global().Get("__moxieArgv")
	if v.Type() != js.TypeObject {
		return args
	}
	for i := 0; i < v.Length(); i++ {
		args = append(args, []byte(v.Index(i).String()))
	}
	return args
}()

func OpenFile(name []byte, flag int32, perm mfs.FileMode) (*File, error) {
	return nil, unavailable([]byte("os.OpenFile"))
}

func Create(name []byte) (*File, error) { return nil, unavailable([]byte("os.Create")) }

func Open(path []byte) (*File, error) { return nil, unavailable([]byte("os.Open")) }

func (f *File) Read(p []byte) (int32, error) {
	if f.f == nil {
		return 0, unavailable([]byte("os.File.Read"))
	}
	n, err := f.f.Read(p)
	return int32(n), err
}

func (f *File) Write(p []byte) (int32, error) {
	if f.stdio {
		if f.isErr { moxierun.WriteErr(string(p)) } else { moxierun.WriteOut(string(p)) }
		return int32(len(p)), nil
	}
	if f.f == nil {
		return 0, unavailable([]byte("os.File.Write"))
	}
	n, err := f.f.Write(p)
	return int32(n), err
}

func (f *File) Close() error {
	if f.f == nil { return nil }
	return f.f.Close()
}

func (f *File) WriteString(p []byte) (int32, error) { return f.Write(p) }

func (f *File) Sync() error { return nil }

func (f *File) Name() []byte {
	if f.f == nil { return []byte(f.name()) }
	return []byte(f.f.Name())
}

func (f *File) name() (s string) {
	if f.isErr { return "/dev/stderr" }
	return "/dev/stdout"
}

func (f *File) Stat() (FileInfo, error) { return nil, unavailable([]byte("os.File.Stat")) }

func (f *File) Truncate(size int64) error { return unavailable([]byte("os.File.Truncate")) }

func (f *File) Chown(uid, gid int32) error { return unavailable([]byte("os.File.Chown")) }

func (f *File) Fd() uintptr { return 0 }

func (f *File) ReadAt(p []byte, off int64) (int32, error) {
	return 0, unavailable([]byte("os.File.ReadAt"))
}

func (f *File) WriteAt(p []byte, off int64) (int32, error) {
	return 0, unavailable([]byte("os.File.WriteAt"))
}

func (f *File) Seek(offset int64, whence int32) (int64, error) {
	return 0, unavailable([]byte("os.File.Seek"))
}

func (f *File) Readdir(n int32) ([]FileInfo, error) {
	return nil, unavailable([]byte("os.File.Readdir"))
}

func (f *File) Readdirnames(n int32) ([][]byte, error) {
	return nil, unavailable([]byte("os.File.Readdirnames"))
}

func (f *File) ReadDir(n int32) ([]mfs.DirEntry, error) {
	return nil, unavailable([]byte("os.File.ReadDir"))
}

func UserHomeDir() ([]byte, error) { return nil, unavailable([]byte("os.UserHomeDir")) }

func Hostname() ([]byte, error) { return nil, unavailable([]byte("os.Hostname")) }

func Executable() ([]byte, error) { return nil, unavailable([]byte("os.Executable")) }

func Getuid() int32  { return 0 }
func Geteuid() int32 { return 0 }
func Getgid() int32  { return 0 }
func Getegid() int32 { return 0 }

func Readlink(name []byte) ([]byte, error)     { return nil, unavailable([]byte("os.Readlink")) }
func Symlink(oldname, newname []byte) error    { return unavailable([]byte("os.Symlink")) }
func Link(oldname, newname []byte) error       { return unavailable([]byte("os.Link")) }
func Chown(name []byte, uid, gid int32) error  { return unavailable([]byte("os.Chown")) }
func Lchown(name []byte, uid, gid int32) error { return unavailable([]byte("os.Lchown")) }
func Truncate(name []byte, size int64) error   { return unavailable([]byte("os.Truncate")) }

func CreateTemp(dir, pattern []byte) (*File, error) { return nil, unavailable([]byte("os.CreateTemp")) }
func MkdirTemp(dir, pattern []byte) ([]byte, error) { return nil, unavailable([]byte("os.MkdirTemp")) }
