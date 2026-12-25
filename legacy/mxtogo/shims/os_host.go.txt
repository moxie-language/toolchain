//go:build !js

package os

import (
	gos "os"
	"unsafe"

	mfs "moxieout/io/fs"
	"moxieout/time"
)

// The host build forwards every filesystem operation to Go's os. The js build
// has its own file (os_js.go.txt) because Go's os under TinyGo's wasm target
// answers ENOSYS for every one of these: the browser has no filesystem and the
// wasm_exec polyfill defines a stub, so a Node-hosted run needs a bridge.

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

var (
	Stdout = &File{f: gos.Stdout}
	Stderr = &File{f: gos.Stderr}
)

var Args = func() [][]byte {
	out := make([][]byte, 0, len(gos.Args))
	for _, a := range gos.Args {
		out = append(out, []byte(a))
	}
	return out
}()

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

func RemoveAll(path []byte) error { return gos.RemoveAll(string(path)) }

func Rename(oldpath, newpath []byte) error {
	return gos.Rename(string(oldpath), string(newpath))
}

func ReadFile(path []byte) ([]byte, error) { return gos.ReadFile(string(path)) }

func WriteFile(path, data []byte, mode mfs.FileMode) error {
	return gos.WriteFile(string(path), data, gos.FileMode(mode))
}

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

func Lstat(path []byte) (FileInfo, error) {
	fi, err := gos.Lstat(string(path))
	if err != nil {
		return nil, err
	}
	return fileInfo{fi}, nil
}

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

func Getuid() int32 { return int32(gos.Getuid()) }

func Geteuid() int32 { return int32(gos.Geteuid()) }

func Getgid() int32 { return int32(gos.Getgid()) }

func Getegid() int32 { return int32(gos.Getegid()) }

func Readlink(name []byte) ([]byte, error) {
	t, err := gos.Readlink(string(name))
	return []byte(t), err
}

func Symlink(oldname, newname []byte) error {
	return gos.Symlink(string(oldname), string(newname))
}

func Link(oldname, newname []byte) error {
	return gos.Link(string(oldname), string(newname))
}

func Chown(name []byte, uid, gid int32) error {
	return gos.Chown(string(name), int(uid), int(gid))
}

func Lchown(name []byte, uid, gid int32) error {
	return gos.Lchown(string(name), int(uid), int(gid))
}

func Truncate(name []byte, size int64) error {
	return gos.Truncate(string(name), size)
}

func CreateTemp(dir, pattern []byte) (*File, error) {
	f, err := gos.CreateTemp(string(dir), string(pattern))
	if err != nil {
		return nil, err
	}
	return &File{f: f}, nil
}

func MkdirTemp(dir, pattern []byte) ([]byte, error) {
	d, err := gos.MkdirTemp(string(dir), string(pattern))
	return []byte(d), err
}
