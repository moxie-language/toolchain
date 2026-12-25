package os

import (
	"moxieout/errors"
	"moxieout/io"
	"moxieout/io/fs"
	"moxieout/moxierun"
	"moxieout/syscall"
	"moxieout/time"
)

var SEEK_SET int32 = io.SeekStart

var SEEK_CUR int32 = io.SeekCurrent

var SEEK_END int32 = io.SeekEnd

func Mkdir(path []byte, perm FileMode) (rerr error) {
	mnt, suffix := findMount(path)
	_ = mnt
	_ = suffix
	if mnt == nil {
		return &PathError{Op: moxierun.Lit("mkdir"), Path: []byte(path), Err: ErrNotExist}
	}
	err := mnt.Mkdir(suffix, perm)
	_ = err
	if err != nil {
		return &PathError{Op: moxierun.Lit("mkdir"), Path: []byte(path), Err: err}
	}
	return nil
}

func fixCount(n int32, err error) (rn int32, rerr error) {
	if n < 0 {
		n = 0
	}
	return n, err
}

func Remove(path []byte) (rerr error) {
	mnt, suffix := findMount(path)
	_ = mnt
	_ = suffix
	if mnt == nil {
		return &PathError{Op: moxierun.Lit("remove"), Path: []byte(path), Err: ErrNotExist}
	}
	err := mnt.Remove(suffix)
	_ = err
	if err != nil {
		return err
	}
	return nil
}

func (f *File) Name() (rs []byte) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*File).Name called on nil"))
	}
	return []byte(f.name)
}

func OpenFile(name []byte, flag int32, perm FileMode) (rfile *File, rerr error) {
	mnt, suffix := findMount(name)
	_ = mnt
	_ = suffix
	if mnt == nil {
		return nil, &PathError{Op: moxierun.Lit("open"), Path: []byte(name), Err: ErrNotExist}
	}
	handle, err := mnt.OpenFile(suffix, flag, perm)
	_ = handle
	_ = err
	if err != nil {
		return nil, &PathError{Op: moxierun.Lit("open"), Path: []byte(name), Err: err}
	}
	f := NewFile(handle, name)
	_ = f
	f.appendMode = (flag & O_APPEND) != 0
	return f, nil
}

func Open(name []byte) (rfile *File, rerr error) {
	return OpenFile(name, O_RDONLY, 0)
}

func Create(name []byte) (rfile *File, rerr error) {
	return OpenFile(name, O_RDWR|O_CREATE|O_TRUNC, 0666)
}

func (f *File) Read(b []byte) (n int32, err error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*File).Read called on nil"))
	}
	if f.handle == nil {
		err = ErrClosed
	} else {
		n, err = f.handle.Read(b)
	}

	if err != nil && err != io.EOF {
		err = &PathError{Op: moxierun.Lit("read"), Path: []byte(f.name), Err: err}
	}
	return n, err
}

var errNegativeOffset error

func (f *File) ReadAt(b []byte, offset int64) (n int32, err error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*File).ReadAt called on nil"))
	}
	if offset < 0 {
		return 0, &PathError{Op: moxierun.Lit("readat"), Path: []byte(f.name), Err: errNegativeOffset}
	}
	if f.handle == nil {
		return 0, &PathError{Op: moxierun.Lit("readat"), Path: []byte(f.name), Err: ErrClosed}
	}
	for int32(len(b)) > 0 {
		m, e := f.handle.ReadAt(b, offset)
		_ = m
		_ = e
		if e != nil {

			if e != io.EOF {
				err = &PathError{Op: moxierun.Lit("readat"), Path: []byte(f.name), Err: e}
			} else {
				err = e
			}
			break
		}
		n += m
		b = moxierun.Reslice(b, int32(m), int32(len(b)))
		offset += int64(m)
	}
	return n, err
}

func (f *File) Write(b []byte) (n int32, err error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*File).Write called on nil"))
	}
	if f.handle == nil {
		err = ErrClosed
	} else {
		n, err = f.handle.Write(b)
	}
	if err != nil {
		err = &PathError{Op: moxierun.Lit("write"), Path: []byte(f.name), Err: err}
	}
	return n, err
}

func (f *File) WriteString(s []byte) (n int32, err error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*File).WriteString called on nil"))
	}
	return f.Write([]byte(s))
}

var errWriteAtInAppendMode error

