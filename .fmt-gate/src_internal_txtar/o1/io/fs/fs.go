package fs

import (
	"moxieout/errors"
	"moxieout/internal/oserror"
	"moxieout/moxierun"
	"moxieout/time"
	"moxieout/unicode/utf8"
	"unsafe"
)

type FS interface {
	Open(name []byte) (File, error)
}

func ValidPath(name []byte) (valid bool) {
	if !utf8.ValidString(name) {
		return false
	}
	if moxierun.BytesEqual(name, moxierun.Lit(".")) {

		return true
	}

	for {
		var i int32 = 0
		_ = i
		for i < int32(len(name)) && name[i] != '/' {
			i++
		}
		elem := moxierun.Reslice(name, int32(0), int32(i))
		_ = elem
		if int32(len(elem)) == 0 || moxierun.BytesEqual(elem, moxierun.Lit(".")) || moxierun.BytesEqual(elem, moxierun.Lit("..")) {
			return false
		}
		if i == int32(len(name)) {
			return true
		}
		name = moxierun.Reslice(name, int32(i+1), int32(len(name)))
	}
	panic("moxie: unreachable")
}

type File interface {
	Stat() (FileInfo, error)
	Read([]byte) (int32, error)
	Close() error
}

type DirEntry interface {
	Name() []byte
	IsDir() bool
	Type() FileMode
	Info() (FileInfo, error)
}

type ReadDirFile interface {
	File
	ReadDir(n int32) ([]DirEntry, error)
}

var ErrInvalid error

var ErrPermission error

var ErrExist error

var ErrNotExist error

var ErrClosed error

type FileInfo interface {
	Name() []byte
	Size() int64
	Mode() FileMode
	ModTime() time.Time
	IsDir() bool
	Sys() unsafe.Pointer
}

type FileMode uint32

const (
	ModeDir        FileMode = 1 << (32 - 1 - 0)
	ModeAppend              = FileMode(1 << (32 - 1 - 1))
	ModeExclusive           = FileMode(1 << (32 - 1 - 2))
	ModeTemporary           = FileMode(1 << (32 - 1 - 3))
	ModeSymlink             = FileMode(1 << (32 - 1 - 4))
	ModeDevice              = FileMode(1 << (32 - 1 - 5))
	ModeNamedPipe           = FileMode(1 << (32 - 1 - 6))
	ModeSocket              = FileMode(1 << (32 - 1 - 7))
	ModeSetuid              = FileMode(1 << (32 - 1 - 8))
	ModeSetgid              = FileMode(1 << (32 - 1 - 9))
	ModeCharDevice          = FileMode(1 << (32 - 1 - 10))
	ModeSticky              = FileMode(1 << (32 - 1 - 11))
	ModeIrregular           = FileMode(1 << (32 - 1 - 12))
)

var ModeType FileMode = ModeDir | ModeSymlink | ModeNamedPipe | ModeSocket | ModeDevice | ModeCharDevice | ModeIrregular

var ModePerm FileMode = 0777

func (m FileMode) String() (s string) {
	var str = moxierun.Lit("dalTLDpSugct?")
	_ = str
	buf := make([]byte, 32)
	_ = buf
	var w int32 = 0
	_ = w
	for __moxie_i, c := range str {
		_ = __moxie_i
		_ = c
		var i int32 = int32(__moxie_i)
		_ = i
		if m&(1<<uint32(32-1-i)) != 0 {
			buf[w] = byte(c)
			w++
		}
	}
	if w == 0 {
		buf[w] = '-'
		w++
	}
	var rwx = moxierun.Lit("rwxrwxrwx")
	_ = rwx
	for __moxie_i, c := range rwx {
		_ = __moxie_i
		_ = c
		var i int32 = int32(__moxie_i)
		_ = i
		if m&(1<<uint32(9-1-i)) != 0 {
			buf[w] = byte(c)
		} else {
			buf[w] = '-'
		}
		w++
	}
	return string(moxierun.Push([]byte{}, moxierun.Reslice(buf, int32(0), int32(w))...))
}

func (m FileMode) IsDir() (isDir bool) { return m&ModeDir != 0 }

func (m FileMode) IsRegular() (regular bool) { return m&ModeType == 0 }

func (m FileMode) Perm() (perm FileMode) { return m & ModePerm }

func (m FileMode) Type() (modeType FileMode) { return m & ModeType }

type PathError struct {
	Op   []byte
	Path []byte
	Err  error
}

func (e PathError) Error() (msg string) {
	return string(moxierun.ConcatN([][]byte{[]byte(e.Op), moxierun.Lit(" "), []byte(e.Path), moxierun.Lit(": "), []byte(e.Err.Error())}))
}

func (e PathError) String() (msg string) { return string(e.Error()) }

func (e *PathError) Unwrap() (err error) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fs.(*PathError).Unwrap called on nil"))
	}
	return e.Err
}

func (e *PathError) Timeout() (timedOut bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fs.(*PathError).Timeout called on nil"))
	}
	t, ok := e.Err.(interface {
		Timeout() bool
	})
	_ = t
	_ = ok

	return ok && t.Timeout()
}

func init() {
	ErrInvalid = oserror.ErrInvalid
	ErrPermission = oserror.ErrPermission
	ErrExist = oserror.ErrExist
	ErrNotExist = oserror.ErrNotExist
	ErrClosed = oserror.ErrClosed
	SkipDir = errors.New(moxierun.Lit("skip this directory"))
	SkipAll = errors.New(moxierun.Lit("skip everything and stop the walk"))
}
