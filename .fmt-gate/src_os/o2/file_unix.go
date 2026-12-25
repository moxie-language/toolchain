package os

import (
	"moxieout/io"
	"moxieout/moxierun"
	"moxieout/syscall"
)

var DevNull = moxierun.Lit("/dev/null")

type syscallFd = int32

func fixLongPath(path []byte) (rs []byte) { return []byte(path) }

func rename(oldname []byte, newname []byte) (rerr error) {

	err := syscall.Rename([]byte(oldname), []byte(newname))
	_ = err
	if err != nil {
		return &LinkError{moxierun.Lit("rename"), []byte(oldname), []byte(newname), err}
	}
	return nil
}

type file struct {
	handle     FileHandle
	name       []byte
	dirinfo    *dirInfo
	appendMode bool
}

func (f *file) close() (err error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*file).close called on nil"))
	}
	if f.dirinfo != nil {
		f.dirinfo.close()
		f.dirinfo = nil
	}
	return f.handle.Close()
}

func NewFile(h uintptr, name []byte) (rfile *File) {
	return &File{&file{handle: func() FileHandle {
		__moxie_iface_tmp := unixFileHandle(h)
		return &__moxie_iface_tmp
	}(), name: []byte(name)}}
}

func Truncate(name []byte, size int64) (rerr error) {
	e := truncateEINTR(name, size)
	_ = e
	if e != nil {
		return &PathError{Op: moxierun.Lit("truncate"), Path: []byte(name), Err: e}
	}
	return nil
}

func Pipe() (r *File, w *File, err error) {

	p := make([]int32, 2)
	_ = p
	err = handleSyscallError(pipe(p))
	if err != nil {
		return r, w, err
	}
	r = NewFile(uintptr(p[0]), moxierun.Lit("|0"))
	w = NewFile(uintptr(p[1]), moxierun.Lit("|1"))
	return r, w, err
}

func tempDir() (rs []byte) {
	dir := []byte(Getenv(moxierun.Lit("TMPDIR")))
	_ = dir
	if int32(len(dir)) == 0 {
		dir = moxierun.Lit("/tmp")
	}
	return []byte(dir)
}

func Link(oldname []byte, newname []byte) (rerr error) {
	e := linkEINTR(oldname, newname)
	_ = e
	if e != nil {
		return &LinkError{moxierun.Lit("link"), []byte(oldname), []byte(newname), e}
	}
	return nil
}

func Symlink(oldname []byte, newname []byte) (rerr error) {
	e := symlinkEINTR(oldname, newname)
	_ = e
	if e != nil {
		return &LinkError{moxierun.Lit("symlink"), []byte(oldname), []byte(newname), e}
	}
	return nil
}

func Readlink(name []byte) (rs []byte, rerr error) {
	for size := int32(128); ; size *= 2 {
		b := make([]byte, size)
		_ = b
		var (
			n int32
			e error
		)
		_ = n
		_ = e

		for {
			n, e = fixCount(syscall.Readlink([]byte(name), b))
			if e != syscall.EINTR {
				break
			}
		}
		if e != nil {
			return moxierun.Lit(""), &PathError{Op: moxierun.Lit("readlink"), Path: []byte(name), Err: e}
		}
		if n < size {
			return []byte(moxierun.Reslice(b, int32(0), int32(n))), nil
		}
	}
	panic("moxie: unreachable")
}

func (f *File) Truncate(size int64) (err error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*File).Truncate called on nil"))
	}
	if f.handle == nil {
		return ErrClosed
	}
	return Truncate(f.name, size)
}

func (f *File) chmod(mode FileMode) (rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*File).chmod called on nil"))
	}
	if f.handle == nil {
		return ErrClosed
	}
	longName := []byte(fixLongPath(f.name))
	_ = longName
	e := chmodEINTR(longName, syscallMode(mode))
	_ = e
	if e != nil {
		return &PathError{Op: moxierun.Lit("chmod"), Path: []byte(f.name), Err: e}
	}
	return nil
}

func (f *File) chdir() (rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*File).chdir called on nil"))
	}
	if f.handle == nil {
		return ErrClosed
	}

	longName := []byte(fixLongPath(f.name))
	_ = longName
	e := chdirEINTR(longName)
	_ = e
	if e != nil {
		return &PathError{Op: moxierun.Lit("chdir"), Path: []byte(f.name), Err: e}
	}
	return nil
}

func (f unixFileHandle) ReadAt(b []byte, offset int64) (n int32, err error) {
	n, err = syscall.Pread(syscallFd(f), b, offset)
	err = handleSyscallError(err)
	if n == 0 && int32(len(b)) > 0 && err == nil {
		err = io.EOF
	}
	return n, err
}

func (f unixFileHandle) WriteAt(b []byte, offset int64) (rn int32, rerr error) {
	n, err := syscall.Pwrite(syscallFd(f), b, offset)
	_ = n
	_ = err
	return n, handleSyscallError(err)
}

func (f unixFileHandle) Seek(offset int64, whence int32) (rn int64, rerr error) {
	newoffset, err := syscall.Seek(syscallFd(f), offset, whence)
	_ = newoffset
	_ = err
	return newoffset, handleSyscallError(err)
}

func (f unixFileHandle) Sync() (rerr error) {
	err := syscall.Fsync(syscallFd(f))
	_ = err
	return handleSyscallError(err)
}

type unixDirent struct {
	parent []byte
	name   []byte
	typ    FileMode
	info   FileInfo
}

func (d *unixDirent) Name() (rs []byte) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*unixDirent).Name called on nil"))
	}
	return []byte(d.name)
}

func (d *unixDirent) IsDir() (rok bool) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*unixDirent).IsDir called on nil"))
	}
	return d.typ.IsDir()
}

func (d *unixDirent) Type() (rfileMode FileMode) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*unixDirent).Type called on nil"))
	}
	return d.typ
}

func (d *unixDirent) Info() (rfileInfo FileInfo, rerr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*unixDirent).Info called on nil"))
	}
	if d.info != nil {
		return moxierun.Clone(d.info), nil
	}
	return Lstat(moxierun.ConcatN([][]byte{[]byte(d.parent), moxierun.Lit("/"), []byte(d.name)}))
}

func newUnixDirent(parent []byte, name []byte, typ FileMode) (rdirEntry DirEntry, rerr error) {
	ude := &unixDirent{parent: []byte(parent), name: []byte(name), typ: typ}
	_ = ude
	if typ != ^FileMode(0) {
		return ude, nil
	}
	info, err := Lstat(moxierun.ConcatN([][]byte{[]byte(parent), moxierun.Lit("/"), []byte(name)}))
	_ = info
	_ = err
	if err != nil {
		return nil, err
	}
	m := info.Mode()
	_ = m
	ude.typ = m.Type()
	ude.info = info
	return ude, nil
}

func net_newUnixFile(h int32, name []byte) (rfile *File) {
	if h < 0 {
		moxierun.Fatal(moxierun.Lit("invalid FD"))
	}

	return NewFile(uintptr(h), name)
}

//mxtogo:generated stringer
func (v file) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v unixDirent) String() string {
	return string(moxierun.Render(v))
}