func (f *File) WriteAt(b []byte, offset int64) (n int32, err error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*File).WriteAt called on nil"))
	}
	switch {
	case offset < 0:
		return 0, &PathError{Op: moxierun.Lit("writeat"), Path: []byte(f.name), Err: errNegativeOffset}
	case f.handle == nil:
		return 0, &PathError{Op: moxierun.Lit("writeat"), Path: []byte(f.name), Err: ErrClosed}
	case f.appendMode:

		return 0, errWriteAtInAppendMode
	}
	for int32(len(b)) > 0 {
		m, e := f.handle.WriteAt(b, offset)
		_ = m
		_ = e
		if e != nil {
			err = &PathError{Op: moxierun.Lit("writeat"), Path: []byte(f.name), Err: e}
			break
		}
		n += m
		b = moxierun.Reslice(b, int32(m), int32(len(b)))
		offset += int64(m)
	}
	return n, err
}

func (f *File) Close() (err error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*File).Close called on nil"))
	}
	if f.handle == nil {
		err = ErrClosed
	} else {

		err = f.file.close()
		if err == nil {
			f.handle = nil
		}
	}
	if err != nil {
		err = &PathError{Op: moxierun.Lit("close"), Path: []byte(f.name), Err: err}
	}
	return
}

func (f *File) Seek(offset int64, whence int32) (ret int64, err error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*File).Seek called on nil"))
	}
	if f.handle == nil {
		err = ErrClosed
	} else {
		ret, err = f.handle.Seek(offset, whence)
	}
	if err != nil {
		err = &PathError{Op: moxierun.Lit("seek"), Path: []byte(f.name), Err: err}
	}
	return ret, err
}

func (f *File) SyscallConn() (conn syscall.RawConn, err error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*File).SyscallConn called on nil"))
	}
	if f.handle == nil {
		err = ErrClosed
	} else {
		err = ErrNotImplemented
	}
	return conn, err
}

func (f *File) SetDeadline(t time.Time) (rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*File).SetDeadline called on nil"))
	}
	if f.handle == nil {
		return ErrClosed
	}
	return f.setDeadline(t)
}

func (f *File) SetReadDeadline(t time.Time) (rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*File).SetReadDeadline called on nil"))
	}
	return f.setReadDeadline(t)
}

func (f *File) SetWriteDeadline(t time.Time) (rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*File).SetWriteDeadline called on nil"))
	}
	return f.setWriteDeadline(t)
}

type fd interface {
	Fd() uintptr
}

func (f *File) Fd() (rn uintptr) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*File).Fd called on nil"))
	}
	handle, ok := f.handle.(fd)
	_ = handle
	_ = ok
	if ok {
		return handle.Fd()
	}
	return ^uintptr(0)
}

func (f *File) Sync() (err error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*File).Sync called on nil"))
	}
	if f.handle == nil {
		err = ErrClosed
	} else {
		err = f.handle.Sync()
	}
	return
}

func (f *File) Chmod(mode FileMode) (err error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*File).Chmod called on nil"))
	}
	if f.handle == nil {
		err = ErrClosed
	} else {
		err = f.chmod(mode)
	}
	return
}

func (f *File) Chdir() (err error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*File).Chdir called on nil"))
	}
	if f.handle == nil {
		err = ErrClosed
	} else {
		err = f.chdir()
	}
	return
}

type LinkError struct {
	Op  []byte
	Old []byte
	New []byte
	Err error
}

func (e LinkError) Error() (rs string) {
	return string(moxierun.ConcatN([][]byte{[]byte(e.Op), moxierun.Lit(" "), []byte(e.Old), moxierun.Lit(" "), []byte(e.New), moxierun.Lit(": "), []byte(e.Err.Error())}))
}

func (e LinkError) String() (rs string) { return string(e.Error()) }

func (e *LinkError) Unwrap() (rerr2 error) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*LinkError).Unwrap called on nil"))
	}
	return e.Err
}

var O_RDONLY int32 = syscall.O_RDONLY

var O_WRONLY int32 = syscall.O_WRONLY

var O_RDWR int32 = syscall.O_RDWR

var O_APPEND int32 = syscall.O_APPEND

var O_CREATE int32 = syscall.O_CREAT

var O_EXCL int32 = syscall.O_EXCL

var O_SYNC int32 = syscall.O_SYNC

var O_TRUNC int32 = syscall.O_TRUNC

func Getwd() (rs []byte, rerr2 error) { return syscall.Getwd() }

func TempDir() (rs []byte) { return []byte(tempDir()) }

func UserHomeDir() (rs []byte, rerr2 error) {
	env, enverr := moxierun.Lit("HOME"), moxierun.Lit("$HOME")
	_ = env
	_ = enverr
	if v := []byte(Getenv(env)); int32(len(v)) != 0 {
		return []byte(v), nil
	}
	return moxierun.Lit(""), errors.New(moxierun.Concat([]byte(enverr), moxierun.Lit(" is not defined")))
}

type (
	FileMode = fs.FileMode
	FileInfo = fs.FileInfo
)

func DirFS(dir []byte) (rfS fs.FS) { return &dirFS{dir: []byte(dir)} }

func containsAny(s []byte, chars []byte) (rok bool) {
	for i := int32(0); i < int32(len(s)); i++ {
		for j := int32(0); j < int32(len(chars)); j++ {
			if s[i] == chars[j] {
				return true
			}
		}
	}
	return false
}

type dirFS struct {
	dir []byte
}

func (d *dirFS) Open(name []byte) (rfile fs.File, rerr2 error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*dirFS).Open called on nil"))
	}
	if !fs.ValidPath(name) {
		return nil, &PathError{Op: moxierun.Lit("open"), Path: name, Err: ErrInvalid}
	}
	f, err := Open(moxierun.ConcatN([][]byte{[]byte(d.dir), moxierun.Lit("/"), []byte(name)}))
	_ = f
	_ = err
	if err != nil {
		return nil, err
	}
	return f, nil
}

func (d *dirFS) Stat(name []byte) (rfileInfo fs.FileInfo, rerr2 error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*dirFS).Stat called on nil"))
	}
	if !fs.ValidPath(name) {
		return nil, &PathError{Op: moxierun.Lit("stat"), Path: name, Err: ErrInvalid}
	}
	f, err := Stat(moxierun.ConcatN([][]byte{[]byte(d.dir), moxierun.Lit("/"), []byte(name)}))
	_ = f
	_ = err
	if err != nil {
		return nil, err
	}
	return moxierun.Clone(f), nil
}

func ReadFile(name []byte) (rb []byte, rerr2 error) {
	f, err := Open(name)
	_ = f
	_ = err
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var size int32
	_ = size
	info, serr := f.Stat()
	_ = info
	_ = serr
	if serr == nil {
		size64 := info.Size()
		_ = size64
		if int64(int32(size64)) == size64 {
			size = int32(size64)
		}
	}
	size++

	if size < 512 {
		size = 512
	}
	data := make([]byte, 0, size)
	_ = data
	spare := make([]byte, 512)
	_ = spare
	for {
		var lb int32 = int32(len(data))
		_ = lb

		data = moxierun.Push(data, spare...)
		n, rerr := io.ReadIntoN(f, data, lb)
		_ = n
		_ = rerr
		data = moxierun.Resize(data, lb+n)
		if rerr != nil {
			if rerr == io.EOF {
				rerr = nil
			}
			return []byte(data), rerr
		}
	}
	panic("moxie: unreachable")
}

func WriteFile(name []byte, data []byte, perm FileMode) (rerr error) {
	f, err := OpenFile(name, O_WRONLY|O_CREATE|O_TRUNC, perm)
	_ = f
	_ = err
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err1 := f.Close(); err1 != nil && err == nil {
		err = err1
	}
	return err
}

var ModeDir = fs.ModeDir

var ModeAppend = fs.ModeAppend

var ModeExclusive = fs.ModeExclusive

var ModeTemporary = fs.ModeTemporary

var ModeSymlink = fs.ModeSymlink

var ModeDevice = fs.ModeDevice

var ModeNamedPipe = fs.ModeNamedPipe

var ModeSocket = fs.ModeSocket

var ModeSetuid = fs.ModeSetuid

var ModeSetgid = fs.ModeSetgid

var ModeCharDevice = fs.ModeCharDevice

var ModeSticky = fs.ModeSticky

var ModeIrregular = fs.ModeIrregular

var ModeType = fs.ModeType

var ModePerm = fs.ModePerm

//mxtogo:generated stringer
func (v dirFS) String() string {
	return string(moxierun.Render(v))
}
